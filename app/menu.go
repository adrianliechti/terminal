package app

import (
	"net"
	"net/http"
	"strings"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/config"
	"github.com/adrianliechti/terminal/render"
)

// BarHeight is the height of the bar with the tabs.
const BarHeight = 40

// icons are what native menus show for commands: a name in SF Symbols on macOS
// and a character of Segoe Fluent Icons on Windows. The page has its own, see
// web/lucide.
var icons = map[string]struct{ symbol, glyph string }{
	"newTab":         {"plus", "\uE710"},
	"newWindow":      {"macwindow.badge.plus", "\uE78B"},
	"renameTab":      {"pencil", "\uE8AC"},
	"tabColor":       {"paintpalette", "\uE790"},
	"duplicateTab":   {"plus.square.on.square", "\uE8C8"},
	"moveToWindow":   {"macwindow.on.rectangle", "\uE8A7"},
	"moveTo":         {"macwindow", "\uE8A7"},
	"closeOtherTabs": {"rectangle.stack.badge.minus", "\uE8E6"},
	"closeTabsRight": {"arrow.right.to.line", "\uE89F"},
	"closePane":      {"xmark.square", "\uE711"},
	"closeTab":       {"xmark.rectangle", "\uE711"},
	"splitRight":     {"rectangle.split.2x1", "\uE90D"},
	"splitDown":      {"rectangle.split.1x2", "\uE90E"},
	"zoomPane":       {"arrow.up.left.and.arrow.down.right", "\uE740"},
	"unzoomPane":     {"arrow.down.right.and.arrow.up.left", "\uE73F"},
	"openLink":       {"safari", "\uE774"},
	"copyLink":       {"link", "\uE71B"},
	"copy":           {"document.on.document", "\uE8C8"},
	"paste":          {"document.on.clipboard", "\uE77F"},
	"selectAll":      {"character.textbox", "\uE8B3"},
	"find":           {"magnifyingglass", "\uE721"},
	"findNext":       {"chevron.down", "\uE70D"},
	"findPrevious":   {"chevron.up", "\uE70E"},
	"clear":          {"eraser", "\uE75C"},
	"palette":        {"command", "\uE756"},
	"settings":       {"gear", "\uE713"},
	"profile":        {"terminal", "\uE756"},
}

// addIcon sets the icon of a menu item for its command, if there is one. What
// follows a colon in the command, such as a profile, does not matter.
func addIcon(item *shell.MenuItem) {
	command, _, _ := strings.Cut(item.Command, ":")
	icon := icons[command]
	item.Symbol, item.Glyph = icon.symbol, icon.glyph
}

// Menu returns the application's part of the File menu, which macOS shows.
func (a *App) Menu() []shell.MenuItem {
	keys := map[string][]string{}
	names := map[string]string{}
	for _, action := range config.Actions() {
		keys[action.ID], names[action.ID] = action.Keys, action.Name
	}
	for id, list := range a.store.Get().Keys {
		keys[id] = list
	}
	var items []shell.MenuItem
	for _, id := range []string{
		"newTab", "newWindow", "", "splitRight", "splitDown", "zoomPane", "", "closePane", "closeTab", "",
		"find", "findNext", "findPrevious", "clear", "", "palette", "settings", "",
	} {
		if id == "" {
			items = append(items, shell.MenuItem{Separator: true})
			continue
		}
		item := shell.MenuItem{Title: names[id], Command: id}
		addIcon(&item)
		for _, k := range keys[id] {
			if shortcut(&item, k) {
				break
			}
		}
		items = append(items, item)
	}
	return items
}

// shortcut sets the keys of a menu item, which always have Command.
func shortcut(item *shell.MenuItem, keys string) bool {
	mods := keys
	key := keys
	if i := strings.LastIndex(strings.TrimSuffix(keys, "+"), "+"); i >= 0 {
		mods, key = keys[:i], keys[i+1:]
	}
	if len(key) != 1 || !strings.Contains(mods, "cmd") {
		return false
	}
	item.Key = key
	item.Shift = strings.Contains(mods, "shift")
	item.Alt = strings.Contains(mods, "alt")
	item.Control = strings.Contains(mods, "ctrl")
	return true
}

// WindowSize returns the size of a new window for the cells of the settings.
func (a *App) WindowSize() (width, height int) {
	s := a.store.Get()
	p := a.store.Profile("")
	f := render.NewFonts(a.paneConfig(p).Font)
	return s.InitialCols*f.Width + 2*p.Padding, s.InitialRows*f.Height + 2*p.Padding + BarHeight
}

// Local lets only pages of the address itself through, for other sites not
// to reach the terminal in a browser.
func Local(address string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() || r.Host != address || origin != "" && origin != "http://"+address {
			http.Error(w, "not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
