package vt

import (
	"fmt"
	"strings"
	"testing"
)

func write(t *Terminal, s string) { t.Write([]byte(s)) }

func TestCopy(t *testing.T) {
	term := newTest(10, 6)
	write(term, "hello wonderful world\r\n  a  b  \r\n\r\nx 漢字 y\r\nend")
	p := func(line, col int) Point { return Point{int64(line), col} }
	for _, c := range []struct {
		from, to    Point
		block, trim bool
		want        string
	}{
		{p(0, 0), p(2, 1), false, false, "hello wonderful world"},
		{p(0, 6), p(1, 5), false, false, "wonderful"},
		{p(1, 5), p(0, 6), false, false, "wonderful"},
		{p(0, 0), p(0, 6), false, false, "hello "}, // a blank that someone selected
		{p(2, 0), p(4, 1), false, false, "d\n  a  b\n"},
		{p(3, 0), p(5, 10), false, false, "  a  b\n\nx 漢字 y"},
	} {
		if got := term.Copy(c.from, c.to, c.block, c.trim); got != c.want && c.want != "" {
			t.Errorf("%v-%v: %q, want %q", c.from, c.to, got, c.want)
		}
	}
	term = newTest(10, 5)
	write(term, "ab  cd\r\nefghijkl\r\n漢字漢字\r\n\r\nz")
	if got := term.Copy(p(0, 1), p(3, 5), true, true); got != "b  c\nfghi\n漢字漢\n" {
		t.Errorf("trimmed block %q", got)
	}
	if got := term.Copy(p(3, 5), p(0, 1), true, false); got != "b  c\nfghi\n漢字漢\n    " {
		t.Errorf("block %q", got)
	}
	from, to := term.All()
	if got := term.Copy(from, to, false, false); got != "ab  cd\nefghijkl\n漢字漢字\n\nz" {
		t.Errorf("all %q", got)
	}
	// A wide character that does not fit wraps with a gap.
	term = newTest(5, 4)
	write(term, "abcd漢e f")
	if got := term.Copy(p(0, 0), p(1, 5), false, false); got != "abcd漢e f" {
		t.Errorf("%q", got)
	}
}

func TestWord(t *testing.T) {
	term := newTest(10, 5)
	write(term, "ls foo/bar-baz (漢字x)  \"é\"")
	for _, c := range []struct {
		line, col int
		want      string
	}{
		{0, 0, "ls"}, {0, 2, " "}, {0, 5, "foo/bar-baz"}, {1, 0, "foo/bar-baz"},
		{1, 5, "("}, {1, 6, "漢字x"}, {1, 7, "漢字x"}, {2, 1, ")"}, {2, 5, "é"},
	} {
		from, to := term.Word(Point{int64(c.line), c.col}, " ()\"")
		if got := term.Copy(from, to, false, false); got != c.want {
			t.Errorf("%d,%d: %q, want %q", c.line, c.col, got, c.want)
		}
	}
}

func matches(term *Terminal, s *Search) (out []string) {
	for _, m := range s.Matches {
		out = append(out, fmt.Sprintf("%d,%d %s", m.From.Line, m.From.Col, term.Copy(m.From, m.To, false, false)))
	}
	return out
}

func search(t *testing.T, term *Terminal, q Query) []string {
	t.Helper()
	s, err := NewSearch(q)
	if err != nil {
		t.Fatal(err)
	}
	for !s.Update(term, 1) {
	}
	return matches(term, s)
}

func TestSearch(t *testing.T) {
	term := newTest(10, 4)
	write(term, "Needle here is a needle\r\nneedles 漢needle字\r\nnothing\r\n\x1b[31mne\x1b[1medle\x1b[m\r\nlast")
	for _, c := range []struct {
		q    Query
		want string
	}{
		{Query{Text: "needle"}, "0,0 Needle|1,7 needle|3,0 needle|4,0 needle|6,0 needle"},
		{Query{Text: "needle", Case: true}, "1,7 needle|3,0 needle|4,0 needle|6,0 needle"},
		{Query{Text: "Needle", Word: true}, "0,0 Needle|1,7 needle|6,0 needle"},
		{Query{Text: `n\w+g|s\s+漢`, Regexp: true}, "3,6 s 漢|5,0 nothing"},
		{Query{Text: "."}, ""},
		{Query{Text: "x*", Regexp: true}, ""},
		{Query{Text: "漢"}, "3,8 漢"},
	} {
		if got := strings.Join(search(t, term, c.q), "|"); got != c.want {
			t.Errorf("%+v:\ngot  %s\nwant %s", c.q, got, c.want)
		}
	}
	if _, err := NewSearch(Query{Text: "(", Regexp: true}); err == nil {
		t.Error("no error")
	}
}

// TestSearchUpdates checks a search that goes on while things change against
// one that starts anew.
func TestSearchUpdates(t *testing.T) {
	term := New(Options{Cols: 12, Rows: 5, Scrollback: 20})
	s, _ := NewSearch(Query{Text: "ab"})
	step := func(name string) {
		t.Helper()
		for !s.Update(term, 3) {
		}
		got, want := strings.Join(matches(term, s), "|"), strings.Join(search(t, term, Query{Text: "ab"}), "|")
		if got != want {
			t.Fatalf("%s:\ngot  %s\nwant %s", name, got, want)
		}
	}
	for i := range 60 {
		write(term, fmt.Sprintf("line %d ab %s\r\n", i, strings.Repeat("ab", i%9)))
		step("write")
		switch i % 10 {
		case 3:
			write(term, "\x1b[H\x1b[Kab\x1b[5;1H")
			step("overwrite")
		case 5:
			term.Resize(9+i%5, 5, 10, 20)
			step("wrap anew")
		case 6:
			term.Resize(9+i%5, 9, 10, 20)
			write(term, "\x1b[1;1Hxx\x1b[2;1Hxx\x1b[9;1H")
			step("more rows")
			term.Resize(9+i%5, 5, 10, 20)
		case 7:
			write(term, "\x1b[?1049h\x1b[Hab")
			step("alternate screen")
			write(term, "\x1b[?1049l")
			step("back")
		case 8:
			write(term, "\x1b[2;4r\x1b[4;1H\nab\n\x1b[r\x1b[5;1H")
			step("region")
		case 9:
			write(term, "\x1b[3J")
			step("clear")
		}
	}
}

func TestLinks(t *testing.T) {
	term := newTest(20, 8)
	write(term, "see https://example.com/a_(b)?q=1, (http://x.org/). \x1b]8;id=1;https://hidden.org\x1b\\over\r\nhere\x1b]8;;\x1b\\ no\r\n")
	for _, c := range []struct {
		line, col int
		uri       string
		text      string
	}{
		{0, 1, "", ""},
		{0, 4, "https://example.com/a_(b)?q=1", "https://example.com/a_(b)?q=1"},
		{1, 12, "https://example.com/a_(b)?q=1", "https://example.com/a_(b)?q=1"},
		{1, 13, "", ""},
		{1, 17, "http://x.org/", "http://x.org/"},
		{2, 14, "https://hidden.org", "over|here"},
		{3, 0, "https://hidden.org", "over|here"},
		{3, 5, "", ""},
	} {
		uri, text := term.LinkAt(int64(c.line), c.col)
		var got []string
		for _, m := range text {
			got = append(got, term.Copy(m.From, m.To, false, false))
		}
		if uri != c.uri || strings.Join(got, "|") != c.text {
			t.Errorf("%d,%d: %q %q", c.line, c.col, uri, got)
		}
	}
}

func TestPrompts(t *testing.T) {
	term := newTest(20, 10)
	write(term, "\x1b]133;A\x07$ \x1b]133;B\x07one\r\n\x1b]133;C\x07out 1\r\nout 2\r\n\x1b]133;D;1\x07\x1b]133;A\x07$ \x1b]133;B\x07two\r\n\x1b]133;C\x07\r\nx\r\n\r\n\x1b]133;D;0\x07\x1b]133;A\x07$ \x1b]133;B\x07")
	from, to, ok := term.Output(2)
	if got := term.Copy(from, to, false, false); !ok || got != "out 1\nout 2" {
		t.Errorf("%q", got)
	}
	from, to, ok = term.Output(term.End() - 1)
	if got := term.Copy(from, to, false, false); !ok || got != "\nx" {
		t.Errorf("%q", got)
	}
	line, ok := term.Prompt(7, -1)
	if !ok || line != 3 {
		t.Errorf("prompt at %d", line)
	}
	if line, _ = term.Prompt(line, -1); line != 0 {
		t.Errorf("prompt at %d", line)
	}
	if _, ok = term.Prompt(7, 1); ok {
		t.Error("a prompt after the last")
	}
}
