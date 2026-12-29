package pane

import (
	"io"
	"sync"
	"unicode/utf8"

	"github.com/adrianliechti/terminal/pty"
)

// remote is in the place of a program that the page has.
type remote struct {
	p      *Pane
	rest   []byte // of a character
	once   sync.Once
	closed chan struct{}
}

func newRemote(p *Pane) *remote { return &remote{p: p, closed: make(chan struct{})} }

// Write sends input to the page.
func (r *remote) Write(b []byte) (int, error) {
	all := append(r.rest, b...)
	n := len(all)
	for i := 1; i < utf8.UTFMax && i <= len(all); i++ {
		if c := all[len(all)-i]; utf8.RuneStart(c) {
			if !utf8.FullRune(all[len(all)-i:]) {
				n -= i
			}
			break
		}
	}
	r.rest = append([]byte(nil), all[n:]...)
	if n > 0 {
		r.p.mu.Lock()
		r.p.event(map[string]any{"type": "input", "text": string(all[:n])})
		r.p.mu.Unlock()
	}
	return len(b), nil
}

func (r *remote) Read([]byte) (int, error) {
	<-r.closed
	return 0, io.EOF
}

func (r *remote) Wait() int {
	<-r.closed
	return 0
}

func (r *remote) Close() error {
	r.once.Do(func() { close(r.closed) })
	return nil
}

// The page knows the size from the state of the pane.
func (r *remote) Resize(pty.Size) error { return nil }

func (r *remote) Foreground() string { return "" }
func (r *remote) Dir() string        { return "" }
func (r *remote) Console() bool      { return false }
