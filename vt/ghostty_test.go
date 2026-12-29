package vt

import (
	"reflect"
	"strings"
	"testing"
)

// The tests of ghostty_terminal_test.go are Ghostty's, translated by a
// script. This is what they need: names for what the terminal can do, and
// questions about its state.

type ghosttyTest struct {
	name string
	f    func(*testing.T)
}

// ghosttyDeviations are the tests of something that is done otherwise here.
var ghosttyDeviations = map[string]string{}

func TestGhostty(t *testing.T) {
	for _, test := range ghosttyTests {
		t.Run(test.name, func(t *testing.T) {
			if why := ghosttyDeviations[test.name]; why != "" {
				t.Skip(why)
			}
			test.f(t)
		})
	}
}

type gtOpts struct{ cols, rows, scrollback int }

type ghostty struct {
	*Terminal
	view *int64 // the first line that plain returns, -1 for the screen's
}

func newGhostty(t *testing.T, o gtOpts) ghostty {
	term := New(Options{Cols: o.cols, Rows: o.rows, CellWidth: 10, CellHeight: 20, Scrollback: o.scrollback})
	term.modes[modeGraphemes] = false // its default
	view := int64(-1)
	return ghostty{term, &view}
}

func check(t *testing.T, ok bool) {
	t.Helper()
	if !ok {
		t.Error("not true")
	}
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	switch w := want.(type) {
	case string:
		g := got.(string)
		var lines []string
		for _, l := range strings.Split(w, "\n") {
			lines = append(lines, strings.TrimRight(l, " "))
		}
		if w = strings.TrimRight(strings.Join(lines, "\n"), "\n"); g != w {
			t.Errorf("got\n%s\nwant\n%s", quoteLines(g), quoteLines(w))
		}
		return
	case bool:
		if got == 0 {
			got = false
		}
		if got != want {
			t.Errorf("got %v, want %v", got, want)
		}
		return
	}
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	switch {
	case g.CanInt() && w.CanInt():
		if g.Int() != w.Int() {
			t.Errorf("got %#x, want %#x", g.Int(), w.Int())
		}
	case g.CanUint() && w.CanInt():
		if int64(g.Uint()) != w.Int() {
			t.Errorf("got %#x, want %#x", g.Uint(), w.Int())
		}
	case !reflect.DeepEqual(got, want):
		t.Errorf("got %v, want %v", got, want)
	}
}

func upTo(from, to int) (list []int) {
	for ; from < to; from++ {
		list = append(list, from)
	}
	return list
}

func (t ghostty) gtPrint(r rune) {
	if r < 0x80 {
		t.printASCII([]byte{byte(r)})
	} else {
		t.Terminal.print(r)
	}
}

func (t ghostty) gtString(s string) {
	t.Write([]byte(strings.ReplaceAll(s, "\n", "\r\n")))
}

func (t ghostty) gtSlice(s string) { t.Write([]byte(s)) }

func (t ghostty) gtLineFeed()       { t.lineFeed() }
func (t ghostty) tab1()             { t.tab(1) }
func (t ghostty) tabBack1()         { t.tabBack(1) }
func (t ghostty) backspace()        { t.cursorLeft(1) }
func (t ghostty) eraseChars1(n int) { t.eraseChars(max(n, 1)) }
func (t ghostty) gtRepeat(n int)    { t.repeat(n) }

func (t ghostty) gtMargins(top, bottom int) { t.setMargins(top, bottom) }

func (t ghostty) gtSideMargins(left, right int) {
	if t.modes[modeMargins] {
		t.setSideMargins(left, right)
	}
}

func (t ghostty) scrollTop() { *t.view = t.First() }

func (t ghostty) scrollView(n int64) {
	if *t.view < 0 {
		*t.view = t.Top()
	}
	*t.view = max(min(*t.view+n, t.Top()), t.First())
}

// plain returns the text the viewport shows.
func (t ghostty) plain() string {
	if *t.view < 0 {
		return t.screen()
	}
	var lines []string
	for y := range t.rows {
		lines = append(lines, t.rowText(t.Line(*t.view+int64(y))))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func (t ghostty) gtProtect(kind string) {
	switch kind {
	case "dec":
		t.Write([]byte("\x1b[1\"q"))
	case "iso":
		t.Write([]byte("\x1bV"))
	case "off":
		t.Write([]byte("\x1b[0\"q"))
	}
}

func (t ghostty) gtLink(uri, id string) {
	if id != "" {
		id = "id=" + id
	}
	t.Write([]byte("\x1b]8;" + id + ";" + uri + "\a"))
}

func (t ghostty) gtInvoke(half string, g int, single bool) {
	switch {
	case single:
		t.scr.cur.charset.single = uint8(g) + 1
	case half == "GL":
		t.Write([][]byte{{0x0f}, {0x0e}, {0x1b, 'n'}, {0x1b, 'o'}}[g])
	}
}

func (t ghostty) gtTabClear(what string) {
	t.Write([]byte(map[string]string{"current": "\x1b[g", "all": "\x1b[3g"}[what]))
}

func (t ghostty) tabAt(x int) bool { return t.tabs[x] }
func (t ghostty) protected() bool  { return t.scr.cur.pen.attr&protected != 0 }
func (t ghostty) bold() bool       { return t.scr.cur.pen.attr&Bold != 0 }
func (t ghostty) styled() bool {
	p := t.scr.cur.pen
	return p.fg != 0 || p.bg != 0 || p.attr&^protected != 0
}
func (t ghostty) atPrompt() bool { return t.AtPrompt() }
func (t ghostty) widthPx() int   { return t.cols * t.opts.CellWidth }
func (t ghostty) heightPx() int  { return t.rows * t.opts.CellHeight }
func (t ghostty) cursorShape() string {
	return map[CursorShape]string{CursorBlock: "block", CursorUnderline: "underline", CursorBar: "bar"}[t.Cursor().Shape]
}

func (t ghostty) screenKey() string {
	if t.AltScreen() {
		return "alternate"
	}
	return "primary"
}

// unwrapped returns the screen's text with wrapped lines joined.
func (t ghostty) unwrapped() string {
	var b strings.Builder
	for y := range t.rows {
		r := t.Line(t.Top() + int64(y))
		if !r.Wrap {
			b.WriteString(t.rowText(r) + "\n")
			continue
		}
		for _, c := range r.Cells {
			if c.Width() == SpacerTail || c.Width() == SpacerHead {
				continue
			}
			if s := t.Text(c); s != "" {
				b.WriteString(s)
			} else {
				b.WriteByte(' ')
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

type gtCell struct {
	t ghostty
	c Cell
}

type gtRow struct {
	t    ghostty
	r    *Row
	line int64
}

type gtListCell struct {
	cell gtCell
	row  gtRow
}

func (t ghostty) cellAt(where string, x, y int) gtListCell {
	line := t.Top() + int64(y)
	if where == "screen" {
		line = t.First() + int64(y)
	}
	r := t.Line(line)
	return gtListCell{gtCell{t, r.Cell(x)}, gtRow{t, r, line}}
}

func (c gtCell) runes() []rune { return []rune(c.t.Text(c.c)) }

func (c gtCell) cp() rune {
	if r := c.runes(); len(r) > 0 {
		return r[0]
	}
	return 0
}

func (c gtCell) rest() []rune      { return c.runes()[1:] }
func (c gtCell) hasGrapheme() bool { return len(c.runes()) > 1 }
func (c gtCell) wide() Width       { return c.c.Width() }
func (c gtCell) hyperlink() bool   { return c.t.Link(c.c) != nil }
func (c gtCell) protected() bool   { return c.c.Attr&protected != 0 }
func (c gtCell) styled() bool {
	return c.c.FG != 0 || c.c.BG != 0 || c.c.Attr&^protected != 0
}
func (c gtCell) bgOnly() bool { return c.c.BG != 0 && len(c.runes()) == 0 }
func (c gtCell) bgRGB() RGB   { return directRGB(c.c.BG) }

// linkID is 1 for the first link of a test.
func (c gtCell) linkID() int {
	switch l := c.t.Link(c.c); {
	case l == nil:
		return 0
	case strings.Contains(l.URI, "two") || strings.HasSuffix(l.URI, ".org"):
		return 2
	}
	return 1
}

func (r gtRow) wrap() bool { return r.r.Wrap }

func (r gtRow) continued() bool {
	return r.line > r.t.First() && r.t.Line(r.line-1).Wrap
}

func (r gtRow) hyperlink() bool {
	for _, c := range r.r.Cells {
		if r.t.Link(c) != nil {
			return true
		}
	}
	return false
}

func (r gtRow) semantic() string {
	switch {
	case r.r.Mark&MarkPrompt != 0:
		return "prompt"
	case r.r.Mark&MarkContinuation != 0:
		return "prompt_continuation"
	}
	return "none"
}

func directRGB(c Color) RGB {
	rgb, _ := c.RGB()
	return rgb
}

func (r gtRow) styled() bool {
	for _, c := range r.r.Cells {
		if (gtCell{r.t, c}).styled() {
			return true
		}
	}
	return false
}

func (t ghostty) blankRow(y int) bool { return t.Line(t.Top()+int64(y)).used() == 0 }
