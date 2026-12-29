package vt

import (
	"strings"
	"testing"

	"github.com/adrianliechti/go-cli/termtext"
)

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

// What joins knows without looking has to be what the rules say.
func TestAloneNeverJoins(t *testing.T) {
	var runes []rune
	for r := rune(0x80); r < 0x10000; r++ {
		if r < 0x300 || alone(r) {
			runes = append(runes, r)
		}
	}
	for i := range 40_000 {
		a, b := runes[i*7919%len(runes)], runes[i*104729%len(runes)]
		if n, _ := termtext.Next(string(a) + string(b)); n != len(string(a)) {
			t.Fatalf("%U and %U join", a, b)
		}
	}
}

// More clusters than there is room for: the old ones go, and what is on the
// screen stays what it was.
func TestManyClusters(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 4, Scrollback: 5, CellWidth: 10, CellHeight: 20})
	term.Write([]byte("\x1b[?2027h"))
	var want string
	for i := range 3 * minTable {
		want = string(rune(0x100+i%200)) + string(rune(0x300+i/200%100))
		term.Write([]byte("\r\n" + want))
	}
	from, to := term.All()
	text := term.Copy(from, to, false, true)
	if lines := strings.Split(text, "\n"); lines[len(lines)-1] != want {
		t.Errorf("last line is %q, want %q", lines[len(lines)-1], want)
	}
	if n := len(term.clusters.list); n > 2*minTable {
		t.Errorf("%d clusters are left", n)
	}
}
