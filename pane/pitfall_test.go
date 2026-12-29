//go:build unix

package pane

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/adrianliechti/terminal/vt"
)

// The tests here are for what other terminals got wrong at some time. The
// numbers are those of Ghostty (GT) and Windows Terminal (WT).

// quiet returns a pane of 40 × 10 cells whose program does nothing, for a
// test to write to the terminal itself.
func quiet(t *testing.T, scrollback int) (*Pane, *page) {
	o := Options{Config: testConfig(), Cols: 40, Rows: 10, Command: script("stty raw -echo; echo ready")}
	o.Config.Scrollback = scrollback
	p, c := start(t, o)
	p.shows(t, "ready")
	f := p.view.Fonts()
	c.size(float64(40*f.Width)+20, float64(10*f.Height)+20, map[string]any{"ratio": 1})
	eventually(t, "the size", func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		cols, rows := p.term.Size()
		return p.size.Width > 0 && p.resize == nil && cols == 40 && rows == 10
	})
	return p, c
}

func (p *Pane) write(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.term.Write([]byte(text))
}

// mouseAt sends the mouse to a cell, with a part of it.
func (c *page) mouseAt(p *Pane, action string, button int, col, row float64, more map[string]any) {
	f := p.view.Fonts()
	m := map[string]any{"type": "mouse", "action": action, "button": button, "clicks": 1, "mx": 10 + col*float64(f.Width), "my": 10 + row*float64(f.Height)}
	for k, v := range more {
		m[k] = v
	}
	c.send(m)
}

func (p *Pane) selectionIs(t *testing.T, want string) {
	t.Helper()
	var got string
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		p.mu.Lock()
		got = p.selectedText()
		p.mu.Unlock()
		if got == want {
			return
		}
	}
	t.Fatalf("%q is selected, not %q", got, want)
}

func lines(from, to int) string {
	var b strings.Builder
	for i := from; i < to; i++ {
		fmt.Fprintf(&b, "\r\nline %04d", i)
	}
	return b.String()
}

// The selection stays with its text while output comes, also when the
// history is full, until the text is gone (WT 10749, WT 14462).
func TestSelectionStays(t *testing.T) {
	p, c := quiet(t, 50)
	p.write(lines(0, 200))
	c.mouseAt(p, "down", 0, 0.1, 2.5, nil)
	c.mouseAt(p, "move", 0, 8.9, 3.5, nil)
	p.selectionIs(t, "line 0192\nline 0193")
	p.write(lines(200, 220))
	p.selectionIs(t, "line 0192\nline 0193")
	// Dragging goes on from where it began.
	c.mouseAt(p, "move", 0, 8.9, 0.5, nil)
	p.selectionIs(t, "line 0192\n"+strings.TrimPrefix(strings.ReplaceAll(lines(193, 211), "\r", ""), "\n"))
	c.mouseAt(p, "up", 0, 8.9, 0.5, nil)
	p.write(lines(220, 400))
	p.selectionIs(t, "")
}

// A click that gives the window the focus, or a hand that shakes, selects
// nothing (WT 9725). A program that switches screens ends the selection.
func TestSelectionStarts(t *testing.T) {
	p, c := quiet(t, 50)
	p.write("\rsome words here")
	at := map[string]any{}
	c.mouseAt(p, "down", 0, 3.6, 1.5, at)
	c.mouseAt(p, "move", 0, 3.9, 1.6, at)
	c.mouseAt(p, "up", 0, 3.9, 1.6, at)
	p.selectionIs(t, "")
	c.mouseAt(p, "down", 0, 6.5, 1.5, map[string]any{"clicks": 2})
	c.mouseAt(p, "up", 0, 6.5, 1.5, map[string]any{"clicks": 2})
	p.selectionIs(t, "words")
	// Beyond all edges.
	c.mouseAt(p, "down", 0, 6.4, 1.5, at)
	c.mouseAt(p, "move", 0, -50, -2, at)
	p.selectionIs(t, "ready\nsome w")
	c.mouseAt(p, "move", 0, 500, 300, at)
	p.selectionIs(t, "ords here")
	c.mouseAt(p, "up", 0, 500, 300, at)
	p.write("\x1b[?1049h\x1b[Hother")
	p.selectionIs(t, "")
	c.mouseAt(p, "down", 0, 0, 0.5, at)
	c.mouseAt(p, "move", 0, 40, 9.5, at)
	p.selectionIs(t, "other")
	p.write("\x1b[?1049l")
	p.selectionIs(t, "")
	c.mouseAt(p, "move", 0, 20, 5.5, at)
	c.mouseAt(p, "up", 0, 20, 5.5, at)
	p.selectionIs(t, "")
}

func (p *Pane) firstLine() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	top, _ := p.origin()
	return p.term.Copy(vt.Point{Line: top}, vt.Point{Line: top, Col: 40}, false, true)
}

// Whoever reads in the history goes on reading there, whatever comes, and
// when the size changes (GT 12298, WT 3863).
func TestViewStays(t *testing.T) {
	p, c := quiet(t, 400)
	p.write(lines(0, 90))
	c.send(map[string]any{"type": "wheel", "dy": -20, "lines": true})
	eventually(t, "the scrolling", func() bool { return p.firstLine() == "line 0060" })
	p.write(lines(90, 120))
	if s := p.firstLine(); s != "line 0060" {
		t.Errorf("after output it shows %q", s)
	}
	f := p.view.Fonts()
	for _, w := range []int{25, 60, 7, 40} {
		c.size(float64(w*f.Width)+20, float64(10*f.Height)+20, map[string]any{"ratio": 1})
		eventually(t, "the size", func() bool {
			p.mu.Lock()
			defer p.mu.Unlock()
			cols, _ := p.term.Size()
			return cols == w
		})
		if s := p.firstLine(); !strings.HasPrefix("line 0060", strings.TrimSpace(s)) || s == "" {
			t.Errorf("with %d columns it shows %q", w, s)
		}
	}
	// Then the text leaves the history.
	p.write(lines(120, 700))
	if s := p.firstLine(); s != "line 0290" {
		t.Errorf("at the start of the history it shows %q", s)
	}
	c.typed("x")
	eventually(t, "the end", func() bool { return p.firstLine() == "line 0690" })
	p.write("\x1b[H\x1b[2J\x1b[3J")
	c.send(map[string]any{"type": "wheel", "dy": -20, "lines": true})
	p.write("new")
	p.shows(t, "new")
}

// Small steps of a touchpad or a fine wheel add up (WT 9955), and going back
// takes effect at once.
func TestWheel(t *testing.T) {
	p, c := quiet(t, 100)
	p.write(lines(0, 90))
	for range 5 {
		c.send(map[string]any{"type": "wheel", "dy": -0.4, "lines": true})
	}
	eventually(t, "two lines", func() bool { return p.firstLine() == "line 0078" })
	h := p.view.Fonts().Height
	for range 4 * h {
		c.send(map[string]any{"type": "wheel", "dy": -0.25})
	}
	eventually(t, "a line by pixels", func() bool { return p.firstLine() == "line 0077" })
	// In a program that takes the mouse, a line is a click.
	p.write("\x1b[?1000h\x1b[?1006h")
	p.mu.Lock()
	p.velocity = 0
	p.mu.Unlock()
}

// The mouse of a program stays on its cells, even when it leaves the pane
// (WT 10642), and what was pressed is released.
func TestMouseOutside(t *testing.T) {
	p, c := start(t, Options{Config: testConfig(), Cols: 40, Rows: 10, Command: script("stty raw -echo; echo ready; dd bs=1 count=60 2>/dev/null | od -An -c | tr -d ' \\n'")})
	p.shows(t, "ready")
	f := p.view.Fonts()
	c.size(float64(40*f.Width)+20, float64(10*f.Height)+20, map[string]any{"ratio": 1})
	eventually(t, "the size", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.size.Width > 0 })
	p.write("\x1b[?1002h\x1b[?1006h")
	c.mouseAt(p, "down", 0, 500, -7, nil)
	c.mouseAt(p, "move", 0, -30, 100, nil)
	c.mouseAt(p, "up", 0, -30, 100, nil)
	for range 60 {
		c.typed(".")
	}
	p.shows(t, "033[<0;40;1M033[<32;1;10M033[<0;1;10m")
}

// A program can say that it draws, and die. What it drew shows anyway
// (GT 2060: a frozen window).
func TestSynchronizedForever(t *testing.T) {
	p, c := quiet(t, 100)
	c.wait("state", nil)
	time.Sleep(50 * time.Millisecond)
	c.mu.Lock()
	before := c.frames
	c.mu.Unlock()
	p.write("\x1b[?2026h\r\nhidden")
	p.redraw()
	time.Sleep(300 * time.Millisecond)
	c.mu.Lock()
	if c.frames > before+1 { // one that was on its way
		t.Errorf("%d frames during the update", c.frames-before)
	}
	c.mu.Unlock()
	eventually(t, "a frame", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.frames > before })
}

// While a program floods the terminal, keys still reach it soon, and the
// page gets a bounded number of frames and events.
func TestFlood(t *testing.T) {
	for name, line := range map[string]string{
		"text":          "some text that goes on and on over the whole line",
		"titles":        `\033]2;title $i\007`,
		"bells":         `\007\007\007\007\007\007\007\007`,
		"notifications": `\033]9;hello $i\007`,
		"clipboard":     `\033]52;c;aGVsbG8=\007`,
		"progress":      `\033]9;4;1;$((i%100))\007`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := Options{Config: testConfig(), Cols: 80, Rows: 24}
			o.Command = script(`trap 'printf "\033\\\\"; echo; echo stopped; exec cat' INT; i=0; while :; do i=$((i+1)); printf "` + line + `\n"; done`)
			p, c := start(t, o)
			c.size(800, 400, nil)
			time.Sleep(700 * time.Millisecond)
			c.mu.Lock()
			frames, events := c.frames, len(c.events)
			c.mu.Unlock()
			if frames < 1 || frames > 150 {
				t.Errorf("%d frames", frames)
			}
			if events > 150 {
				t.Errorf("%d events", events)
			}
			pressed := time.Now()
			c.typed("\x03")
			p.shows(t, "stopped")
			if d := time.Since(pressed); d > time.Second {
				t.Errorf("the key took %v", d)
			}
		})
	}
}

// A window that changes its size again and again ends with the right one,
// also for the program (WT 5113, GT 12298). Sizes of nothing do no harm.
func TestResizeStorm(t *testing.T) {
	p, c := start(t, Options{Command: script(`trap 'stty size' WINCH; echo ready; while :; do sleep 0.02; done`)})
	p.shows(t, "ready")
	r := rand.New(rand.NewPCG(1, 1))
	for range 300 {
		c.size(float64(r.IntN(2000)-100), float64(r.IntN(1500)-100), map[string]any{"ratio": []float64{0, 0.5, 1, 1.25, 1.5, 2, 3}[r.IntN(7)], "visible": r.IntN(4) > 0})
	}
	c.size(1e300, 1e300, nil)
	c.size(800, 400, nil)
	c.wait("state", func(e map[string]any) bool { return e["cols"].(float64) == 97 && e["rows"].(float64) == 23 })
	p.shows(t, "23 97")
	time.Sleep(100 * time.Millisecond)
	p.mu.Lock()
	defer p.mu.Unlock()
	if s := p.cells(); s.Cols != 97 || s.Rows != 23 {
		t.Errorf("it is %+v", s)
	}
}

// Going through matches while the text changes and goes (GT 11957).
func TestSearchWhileWriting(t *testing.T) {
	p, c := quiet(t, 200)
	p.write(lines(0, 150))
	c.send(map[string]any{"type": "find", "text": "line"})
	c.wait("state", func(e map[string]any) bool { return e["matches"].(float64) == 150 })
	r := rand.New(rand.NewPCG(2, 1))
	for i := range 200 {
		c.command([]string{"findNext", "findPrevious"}[r.IntN(2)])
		switch r.IntN(8) {
		case 0:
			p.write("\x1b[3J")
		case 1:
			p.write("\x1b[?1049h")
		case 2:
			p.write("\x1b[?1049l")
		case 3:
			p.write("\x1b[H\x1b[2J")
		case 4:
			f := p.view.Fonts()
			c.size(float64((r.IntN(60)+2)*f.Width)+20, float64(10*f.Height)+20, map[string]any{"ratio": 1})
		default:
			p.write(lines(i*10, i*10+r.IntN(30)))
		}
		p.redraw()
	}
	p.write("\x1bc" + lines(0, 5))
	p.redraw()
	c.wait("state", func(e map[string]any) bool { return e["matches"].(float64) == 5 })
}
