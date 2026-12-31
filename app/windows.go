package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/adrianliechti/go-shell"
)

// Tabs move between windows without their programs noticing: the page of one
// window lets go of the panes, and the page of another shows them. The pages
// agree on this with messages.

func (a *App) windowRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/windows", a.getWindows)
	mux.HandleFunc("POST /api/window", a.postWindow)
	mux.HandleFunc("DELETE /api/window", func(w http.ResponseWriter, r *http.Request) {
		native := a.nativeWindow(r)
		if native == nil {
			fail(w, http.StatusNotImplemented, errors.ErrUnsupported)
			return
		}
		go native.Close()
		w.WriteHeader(http.StatusNoContent)
	})
	// front brings a window before the others.
	mux.HandleFunc("POST /api/front", func(w http.ResponseWriter, r *http.Request) {
		if native := a.nativeWindow(r); native != nil {
			go native.Show()
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/message", a.postMessage)
	mux.HandleFunc("GET /api/pointer", a.getPointer)
}

// WindowOpened takes the first window, once it is open.
func (a *App) WindowOpened(native *shell.Window) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if w := a.windows[""]; w != nil {
		w.shell = native
	}
}

func (a *App) nativeWindow(r *http.Request) *shell.Window {
	a.mu.Lock()
	defer a.mu.Unlock()
	if w := a.windows[r.URL.Query().Get("window")]; w != nil {
		return w.shell
	}
	return nil
}

// getWindows returns the windows besides the one that asks, with the titles
// of their tabs in front.
func (a *App) getWindows(w http.ResponseWriter, r *http.Request) {
	type entry struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	list := []entry{}
	layouts := map[string]json.RawMessage{}
	a.mu.Lock()
	for id, win := range a.windows {
		if id != r.URL.Query().Get("window") && len(win.events) > 0 {
			list = append(list, entry{ID: id})
			layouts[id] = win.layout
		}
	}
	a.mu.Unlock()
	slices.SortFunc(list, func(x, y entry) int {
		if d := len(x.ID) - len(y.ID); d != 0 {
			return d
		}
		return strings.Compare(x.ID, y.ID)
	})
	for i := range list {
		list[i].Title = a.titleOf(layouts[list[i].ID])
	}
	answer(w, list)
}

// titleOf returns the title of the tab in front in a layout, as titleOf in
// app.js does.
func (a *App) titleOf(layout json.RawMessage) string {
	var l struct {
		Tabs []struct {
			Title string `json:"title"`
			Focus string `json:"focus"`
		} `json:"tabs"`
		Active int `json:"active"`
	}
	if json.Unmarshal(layout, &l) != nil || l.Active < 0 || l.Active >= len(l.Tabs) {
		return Name
	}
	tab := l.Tabs[l.Active]
	if tab.Title != "" {
		return tab.Title
	}
	s := a.pane(tab.Focus)
	if s == nil {
		return Name
	}
	p := a.store.Profile(s.profile)
	if title := s.Info().Title; title != "" && !p.SuppressTitle {
		return title
	}
	if p.TabTitle != "" {
		return p.TabTitle
	}
	return p.Name
}

// postWindow opens a window with what the page sends, at a place on the screen
// if it names one.
func (a *App) postWindow(w http.ResponseWriter, r *http.Request) {
	var open json.RawMessage
	if !read(w, r, &open) {
		return
	}
	var position *shell.Point
	if q := r.URL.Query(); q.Has("x") {
		x, errX := strconv.Atoi(q.Get("x"))
		y, errY := strconv.Atoi(q.Get("y"))
		if err := errors.Join(errX, errY); err != nil {
			fail(w, http.StatusBadRequest, err)
			return
		}
		position = &shell.Point{X: x, Y: y}
	}
	if err := a.openWindow(open, position); err != nil {
		fail(w, http.StatusNotImplemented, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// postMessage hands something to the page of a window. It fails if no page
// listens, for a tab not to get lost.
func (a *App) postMessage(w http.ResponseWriter, r *http.Request) {
	var message json.RawMessage
	if !read(w, r, &message) {
		return
	}
	a.mu.Lock()
	win := a.windows[r.URL.Query().Get("window")]
	listens := win != nil && len(win.events) > 0
	a.mu.Unlock()
	if !listens {
		fail(w, http.StatusConflict, errors.New("the window is closed"))
		return
	}
	a.push(win, message)
	w.WriteHeader(http.StatusNoContent)
}

// getPointer returns where the pointer is on the screen, how many units of the
// screen a pixel of a page has there, and whether a button is down.
func (a *App) getPointer(w http.ResponseWriter, r *http.Request) {
	if !a.opts.Native {
		fail(w, http.StatusNotImplemented, errors.ErrUnsupported)
		return
	}
	down := buttonDown()
	p, err := shell.CursorPosition()
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	scale := 1.0 // macOS counts in points
	if runtime.GOOS == "windows" {
		if d, err := shell.DisplayAt(p); err == nil {
			scale = d.Scale
		}
	}
	answer(w, map[string]any{"x": p.X, "y": p.Y, "scale": scale, "down": down})
}
