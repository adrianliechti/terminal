package pty

import (
	"os"
	"os/exec"
	"strings"
	"sync"
)

// locale returns the user's language for programs. Applications do not get
// one from the system.
var locale = sync.OnceValue(func() string {
	out, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLocale").Output()
	name, _, _ := strings.Cut(strings.TrimSpace(string(out)), "@")
	if err == nil && name != "" && !strings.ContainsAny(name, "/.") {
		name += ".UTF-8"
		if _, err := os.Stat("/usr/share/locale/" + name); err == nil {
			return name
		}
	}
	return "en_US.UTF-8"
})

func environ() []string {
	env := os.Environ()
	if os.Getenv("LANG") == "" && os.Getenv("LC_ALL") == "" {
		env = append(env, "LANG="+locale())
	}
	return env
}
