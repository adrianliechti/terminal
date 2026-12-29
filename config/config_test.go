package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var found = []Profile{
	{ID: "zsh", Name: "Zsh", Source: "shell", Command: "/bin/zsh"},
	{ID: "bash", Name: "Bash", Source: "shell", Command: "/bin/bash"},
}

func open(t *testing.T, content string) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dir", "settings.json")
	if content != "" {
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return Open(path, found)
}

func ids(list []Profile) (s []string) {
	for _, p := range list {
		s = append(s, p.ID)
	}
	return s
}

func TestInheritance(t *testing.T) {
	s := open(t, `{
		"defaultProfile": "work",
		"copyOnSelect": true,
		"unknown": 1,
		"profiles": {
			"defaults": {"font": {"size": 18}, "environment": {"A": "1"}, "bellStyle": ["sound"]},
			"list": [
				{"id": "work", "name": "Work", "command": "ssh work", "font": {"weight": 500}, "environment": {"B": "2"}},
				{"id": "bash", "name": "My Bash", "colorScheme": "Dracula"},
				{"id": "wsl-Old", "source": "wsl", "name": "gone"}
			]
		}
	}`)
	if err := s.Problem(); err != nil {
		t.Fatal(err)
	}
	if got := ids(s.Profiles()); !slices.Equal(got, []string{"work", "bash", "zsh"}) {
		t.Errorf("profiles %v", got)
	}
	p := s.Profile("")
	if p.ID != "work" || p.Font.Size != 18 || p.Font.Weight != 500 || p.Font.Family != "Cascadia Mono" ||
		p.Environment["A"] != "1" || p.Environment["B"] != "2" || p.Bell[0] != "sound" {
		t.Errorf("%+v", p)
	}
	p = s.Profile("bash")
	if p.Name != "My Bash" || p.Command != "/bin/bash" || p.Scheme != (SchemePair{"Dracula", "Dracula"}) || len(p.Environment) != 1 {
		t.Errorf("%+v", p)
	}
	if p = s.Profile("zsh"); p.Font.Size != 18 || p.Scheme.Light != "Graphite Light" {
		t.Errorf("%+v", p)
	}
	if !s.Get().CopyOnSelect || !s.Get().TrimPaste {
		t.Error("settings")
	}
	if !strings.Contains(string(s.Raw()), "unknown") {
		t.Error("an unknown setting got lost")
	}
}

func TestMistakes(t *testing.T) {
	for content, want := range map[string]string{
		"{\n\"theme\": \"dark\",\n}":                                       "line 3",
		"{\n\n\"initialCols\": \"x\"}":                                     "line 3",
		`{"profiles": {"list": [{"name": "x"}]}}`:                          "no id",
		`{"profiles": {"list": [{"id": "x"}, {"id": "x"}]}}`:               "no id of its own",
		`{"profiles": {"defaults": {"padding": "a"}}}`:                     "defaults",
		`{"schemes": [{"name": "x", "red": "redd"}]}`:                      "not a color",
		`{"schemes": [{"red": "#ff0000"}]}`:                                "no name",
		`{"profiles": {"list": [{"id": "x", "font": {"size": "large"}}]}}`: "profile 1",
	} {
		s := open(t, content)
		if err := s.Problem(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", content, err)
		}
		if len(s.Profiles()) != 2 || s.Get().Theme != "system" {
			t.Errorf("%s: no settings to go on with", content)
		}
		// Changing something in the application keeps what was there.
		if err := s.Save(json.RawMessage(`{"theme": "light"}`)); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(s.Path() + ".broken"); string(data) != content {
			t.Errorf("%s: the file is lost: %s", content, data)
		}
		if s.Problem() != nil || s.Get().Theme != "light" {
			t.Error("not saved")
		}
	}
}

func TestSave(t *testing.T) {
	s := open(t, "")
	if string(s.Raw()) != "{}" || s.Get().DefaultProfile != "zsh" {
		t.Fatalf("%s %s", s.Raw(), s.Get().DefaultProfile)
	}
	if err := s.Save(json.RawMessage(`{"profiles":{"list":[{"id":"zsh","hidden":true}]}}`)); err != nil {
		t.Fatal(err)
	}
	if s.Get().DefaultProfile != "bash" {
		t.Error("the default profile is hidden")
	}
	if s.Reload() {
		t.Error("reloaded what it wrote")
	}
	if err := s.Save(json.RawMessage(`{"initialCols":"a"}`)); err == nil || s.Get().InitialCols != 110 {
		t.Error("saved a mistake")
	}
	other := Open(s.Path(), found)
	if !other.Profile("zsh").Hidden {
		t.Error("not in the file")
	}
	// With the mark that some editors on Windows write.
	os.WriteFile(s.Path(), []byte("\ufeff{\"theme\": \"dark\"}"), 0o600)
	other.stamp = other.stamp.Add(1)
	if !other.Reload() || other.Problem() != nil || other.Get().Theme != "dark" {
		t.Error(other.Problem())
	}
}

func TestSchemes(t *testing.T) {
	for _, c := range Builtin() {
		if th := c.Theme(); th.Foreground == th.Background || th.Selection == th.Background || th.Palette[1] == th.Foreground {
			t.Errorf("%s: %+v", c.Name, th)
		}
	}
	s := open(t, `{"schemes": [{"name": "Nord", "background": "#123"}]}`)
	if th := s.Scheme("Nord", true).Theme(); th.Background.String() != "#112233" {
		t.Error(th.Background)
	}
	if s.Scheme("missing", false).Name != "Graphite Light" {
		t.Error("no fallback")
	}
}

func TestSSH(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config"), []byte("Include more\nHost *\n  User me\nHost web db *.example\n\tHostName=10.0.0.1\nHost none\nHost -oProxyCommand=x a;b\nHostName x\nMatch all\nHostName y\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "more"), []byte("Include config\nhost first\nhostname f.example\n"), 0o600)
	if got := sshHosts([]string{filepath.Join(dir, "config"), ""}); !slices.Equal(got, []string{"first", "web", "db"}) {
		t.Error(got)
	}
}

// TestActions checks that no key does two things.
func TestActions(t *testing.T) {
	for _, mac := range []bool{true, false} {
		keys := map[string]string{}
		for _, a := range actions(mac) {
			for _, k := range a.Keys {
				if keys[k] != "" {
					t.Errorf("%s is for %s and %s", k, keys[k], a.ID)
				}
				keys[k] = a.ID
			}
		}
	}
}

func TestDetect(t *testing.T) {
	list := Detect()
	if len(list) == 0 || list[0].Command == "" || list[0].Name == "" {
		t.Fatalf("%+v", list)
	}
	for _, p := range list {
		t.Logf("%s: %s, %s", p.ID, p.Name, p.Command)
	}
}
