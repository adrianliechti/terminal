//go:build unix

package pane

import (
	"testing"
	"time"
)

func TestInput(t *testing.T) {
	p, c := start(t, Options{Command: script("stty size; stty raw -echo; echo ready; dd bs=1 count=60 2>/dev/null | LC_ALL=C od -An -c")})
	c.size(800, 400, nil)
	p.shows(t, "ready")
	key := func(m map[string]any) {
		m["type"] = "key"
		if m["action"] == nil {
			m["action"] = "down"
		}
		c.send(m)
	}
	key(map[string]any{"key": "a", "code": "KeyA", "base": "a"})
	key(map[string]any{"key": "a", "code": "KeyA", "base": "a", "action": "up"})
	key(map[string]any{"key": "c", "code": "KeyC", "base": "c", "mods": 4})
	key(map[string]any{"key": "ArrowUp", "code": "ArrowUp"})
	key(map[string]any{"key": "Shift", "code": "ShiftLeft", "mods": 1})
	key(map[string]any{"key": "b", "code": "KeyB", "base": "b", "mods": 2})
	c.typed("é漢")
	c.send(map[string]any{"type": "paste", "text": "x\ny", "confirmed": true})
	for range 45 {
		c.typed(".")
	}
	p.shows(t, `a 003 033   [   A 033   b 303 251 346 274 242   x  \r   y`)
}

func TestResize(t *testing.T) {
	p, c := start(t, Options{Command: script(`trap 'stty size' WINCH; echo ready; while :; do sleep 0.02; done`)})
	p.shows(t, "ready")
	c.size(800, 400, nil)
	c.wait("state", func(e map[string]any) bool { return e["cols"].(float64) == 97 })
	p.shows(t, "23 97")
	c.size(400, 200, nil)
	p.shows(t, "10 47")
}

// After the end, Enter starts the program again.
func TestRestart(t *testing.T) {
	codes := make(chan int, 10)
	p, c := start(t, Options{Config: testConfig(), Cols: 80, Rows: 24, Command: script("echo run $$; exit 3"), Ended: func(code int) { codes <- code }})
	select {
	case code := <-codes:
		if code != 3 {
			t.Errorf("the code is %d", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("it did not end")
	}
	p.Say("ended")
	c.send(map[string]any{"type": "key", "key": "Enter", "code": "Enter", "action": "down"})
	if e := c.wait("exitKey", nil); e["close"] != false {
		t.Errorf("enter gives %v", e)
	}
	if err := p.Restart(); err != nil {
		t.Fatal(err)
	}
	<-codes
	c.send(map[string]any{"type": "key", "key": "d", "code": "KeyD", "mods": 4, "action": "down"})
	c.wait("exitKey", func(e map[string]any) bool { return e["close"] == true })
}

// Input does not block the pane if the program does not read it.
func TestStuckProgram(t *testing.T) {
	p, c := start(t, Options{Command: script("stty raw -echo; echo ready; sleep 60")})
	c.size(800, 400, nil)
	p.shows(t, "ready")
	big := make([]byte, 1<<20)
	for i := range big {
		big[i] = 'x'
	}
	c.send(map[string]any{"type": "paste", "text": string(big), "confirmed": true})
	c.command("reset")
	eventually(t, "the reset", func() bool { return p.text() == "" })
	done := make(chan bool)
	go func() { p.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("it does not close")
	}
}
