// Package pty runs programs in a pseudo terminal, which is a pseudo console
// (ConPTY) on Windows.
package pty

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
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

// PTY is a running program. Someone has to read it until it ends, also after
// Close: it does not end otherwise.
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
	// Close hangs up. A program that does not end then is killed.
	Close() error
	// Console reports whether this is a pseudo console of Windows.
	Console() bool
}

// grace is how long a program has to end after its terminal closed.
const grace = 2 * time.Second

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
