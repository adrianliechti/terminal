package app

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/adrianliechti/go-cli/shlex"

	"github.com/adrianliechti/terminal/pty"
)

// shellFiles make shells tell their directory, their prompts and the results
// of commands (OSC 7 and 133), and what runs as the title.
//
//go:embed all:shell
var shellFiles embed.FS

// shellDir has the files where shells find them.
var shellDir = sync.OnceValue(func() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	dir := filepath.Join(cache, "Terminal", "shell")
	err = fs.WalkDir(shellFiles, "shell", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		to := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(path, "shell")))
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		data, err := shellFiles.ReadFile(path)
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(to); err == nil && string(old) == string(data) {
			return nil
		}
		return os.WriteFile(to, data, 0o644)
	})
	if err != nil {
		return ""
	}
	return dir
})

// integrate changes a command for its shell to read them. What a shell
// starts with otherwise stays as it is.
func integrate(c *pty.Command) {
	dir := shellDir()
	if dir == "" {
		return
	}
	line := strings.TrimSpace(c.Line)
	name := ""
	if runtime.GOOS == "windows" {
		name = strings.TrimSuffix(strings.ToLower(filepath.Base(strings.Trim(line, `"`))), ".exe")
	} else {
		if line == "" {
			line = shlex.Quote(pty.DefaultShell())
		}
		words, err := shlex.Split(line, true)
		if err != nil || len(words) != 1 {
			return // it has arguments of its own
		}
		name = filepath.Base(words[0])
	}
	env := map[string]string{}
	for k, v := range c.Env {
		env[k] = v
	}
	c.Env = env
	set := func(name, value string) {
		if _, ok := env[name]; !ok {
			env[name] = value
		}
	}
	switch name {
	case "zsh":
		// zsh reads the first file from there, which sets it back.
		old, ok := env["ZDOTDIR"]
		if !ok {
			old = os.Getenv("ZDOTDIR")
		}
		set("TERMINAL_ZDOTDIR", old)
		env["ZDOTDIR"] = filepath.Join(dir, "zsh")
	case "bash":
		if runtime.GOOS == "windows" {
			return
		}
		// A login shell has no option for another file, so this one reads
		// what a login shell would.
		c.Args = append([]string{"--rcfile", filepath.Join(dir, "bash", "terminal.bash")}, c.Args...)
	case "fish":
		data := os.Getenv("XDG_DATA_DIRS")
		if data == "" {
			data = "/usr/local/share:/usr/share"
		}
		set("XDG_DATA_DIRS", dir+":"+data)
		set("TERMINAL_DATA_DIR", dir)
	case "pwsh", "powershell":
		c.Args = append([]string{"-NoLogo", "-NoExit", "-Command", ". '" + strings.ReplaceAll(filepath.Join(dir, "powershell", "terminal.ps1"), "'", "''") + "'"}, c.Args...)
	case "cmd":
		set("PROMPT", `$e]133;D$e\$e]133;A$e\$e]9;9;$P$e\$P$G$e]133;B$e\`)
	}
}
