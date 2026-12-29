//go:build unix

package pty

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/adrianliechti/go-cli/pty"
	"github.com/adrianliechti/go-cli/shlex"
)

type unixPTY struct {
	cmd    *exec.Cmd
	master *os.File
	exited chan struct{}
	code   int
	once   sync.Once
}

var shells = []string{"sh", "bash", "zsh", "fish", "nu", "pwsh", "dash", "ksh", "tcsh", "csh", "elvish", "xonsh"}

// Start runs a command.
func Start(c Command, size Size) (PTY, error) {
	cmd, err := command(c)
	if err != nil {
		return nil, err
	}
	cmd.Dir = directory(c.Dir)
	cmd.Env = append(environment(environ(), c), "PWD="+cmd.Dir)
	master, err := pty.StartWithSize(cmd, winsize(size))
	if err != nil {
		return nil, err
	}
	p := &unixPTY{cmd: cmd, master: master, exited: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if p.code = exit.ExitCode(); p.code < 0 {
				if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
					p.code = 128 + int(status.Signal())
				}
			}
		} else if err != nil {
			p.code = 1
		}
		close(p.exited)
	}()
	return p, nil
}

// command returns how to run a command. Applications have a short PATH on
// macOS, so everything but a shell runs in one.
func command(c Command) (*exec.Cmd, error) {
	line := strings.TrimSpace(c.Line)
	if line == "" {
		line = shlex.Quote(DefaultShell())
	}
	words, err := shlex.Split(line, true)
	if err != nil {
		return nil, err
	}
	if len(words) == 0 {
		return nil, errors.New("no command")
	}
	if rest, ok := strings.CutPrefix(words[0], "~/"); ok {
		home, _ := os.UserHomeDir()
		words[0] = filepath.Join(home, rest)
	}
	name := filepath.Base(words[0])
	if slices.Contains(shells, name) {
		path := Find(words[0])
		if path == "" {
			return nil, errors.New(words[0] + " was not found")
		}
		cmd := exec.Command(path, append(words[1:], c.Args...)...)
		if len(words) == 1 && len(c.Args) == 0 {
			cmd.Args[0] = "-" + name
		}
		return cmd, nil
	}
	shell := DefaultShell()
	if !slices.Contains(shells[:4], filepath.Base(shell)) {
		shell = "/bin/sh"
	}
	if len(c.Args) > 0 {
		line += " " + shlex.Join(c.Args)
	}
	return exec.Command(shell, "-l", "-c", "exec "+line), nil
}

// DefaultShell returns the user's shell.
func DefaultShell() string {
	if s := os.Getenv("SHELL"); s != "" && Find(s) != "" {
		return s
	}
	for _, s := range []string{"/bin/zsh", "/bin/bash"} {
		if Find(s) != "" {
			return s
		}
	}
	return "/bin/sh"
}

// Find returns the path of a program, "" if there is none.
func Find(name string) string {
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	if strings.Contains(name, "/") {
		return ""
	}
	home, _ := os.UserHomeDir()
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin", home + "/.local/bin", home + "/.cargo/bin", "/run/current-system/sw/bin", home + "/.nix-profile/bin"} {
		if path, err := exec.LookPath(filepath.Join(dir, name)); err == nil {
			return path
		}
	}
	return ""
}

func winsize(s Size) *pty.Winsize {
	clamp := func(v int) uint16 { return uint16(min(max(v, 0), 0xffff)) }
	return &pty.Winsize{Cols: max(clamp(s.Cols), 1), Rows: max(clamp(s.Rows), 1), X: clamp(s.Width), Y: clamp(s.Height)}
}

func (p *unixPTY) Read(b []byte) (int, error)  { return p.master.Read(b) }
func (p *unixPTY) Write(b []byte) (int, error) { return p.master.Write(b) }
func (p *unixPTY) Resize(s Size) error         { return pty.Setsize(p.master, winsize(s)) }
func (p *unixPTY) Console() bool               { return false }

func (p *unixPTY) Wait() int {
	<-p.exited
	return p.code
}

func (p *unixPTY) foreground() (pid int, idle bool) {
	select {
	case <-p.exited:
		return 0, true
	default:
	}
	group, err := pty.ForegroundProcessGroup(p.master)
	if err != nil || group <= 0 {
		return p.cmd.Process.Pid, true
	}
	return group, group == p.cmd.Process.Pid
}

func (p *unixPTY) Foreground() string {
	pid, idle := p.foreground()
	if idle {
		return ""
	}
	if name := processName(pid); name != "" {
		return name
	}
	return "a program"
}

func (p *unixPTY) Dir() string {
	select {
	case <-p.exited:
		return ""
	default:
		return processDir(p.cmd.Process.Pid)
	}
}

func (p *unixPTY) Close() error {
	p.once.Do(func() {
		go func() {
			defer p.master.Close()
			pid := p.cmd.Process.Pid
			// A shell passes the signal on to its jobs, which are in other
			// groups.
			if syscall.Kill(-pid, syscall.SIGHUP) != nil {
				syscall.Kill(pid, syscall.SIGHUP)
			}
			syscall.Kill(-pid, syscall.SIGCONT)
			select {
			case <-p.exited:
			case <-time.After(grace):
				if syscall.Kill(-pid, syscall.SIGKILL) != nil {
					p.cmd.Process.Kill()
				}
				<-p.exited
			}
		}()
	})
	return nil
}
