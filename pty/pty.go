// Package pty runs programs in a pseudo terminal, which is a pseudo console
// (ConPTY) on Windows.
package pty

import (
	"cmp"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/adrianliechti/go-cli/pty"
)

// Command is what to run.
type Command struct {
	// Line is the command with its arguments. On Windows, it goes to the
	// program as it is, with %variables% expanded. A shell on its own is
	// started as a login shell, unless it gets Args.
	Line string
	// Args are more arguments. They are not split.
	Args []string
	// Dir is where the program starts. One that does not exist is replaced
	// by the home directory.
	Dir string
	// Env has variables to set, or to remove with an empty value.
	Env map[string]string
	// Name and Version identify the terminal.
	Name, Version string
}

// Size is the size of a terminal, in cells and in pixels.
type Size struct{ Cols, Rows, Width, Height int }

// PTY is a running program.
type PTY interface {
	io.ReadWriter
	Resize(Size) error
	// Wait returns the exit code once the program ended.
	Wait() int
	// Foreground returns the name of the program that the shell runs right
	// now, "" if it waits at its prompt.
	Foreground() string
	// Dir returns the current directory of the program, "" if unknown.
	Dir() string
	// Close hangs up and does not wait. A program that does not end then is
	// killed.
	Close() error
	// Console reports whether this is a pseudo console of Windows.
	Console() bool
}

type program struct {
	*pty.Terminal
	pid    int
	exited chan struct{}
	code   int
}

// Start runs a command.
func Start(c Command, size Size) (PTY, error) {
	cmd, err := command(c)
	if err != nil {
		return nil, err
	}
	terminal, err := pty.StartTerminal(cmd, winsize(size))
	if err != nil {
		return nil, err
	}
	p := &program{Terminal: terminal, pid: cmd.Process.Pid, exited: make(chan struct{})}
	go func() {
		p.code = exitCode(terminal.Wait())
		close(p.exited)
	}()
	return p, nil
}

func winsize(s Size) pty.Winsize {
	clamp := func(v int) uint16 { return uint16(min(max(v, 0), 0xffff)) }
	return pty.Winsize{Cols: max(clamp(s.Cols), 1), Rows: max(clamp(s.Rows), 1), X: clamp(s.Width), Y: clamp(s.Height)}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return 1
	}
	if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return int(int32(exit.ExitCode()))
}

func (p *program) Resize(s Size) error { return p.Terminal.Resize(winsize(s)) }
func (p *program) Console() bool       { return runtime.GOOS == "windows" }

func (p *program) Wait() int {
	<-p.exited
	return p.code
}

func (p *program) Foreground() string {
	pid := p.Terminal.Foreground()
	if pid == 0 {
		return ""
	}
	return cmp.Or(processName(pid), "a program")
}

func (p *program) Dir() string {
	select {
	case <-p.exited:
		return ""
	default:
		return processDir(p.pid)
	}
}

func (p *program) Close() error {
	go p.Terminal.Close()
	return nil
}

// foreign are the variables by which programs would take this for another
// terminal: the one that the application was started from.
var foreign = []string{
	"TERM", "TERMINFO", "TERMCAP", "COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "TERM_SESSION_ID",
	"COLUMNS", "LINES", "WINDOWID", "VTE_VERSION", "WT_SESSION", "WT_PROFILE_ID", "ConEmuANSI", "ConEmuPID",
	"TMUX", "TMUX_PANE", "STY", "ZELLIJ", "LC_TERMINAL", "LC_TERMINAL_VERSION", "NVIM", "VIM", "VIMRUNTIME",
	"INSIDE_EMACS", "SHLVL", "SHELL_SESSION_ID", "XTERM_VERSION", "XTERM_LOCALE", "KONSOLE_VERSION",
}

var foreignPrefixes = []string{"ITERM_", "KITTY_", "GHOSTTY_", "WEZTERM_", "ALACRITTY_", "VSCODE_", "ZELLIJ_", "KONSOLE_"}

// environment adapts variables for a program in this terminal.
func environment(base []string, c Command) []string {
	same := func(a, b string) bool { return a == b }
	if filepath.Separator == '\\' {
		same = strings.EqualFold
	}
	drop := func(name string) bool {
		if slices.ContainsFunc(foreign, func(f string) bool { return same(f, name) }) {
			return true
		}
		for _, p := range foreignPrefixes {
			if strings.HasPrefix(name, p) {
				return true
			}
		}
		return false
	}
	env := slices.DeleteFunc(slices.Clone(base), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return drop(name)
	})
	set := func(name, value string) {
		env = slices.DeleteFunc(env, func(v string) bool {
			n, _, ok := strings.Cut(v, "=")
			return ok && n != "" && same(n, name)
		})
		if value != "" {
			env = append(env, name+"="+value)
		}
	}
	set("TERM", "xterm-256color")
	set("COLORTERM", "truecolor")
	set("TERM_PROGRAM", c.Name)
	set("TERM_PROGRAM_VERSION", c.Version)
	for name, value := range c.Env {
		if name != "" && !strings.ContainsAny(name, "=\x00") && !strings.Contains(value, "\x00") {
			set(name, value)
		}
	}
	return env
}

// directory returns a directory that exists.
func directory(dir string) string {
	home, _ := os.UserHomeDir()
	if dir == "~" {
		dir = home
	} else if rest, ok := strings.CutPrefix(dir, "~/"); ok {
		dir = filepath.Join(home, rest)
	}
	if dir != "" {
		if s, err := os.Stat(dir); err == nil && s.IsDir() {
			return dir
		}
	}
	return home
}
