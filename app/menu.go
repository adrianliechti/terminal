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
