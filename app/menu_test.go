package app

import (
	"path/filepath"
	"regexp"
	"testing"
	"unicode/utf8"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/config"
)

func TestMenuItemsHaveIcons(t *testing.T) {
	a := &App{store: config.Open(filepath.Join(t.TempDir(), "settings.json"), nil)}
	for _, item := range a.Menu() {
		if !item.Separator && (item.Symbol == "" || item.Glyph == "") {
			t.Errorf("%s has no icon", item.Command)
		}
	}
	for command, icon := range icons {
		// Segoe Fluent Icons has its characters in the private use area.
		r, size := utf8.DecodeRuneInString(icon.glyph)
		if size != len(icon.glyph) || r < 0xE000 || r > 0xF8FF {
			t.Errorf("%s has the glyph %q", command, icon.glyph)
		}
	}
	item := shell.MenuItem{Command: "profile:zsh"}
	if addIcon(&item); item.Symbol != "terminal" {
		t.Errorf("a profile has the symbol %q", item.Symbol)
	}
}

func TestPaletteHasIcons(t *testing.T) {
	data, err := web.ReadFile("web/lucide/icons.js")
	if err != nil {
		t.Fatal(err)
	}
	drawn := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^  (\w+): '<`).FindAllSubmatch(data, -1) {
		drawn[string(m[1])] = true
	}
	// The palette lists these by the names of the tabs and profiles.
	other := regexp.MustCompile(`^(tab\d|newTabProfile\d|lastTab)$`)
	for _, action := range config.Actions() {
		if !drawn[action.ID] && !other.MatchString(action.ID) {
			t.Errorf("%s has no icon", action.ID)
		}
	}
}
