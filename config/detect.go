package config

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Detect finds the shells of this computer and the hosts of SSH.
func Detect() []Profile {
	list := shells()
	home, _ := os.UserHomeDir()
	files := []string{filepath.Join(home, ".ssh", "config"), systemSSH()}
	for _, host := range sshHosts(files) {
		list = append(list, Profile{
			ID: "ssh-" + host, Name: "SSH - " + host, Source: "ssh", Icon: "ssh", Command: "ssh " + host,
		})
	}
	return list
}

// sshHosts returns the hosts with an address of their own in configurations
// of SSH.
func sshHosts(files []string) (hosts []string) {
	seen := map[string]bool{}
	done := map[string]bool{}
	var read func(path string)
	read = func(path string) {
		f, err := os.Open(path)
		if err != nil {
			return
		}
		defer f.Close()
		if done[path] {
			return
		}
		done[path] = true
		var names []string
		s := bufio.NewScanner(f)
		for s.Scan() {
			line := strings.TrimSpace(s.Text())
			if line == "" || line[0] == '#' {
				continue
			}
			i := strings.IndexAny(line, " \t=")
			if i < 0 {
				continue
			}
			key, value := strings.ToLower(line[:i]), strings.TrimSpace(strings.TrimLeft(line[i:], " \t="))
			switch key {
			case "host":
				names = strings.Fields(value)
			case "match":
				names = nil
			case "hostname":
				for _, n := range names {
					n = strings.Trim(n, `"`)
					if !seen[n] && validHost(n) {
						seen[n] = true
						hosts = append(hosts, n)
					}
				}
				names = nil
			case "include":
				for _, pattern := range strings.Fields(value) {
					pattern = strings.Trim(pattern, `"`)
					if rest, ok := strings.CutPrefix(pattern, "~/"); ok {
						home, _ := os.UserHomeDir()
						pattern = filepath.Join(home, rest)
					} else if !filepath.IsAbs(pattern) {
						pattern = filepath.Join(filepath.Dir(path), pattern)
					}
					list, _ := filepath.Glob(pattern)
					slices.Sort(list)
					for _, p := range list {
						read(p)
					}
				}
			}
		}
	}
	for _, f := range files {
		if f != "" {
			read(f)
		}
	}
	return hosts
}

// validHost reports whether a name can be in a command as it is: no pattern,
// and nothing that a shell or ssh would take for something else.
func validHost(s string) bool {
	return s != "" && s[0] != '-' && !strings.ContainsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(".-_@:", r))
	})
}
