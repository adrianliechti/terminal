package pty

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/adrianliechti/go-cli/pty"
)

// bundledConsole uses the pseudo console that comes with the application as
// conpty.dll and OpenConsole.exe. Without it, the one of Windows has to do,
// which passes images and other new sequences on only in recent versions.
var bundledConsole = sync.OnceFunc(func() {
	path := os.Getenv("TERMINAL_CONPTY")
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		path = filepath.Join(filepath.Dir(exe), "conpty.dll")
	}
	_ = pty.LoadConsole(path)
})

// command returns how to run a command.
func command(c Command) (*exec.Cmd, error) {
	bundledConsole()
	line := strings.TrimSpace(c.Line)
	if line == "" {
		line = windows.EscapeArg(DefaultShell())
	}
	if s, err := registry.ExpandString(line); err == nil {
		line = s
	}
	dir := directory(c.Dir)
	name, rest := cutProgram(line)
	if isWSL(name) && c.Dir != "" && !strings.Contains(rest, "--cd") {
		// WSL has directories that only it knows.
		if c.Dir == "~" || strings.HasPrefix(c.Dir, "/") || dir == c.Dir {
			line = windows.EscapeArg(name) + " --cd " + windows.EscapeArg(c.Dir) + " " + strings.TrimSpace(rest)
		}
	}
	for _, a := range c.Args {
		line += " " + windows.EscapeArg(a)
	}
	cmd := exec.Command(name)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: line}
	cmd.Dir = dir
	cmd.Env = consoleEnvironment(c)
	return cmd, nil
}

// cutProgram splits a command line after the program. Like Windows, it finds
// one with spaces in its path without quotes.
func cutProgram(line string) (program, rest string) {
	if s, ok := strings.CutPrefix(line, `"`); ok {
		program, rest, _ = strings.Cut(s, `"`)
		return program, rest
	}
	for i, r := range line {
		if r == ' ' && Find(line[:i]) != "" {
			return line[:i], line[i+1:]
		}
	}
	if Find(line) != "" {
		return line, ""
	}
	program, rest, _ = strings.Cut(line, " ")
	return program, rest
}

func isWSL(program string) bool {
	name := strings.ToLower(filepath.Base(program))
	return name == "wsl.exe" || name == "wsl"
}

// consoleEnvironment returns the variables as a new session would have them,
// for changes since the application started to show. Those that describe the
// terminal are passed on to WSL.
func consoleEnvironment(c Command) []string {
	base, err := windows.GetCurrentProcessToken().Environ(false)
	if err != nil || len(base) == 0 {
		base = os.Environ()
	}
	env := environment(base, c)
	share := []string{"COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION"}
	for name := range c.Env {
		if !strings.EqualFold(name, "PATH") && !strings.EqualFold(name, "WSLENV") {
			share = append(share, name)
		}
	}
	at := slices.IndexFunc(env, func(v string) bool { return strings.HasPrefix(strings.ToUpper(v), "WSLENV=") })
	given := ""
	if at >= 0 {
		given = env[at][len("WSLENV="):]
		env = slices.Delete(env, at, at+1)
	}
	has := strings.Split(given, ":")
	for _, name := range share {
		if !slices.ContainsFunc(has, func(v string) bool { n, _, _ := strings.Cut(v, "/"); return n == name }) {
			has = append(has, name)
		}
	}
	return append(env, "WSLENV="+strings.Trim(strings.Join(has, ":"), ":"))
}

func processName(pid int) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	path := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(h, 0, &path[0], &size) != nil {
		return ""
	}
	name := filepath.Base(windows.UTF16ToString(path[:size]))
	return strings.TrimSuffix(strings.ToLower(name), ".exe")
}

func processDir(int) string { return "" }

// DefaultShell returns the best shell there is.
func DefaultShell() string {
	for _, name := range []string{"pwsh.exe", "powershell.exe", "cmd.exe"} {
		if path := Find(name); path != "" {
			return path
		}
	}
	return "cmd.exe"
}

// Find returns the path of a program, "" if there is none.
func Find(name string) string {
	path, _ := exec.LookPath(name)
	return path
}
