package config

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/adrianliechti/terminal/pty"
)

func systemSSH() string { return filepath.Join(os.Getenv("ProgramData"), "ssh", "ssh_config") }

// shells returns the profiles of the shells and the Linux distributions, the
// best one first.
func shells() []Profile {
	var list []Profile
	add := func(id, name, icon, path string) {
		if path == "" {
			return
		}
		if _, err := os.Stat(path); err != nil {
			return
		}
		for _, p := range list {
			if p.ID == id {
				return
			}
		}
		list = append(list, Profile{ID: id, Name: name, Source: "shell", Icon: icon, Command: windows.EscapeArg(path)})
	}
	home, _ := os.UserHomeDir()
	programs, x86, local := os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")
	system := filepath.Join(os.Getenv("SystemRoot"), "System32")

	for _, dir := range []string{programs, x86} {
		found, _ := filepath.Glob(filepath.Join(dir, "PowerShell", "*", "pwsh.exe"))
		for i := len(found) - 1; i >= 0; i-- { // the latest version first
			version := filepath.Base(filepath.Dir(found[i]))
			if strings.Contains(version, "preview") {
				add("pwsh-preview", "PowerShell Preview", "pwsh", found[i])
			} else {
				add("pwsh", "PowerShell", "pwsh", found[i])
			}
		}
	}
	for _, path := range []string{
		filepath.Join(local, "Microsoft", "WindowsApps", "pwsh.exe"),
		filepath.Join(home, ".dotnet", "tools", "pwsh.exe"),
		filepath.Join(home, "scoop", "shims", "pwsh.exe"),
		pty.Find("pwsh.exe"),
	} {
		add("pwsh", "PowerShell", "pwsh", path)
	}
	add("powershell", "Windows PowerShell", "powershell", filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"))
	add("cmd", "Command Prompt", "cmd", filepath.Join(system, "cmd.exe"))
	for _, dir := range []string{programs, x86, filepath.Join(local, "Programs")} {
		n := len(list)
		add("git-bash", "Git Bash", "bash", filepath.Join(dir, "Git", "bin", "bash.exe"))
		if len(list) > n {
			list[n].Command += " -i -l"
		}
	}
	add("nu", "Nushell", "nu", pty.Find("nu.exe"))

	wsl := filepath.Join(system, "wsl.exe")
	if _, err := os.Stat(wsl); err == nil {
		for _, name := range distributions() {
			list = append(list, Profile{
				ID: "wsl-" + name, Name: name, Source: "wsl", Icon: "linux", Dir: "~",
				Command: windows.EscapeArg(wsl) + " -d " + windows.EscapeArg(name),
			})
		}
	}
	return list
}

// distributions returns the installed Linux distributions. Asking wsl.exe
// would start it.
func distributions() (names []string) {
	const path = `Software\Microsoft\Windows\CurrentVersion\Lxss`
	root, err := registry.OpenKey(registry.CURRENT_USER, path, registry.READ)
	if err != nil {
		return nil
	}
	defer root.Close()
	first, _, _ := root.GetStringValue("DefaultDistribution")
	keys, _ := root.ReadSubKeyNames(-1)
	for _, id := range keys {
		if !strings.HasPrefix(id, "{") {
			continue
		}
		key, err := registry.OpenKey(root, id, registry.READ)
		if err != nil {
			continue
		}
		name, _, err := key.GetStringValue("DistributionName")
		key.Close()
		// These are parts of other applications.
		if err != nil || strings.HasPrefix(name, "docker-desktop") || strings.HasPrefix(name, "rancher-desktop") {
			continue
		}
		if strings.EqualFold(id, first) {
			names = append([]string{name}, names...)
		} else {
			names = append(names, name)
		}
	}
	return names
}
