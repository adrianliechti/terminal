package vt

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Match is text that a search found.
type Match struct{ From, To Point }

// Query is what to search for.
type Query struct {
	Text   string
	Case   bool // upper and lower case differ
	Word   bool // whole words only
	Regexp bool
}

// Search finds text in the screen and the scrollback, also across lines that
// wrap, and keeps up with what a program writes.
type Search struct {
	exp  *regexp.Regexp
	word bool
	// Matches are in the order of the text.
	Matches []Match
	// More is set if there are more matches than it keeps.
	More bool

	scr     *screen
	resized uint64
	next    int64 // the first line that was not searched for good
	line    joined
}

const maxMatches = 100_000

// NewSearch prepares a search. An error is about a regular expression.
func NewSearch(q Query) (*Search, error) {
	expr := q.Text
	if !q.Regexp {
		expr = regexp.QuoteMeta(expr)
	}
	if !q.Case {
		expr = `(?i)` + expr
	}
	exp, err := regexp.Compile(expr)
	if err != nil {
		return nil, err
	}
	return &Search{exp: exp, word: q.Word}, nil
}

// Update searches what is new, for as many lines of the scrollback as given,
// and reports whether it is done.
func (s *Search) Update(t *Terminal, lines int) bool {
	if s.scr != t.scr || s.resized != t.resized {
		s.scr, s.resized = t.scr, t.resized
		s.Matches, s.More, s.next = nil, false, t.First()
	}
	// Lines can be gone, and those of the screen can have changed.
	first := t.First()
	if s.next < first {
		s.next = first
		if r := t.Line(first - 1); r != nil {
			s.next, _ = t.Logical(first)
		}
	}
	top, _ := t.Logical(t.Top())
	s.next = min(s.next, top)
	gone := sort.Search(len(s.Matches), func(i int) bool { return s.Matches[i].From.Line >= first })
	kept := sort.Search(len(s.Matches), func(i int) bool { return s.Matches[i].From.Line >= s.next })
	s.Matches = s.Matches[gone:max(kept, gone)]
	s.More = len(s.Matches) >= maxMatches

	for ; s.next < top; lines-- {
		if lines <= 0 {
			return false
		}
		s.next = s.find(t, s.next)
	}
	// The screen can change, so its matches are only for now.
	for line := s.next; line < t.End(); {
		line = s.find(t, line)
	}
	return true
}

// find searches one line of text and returns the line after it.
func (s *Search) find(t *Terminal, line int64) int64 {
	j := &s.line
	end := j.read(t, line)
	for _, m := range s.exp.FindAllStringIndex(j.text, -1) {
		if m[0] == m[1] || s.word && !isWord(j.text, m[0], m[1]) {
			continue
		}
		if len(s.Matches) >= maxMatches {
			s.More = true
			break
		}
		s.Matches = append(s.Matches, Match{j.point(m[0], false), j.point(m[1], true)})
	}
	return end
}

// isWord reports whether a part of a text does not begin or end within a
// word. The \b of regular expressions only knows ASCII.
func isWord(s string, from, to int) bool {
	in := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }
	before, _ := utf8.DecodeLastRuneInString(s[:from])
	first, _ := utf8.DecodeRuneInString(s[from:])
	last, _ := utf8.DecodeLastRuneInString(s[:to])
	after, _ := utf8.DecodeRuneInString(s[to:])
	return !(from > 0 && in(before) && in(first)) && !(to < len(s) && in(last) && in(after))
}

// joined is a line of text over all rows that it wraps to.
type joined struct {
	text string
	buf  []byte
	line int64
	cols int
	// ends has where the text of each cell ends.
	ends []int32
}

func (j *joined) read(t *Terminal, line int64) (next int64) {
	j.buf, j.ends, j.line, j.cols = j.buf[:0], j.ends[:0], line, t.cols
	for {
		r := t.Line(line)
		if r == nil {
			break
		}
		n := t.cols
		if !r.Wrap {
			n = r.used()
		}
		for x := range n {
			c := r.Cell(x)
			if ch, ok := c.Rune(); ok && ch < utf8.RuneSelf {
				if ch == 0 {
					ch = ' '
				}
				if c.Width() == Narrow {
					j.buf = append(j.buf, byte(ch))
				}
			} else {
				j.buf = append(j.buf, t.Text(c)...)
			}
			j.ends = append(j.ends, int32(len(j.buf)))
		}
		line++
		if !r.Wrap || line >= t.End() {
			break
		}
	}
	j.text = string(j.buf)
	return max(line, j.line+1)
}

// point returns the place of a byte of the text: the start of its cell, or
// the end of the cell before.
func (j *joined) point(at int, end bool) Point {
	i := sort.Search(len(j.ends), func(i int) bool { return int(j.ends[i]) > at })
	if end {
		i = sort.Search(len(j.ends), func(i int) bool { return int(j.ends[i]) >= at }) + 1
		// The second half of a wide character belongs to it.
		for i < len(j.ends) && j.ends[i] == j.ends[i-1] {
			i++
		}
		if i > 0 && i%j.cols == 0 {
			return Point{j.line + int64(i/j.cols) - 1, j.cols}
		}
	}
	return Point{j.line + int64(i/j.cols), i % j.cols}
}

// links are addresses in text. What follows them in prose is not a part.
var links = regexp.MustCompile(`(?i)\b(?:https?|ftp|file|ssh|git)://[^\s<>"'` + "`" + `{}|\\^│┃]+|\bmailto:[^\s<>"'` + "`" + `{}|\\^│┃]+`)

// LinkAt returns the hyperlink at a cell with the text that belongs to it:
// one that the program set, or an address in the text.
func (t *Terminal) LinkAt(line int64, col int) (uri string, text []Match) {
	r := t.Line(line)
	if r == nil || col < 0 || col >= t.cols {
		return "", nil
	}
	if link := t.Link(r.Cell(col)); link != nil {
		// Its cells on the screen around, since a link can go over several
		// lines with other text between them.
		same := func(c Cell) bool {
			l := t.Link(c)
			return l != nil && (l == link || l.URI == link.URI && l.ID == link.ID && l.ID != "")
		}
		from, to := line, line
		has := func(n int64) bool {
			r := t.Line(n)
			if r == nil {
				return false
			}
			for x := range r.Cells {
				if same(r.Cells[x]) {
					return true
				}
			}
			return false
		}
		for line-from < int64(t.rows) && has(from-1) {
			from--
		}
		for to-line < int64(t.rows) && has(to+1) {
			to++
		}
		for n := from; n <= to; n++ {
			r := t.Line(n)
			for x := 0; x < len(r.Cells); x++ {
				if !same(r.Cells[x]) {
					continue
				}
				start := x
				for x < len(r.Cells) && same(r.Cells[x]) {
					x++
				}
				text = append(text, Match{Point{n, start}, Point{n, x}})
			}
		}
		return link.URI, text
	}
	first, last := t.Logical(line)
	if last-first > 200 {
		return "", nil
	}
	var j joined
	j.read(t, first)
	at := Point{line, col}
	for _, m := range links.FindAllStringIndex(j.text, -1) {
		uri := trimLink(j.text[m[0]:m[1]])
		from, to := j.point(m[0], false), j.point(m[0]+len(uri), true)
		if !at.Before(from) && at.Before(to) {
			return uri, []Match{{from, to}}
		}
	}
	return "", nil
}

// trimLink leaves out the punctuation after an address, and brackets that
// close one from before it.
func trimLink(s string) string {
	for s != "" {
		last := s[len(s)-1]
		if strings.IndexByte(".,;:!?*_~", last) >= 0 {
			s = s[:len(s)-1]
			continue
		}
		open := map[byte]string{')': "(", ']': "["}[last]
		if open != "" && strings.Count(s, open) < strings.Count(s, string(last)) {
			s = s[:len(s)-1]
			continue
		}
		break
	}
	return s
}

// Rows returns the columns of a match on each of its lines.
func (m Match) Rows(cols int, each func(line int64, from, to int)) {
	for n := m.From.Line; n <= m.To.Line; n++ {
		from, to := 0, cols
		if n == m.From.Line {
			from = m.From.Col
		}
		if n == m.To.Line {
			to = m.To.Col
		}
		if from < to {
			each(n, from, to)
		}
	}
}
