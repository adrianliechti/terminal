package pane

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/adrianliechti/terminal/config"
	"github.com/adrianliechti/terminal/pty"
	"github.com/adrianliechti/terminal/render"
)

// page is what a test has in place of pane.js.
type page struct {
	t    *testing.T
	conn *websocket.Conn

	mu     sync.Mutex
	events []map[string]any
	frames int
	images map[uint64]bool
	hold   bool // it does not answer frames
	bad    string
}

func testConfig() Config {
	return Config{
		Font:  render.FontOptions{Family: "Cascadia Mono", Size: 14, Weight: 400, BoldWeight: 700, LineHeight: 1, CellWidth: 1},
		Theme: config.Builtin()[0].Theme(), Padding: 10, Scrollback: 1000, Scrollbar: true, SnapOnInput: true,
		TrimBlock: true, TrimPaste: true, WarnLines: true, WarnSize: true, WordDelimiters: " ", RightClick: "menu", Scroll: 1,
		ClipboardWrite: true, ClipboardRead: "ask",
	}
}

func start(t *testing.T, o Options) (*Pane, *page) {
	t.Helper()
	if o.Cols == 0 {
		o.Config, o.Cols, o.Rows = testConfig(), 80, 24
	}
	p, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p, connect(t, p)
}

func connect(t *testing.T, p *Pane) *page {
	t.Helper()
	server := httptest.NewServer(p)
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(64 << 20)
	c := &page{t: t, conn: conn, images: map[uint64]bool{}}
	t.Cleanup(func() { conn.CloseNow(); server.Close() })
	go c.read()
	return c
}

func (c *page) read() {
	for {
		kind, data, err := c.conn.Read(context.Background())
		if err != nil {
			return
		}
		c.mu.Lock()
		if kind == websocket.MessageText {
			var e map[string]any
			json.Unmarshal(data, &e)
			c.events = append(c.events, e)
			c.mu.Unlock()
			continue
		}
		n := binary.LittleEndian.Uint32(data)
		var frame struct {
			Layers []canvasLayer `json:"layers"`
		}
		if err := json.Unmarshal(data[4:4+n], &frame); err != nil {
			c.bad = err.Error()
		}
		images := map[uint64]bool{}
		for _, l := range frame.Layers {
			if l.At < 0 && !c.images[l.ID] && !images[l.ID] {
				c.bad = "a layer has no picture"
			}
			if l.At >= 0 && int(4+n)+l.At+l.Size[0]*l.Size[1]*4 > len(data) {
				c.bad = "a picture is too short"
			}
			images[l.ID] = true
		}
		c.images = images
		c.frames++
		hold := c.hold
		c.mu.Unlock()
		if !hold {
			c.send(map[string]any{"type": "drawn"})
		}
	}
}

func (c *page) send(v map[string]any) {
	data, _ := json.Marshal(v)
	c.conn.Write(context.Background(), websocket.MessageText, data)
}

func (c *page) size(width, height float64, more map[string]any) {
	m := map[string]any{"type": "size", "x": 0, "y": 40, "width": width, "height": height, "ratio": 2, "visible": true, "focused": true}
	for k, v := range more {
		m[k] = v
	}
	c.send(m)
}

func (c *page) typed(text string) { c.send(map[string]any{"type": "text", "text": text}) }

func (c *page) command(name string) { c.send(map[string]any{"type": "command", "name": name}) }

// wait returns the last event of a kind that is as wanted.
func (c *page) wait(kind string, want func(map[string]any) bool) map[string]any {
	c.t.Helper()
	var found map[string]any
	eventually(c.t, "the event "+kind, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		for i := len(c.events) - 1; i >= 0; i-- {
			if e := c.events[i]; e["type"] == kind && (want == nil || want(e)) {
				found = e
				return true
			}
		}
		return false
	})
	return found
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if done() {
			return
		}
	}
	t.Fatalf("%s did not come", what)
}

// text returns what the screen shows.
func (p *Pane) text() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	from, to := p.term.All()
	return p.term.Copy(from, to, false, true)
}

func (p *Pane) shows(t *testing.T, text string) {
	t.Helper()
	end := time.Now().Add(15 * time.Second)
	for !strings.Contains(p.text(), text) {
		if time.Now().After(end) {
			t.Fatalf("it does not show %q:\n%s", text, p.text())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func script(text string) pty.Command {
	if runtime.GOOS == "windows" {
		return pty.Command{Line: "cmd.exe", Args: []string{"/q", "/d", "/k", text}}
	}
	return pty.Command{Line: "/bin/sh", Args: []string{"-c", text + "; exec cat"}, Env: map[string]string{"PS1": "$ ", "ENV": ""}}
}

func TestCanvas(t *testing.T) {
	p, c := start(t, Options{Command: script("echo hello")})
	c.size(800, 400, nil)
	p.shows(t, "hello")
	eventually(t, "a frame", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.frames > 0 })
	s := c.wait("state", func(e map[string]any) bool { return e["cols"].(float64) > 90 })
	if s["rows"].(float64) < 18 || s["color"] == "" {
		t.Errorf("the state is %v", s)
	}
	if caret := c.wait("caret", nil); caret["y"].(float64) < 10 {
		t.Errorf("the caret is at %v", caret)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bad != "" {
		t.Error(c.bad)
	}
}

// A page that does not draw does not get more and more frames.
func TestSlowPage(t *testing.T) {
	p, c := start(t, Options{Command: script("echo start")})
	c.hold = true
	c.size(800, 400, nil)
	p.shows(t, "start")
	eventually(t, "a frame", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.frames == 1 })
	for i := range 40 {
		p.mu.Lock()
		p.term.Write([]byte{byte('a' + i%26)})
		p.mu.Unlock()
		p.redraw()
		time.Sleep(5 * time.Millisecond)
	}
	c.mu.Lock()
	n := c.frames
	c.hold = false
	c.mu.Unlock()
	if n != 1 {
		t.Errorf("it got %d frames without an answer", n)
	}
	c.send(map[string]any{"type": "drawn"})
	eventually(t, "the next frame", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.frames > 1 })
}

// surface is one above the page.
type surface struct {
	mu     sync.Mutex
	shown  int
	bounds image.Rectangle
	closed bool
}

func (s *surface) Present(b image.Rectangle, layers []render.Layer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shown++
	s.bounds = b
	return nil
}

func (s *surface) Close() { s.mu.Lock(); s.closed = true; s.mu.Unlock() }

func TestSurface(t *testing.T) {
	var mu sync.Mutex
	var list []*surface
	last := func(ok func(*surface) bool) func() bool {
		return func() bool {
			mu.Lock()
			defer mu.Unlock()
			if len(list) == 0 {
				return false
			}
			s := list[len(list)-1]
			s.mu.Lock()
			defer s.mu.Unlock()
			return ok(s)
		}
	}
	_, c := start(t, Options{
		Config: testConfig(), Cols: 80, Rows: 24, Command: script("echo hello"),
		Surface: func(string) (Surface, error) {
			mu.Lock()
			defer mu.Unlock()
			list = append(list, &surface{})
			return list[len(list)-1], nil
		},
	})
	c.size(800, 400, nil)
	eventually(t, "a frame above the page", last(func(s *surface) bool { return s.shown > 0 && !s.closed }))
	last(func(s *surface) bool {
		if s.bounds != image.Rect(0, 80, 1600, 880) {
			t.Errorf("it is at %v", s.bounds)
		}
		return true
	})()
	// Something covers the pane.
	c.size(800, 400, map[string]any{"canvas": true})
	eventually(t, "a canvas", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.frames > 0 })
	eventually(t, "the end of the surface", last(func(s *surface) bool { return s.closed }))
	c.size(800, 400, nil)
	eventually(t, "a new surface", last(func(s *surface) bool { return s.shown > 0 && !s.closed }))
	// Another tab shows.
	c.size(800, 400, map[string]any{"visible": false})
	eventually(t, "the end of the surface", last(func(s *surface) bool { return s.closed }))
	c.size(800, 400, nil)
	eventually(t, "a new surface", last(func(s *surface) bool { return s.shown > 0 && !s.closed }))
	// The page is gone.
	c.conn.CloseNow()
	eventually(t, "the end of the surface", last(func(s *surface) bool { return s.closed }))
}

// The program stays when a page reloads.
func TestReconnect(t *testing.T) {
	p, c := start(t, Options{Command: script("echo first")})
	c.size(800, 400, nil)
	p.shows(t, "first")
	again := connect(t, p)
	again.size(700, 400, nil)
	again.wait("state", nil)
	eventually(t, "a frame", func() bool { again.mu.Lock(); defer again.mu.Unlock(); return again.frames > 0 && again.bad == "" })
}

func TestClipboard(t *testing.T) {
	var mu sync.Mutex
	copied := ""
	p, c := start(t, Options{
		Config: testConfig(), Cols: 80, Rows: 24, Command: script("echo hello"),
		Copy:  func(text string) error { mu.Lock(); defer mu.Unlock(); copied = text; return nil },
		Paste: func() (string, error) { return "secret", nil },
	})
	c.size(800, 400, nil)
	p.shows(t, "hello")
	has := func(text string) func() bool {
		return func() bool { mu.Lock(); defer mu.Unlock(); return strings.Contains(copied, text) }
	}
	c.command("selectAll")
	c.command("copy")
	eventually(t, "the text", has("hello"))
	write := func(s string) {
		p.mu.Lock()
		p.term.Write([]byte(s))
		p.mu.Unlock()
	}
	write("\x1b]52;c;d29ybGQ=\a")
	eventually(t, "the program's text", has("world"))
	// Reading needs a yes.
	write("\x1b]52;c;?\a")
	c.wait("askPaste", nil)
	c.command("denyPaste")
	eventually(t, "a no", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.answer == nil })
	// Several lines too, unless the program takes them as a paste.
	c.send(map[string]any{"type": "paste", "text": "one\ntwo\n"})
	if e := c.wait("confirmPaste", nil); e["lines"].(float64) != 2 {
		t.Errorf("it asks for %v lines", e["lines"])
	}
}
