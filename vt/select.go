package vt

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Point is a place between two cells: before the column Col of a line, from
// 0 up to the number of columns.
type Point struct {
	Line int64
	Col  int
}

// Before reports whether p comes before q.
func (p Point) Before(q Point) bool { return p.Line < q.Line || p.Line == q.Line && p.Col < q.Col }

// WholeCells moves a point out of the middle of a wide character, to its
// start or its end.
func (t *Terminal) WholeCells(p Point, end bool) Point {
	if r := t.Line(p.Line); r != nil {
		c := r.Cell(p.Col)
		if p.Col > 0 && c.Width() == SpacerTail {
			if end {
				p.Col++
			} else {
				p.Col--
			}
		}
	}
	return p
}

// Logical returns the first and the last line of the text that a line is a
// part of, for text that wraps.
func (t *Terminal) Logical(line int64) (first, last int64) {
	first, last = line, line
	for {
		r := t.Line(first - 1)
		if r == nil || !r.Wrap {
			break
		}
		first--
	}
	for {
		r := t.Line(last)
		if r == nil || !r.Wrap || last+1 >= t.End() {
			break
		}
		last++
	}
	return first, last
}

// Word returns the ends of the word at a cell: the characters around it that
// are of its kind. The delimiters are one kind, blanks another.
func (t *Terminal) Word(at Point, delimiters string) (from, to Point) {
	kind := func(line int64, col int) int {
		r := t.Line(line)
		if r == nil {
			return -1
		}
		c := r.Cell(col)
		if c.Width() == SpacerTail && col > 0 {
			c = r.Cell(col - 1)
		}
		if c.Width() == SpacerHead {
			return -2 // belongs to whatever is around
		}
		ch, _ := utf8.DecodeRuneInString(t.Text(c))
		switch {
		case c.empty() || ch == ' ':
			return 0
		case strings.ContainsRune(delimiters, ch) || unicode.IsSpace(ch):
			return 1
		}
		return 2
	}
	at.Col = min(max(at.Col, 0), t.cols-1)
	want := kind(at.Line, at.Col)
	from, to = at, Point{at.Line, at.Col + 1}
	for {
		p := Point{from.Line, from.Col - 1}
		if p.Col < 0 {
			if r := t.Line(from.Line - 1); r == nil || !r.Wrap {
				break
			}
			p = Point{from.Line - 1, t.cols - 1}
		}
		if k := kind(p.Line, p.Col); k != want && k != -2 {
			break
		}
		from = p
	}
	for {
		p := to
		if p.Col >= t.cols {
			if r := t.Line(p.Line); r == nil || !r.Wrap {
				break
			}
			p = Point{p.Line + 1, 0}
		}
		if k := kind(p.Line, p.Col); k != want && k != -2 {
			break
		}
		to = Point{p.Line, p.Col + 1}
	}
	return from, to
}

// Copy returns the text between two points. Lines that wrap are one line,
// and blanks at the end of a line are left out. A block is the rectangle
// between the points; its lines keep their blanks unless trim is set.
func (t *Terminal) Copy(from, to Point, block, trim bool) string {
	if to.Before(from) {
		from, to = to, from
	}
	if block && from.Col > to.Col {
		from.Col, to.Col = to.Col, from.Col
	}
	var b []byte
	mark, text := 0, 0 // where the line begins, and ends without its blanks
	for line := max(from.Line, t.First()); line <= to.Line && line < t.End(); line++ {
		r := t.Line(line)
		start, end := 0, t.cols
		if line == from.Line || block {
			start = from.Col
		}
		if line == to.Line || block {
			end = to.Col
		}
		used := len(r.Cells)
		if r.Wrap {
			used = t.cols // blanks before the next line are not in the history
		}
		for x := start; x < min(end, used); x++ {
			c := r.Cell(x)
			switch c.Width() {
			case SpacerHead:
				continue
			case SpacerTail:
				// The half of a character counts for all of it, on the left.
				if x > start || x == 0 {
					continue
				}
				c = r.Cells[x-1]
			}
			s := t.Text(c)
			if s == "" {
				b = append(b, ' ')
				continue
			}
			b = append(b, s...)
			if s != " " {
				text = len(b)
			}
		}
		wraps := r.Wrap && !block && line < to.Line
		if !wraps && (!block || trim) {
			// Only what is after the text of a line goes, not the blanks that
			// someone selected before the end of it.
			if end >= len(r.Cells) || block || t.blankFrom(r, end) {
				b = b[:max(text, mark)]
			}
		} else if block && !trim {
			for n := end - max(start, len(r.Cells)); n > 0; n-- {
				b = append(b, ' ')
			}
		}
		if !wraps {
			if line < to.Line {
				b = append(b, '\n')
			}
			mark, text = len(b), len(b)
		}
	}
	return string(b)
}

// blankFrom reports whether nothing is in a row from a column on.
func (t *Terminal) blankFrom(r *Row, col int) bool {
	for x := col; x < len(r.Cells); x++ {
		if s := t.Text(r.Cells[x]); s != "" && s != " " {
			return false
		}
	}
	return true
}

// All returns the ends of everything there is, up to the last line that has
// something.
func (t *Terminal) All() (from, to Point) {
	last := t.End() - 1
	for last > t.First() {
		if r := t.Line(last); r.used() > 0 {
			break
		}
		last--
	}
	return Point{t.First(), 0}, Point{last, t.cols}
}

// Prompt returns the next line with a prompt after a line, or before it if
// dir is negative. Shell integration (OSC 133) marks them.
func (t *Terminal) Prompt(line int64, dir int) (int64, bool) {
	for line += int64(dir); line >= t.First() && line < t.End(); line += int64(dir) {
		if t.Line(line).Mark&MarkPrompt != 0 {
			return line, true
		}
	}
	return 0, false
}

// Output returns the ends of the output of the command around a line, or of
// the last one that has some.
func (t *Terminal) Output(line int64) (from, to Point, ok bool) {
	for ; line >= t.First(); line-- {
		r := t.Line(line)
		if r == nil || r.Mark&MarkOutput == 0 {
			continue
		}
		from = Point{line, 0}
		end := line + 1
		for ; end < t.End() && t.Line(end).Mark&(MarkPrompt|MarkOutput) == 0; end++ {
		}
		for end-1 > line && t.Line(end-1).used() == 0 {
			end--
		}
		return from, Point{end - 1, t.cols}, true
	}
	return from, to, false
}
