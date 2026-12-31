//go:build unix

package pty

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/adrianliechti/go-cli/shlex"
)

var shells = []string{"sh", "bash", "zsh", "fish", "nu", "pwsh", "dash", "ksh", "tcsh", "csh", "elvish", "xonsh"}

// command returns how to run a command.
func command(c Command) (*exec.Cmd, error) {
	cmd, err := shellCommand(c)
	if err != nil {
		return nil, err
	}
	cmd.Dir = directory(c.Dir)
	cmd.Env = append(environment(environ(), c), "PWD="+cmd.Dir)
	return cmd, nil
}

// shellCommand returns the command itself. Applications have a short PATH on
// macOS, so everything but a shell runs in one.
func shellCommand(c Command) (*exec.Cmd, error) {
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
