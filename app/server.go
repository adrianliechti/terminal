package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/config"
	"github.com/adrianliechti/terminal/fonts"
	"github.com/adrianliechti/terminal/pane"
	"github.com/adrianliechti/terminal/render"
)

func (a *App) routes() {
	mux := http.NewServeMux()
	a.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		mux.ServeHTTP(w, r)
	})
	mux.Handle("/", http.FileServerFS(files()))
	mux.HandleFunc("GET /fonts/mono.ttf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "font/ttf")
		w.Write(fonts.Regular)
	})
	mux.Handle("GET /pane/", http.StripPrefix("/pane/", http.FileServerFS(pane.Assets())))

	mux.HandleFunc("GET /api/state", a.getState)
	mux.HandleFunc("PUT /api/layout", a.putLayout)
	mux.HandleFunc("GET /api/events", a.getEvents)

	mux.HandleFunc("GET /api/settings", a.getSettings)
	mux.HandleFunc("PUT /api/settings", a.putSettings)

	mux.HandleFunc("POST /api/panes", a.postPane)
	mux.HandleFunc("GET /api/panes/{id}/socket", a.withPane(func(s *session, w http.ResponseWriter, r *http.Request) { s.ServeHTTP(w, r) }))
	mux.HandleFunc("GET /api/panes/{id}", a.withPane(func(s *session, w http.ResponseWriter, r *http.Request) { answer(w, s.Info()) }))
	mux.HandleFunc("DELETE /api/panes/{id}", a.withPane(func(s *session, w http.ResponseWriter, r *http.Request) {
		a.closePane(s.id)
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("POST /api/panes/{id}/restart", a.withPane(func(s *session, w http.ResponseWriter, r *http.Request) {
		if err := s.Restart(); err != nil {
			fail(w, http.StatusConflict, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("POST /api/window", func(w http.ResponseWriter, r *http.Request) {
		open, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err == nil {
			err = a.openWindow(open)
		}
		if err != nil {
			fail(w, http.StatusNotImplemented, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("DELETE /api/window", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		win := a.windows[r.URL.Query().Get("window")]
		last := len(a.windows) == 1
		a.mu.Unlock()
		switch {
		case win == nil || !a.opts.Native:
			fail(w, http.StatusNotImplemented, errors.ErrUnsupported)
			return
		case win.shell != nil:
			go win.shell.Close()
		case last:
			go shell.Quit()
		default:
			fail(w, http.StatusConflict, errors.New("the first window closes itself"))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/menu", a.postMenu)
	mux.HandleFunc("POST /api/attention", func(w http.ResponseWriter, r *http.Request) {
		attention()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/folder", func(w http.ResponseWriter, r *http.Request) {
		if !a.opts.Native {
			fail(w, http.StatusNotImplemented, errors.ErrUnsupported)
			return
		}
		dir, err := shell.PickFolder("Choose a Directory")
		if err != nil {
			fail(w, http.StatusConflict, err)
			return
		}
		answer(w, map[string]string{"dir": dir})
	})
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func (a *App) withPane(fn func(*session, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := a.pane(r.PathValue("id"))
		if s == nil {
			fail(w, http.StatusNotFound, errors.New("the pane is closed"))
			return
		}
		fn(s, w, r)
	}
}

// getState returns what a page needs at its start.
func (a *App) getState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	win := a.windows[r.URL.Query().Get("window")]
	if win == nil {
		a.mu.Unlock()
		fail(w, http.StatusNotFound, errors.New("the window is closed"))
		return
	}
	alive := []string{}
	for _, id := range panesOf(win.layout) {
		if a.panes[id] != nil {
			alive = append(alive, id)
		}
	}
	state := map[string]any{"layout": win.layout, "alive": alive, "open": win.open}
	if win.id == "" && win.layout == nil && a.restore != nil {
		state["restore"] = a.restore
		a.restore = nil
	}
	win.open = nil
	a.mu.Unlock()
	state["settings"] = a.settings()
	answer(w, state)
}

func (a *App) settings() map[string]any {
	host, _ := os.Hostname()
	s := map[string]any{
		"settings": a.store.Get(), "profiles": a.store.Profiles(), "schemes": a.store.Schemes(),
		"actions": config.Actions(), "dark": a.Dark(), "native": a.opts.Native, "platform": runtime.GOOS,
		"version": a.opts.Version, "host": host, "path": a.store.Path(),
	}
	if err := a.store.Problem(); err != nil {
		s["problem"] = err.Error()
	}
	return s
}

// getSettings returns what the settings page needs.
func (a *App) getSettings(w http.ResponseWriter, r *http.Request) {
	s := a.settings()
	s["raw"] = a.store.Raw()
	s["defaults"] = a.store.Defaults(false)
	s["original"] = a.store.Defaults(true)
	s["builtin"] = config.Builtin()
	s["fonts"] = render.Families()
	answer(w, s)
}

func (a *App) putSettings(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if !read(w, r, &raw) {
		return
	}
	if err := a.store.Save(raw); err != nil {
		fail(w, http.StatusUnprocessableEntity, err)
		return
	}
	a.settingsChanged()
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) postPane(w http.ResponseWriter, r *http.Request) {
	var request paneRequest
	if !read(w, r, &request) {
		return
	}
	s, err := a.newPane(request)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err)
		return
	}
	p := a.store.Profile(s.profile)
	answer(w, map[string]any{"pane": s.id, "profile": p.ID})
}

func (a *App) putLayout(w http.ResponseWriter, r *http.Request) {
	var layout json.RawMessage
	if !read(w, r, &layout) {
		return
	}
	id := r.URL.Query().Get("window")
	a.mu.Lock()
	win := a.windows[id]
	if win != nil {
		win.layout = layout
	}
	a.mu.Unlock()
	if win != nil && a.store.Get().RestoreTabs {
		a.saveState(layout)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) statePath() string { return filepath.Join(filepath.Dir(a.store.Path()), "state.json") }

func (a *App) loadState() json.RawMessage {
	data, err := os.ReadFile(a.statePath())
	if err != nil || !json.Valid(data) {
		return nil
	}
	return data
}

func (a *App) saveState(layout json.RawMessage) {
	path := a.statePath()
	if os.MkdirAll(filepath.Dir(path), 0o755) == nil && os.WriteFile(path+".new", layout, 0o600) == nil {
		os.Rename(path+".new", path)
	}
}

// getEvents tells a page what happens elsewhere.
func (a *App) getEvents(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	win := a.windows[r.URL.Query().Get("window")]
	if win == nil {
		a.mu.Unlock()
		fail(w, http.StatusNotFound, errors.New("the window is closed"))
		return
	}
	ch := make(chan []byte, 100)
	win.events[ch] = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(win.events, ch)
		a.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	out := http.NewResponseController(w)
	fmt.Fprint(w, ": hello\n\n")
	out.Flush()
	alive := time.NewTicker(20 * time.Second)
	defer alive.Stop()
	for {
		select {
		case data := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", data)
		case <-alive.C:
			fmt.Fprint(w, ": \n\n")
		case <-r.Context().Done():
			return
		case <-a.stop:
			return
		}
		if out.Flush() != nil {
			return
		}
	}
}

// postMenu shows a native menu and returns what the user picked.
func (a *App) postMenu(w http.ResponseWriter, r *http.Request) {
	var items []shell.MenuItem
	if !read(w, r, &items) {
		return
	}
	if !a.opts.Native {
		fail(w, http.StatusNotImplemented, errors.ErrUnsupported)
		return
	}
	command, err := shell.ShowContextMenu(items)
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	answer(w, map[string]string{"command": command})
}
