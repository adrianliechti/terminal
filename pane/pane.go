// Package pane is a terminal in a part of a web page: a program in a pseudo
// terminal, its screen, and what the user does with it. The page tells where
// the pane is and passes on keys and the mouse (web/pane.js). The pictures
// go to a native surface above the page, or to a canvas in it.
package pane

import (
	"errors"
	"fmt"
	"image"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/adrianliechti/terminal/pty"
	"github.com/adrianliechti/terminal/render"
	"github.com/adrianliechti/terminal/vt"
)

// Config is how a pane looks and behaves. It can change at any time.
type Config struct {
	Font    render.FontOptions // with the size in pixels of the page
	Theme   vt.Theme
	Padding int // in pixels of the page
	Cursor  vt.CursorShape
	Blink   bool
	// BoldBright shows bold text in bright colors.
	BoldBright bool
	Scrollbar  bool
	Dim        bool // panes without the focus

	Scrollback     int
	SnapOnInput    bool
	CopyOnSelect   bool
	TrimBlock      bool
	TrimPaste      bool
	WarnLines      bool // before pasting several lines
	WarnSize       bool // before pasting a lot
	WordDelimiters string
	RightClick     string  // "paste", or else a menu
	Scroll         float64 // the speed, 1 is normal
	Flash          bool    // the visual bell
	SuppressTitle  bool
	ClipboardWrite bool
	ClipboardRead  string // "always", "ask", or else never
}

// Surface shows pictures natively. The rectangles are in device pixels.
type Surface interface {
	Present(bounds image.Rectangle, layers []render.Layer) error
	Close()
}

// Options are for a new pane.
type Options struct {
	Config  Config
	Command pty.Command
	// Remote is for a page that has the program, like one that shows a
	// terminal of another host. Nothing starts here. The page writes the
	// output to the pane, and gets what the user types as "input" events.
	Remote bool
	// Named returns the configuration that a page asks for by name, like
	// its dark or its light one.
	Named func(name string) Config
	// Cols and Rows are the size until the page tells one.
	Cols, Rows int
	// Surface creates a surface in the window of a page. nil, or an error,
	// is for a canvas.
	Surface func(window string) (Surface, error)
	// Copy and Paste reach the clipboard. nil is for the page's.
	Copy  func(text string) error
	Paste func() (string, error)
	// Changed is called when the title, the directory or the like changed.
	Changed func()
	// Ended is called when the program ended and the pane is of no more use.
	Ended func(code int)
}

// Pane is a terminal.
type Pane struct {
	opts Options

	mu          sync.Mutex
	config      Config
	term        *vt.Terminal
	view        *render.View
	tty         pty.PTY
	out         *writer
	client      *client
	closed      bool
	connections atomic.Uint64
	wake        chan struct{}
	done        chan struct{}

	// Where the pane is.
	size     size
	surface  Surface
	window   string
	noNative bool // there are no native surfaces
	mirror   mirror
	zoom     float64
	resize   *time.Timer
	resized  time.Time

	// What shows.
	follow   bool // the end of the text shows
	top      int64
	offset   int
	velocity float64 // the rest of a scroll by less than a line

	blink     time.Time // when the cursor began to blink
	syncSince time.Time
	flash     time.Time
	barUntil  time.Time
	barDrag   bool
	barGrab   float64
	barHover  bool

	selection selection
	press     vt.Button // held, and told to the program
	last      mouse
	hover     link
	preedit   string
	answer    func(string) []byte // to a program that wants the clipboard
	search    *vt.Search
	query     vt.Query
	current   int
	jump      bool // to the first match, once it is there

	title     string
	dir       string
	progress  vt.Progress
	bells     int
	notices   limit
	copying   *string // to the clipboard
	changing  bool    // the application will hear of it
	exited    bool
	exitCode  int
	running   time.Time // since when the last command runs
	replaying bool      // the output is old: nobody waits for answers
	sent      state
	sentCaret caret
}

type size struct {
	X, Y, Width, Height float64 // in pixels of the page
	Ratio               float64
	Visible, Focused    bool
	Dim                 bool
	Canvas              bool // something of the page covers the pane
}

// New starts a program.
func New(o Options) (*Pane, error) {
	p := &Pane{opts: o, config: o.Config, zoom: 1, follow: true, wake: make(chan struct{}, 1), done: make(chan struct{}), current: -1}
	p.size = size{Ratio: 1}
	fonts := p.fonts()
	p.view = render.NewView(fonts)
	cols, rows := max(o.Cols, 1), max(o.Rows, 1)
	p.term = vt.New(vt.Options{
		Cols: cols, Rows: rows, CellWidth: fonts.Width, CellHeight: fonts.Height,
		Scrollback: o.Config.Scrollback, Theme: o.Config.Theme, Cursor: o.Config.Cursor, NoBlink: !o.Config.Blink,
		Name: o.Command.Name, Version: o.Command.Version, ConPTY: runtime.GOOS == "windows", Files: !o.Remote,
	})
	p.term.Handler = vt.Handler{
		Reply: p.reply, Bell: p.bell, Title: p.setTitle, Directory: p.setDir, Notify: p.notify,
		Progress:     func(v vt.Progress) { p.progress = v },
		SetClipboard: p.programCopies, Clipboard: p.programPastes,
		Command: p.commandEnded,
	}
	p.dir = o.Command.Dir
	if err := p.start(); err != nil {
		return nil, err
	}
	go p.draw()
	return p, nil
}

// start runs the program. The mutex is held, or not needed yet.
func (p *Pane) start() error {
	var tty pty.PTY = newRemote(p)
	if !p.opts.Remote {
		var err error
		if tty, err = pty.Start(p.opts.Command, p.cells()); err != nil {
			return err
		}
	}
	out := newWriter(tty)
	p.tty, p.out = tty, out
	p.exited, p.exitCode = false, 0
	go p.read(tty, out)
	return nil
}

func (p *Pane) cells() pty.Size {
	cols, rows := p.term.Size()
	f := p.view.Fonts()
	return pty.Size{Cols: cols, Rows: rows, Width: cols * f.Width, Height: rows * f.Height}
}

// read passes the output of a program to the terminal.
func (p *Pane) read(tty pty.PTY, out *writer) {
	buf := make([]byte, 256<<10)
	ended := make(chan struct{})
	go func() {
		// A program can leave others behind that keep the terminal open. A
		// console ends them, but can have a lot of output left.
		tty.Wait()
		limit := 500 * time.Millisecond
		if tty.Console() {
			limit = 5 * time.Second
		}
		select {
		case <-ended:
		case <-time.After(limit):
		}
		tty.Close()
	}()
	for {
		n, err := tty.Read(buf)
		if n > 0 {
			p.mu.Lock()
			if p.tty == tty {
				p.term.Write(buf[:n])
			}
			p.mu.Unlock()
			p.redraw()
		}
		if err != nil {
			break
		}
	}
	close(ended)
	out.close()
	code := tty.Wait()
	p.mu.Lock()
	closed := p.closed
	current := p.tty == tty
	if current {
		p.exited, p.exitCode = true, code
		p.progress = vt.Progress{}
	}
	p.mu.Unlock()
	if current && !closed {
		if p.opts.Ended != nil {
			p.opts.Ended(code)
		}
		p.redraw()
	}
}

// Say writes a line of the application itself to the screen.
func (p *Pane) Say(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.term.Cursor().Col > 0 {
		p.term.Write([]byte("\r\n"))
	}
	p.term.Write([]byte("\x1b[0m\x1b[?25l\x1b[2m" + strings.ReplaceAll(text, "\n", "\r\n") + "\x1b[0m"))
	p.redraw()
}

// Restart runs the program again after it ended.
func (p *Pane) Restart() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.exited || p.closed {
		return errors.New("the program still runs")
	}
	p.term.Write([]byte("\x1b[!p\x1b[?1049l\x1b[?25h\r\n"))
	p.title = ""
	p.follow = true
	return p.start()
}

// Close ends the program and the pane.
func (p *Pane) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	surface, c := p.surface, p.client
	p.surface, p.client = nil, nil
	p.mu.Unlock()
	close(p.done)
	p.tty.Close()
	if surface != nil {
		surface.Close()
	}
	if c != nil {
		c.close()
	}
}

// Configure changes the configuration.
func (p *Pane) Configure(c Config) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.configure(c)
}

func (p *Pane) configure(c Config) {
	old := p.config
	p.config = c
	if c.Theme != old.Theme {
		p.term.SetTheme(c.Theme)
	}
	if c.Scrollback != old.Scrollback {
		p.term.SetScrollback(c.Scrollback)
	}
	if c.Cursor != old.Cursor || c.Blink != old.Blink {
		p.term.SetCursor(c.Cursor, c.Blink)
	}
	if c.Font != old.Font || c.Padding != old.Padding {
		p.layout()
	}
	p.redraw()
}

// Info is what an application shows about a pane.
type Info struct {
	Title    string `json:"title"` // "" if the program gave none
	Dir      string `json:"dir"`
	Running  string `json:"running"` // the program in the foreground, "" at the prompt
	Exited   bool   `json:"exited"`
	ExitCode int    `json:"exitCode"`
}

// Info returns the current state.
func (p *Pane) Info() Info {
	p.mu.Lock()
	tty := p.tty
	i := Info{Title: p.title, Dir: p.dir, Exited: p.exited, ExitCode: p.exitCode}
	prompt := p.term.AtPrompt()
	p.mu.Unlock()
	if !i.Exited {
		if dir := tty.Dir(); dir != "" {
			i.Dir = dir
		}
		if i.Running = tty.Foreground(); i.Running != "" && prompt {
			// The shell says that it waits: what runs is in the background,
			// or a part of the prompt.
			i.Running = ""
		}
	}
	return i
}

// send queues input for the program. The mutex is held.
func (p *Pane) send(b []byte) {
	if len(b) > 0 && p.out != nil {
		p.out.write(b)
	}
}

// reply answers what the program asked.
func (p *Pane) reply(b []byte) {
	if !p.replaying {
		p.send(b)
	}
}

// Input types text into the terminal.
func (p *Pane) Input(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.send([]byte(text))
}

// redraw wakes the drawing up.
func (p *Pane) redraw() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// changed tells the application, once for many changes in a row.
func (p *Pane) changed() {
	if p.opts.Changed == nil || p.changing {
		return
	}
	p.changing = true
	go func() {
		time.Sleep(10 * time.Millisecond)
		p.mu.Lock()
		p.changing = false
		p.mu.Unlock()
		p.opts.Changed()
	}()
}

// limit lets a few of something pass, and then one a second.
type limit struct{ until time.Time }

func (l *limit) ok(now time.Time) bool {
	if l.until.Before(now) {
		l.until = now
	}
	if l.until.Sub(now) > 4*time.Second {
		return false
	}
	l.until = l.until.Add(time.Second)
	return true
}

// What the program asks for. The mutex is held.

func (p *Pane) setTitle(title string) {
	if p.config.SuppressTitle {
		title = ""
	}
	title = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			return -1
		}
		return r
	}, title)
	if len(title) > 1000 {
		title = strings.ToValidUTF8(title[:1000], "")
	}
	if title != p.title {
		p.title = title
		p.changed()
	}
}

func (p *Pane) setDir(dir string) {
	if strings.HasPrefix(dir, "file://") {
		u, err := url.Parse(dir)
		if err != nil {
			return
		}
		if host, _ := os.Hostname(); u.Host != "" && u.Host != "localhost" && !sameHost(u.Host, host) {
			dir = "" // on another computer
		} else if dir = u.Path; runtime.GOOS == "windows" {
			dir = filepath.FromSlash(strings.TrimPrefix(dir, "/"))
		}
	}
	if dir != p.dir {
		p.dir = dir
		p.changed()
	}
}

func sameHost(a, b string) bool {
	short := func(s string) string { s, _, _ = strings.Cut(s, "."); return strings.ToLower(s) }
	return short(a) == short(b)
}

func (p *Pane) bell() {
	if p.replaying {
		return
	}
	p.bells++
	if p.config.Flash && time.Since(p.flash) > 2*flashTime {
		p.flash = time.Now()
	}
}

func (p *Pane) notify(title, body string) {
	if p.replaying || !p.notices.ok(time.Now()) {
		return
	}
	p.event(map[string]any{"type": "notify", "title": clip(title, 200), "body": clip(body, 1000)})
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) > n {
		s = string([]rune(s)[:n]) + "…"
	}
	return s
}

// commandEnded tells the page of commands that took some time.
func (p *Pane) commandEnded(code int) {
	if took := time.Since(p.running); !p.running.IsZero() && took >= time.Second {
		p.event(map[string]any{"type": "command", "code": code, "seconds": took.Seconds()})
	}
	p.running = time.Time{}
}

func (p *Pane) programCopies(text string) {
	if p.config.ClipboardWrite && !p.replaying {
		p.copyText(text)
	}
}

// programPastes answers a program that asks for the clipboard, after the
// user agreed.
func (p *Pane) programPastes(answer func(string) []byte) {
	if p.opts.Paste == nil || p.answer != nil || p.replaying {
		return
	}
	switch p.config.ClipboardRead {
	case "always":
		p.answer = answer
		p.answerPaste()
	case "ask":
		if p.client != nil {
			p.answer = answer
			p.event(map[string]any{"type": "askPaste"})
		}
	}
}

func (p *Pane) answerPaste() {
	answer := p.answer
	p.answer = nil
	if answer == nil {
		return
	}
	go func() {
		if text, err := p.opts.Paste(); err == nil {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.send(answer(text))
		}
	}()
}

func (p *Pane) copyText(text string) {
	if text == "" {
		return
	}
	busy := p.copying != nil
	if p.copying = &text; busy {
		return
	}
	// One after the other. A program that copies all the time does not get
	// all of it to the clipboard, but the last.
	go func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		for p.copying != nil && !p.closed {
			text := p.copying
			if p.opts.Copy == nil {
				p.event(map[string]any{"type": "copy", "text": *text})
			}
			p.mu.Unlock()
			if p.opts.Copy != nil {
				p.opts.Copy(*text)
			}
			time.Sleep(20 * time.Millisecond)
			p.mu.Lock()
			if p.copying == text {
				p.copying = nil
			}
		}
	}()
}

// fonts returns the fonts for the current size.
func (p *Pane) fonts() *render.Fonts {
	o := p.config.Font
	o.Size = math.Round(o.Size*p.zoom*p.size.Ratio*4) / 4
	return shared.get(o)
}

// shared has the fonts in use, since panes mostly have the same ones.
var shared = fontCache{list: map[render.FontOptions]*render.Fonts{}}

type fontCache struct {
	mu    sync.Mutex
	list  map[render.FontOptions]*render.Fonts
	order []render.FontOptions
}

func (c *fontCache) get(o render.FontOptions) *render.Fonts {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.list[o]; f != nil {
		return f
	}
	f := render.NewFonts(o)
	c.list[o] = f
	c.order = append(c.order, o)
	if len(c.order) > 8 {
		delete(c.list, c.order[0])
		c.order = slices.Delete(c.order, 0, 1)
	}
	return f
}

// layout fits the terminal to the size of the pane.
func (p *Pane) layout() {
	if p.size.Width <= 0 || p.size.Height <= 0 {
		return
	}
	if f := p.fonts(); f != p.view.Fonts() {
		p.view.SetFonts(f)
	}
	b := p.bounds()
	pad := int(math.Round(float64(p.config.Padding) * p.size.Ratio))
	p.view.SetSize(b.Size(), image.Pt(pad, pad))
	// While a window changes its size, programs get the new one a few times
	// a second only: they draw everything again each time.
	const pause = 40 * time.Millisecond
	if p.resize != nil {
		return
	}
	if wait := pause - time.Since(p.resized); wait > 0 {
		p.resize = time.AfterFunc(wait, func() {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.resize = nil
			p.fit()
			p.redraw()
		})
		return
	}
	p.fit()
}

func (p *Pane) fit() {
	cols, rows := p.view.Grid()
	before := p.cells()
	oldCols, oldRows := p.term.Size()
	f := p.view.Fonts()
	if p.selection.block && cols != oldCols {
		p.deselect()
	}
	var pin *vt.Pin
	if !p.follow && cols != oldCols {
		pin = p.term.Pin(p.top, 0)
	}
	p.term.Resize(cols, rows, f.Width, f.Height)
	if pin != nil {
		p.top, p.offset = pin.Line, 0
		p.term.Unpin(pin)
	}
	if after := p.cells(); cols != oldCols || rows != oldRows || after != before || p.resized.IsZero() {
		p.resized = time.Now()
		if !p.exited {
			p.tty.Resize(after)
		}
	}
}

// bounds returns where the pane is, in device pixels.
func (p *Pane) bounds() image.Rectangle {
	at := func(v float64) int { return int(math.Round(v * p.size.Ratio)) }
	return image.Rect(at(p.size.X), at(p.size.Y), at(p.size.X+p.size.Width), at(p.size.Y+p.size.Height))
}

// origin returns the first line that shows, and how much of it does not.
func (p *Pane) origin() (top int64, offset int) {
	if p.follow || p.term.AltScreen() {
		return p.term.Top(), 0
	}
	if first := p.term.First(); p.top < first {
		p.top, p.offset = first, 0
	}
	if p.top >= p.term.Top() {
		p.follow = true
		return p.term.Top(), 0
	}
	return p.top, p.offset
}

// scrollTo shows a line at the top.
func (p *Pane) scrollTo(line int64, offset int) {
	h := p.view.Fonts().Height
	line += int64(math.Floor(float64(offset) / float64(h)))
	offset = ((offset % h) + h) % h
	if first := p.term.First(); line < first {
		line, offset = first, 0
	}
	p.follow = line >= p.term.Top()
	p.top, p.offset = line, offset
	if p.follow {
		p.offset = 0
	}
	p.barUntil = time.Now().Add(barTime)
	p.redraw()
}

// scrollBy moves the text by pixels, down for a positive number.
func (p *Pane) scrollBy(pixels int) {
	if p.term.AltScreen() {
		return
	}
	top, offset := p.origin()
	p.scrollTo(top, offset+pixels)
}

// reveal scrolls if a line does not show.
func (p *Pane) reveal(line int64) {
	_, rows := p.term.Size()
	top, offset := p.origin()
	if line > top && line < top+int64(rows)-1 || line == top && offset == 0 {
		return
	}
	p.scrollTo(max(line-int64(rows)/2, p.term.First()), 0)
}

// String describes the pane for logs.
func (p *Pane) String() string {
	cols, rows := p.term.Size()
	return fmt.Sprintf("%s (%dx%d)", p.opts.Command.Line, cols, rows)
}
