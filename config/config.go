// Package config holds the settings of the application and its profiles,
// which work as in Windows Terminal: every profile inherits what it does not
// set from the defaults, and the shells found on the computer have profiles
// without anyone writing them.
package config

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Settings are the settings with their defaults filled in.
type Settings struct {
	DefaultProfile string `json:"defaultProfile"`
	Theme          string `json:"theme"` // system, dark, light

	// The size of a new window, in cells.
	InitialCols int  `json:"initialCols"`
	InitialRows int  `json:"initialRows"`
	RestoreTabs bool `json:"restoreTabs"`

	CopyOnSelect      bool   `json:"copyOnSelect"`
	TrimBlock         bool   `json:"trimBlockSelection"`
	TrimPaste         bool   `json:"trimPaste"`
	WarnPasteLines    bool   `json:"warnAboutMultiLinePaste"`
	WarnPasteSize     bool   `json:"warnAboutLargePaste"`
	WordDelimiters    string `json:"wordDelimiters"`
	RightClick        string `json:"rightClick"`        // menu, paste
	ConfirmClose      string `json:"confirmClose"`      // running, always, never
	OptionAsMeta      string `json:"optionAsMeta"`      // none, left, right, both
	ScrollMultiplier  int    `json:"scrollMultiplier"`  // in percent
	ClipboardWrite    bool   `json:"clipboardWrite"`    // by programs (OSC 52)
	ClipboardRead     string `json:"clipboardRead"`     // ask, always, never
	Notifications     bool   `json:"notifications"`     // of programs
	ShellIntegration  bool   `json:"shellIntegration"`  // set up in shells
	DimInactivePanes  bool   `json:"dimInactivePanes"`  //
	FocusFollowsMouse bool   `json:"focusFollowsMouse"` //

	// Keys are the key combinations of actions other than their defaults.
	Keys map[string][]string `json:"keybindings"`

	Profiles struct {
		Defaults json.RawMessage   `json:"defaults"`
		List     []json.RawMessage `json:"list"`
	} `json:"profiles"`

	// Schemes are color schemes besides the ones that come along, or
	// instead of them.
	Schemes []Scheme `json:"schemes"`
}

// Profile is a profile with everything it inherits filled in.
type Profile struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"` // what found it, "" for one the user made
	Hidden bool   `json:"hidden"`
	Icon   string `json:"icon"`

	Command     string            `json:"command"`
	Dir         string            `json:"startingDirectory"`
	Environment map[string]string `json:"environment"`
	CloseOnExit string            `json:"closeOnExit"` // graceful, always, never

	TabTitle      string `json:"tabTitle"`
	TabColor      string `json:"tabColor"`
	SuppressTitle bool   `json:"suppressApplicationTitle"`

	Font struct {
		Family     string  `json:"family"`
		Size       float64 `json:"size"` // in points: pixels of a screen without scaling
		Weight     int     `json:"weight"`
		BoldWeight int     `json:"boldWeight"`
		LineHeight float64 `json:"lineHeight"`
		CellWidth  float64 `json:"cellWidth"`
		Ligatures  bool    `json:"ligatures"`
	} `json:"font"`
	Scheme      SchemePair `json:"colorScheme"`
	Padding     int        `json:"padding"`
	CursorShape string     `json:"cursorShape"` // bar, block, underline
	CursorBlink bool       `json:"cursorBlink"`
	// BoldText is how bold text shows: bold, bright or all.
	BoldText string `json:"intenseTextStyle"`

	History     int      `json:"historySize"`
	SnapOnInput bool     `json:"snapOnInput"`
	Bell        []string `json:"bellStyle"` // flash, sound, tab, attention
	Scrollbar   bool     `json:"scrollbar"`
}

// SchemePair names the color schemes for dark and light mode. In the file it
// can also be one name for both.
type SchemePair struct {
	Dark  string `json:"dark"`
	Light string `json:"light"`
}

func (p *SchemePair) UnmarshalJSON(data []byte) error {
	var name string
	if json.Unmarshal(data, &name) == nil {
		p.Dark, p.Light = name, name
		return nil
	}
	type plain SchemePair
	return json.Unmarshal(data, (*plain)(p))
}

// defaults are the settings that nobody changed.
func defaults() Settings {
	return Settings{
		Theme: "system", InitialCols: 110, InitialRows: 32,
		TrimBlock: true, TrimPaste: true, WarnPasteLines: true, WarnPasteSize: true,
		WordDelimiters: " ()\"'`,;<>[]{}|│┃", RightClick: "menu", ConfirmClose: "running",
		OptionAsMeta: "none", ScrollMultiplier: 100, ClipboardWrite: true, ClipboardRead: "ask",
		Notifications: true, ShellIntegration: true, DimInactivePanes: true,
	}
}

func defaultProfile() Profile {
	p := Profile{
		CloseOnExit: "graceful", Scheme: SchemePair{Dark: "Graphite Dark", Light: "Graphite Light"},
		Padding: 10, CursorShape: "bar", CursorBlink: true, BoldText: "bold", History: 10000,
		SnapOnInput: true, Bell: []string{"flash", "tab"}, Scrollbar: true,
	}
	p.Font.Family, p.Font.Size, p.Font.Weight, p.Font.BoldWeight = "Cascadia Mono", 14, 400, 700
	p.Font.LineHeight, p.Font.CellWidth, p.Font.Ligatures = 1, 1, true
	return p
}

// overlay sets the fields that JSON has. null is as good as nothing.
func overlay(data json.RawMessage, into any) error {
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, into)
}

// Store reads and writes the settings file. It keeps what it does not know.
type Store struct {
	path string

	mu       sync.Mutex
	raw      []byte
	settings Settings
	found    []Profile
	profiles []Profile
	schemes  []Scheme
	stamp    time.Time
	problem  error
}

// Dir returns the directory of the application's files.
func Dir() (string, error) {
	if dir := os.Getenv("TERMINAL_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "Terminal"), err
}

// Open reads the settings. The profiles found on the computer are given. A
// file with mistakes is left alone; Problem tells about it.
func Open(path string, found []Profile) *Store {
	s := &Store{path: path, found: found}
	if err := s.apply(nil); err != nil {
		panic(err)
	}
	s.Reload()
	return s
}

// Path returns where the file is.
func (s *Store) Path() string { return s.path }

// Reload reads the file if it changed, and reports whether it did.
func (s *Store) Reload() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	info, err := os.Stat(s.path)
	if err != nil || info.ModTime().Equal(s.stamp) {
		return false
	}
	s.stamp = info.ModTime()
	data, err := os.ReadFile(s.path)
	if err != nil || bytes.Equal(data, s.raw) {
		return false
	}
	s.problem = s.apply(data)
	return true
}

// Problem returns what is wrong with the file. The settings before are in
// use then.
func (s *Store) Problem() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.problem
}

// apply takes settings on if they have no mistakes.
func (s *Store) apply(data []byte) error {
	settings := defaults()
	data = bytes.TrimPrefix(data, []byte("\ufeff"))
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &settings); err != nil {
			return describe(data, err)
		}
	}
	base := defaultProfile()
	if err := overlay(settings.Profiles.Defaults, &base); err != nil {
		return fmt.Errorf("the profile defaults: %w", err)
	}
	var profiles []Profile
	for i, raw := range settings.Profiles.List {
		var head struct{ ID, Source string }
		if err := overlay(raw, &head); err != nil {
			return fmt.Errorf("profile %d: %w", i+1, err)
		}
		if head.ID == "" || slices.ContainsFunc(profiles, func(p Profile) bool { return p.ID == head.ID }) {
			return fmt.Errorf("profile %d has no id of its own", i+1)
		}
		p := inherit(base, nil)
		if at := slices.IndexFunc(s.found, func(f Profile) bool { return f.ID == head.ID }); at >= 0 {
			p = inherit(base, &s.found[at])
		} else if head.Source != "" {
			// What it was for is gone. Its settings stay in the file.
			continue
		}
		if err := overlay(raw, &p); err != nil {
			return fmt.Errorf("profile %d: %w", i+1, err)
		}
		p.ID = head.ID
		profiles = append(profiles, p)
	}
	for i := range s.found {
		f := &s.found[i]
		if !slices.ContainsFunc(profiles, func(p Profile) bool { return p.ID == f.ID }) {
			profiles = append(profiles, inherit(base, f))
		}
	}
	for i := range profiles {
		p := &profiles[i]
		p.Name = cmp.Or(p.Name, p.Command, "Profile")
		p.Font.Size = min(max(p.Font.Size, 5), 200)
		p.History = min(max(p.History, 0), 1_000_000)
		p.Padding = min(max(p.Padding, 0), 200)
	}
	if !slices.ContainsFunc(profiles, func(p Profile) bool { return p.ID == settings.DefaultProfile && !p.Hidden }) {
		settings.DefaultProfile = ""
		for _, p := range profiles {
			if !p.Hidden {
				settings.DefaultProfile = p.ID
				break
			}
		}
	}
	schemes := Builtin()
	for _, c := range settings.Schemes {
		if c.Name == "" {
			return errors.New("a color scheme has no name")
		}
		if at := slices.IndexFunc(schemes, func(b Scheme) bool { return b.Name == c.Name }); at >= 0 {
			schemes[at] = c
		} else {
			schemes = append(schemes, c)
		}
	}
	s.raw, s.settings, s.profiles, s.schemes = data, settings, profiles, schemes
	return nil
}

// inherit returns a profile with the values of the defaults, except for what
// makes the found one what it is.
func inherit(base Profile, found *Profile) Profile {
	p := base
	p.ID, p.Name, p.Source, p.Hidden, p.Icon = "", "", "", false, base.Icon
	p.Environment = maps.Clone(base.Environment)
	p.Bell = slices.Clone(base.Bell)
	if found != nil {
		p.ID, p.Name, p.Source, p.Command = found.ID, found.Name, found.Source, found.Command
		p.Icon = cmp.Or(found.Icon, p.Icon)
		if found.Dir != "" {
			p.Dir = found.Dir
		}
	}
	return p
}

// describe tells where a mistake is.
func describe(data []byte, err error) error {
	var syntax *json.SyntaxError
	var kind *json.UnmarshalTypeError
	at := int64(-1)
	if errors.As(err, &syntax) {
		at = syntax.Offset
	} else if errors.As(err, &kind) {
		at = kind.Offset
	}
	if at < 0 || at > int64(len(data)) {
		return err
	}
	return fmt.Errorf("line %d: %w", 1+bytes.Count(data[:at], []byte("\n")), err)
}

// Get returns the settings.
func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

// Raw returns the content of the file as it is in use.
func (s *Store) Raw() json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(bytes.TrimSpace(s.raw)) == 0 {
		return json.RawMessage("{}")
	}
	return slices.Clone(s.raw)
}

// Profiles returns the profiles, also the hidden ones.
func (s *Store) Profiles() []Profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.profiles)
}

// Defaults returns what profiles inherit, as they would without the user's
// changes if original is set.
func (s *Store) Defaults(original bool) Profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := defaultProfile()
	if !original {
		overlay(s.settings.Profiles.Defaults, &p)
	}
	return p
}

// Profile returns a profile, or the default one if there is none with the ID.
func (s *Store) Profile(id string) Profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, want := range []string{id, s.settings.DefaultProfile} {
		for _, p := range s.profiles {
			if p.ID == want {
				return p
			}
		}
	}
	return defaultProfile()
}

// Schemes returns all color schemes.
func (s *Store) Schemes() []Scheme {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.schemes)
}

// Scheme returns a color scheme by its name.
func (s *Store) Scheme(name string, dark bool) Scheme {
	s.mu.Lock()
	defer s.mu.Unlock()
	fallback := "Graphite Light"
	if dark {
		fallback = "Graphite Dark"
	}
	for _, want := range []string{name, fallback} {
		for _, c := range s.schemes {
			if strings.EqualFold(c.Name, want) {
				return c
			}
		}
	}
	return s.schemes[0]
}

// Save changes the file. It is replaced as a whole, for it to be complete
// whatever happens.
func (s *Store) Save(raw json.RawMessage) error {
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err != nil {
		return err
	}
	pretty.WriteByte('\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.problem != nil {
		// Do not throw away what someone wrote by hand.
		if data, err := os.ReadFile(s.path); err == nil {
			os.WriteFile(s.path+".broken", data, 0o600)
		}
	}
	if err := s.apply(pretty.Bytes()); err != nil {
		return err
	}
	s.problem = nil
	if err := write(s.path, pretty.Bytes()); err != nil {
		return err
	}
	if info, err := os.Stat(s.path); err == nil {
		s.stamp = info.ModTime()
	}
	return nil
}

func write(path string, data []byte) error {
	// A link to a file elsewhere stays one.
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	err = errors.Join(err, f.Sync(), f.Close())
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
