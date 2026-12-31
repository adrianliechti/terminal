// Package app is the terminal application: windows with tabs and split
// panes, and their settings. The windows are pages that a Go handler serves.
package app

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/config"
	"github.com/adrianliechti/terminal/pane"
	"github.com/adrianliechti/terminal/pane/native"
	"github.com/adrianliechti/terminal/pty"
	"github.com/adrianliechti/terminal/render"
	"github.com/adrianliechti/terminal/vt"
)

//go:embed web
var web embed.FS

// Name of the application, also for programs that ask.
const Name = "Terminal"

// Options are for the application.
type Options struct {
	Version string
	Store   *config.Store
	// Renderer is the one of the first window. nil is for drawing in the
	// pages.
	Renderer *shell.Renderer
	// Native is set if go-shell runs, with its dialogs and menus.
	Native bool
}

// App is the application.
type App struct {
	http.Handler
	opts  Options
	store *config.Store

	mu      sync.Mutex
	next    int
	panes   map[string]*session
	windows map[string]*window
	dark    bool
	// restore has the tabs of the last run, for the first window.
	restore json.RawMessage
	stop    chan struct{}
}

// session is a pane with what it was started with.
type session struct {
	*pane.Pane
	id      string
	profile string
	request paneRequest
}

type window struct {
	id       string
	renderer *shell.Renderer
	shell    *shell.Window
	layout   json.RawMessage // of its tabs, as its page knows them
	open     json.RawMessage // what it opens at first
	events   map[chan []byte]bool
}

// New returns the application. The first window has the ID "".
func New(o Options) *App {
	a := &App{opts: o, store: o.Store, panes: map[string]*session{}, windows: map[string]*window{}, dark: true, stop: make(chan struct{})}
	if o.Native {
		a.dark = shell.DarkMode()
	}
	a.windows[""] = &window{renderer: o.Renderer, events: map[chan []byte]bool{}}
	if o.Store.Get().RestoreTabs {
		a.restore = a.loadState()
	}
	a.routes()
	go a.watch()
	return a
}

// watch takes changes of the settings file on.
func (a *App) watch() {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if a.store.Reload() {
				a.settingsChanged()
			}
		case <-a.stop:
			return
		}
	}
}

// Close ends all programs.
func (a *App) Close() {
	a.mu.Lock()
	list := a.panes
	a.panes = map[string]*session{}
	select {
	case <-a.stop:
	default:
		close(a.stop)
	}
	a.mu.Unlock()
	for _, s := range list {
		s.Close()
	}
}

// Dark returns whether windows are dark.
func (a *App) Dark() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.isDark()
}

func (a *App) isDark() bool {
	switch a.store.Get().Theme {
	case "dark":
		return true
	case "light":
		return false
	}
	return a.dark
}

// Background returns the color of windows before their page shows. Windows
// also paints it behind the buttons of a window, which are on the bar with the
// tabs: there it is --strip of web/app.css, and --bg elsewhere.
func (a *App) Background() string {
	bar, dark := runtime.GOOS == "windows", a.Dark()
	switch {
	case bar && dark:
		return "#101010"
	case bar:
		return "#e8e8e6"
	case dark:
		return "#191919"
	}
	return "#ffffff"
}

// ThemeChanged is called when the appearance of the system changed.
func (a *App) ThemeChanged(dark bool) {
	a.mu.Lock()
	a.dark = dark
	a.mu.Unlock()
	a.settingsChanged()
}

func (a *App) settingsChanged() {
	a.mu.Lock()
	list := make([]*session, 0, len(a.panes))
	for _, s := range a.panes {
		list = append(list, s)
	}
	a.mu.Unlock()
	for _, s := range list {
		s.Configure(a.paneConfig(a.store.Profile(s.profile)))
	}
	a.broadcast(map[string]any{"type": "settings", "settings": a.settings()})
}

// paneConfig returns how the panes of a profile look and behave.
func (a *App) paneConfig(p config.Profile) pane.Config {
	s := a.store.Get()
	dark := a.Dark()
	scheme := p.Scheme.Light
	if dark {
		scheme = p.Scheme.Dark
	}
	c := pane.Config{
		Font: render.FontOptions{
			Family: p.Font.Family, Size: p.Font.Size, Weight: p.Font.Weight, BoldWeight: p.Font.BoldWeight,
			LineHeight: p.Font.LineHeight, CellWidth: p.Font.CellWidth, Ligatures: p.Font.Ligatures,
		},
		Theme:   a.store.Scheme(scheme, dark).Theme(),
		Padding: p.Padding, Cursor: vt.CursorBar, Blink: p.CursorBlink,
		BoldBright: p.BoldText == "bright" || p.BoldText == "all", Scrollbar: p.Scrollbar, Dim: s.DimInactivePanes,
		Scrollback: p.History, SnapOnInput: p.SnapOnInput, CopyOnSelect: s.CopyOnSelect,
		TrimBlock: s.TrimBlock, TrimPaste: s.TrimPaste, WarnLines: s.WarnPasteLines, WarnSize: s.WarnPasteSize,
		WordDelimiters: s.WordDelimiters, RightClick: s.RightClick, Scroll: float64(s.ScrollMultiplier) / 100,
		Flash: slices.Contains(p.Bell, "flash"), SuppressTitle: p.SuppressTitle,
		ClipboardWrite: s.ClipboardWrite, ClipboardRead: s.ClipboardRead,
	}
	if p.BoldText == "bright" {
		c.Font.BoldWeight = c.Font.Weight
	}
	switch p.CursorShape {
	case "block":
		c.Cursor = vt.CursorBlock
	case "underline":
		c.Cursor = vt.CursorUnderline
	}
	return c
}

// paneRequest is what a page wants a new pane to be.
type paneRequest struct {
	Profile string `json:"profile"`
	Dir     string `json:"dir"`
	// Command is another command than the profile's.
	Command string `json:"command,omitempty"`
	// From is a pane whose directory the new one starts in.
	From string `json:"from,omitempty"`
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
}

func (a *App) newPane(r paneRequest) (*session, error) {
	p := a.store.Profile(r.Profile)
	settings := a.store.Get()
	c := pty.Command{Line: p.Command, Dir: p.Dir, Env: p.Environment, Name: Name, Version: a.opts.Version}
	if r.Command != "" {
		c.Line = r.Command
	}
	if r.Dir != "" {
		c.Dir = r.Dir
	}
	if r.From != "" {
		a.mu.Lock()
		from := a.panes[r.From]
		a.mu.Unlock()
		if from != nil && (from.profile == p.ID || p.Source != "wsl" && p.Source != "ssh") {
			if dir := from.Info().Dir; dir != "" {
				c.Dir = dir
			}
		}
	}
	if settings.ShellIntegration {
		integrate(&c)
	}
	a.mu.Lock()
	a.next++
	id := strconv.Itoa(a.next)
	a.mu.Unlock()
	s := &session{id: id, profile: p.ID, request: r}
	o := pane.Options{
		Config: a.paneConfig(p), Command: c,
		Cols: max(r.Cols, 0), Rows: max(r.Rows, 0),
		Ended: func(code int) { a.ended(s, code) },
	}
	if o.Cols == 0 || o.Rows == 0 {
		o.Cols, o.Rows = settings.InitialCols, settings.InitialRows
	}
	if a.opts.Renderer != nil {
		o.Surface = func(window string) (pane.Surface, error) {
			a.mu.Lock()
			w := a.windows[window]
			a.mu.Unlock()
			if w == nil {
				return nil, errors.New("the window is gone")
			}
			return native.New(w.renderer)
		}
	}
	if a.opts.Native {
		o.Copy = func(text string) error {
			err := shell.WriteClipboard(shell.ClipboardItem{"text/plain": []byte(text)})
			if err != nil {
				log.Print(err)
			}
			return err
		}
		o.Paste = func() (string, error) {
			item, err := shell.ReadClipboard()
			return string(item["text/plain"]), err
		}
	}
	started, err := pane.New(o)
	if err != nil {
		return nil, err
	}
	s.Pane = started
	a.mu.Lock()
	a.panes[id] = s
	a.mu.Unlock()
	return s, nil
}

// ended does what the profile says when a program ended.
func (a *App) ended(s *session, code int) {
	p := a.store.Profile(s.profile)
	if p.CloseOnExit == "always" || p.CloseOnExit == "graceful" && code == 0 {
		a.broadcast(map[string]any{"type": "closed", "pane": s.id})
		return
	}
	text := "[the program ended with code " + strconv.Itoa(code) + "]"
	s.Say(text + "\nPress Enter to start it again, or close the pane.")
}

func (a *App) pane(id string) *session {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.panes[id]
}

func (a *App) closePane(id string) {
	a.mu.Lock()
	s := a.panes[id]
	delete(a.panes, id)
	a.mu.Unlock()
	if s != nil {
		s.Close()
	}
}

// openWindow opens another window, which opens what is given. It is next to the
// one in front, unless there is a position.
func (a *App) openWindow(open json.RawMessage, position *shell.Point) error {
	if !a.opts.Native {
		return errors.ErrUnsupported
	}
	a.mu.Lock()
	a.next++
	w := &window{id: "w" + strconv.Itoa(a.next), open: open, events: map[chan []byte]bool{}}
	if a.opts.Renderer != nil {
		w.renderer = new(shell.Renderer)
	}
	a.windows[w.id] = w
	a.mu.Unlock()
	native, err := shell.NewWindow(shell.WindowOptions{
		Params: map[string]string{"window": w.id}, Renderer: w.renderer, BackgroundColor: a.Background(),
		Position:        position,
		OnWindowCreated: WindowCreated,
		OnClose:         func() { a.WindowClosed(w.id) },
	})
	if err != nil {
		a.WindowClosed(w.id)
		return err
	}
	a.mu.Lock()
	w.shell = native
	a.mu.Unlock()
	return nil
}

// Open opens a new tab for arguments of the command line: a directory to
// start in, or nothing.
func (a *App) Open(args []string) {
	request := paneRequest{}
	if len(args) > 0 {
		if dir, err := filepath.Abs(args[0]); err == nil {
			request.Dir = dir
		}
	}
	data, _ := json.Marshal(request)
	a.mu.Lock()
	var target *window
	for _, w := range a.windows {
		if len(w.events) > 0 && (target == nil || w.id > target.id) {
			target = w
		}
	}
	a.mu.Unlock()
	if target != nil {
		a.push(target, map[string]any{"type": "open", "request": request})
		return
	}
	if err := a.openWindow(data, nil); err != nil {
		log.Print(err)
	}
}

// WindowClosed ends the programs of a window that closed.
func (a *App) WindowClosed(id string) {
	a.mu.Lock()
	w := a.windows[id]
	delete(a.windows, id)
	var list []string
	if w != nil {
		list = panesOf(w.layout)
	}
	a.mu.Unlock()
	for _, p := range list {
		a.closePane(p)
	}
}

// panesOf returns the panes in the layout of a window: the values of "pane"
// wherever they are.
func panesOf(layout json.RawMessage) (ids []string) {
	var v any
	if json.Unmarshal(layout, &v) != nil {
		return nil
	}
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, e := range v {
				walk(e)
			}
		case map[string]any:
			for k, e := range v {
				if s, ok := e.(string); ok && k == "pane" {
					ids = append(ids, s)
				} else {
					walk(e)
				}
			}
		}
	}
	walk(v)
	return ids
}

// Events to the pages.

func (a *App) broadcast(v any) {
	a.mu.Lock()
	list := make([]*window, 0, len(a.windows))
	for _, w := range a.windows {
		list = append(list, w)
	}
	a.mu.Unlock()
	for _, w := range list {
		a.push(w, v)
	}
}

func (a *App) push(w *window, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for ch := range w.events {
		select {
		case ch <- data:
		default: // the page does not listen
		}
	}
}

func files() fs.FS {
	sub, err := fs.Sub(web, "web")
	if err != nil {
		panic(err)
	}
	return sub
}

var mac = runtime.GOOS == "darwin"
