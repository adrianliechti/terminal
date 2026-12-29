package pane

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/adrianliechti/terminal/render"
	"github.com/adrianliechti/terminal/vt"
)

// client is a page that shows the pane.
type client struct {
	number uint64 // counts the connections of the pane
	conn   *websocket.Conn
	cancel context.CancelFunc
	wake   func()

	mu     sync.Mutex
	cond   *sync.Cond
	queue  []packet
	closed bool

	// The canvas: the pictures it has, and whether it still draws.
	known map[uint64]bool
	busy  bool
	since time.Time
	again bool
}

type packet struct {
	kind websocket.MessageType
	data []byte
}

// ServeHTTP connects a page with the pane, instead of the one before. The
// caller has to know that the request is from the application's own page.
func (p *Pane) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	number := p.connections.Add(1)
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return
	}
	conn.SetReadLimit(64 << 20)
	ctx, cancel := context.WithCancel(context.Background())
	c := &client{number: number, conn: conn, cancel: cancel, wake: p.redraw, known: map[uint64]bool{}}
	c.cond = sync.NewCond(&c.mu)
	go c.write(ctx)

	p.mu.Lock()
	old := p.client
	if p.closed || old != nil && old.number > number {
		p.mu.Unlock()
		c.close() // a newer one was faster
		return
	}
	window := r.URL.Query().Get("window")
	if p.surface != nil && window != p.window {
		// It moved to another window.
		p.surface.Close()
		p.surface = nil
	}
	p.window, p.noNative, p.client = window, false, c
	p.sent, p.sentCaret, p.mirror = state{}, caret{}, mirror{}
	p.mu.Unlock()
	if old != nil {
		old.close()
	}
	p.redraw()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			break
		}
		var m message
		if json.Unmarshal(data, &m) == nil {
			p.handle(c, &m)
		}
	}
	c.close()
	p.mu.Lock()
	if p.client == c {
		p.client = nil
		p.size.Visible = false
		if p.surface != nil {
			p.surface.Close()
			p.surface = nil
		}
	}
	p.mu.Unlock()
}

func (c *client) write(ctx context.Context) {
	for {
		c.mu.Lock()
		for len(c.queue) == 0 && !c.closed {
			c.cond.Wait()
		}
		if c.closed {
			c.mu.Unlock()
			return
		}
		m := c.queue[0]
		c.queue = c.queue[1:]
		c.mu.Unlock()
		wait, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := c.conn.Write(wait, m.kind, m.data)
		cancel()
		if err != nil {
			c.close()
			return
		}
	}
}

func (c *client) push(kind websocket.MessageType, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed && len(c.queue) < 10_000 {
		c.queue = append(c.queue, packet{kind, data})
		c.cond.Signal()
	}
}

func (c *client) send(v any) {
	if data, err := json.Marshal(v); err == nil {
		c.push(websocket.MessageText, data)
	}
}

func (c *client) close() {
	c.mu.Lock()
	closed := c.closed
	c.closed = true
	c.cond.Broadcast()
	c.mu.Unlock()
	if !closed {
		c.cancel()
		c.conn.CloseNow()
	}
}

type canvasLayer struct {
	ID     uint64 `json:"id"`
	Bounds [4]int `json:"bounds"` // x, y, width, height
	Size   [2]int `json:"size,omitempty"`
	At     int    `json:"at"` // of new pixels, -1 if the page has them
}

// present sends the layers to a canvas, one frame at a time. A binary
// message has the length of the JSON at its start, then the pixels.
func (c *client) present(size image.Point, layers []render.Layer) {
	c.mu.Lock()
	if c.busy && time.Since(c.since) < 2*time.Second {
		c.again = true
		c.mu.Unlock()
		return
	}
	c.busy, c.since = true, time.Now()
	c.mu.Unlock()

	known := make(map[uint64]bool, len(layers))
	frame := struct {
		Size   [2]int        `json:"size"`
		Layers []canvasLayer `json:"layers"`
	}{Size: [2]int{size.X, size.Y}}
	n := 0
	var pixels []*image.RGBA
	for _, l := range layers {
		b := l.Bounds
		s := l.Image.Rect.Size()
		out := canvasLayer{ID: l.ID, Bounds: [4]int{b.Min.X, b.Min.Y, b.Dx(), b.Dy()}, Size: [2]int{s.X, s.Y}, At: -1}
		if !c.known[l.ID] && !known[l.ID] {
			out.At = n
			n += len(l.Image.Pix)
			pixels = append(pixels, l.Image)
		}
		known[l.ID] = true
		frame.Layers = append(frame.Layers, out)
	}
	c.known = known
	head, err := json.Marshal(frame)
	if err != nil {
		return
	}
	for len(head)%4 != 0 {
		head = append(head, ' ')
	}
	var b bytes.Buffer
	b.Grow(4 + len(head) + n)
	binary.Write(&b, binary.LittleEndian, uint32(len(head)))
	b.Write(head)
	for _, m := range pixels {
		at := b.Len()
		b.Write(m.Pix)
		// Canvases have straight alpha.
		pix := b.Bytes()[at:]
		for i := 3; i < len(pix); i += 4 {
			if a := uint32(pix[i]); a != 0 && a != 0xff {
				for k := i - 3; k < i; k++ {
					pix[k] = uint8(min(uint32(pix[k])*255/a, 255))
				}
			}
		}
	}
	c.push(websocket.MessageBinary, b.Bytes())
}

// drawn is the page's answer to a frame.
func (c *client) drawn() {
	c.mu.Lock()
	again := c.again
	c.busy, c.again = false, false
	c.mu.Unlock()
	if again {
		c.wake()
	}
}

// event sends something that happened to the page.
func (p *Pane) event(v any) {
	if p.client != nil {
		p.client.send(v)
	}
}

// message is what a page sends.
type message struct {
	Type string `json:"type"`

	size

	Key       string  `json:"key"`
	Code      string  `json:"code"`
	Base      string  `json:"base"` // the key without modifiers, if known
	KeyCode   int     `json:"keyCode"`
	Mods      vt.Mods `json:"mods"`
	OnlyRight vt.Mods `json:"onlyRight"`
	AltGraph  bool    `json:"altGraph"`
	Action    string  `json:"action"` // down, repeat, up; move, leave
	Text      string  `json:"text"`
	Confirmed bool    `json:"confirmed"`

	MouseX float64 `json:"mx"`
	MouseY float64 `json:"my"`
	Button int     `json:"button"` // as in MouseEvent.button
	Clicks int     `json:"clicks"`
	DX     float64 `json:"dx"`
	DY     float64 `json:"dy"`
	Lines  bool    `json:"lines"` // the unit of DX and DY, or else pixels

	Case   bool   `json:"case"`
	Word   bool   `json:"word"`
	Regexp bool   `json:"regexp"`
	Dir    int    `json:"dir"`
	Name   string `json:"name"`
	Replay bool   `json:"replay"`
}

// handle does what a page asks for.
func (p *Pane) handle(c *client, m *message) {
	if m.Type == "drawn" {
		c.drawn()
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.client != c || p.closed {
		return
	}
	switch m.Type {
	case "size":
		p.setSize(c, m.size)
	case "key":
		p.key(m)
	case "text":
		p.typed(p.term.EncodeText(m.Text))
	case "preedit":
		p.preedit = m.Text
		p.redraw()
	case "mods":
		p.last.mods = m.Mods
		p.updateHover()
		p.redraw()
	case "mouse":
		p.mouse(m)
	case "wheel":
		p.wheel(m)
	case "paste":
		p.paste(m.Text, m.Confirmed)
	case "find":
		p.startSearch(vt.Query{Text: m.Text, Case: m.Case, Word: m.Word, Regexp: m.Regexp})
	case "command":
		p.command(m)
	case "mirror":
		p.mirror.on = true
		p.redraw()
	case "configure":
		if p.opts.Named != nil {
			p.configure(p.opts.Named(m.Name))
		}
	case "output":
		if p.opts.Remote {
			p.replaying = m.Replay
			p.term.Write([]byte(m.Text))
			p.replaying = false
			p.redraw()
		}
	}
}

func (p *Pane) setSize(c *client, s size) {
	if s.Ratio <= 0 || s.Ratio > 16 || s.Width > 1<<15 || s.Height > 1<<15 {
		return
	}
	old := p.size
	p.size = s
	if s.Canvas != old.Canvas || s.Visible != old.Visible {
		c.mu.Lock()
		c.busy = false
		c.mu.Unlock()
	}
	if p.surface != nil && (!s.Visible || s.Canvas) {
		// A canvas gets its first frame before the surface goes, for
		// nothing to flicker.
		surface := p.surface
		p.surface = nil
		if s.Visible {
			time.AfterFunc(50*time.Millisecond, surface.Close)
		} else {
			surface.Close()
		}
	}
	if s.Focused != old.Focused {
		p.term.Focus(s.Focused)
		p.blink = time.Now()
		if !s.Focused {
			p.last.mods = 0
			p.updateHover()
		}
	}
	if s.Width > 0 && s.Height > 0 {
		p.layout()
	}
	p.redraw()
}
