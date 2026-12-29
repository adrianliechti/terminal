package pane

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// inputs returns all that the page got as input so far.
func (c *page) inputs() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var b strings.Builder
	for _, e := range c.events {
		if e["type"] == "input" {
			b.WriteString(e["text"].(string))
		}
	}
	return b.String()
}

func (c *page) screen() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.events) - 1; i >= 0; i-- {
		if c.events[i]["type"] == "screen" {
			return c.events[i]["text"].(string)
		}
	}
	return ""
}

// A page that has the program itself.
func TestRemote(t *testing.T) {
	light := testConfig()
	light.Padding = 20
	p, page := start(t, Options{
		Config: testConfig(), Cols: 80, Rows: 24, Remote: true,
		Named: func(name string) Config {
			if name == "light" {
				return light
			}
			return testConfig()
		},
	})
	page.send(map[string]any{"type": "mirror"})
	time.Sleep(30 * time.Millisecond)
	page.mu.Lock()
	for _, e := range page.events {
		if e["type"] == "state" {
			t.Errorf("a state before the size is known: %v", e)
		}
	}
	page.mu.Unlock()
	page.send(map[string]any{"type": "size", "width": 800, "height": 500, "ratio": 1, "visible": true, "focused": true})

	// Old output shows, but gets no answers, bells, and notifications, and
	// does not change the clipboard.
	const asks = "\x1b[c\x1b[6n\x1b[>q\x1b]10;?\a\x07\x1b]9;hello\a\x1b]52;c;aGVsbG8=\a"
	page.send(map[string]any{"type": "output", "text": "old\r\n" + asks, "replay": true})
	eventually(t, "old output", func() bool { return strings.Contains(page.screen(), "old") })
	time.Sleep(50 * time.Millisecond)
	if s := page.inputs(); s != "" {
		t.Errorf("old output was answered with %q", s)
	}
	page.mu.Lock()
	for _, e := range page.events {
		if e["type"] == "notify" || e["type"] == "copy" || e["type"] == "state" && e["bells"] != 0.0 {
			t.Errorf("old output caused %v", e)
		}
	}
	page.mu.Unlock()

	// New output does all of it.
	page.send(map[string]any{"type": "output", "text": "new\r\n\x1b[6n\x07"})
	eventually(t, "the answer to new output", func() bool { return page.inputs() == "\x1b[3;1R" })
	eventually(t, "the text that shows", func() bool { return strings.HasPrefix(page.screen(), "old\nnew") })

	// Characters stay whole, however long the text is.
	text := strings.Repeat("a中é😀", 5000)
	page.send(map[string]any{"type": "text", "text": text})
	eventually(t, "long text", func() bool { return strings.HasSuffix(page.inputs(), text) })
	if !utf8.ValidString(page.inputs()) || strings.Contains(page.inputs(), "\uFFFD") {
		t.Error("characters were split")
	}

	cols := func() int {
		p.mu.Lock()
		defer p.mu.Unlock()
		c, _ := p.term.Size()
		return c
	}
	before := cols()
	page.send(map[string]any{"type": "configure", "name": "light"})
	eventually(t, "the other configuration", func() bool { return cols() < before })

	done := make(chan struct{})
	go func() { p.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the pane does not close")
	}
}
