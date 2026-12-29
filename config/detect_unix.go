//go:build unix

package config

import (
	"os"
	"path/filepath"

	"github.com/adrianliechti/go-cli/shlex"

	"github.com/adrianliechti/terminal/pty"
)

func systemSSH() string { return "/etc/ssh/ssh_config" }

// names are the shells worth offering. /etc/shells also has ones that make
// no good terminal.
var names = map[string]string{
	"zsh": "Zsh", "bash": "Bash", "fish": "Fish", "nu": "Nushell", "pwsh": "PowerShell",
	"elvish": "Elvish", "xonsh": "Xonsh", "sh": "Shell",
}

// shells returns the profiles of the shells, the user's own first.
func shells() []Profile {
	own := pty.DefaultShell()
	list := []Profile{shellProfile(own)}
	for _, name := range []string{"zsh", "bash", "fish", "nu", "pwsh", "elvish", "xonsh"} {
		if name == filepath.Base(own) {
			continue
		}
		if path := pty.Find(name); path != "" {
			list = append(list, shellProfile(path))
		}
	}
	return list
}

func shellProfile(path string) Profile {
	base := filepath.Base(path)
	name := names[base]
	if name == "" {
		name = base
	}
	icon := base
	if _, err := os.Stat(path); err != nil {
		icon = ""
	}
	return Profile{ID: base, Name: name, Source: "shell", Icon: icon, Command: shlex.Quote(path)}
}
