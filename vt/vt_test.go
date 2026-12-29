package vt

import (
	"strings"
	"testing"
)

// recorder is a Handler for tests.
type recorder struct {
	t         *Terminal
	replies   []byte
	events    []string
	clipboard string
}

// screen returns the text of the visible lines, without trailing blanks.
func (t *Terminal) screen() string {
	var lines []string
	for y := range t.rows {
		lines = append(lines, t.rowText(t.Line(t.Top()+int64(y))))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// all is like screen for the scrollback, too.
func (t *Terminal) all() string {
	var lines []string
	for n := t.First(); n < t.End(); n++ {
		lines = append(lines, t.rowText(t.Line(n)))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func (t *Terminal) rowText(r *Row) string {
	var b strings.Builder
	for i := range r.Cells {
		c := r.Cells[i]
		if c.Width() == SpacerTail || c.Width() == SpacerHead {
			continue
		}
		if s := t.Text(c); s != "" {
			b.WriteString(s)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.TrimRight(b.String(), " ")
}

func newTest(cols, rows int) *Terminal {
	return New(Options{Cols: cols, Rows: rows, CellWidth: 10, CellHeight: 20, Scrollback: 1000})
}

func expect(t *testing.T, term *Terminal, want string) {
	t.Helper()
	if got := term.screen(); got != want {
		t.Errorf("got\n%s\nwant\n%s", quoteLines(got), quoteLines(want))
	}
}

func quoteLines(s string) string {
	return "  |" + strings.ReplaceAll(s, "\n", "\n  |")
}
