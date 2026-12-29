package pane

import (
	"image"
	"math"
	"strings"
	"time"

	"github.com/adrianliechti/terminal/render"
	"github.com/adrianliechti/terminal/vt"
)

// selection is the text that is selected. Pins keep its ends at the text
// when it moves.
type selection struct {
	active   bool
	dragging bool
	block    bool
	alt      bool // on the alternate screen
	unit     int  // 1 for characters, 2 for words, 3 for lines
	// The first unit, from which it extends in both directions.
	base [2]*vt.Pin
	ends [2]*vt.Pin
	auto *time.Timer // scrolls while the mouse is beyond the pane
}

type mouse struct {
	x, y float64 // in pixels of the page, from the corner of the pane
	mods vt.Mods
	in   bool
}

type link struct {
	uri  string
	rows []render.Range
}

func (p *Pane) pins(s [2]*vt.Pin, from, to vt.Point) [2]*vt.Pin {
	for _, pin := range s {
		if pin != nil {
			p.term.Unpin(pin)
		}
	}
	return [2]*vt.Pin{p.term.Pin(from.Line, from.Col), p.term.Pin(to.Line, to.Col)}
}

func (p *Pane) deselect() {
	s := &p.selection
	for _, pin := range [...]*vt.Pin{s.base[0], s.base[1], s.ends[0], s.ends[1]} {
		if pin != nil {
			p.term.Unpin(pin)
		}
	}
	if s.auto != nil {
		s.auto.Stop()
	}
	*s = selection{}
	p.redraw()
}

// span returns the ends of the selection.
func (p *Pane) span() (from, to vt.Point, ok bool) {
	s := &p.selection
	if !s.active || s.alt != p.term.AltScreen() || s.ends[0].Gone || s.ends[1].Gone {
		return from, to, false
	}
	return vt.Point{Line: s.ends[0].Line, Col: s.ends[0].Col}, vt.Point{Line: s.ends[1].Line, Col: s.ends[1].Col}, true
}

// hasSelection reports whether some text that still exists is selected.
func (p *Pane) hasSelection() bool {
	_, _, ok := p.span()
	return ok
}

// selected returns the selected columns of a line.
func (p *Pane) selected(line int64) (from, to int, ok bool) {
	a, b, ok := p.span()
	if !ok || line < a.Line || line > b.Line {
		return 0, 0, false
	}
	cols, _ := p.term.Size()
	from, to = 0, cols
	if p.selection.block {
		from, to = min(a.Col, b.Col), max(a.Col, b.Col)
	} else {
		if line == a.Line {
			from = a.Col
		}
		if line == b.Line {
			to = b.Col
		}
	}
	return p.term.WholeCells(vt.Point{Line: line, Col: from}, false).Col, p.term.WholeCells(vt.Point{Line: line, Col: to}, true).Col, true
}

// selectedText returns what is selected.
func (p *Pane) selectedText() string {
	from, to, ok := p.span()
	if !ok {
		return ""
	}
	// Below the text there is nothing, not a number of blank lines.
	if _, end := p.term.All(); to.Line > end.Line {
		if to.Line = end.Line; !p.selection.block {
			to.Col = end.Col
		}
		if from.Line > to.Line {
			return ""
		}
	}
	return p.term.Copy(from, to, p.selection.block, p.config.TrimBlock)
}

// point returns the line and column at a position of the mouse. Those
// outside of the text are moved to it.
func (p *Pane) point(x, y float64) (line int64, col int, right bool) {
	s := render.State{}
	s.Top, s.Offset = p.origin()
	line, col, right = p.view.Cell(p.device(x, y), s)
	cols, rows := p.term.Size()
	last := min(s.Top+int64(rows), p.term.End()) - 1
	if s.Offset > 0 {
		last = min(last+1, p.term.End()-1)
	}
	line = min(max(line, s.Top), last)
	if col < 0 {
		return line, 0, false
	}
	if col >= cols {
		return line, cols - 1, true
	}
	return line, col, right
}

func (p *Pane) device(x, y float64) image.Point {
	return image.Pt(int(math.Floor(x*p.size.Ratio)), int(math.Floor(y*p.size.Ratio)))
}

// boundary returns the place between two cells that is the closest.
func boundary(line int64, col int, right bool) vt.Point {
	if right {
		col++
	}
	return vt.Point{Line: line, Col: col}
}

// unit returns the ends of what is selected at a position.
func (p *Pane) unitAt(unit int, line int64, col int, right bool) (from, to vt.Point) {
	switch unit {
	case 2:
		return p.term.Word(vt.Point{Line: line, Col: col}, p.config.WordDelimiters)
	case 3:
		first, last := p.term.Logical(line)
		cols, _ := p.term.Size()
		return vt.Point{Line: first}, vt.Point{Line: last, Col: cols}
	}
	b := boundary(line, col, right)
	return b, b
}

// selectStart begins a selection at the mouse.
func (p *Pane) selectStart(x, y float64, clicks int, block bool) {
	p.deselect()
	s := &p.selection
	line, col, right := p.point(x, y)
	s.unit, s.block, s.dragging, s.alt = (max(clicks, 1)-1)%3+1, block, true, p.term.AltScreen()
	from, to := p.unitAt(s.unit, line, col, right)
	s.base, s.ends = p.pins(s.base, from, to), p.pins(s.ends, from, to)
	s.active = from != to
}

// selectTo extends the selection to the mouse.
func (p *Pane) selectTo(x, y float64) {
	s := &p.selection
	if s.base[0] == nil || s.alt != p.term.AltScreen() || s.base[0].Gone || s.base[1].Gone {
		p.deselect()
		return
	}
	line, col, right := p.point(x, y)
	from, to := p.unitAt(s.unit, line, col, right)
	a := vt.Point{Line: s.base[0].Line, Col: s.base[0].Col}
	b := vt.Point{Line: s.base[1].Line, Col: s.base[1].Col}
	if s.block {
		// The ends are two corners.
		if from.Before(a) {
			a, b = from, a
		} else {
			b = from
		}
		s.active = a.Col != b.Col
		if a.Line > b.Line {
			a, b = b, a
		}
	} else {
		if from.Before(a) {
			a = from
		}
		if b.Before(to) {
			b = to
		}
		s.active = a != b
	}
	s.ends = p.pins(s.ends, a, b)
	p.redraw()
}

// autoscroll goes on selecting while the mouse is above or below the pane.
func (p *Pane) autoscroll() {
	s := &p.selection
	if s.auto != nil {
		return
	}
	s.auto = time.AfterFunc(30*time.Millisecond, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.closed || !p.selection.dragging || p.selection.auto == nil {
			return
		}
		p.selection.auto = nil
		over := 0.0
		if p.last.y < 0 {
			over = p.last.y
		} else if p.last.y > p.size.Height {
			over = p.last.y - p.size.Height
		}
		if over == 0 || p.term.AltScreen() {
			return
		}
		speed := min(math.Abs(over)/8+2, 120) * p.size.Ratio
		p.scrollBy(int(math.Copysign(speed, over)))
		p.selectTo(p.last.x, p.last.y)
		p.autoscroll()
	})
}

// selectAll selects everything there is.
func (p *Pane) selectAll() {
	from, to := p.term.All()
	p.selectText(from, to)
}

func (p *Pane) selectText(from, to vt.Point) {
	p.deselect()
	s := &p.selection
	s.unit, s.active, s.alt = 1, true, p.term.AltScreen()
	s.base, s.ends = p.pins(s.base, from, to), p.pins(s.ends, from, to)
	p.redraw()
}

// updateHover looks for a link under the mouse. It shows as one with the key
// held that opens it.
func (p *Pane) updateHover() {
	old := p.hover.uri
	p.hover = link{}
	if p.last.in && p.last.mods&openKey != 0 && !p.selection.dragging && p.press == vt.ButtonNone {
		p.hover = p.linkAt(p.last.x, p.last.y)
	}
	if p.hover.uri != old {
		p.redraw()
	}
}

func (p *Pane) linkAt(x, y float64) (l link) {
	if x < 0 || y < 0 || x >= p.size.Width || y >= p.size.Height {
		return l
	}
	line, col, _ := p.point(x, y)
	uri, text := p.term.LinkAt(line, col)
	if !openable(uri) {
		return l
	}
	l.uri = uri
	cols, _ := p.term.Size()
	for _, m := range text {
		m.Rows(cols, func(line int64, from, to int) {
			l.rows = append(l.rows, render.Range{Line: line, From: from, To: to})
		})
	}
	return l
}

// openable reports whether opening an address is harmless. A program can
// write any: others could start an application with arguments.
func openable(uri string) bool {
	scheme, _, ok := strings.Cut(uri, ":")
	if !ok || strings.ContainsFunc(uri, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return false
	}
	switch strings.ToLower(scheme) {
	case "http", "https", "mailto", "ftp":
		return true
	}
	return false
}
