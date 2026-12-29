package pane

import (
	"io"
	"sync"
)

// writer writes to a program without making anyone wait: a program that does
// not read must not block the one that reads its output.
type writer struct {
	mu     sync.Mutex
	cond   *sync.Cond
	buf    []byte
	closed bool
}

// maxQueue is how much waits for a program at most.
const maxQueue = 256 << 20

func newWriter(w io.Writer) *writer {
	q := &writer{}
	q.cond = sync.NewCond(&q.mu)
	go func() {
		for {
			q.mu.Lock()
			for len(q.buf) == 0 && !q.closed {
				q.cond.Wait()
			}
			if q.closed {
				q.mu.Unlock()
				return
			}
			b := q.buf
			q.buf = nil
			q.mu.Unlock()
			for len(b) > 0 {
				n := min(len(b), 4096)
				if _, err := w.Write(b[:n]); err != nil {
					q.close()
					return
				}
				b = b[n:]
			}
		}
	}()
	return q
}

func (q *writer) write(b []byte) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed || len(q.buf)+len(b) > maxQueue {
		return
	}
	q.buf = append(q.buf, b...)
	q.cond.Signal()
}

func (q *writer) close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.cond.Broadcast()
}
