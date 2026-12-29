package vt

// Pin is a position that follows its text: up into the scrollback, within a
// scrolling region and through a resize.
type Pin struct {
	Line int64
	Col  int
	// Gone is set when the text no longer exists.
	Gone bool
}

// Pin returns a pin for a position of the current screen. Unpin releases it.
func (t *Terminal) Pin(line int64, col int) *Pin {
	p := &Pin{Line: line, Col: col}
	t.scr.pins = append(t.scr.pins, p)
	return p
}

// Unpin releases a pin.
func (t *Terminal) Unpin(p *Pin) {
	for _, s := range [...]*screen{t.main, t.alt} {
		if s == nil {
			continue
		}
		for i := range s.pins {
			if s.pins[i] == p {
				s.pins = append(s.pins[:i], s.pins[i+1:]...)
				return
			}
		}
	}
}

// moved keeps pins with the lines from up to to (both of the
// screen) after these moved down by n, or up for a negative one.
func (t *Terminal) moved(from, to, n int) {
	s := t.scr
	if len(s.pins) == 0 {
		return
	}
	top := t.Top()
	first, last := top+int64(from), top+int64(to)
	for _, p := range s.pins {
		if p.Line < first || p.Line > last {
			continue
		}
		if p.Line += int64(n); p.Line < first || p.Line > last {
			p.Line = min(max(p.Line, first), last)
			p.Col, p.Gone = 0, true
		}
	}
}

// clampSize limits a size to what a screen can have.
func clampSize(cols, rows int) (int, int) {
	const most = 5000
	return min(max(cols, 1), most), min(max(rows, 1), most)
}

// Resize changes the size of the terminal. The lines of the main screen wrap
// anew.
func (t *Terminal) Resize(cols, rows, cellWidth, cellHeight int) {
	cols, rows = clampSize(cols, rows)
	oldW, oldH := t.opts.CellWidth, t.opts.CellHeight
	t.opts.CellWidth, t.opts.CellHeight = cellWidth, cellHeight
	t.modes[modeSynchronized] = false
	if cols == t.cols && rows == t.rows {
		if t.modes[modeInBandSize] && (oldW != cellWidth || oldH != cellHeight) {
			t.reportSize()
		}
		return
	}
	t.resized++
	t.clearPrompt()
	oldCols, oldRows := t.cols, t.rows
	t.cols, t.rows = cols, rows
	t.resizeScreen(t.main, oldCols, oldRows, t.modes[modeWrap])
	if t.alt != nil {
		t.resizeScreen(t.alt, oldCols, oldRows, false)
	}
	t.resetMargins()
	if cols != oldCols {
		t.resetTabs()
	}
	if t.modes[modeInBandSize] {
		t.reportSize()
	}
}

// clearPrompt blanks the shell's prompt, which it draws anew after a resize.
func (t *Terminal) clearPrompt() {
	s := t.scr
	if s != t.main || s.semantic == semanticOutput || t.redraw == redrawNone || t.opts.ConPTY {
		return
	}
	from, to := s.cur.y, t.rows
	switch t.redraw {
	case redrawAll:
		for from > 0 && s.rows[from].Mark&MarkPrompt == 0 {
			from--
		}
		if s.rows[from].Mark&MarkPrompt == 0 {
			return
		}
	case redrawLast:
		for from > 0 && s.rows[from-1].Wrap && s.rows[from-1].Mark != 0 {
			from--
		}
		to = s.cur.y + 1
	}
	if from > 0 {
		t.unwrap(from - 1)
	}
	for _, r := range s.rows[from:to] {
		clear(r.Cells)
		r.Wrap = false
		t.touch(r)
	}
}

type point struct{ row, col int }

// resizer resizes a screen. It works on all of its lines, with positions
// counted from the oldest one.
type resizer struct {
	t      *Terminal
	lines  []*Row
	cols   int
	rows   int // the last ones are the visible part
	cursor *point
	points []*point // follow the text, the first is the cursor
	pull   bool     // lines may come back from the scrollback
}

func (z *resizer) top() int { return max(len(z.lines)-z.rows, 0) }

func (t *Terminal) resizeScreen(s *screen, oldCols, oldRows int, reflow bool) {
	s.history.straighten()
	h := len(s.history.rows)
	z := &resizer{
		t: t, cols: oldCols, rows: oldRows, pull: !t.opts.ConPTY,
		lines: append(append(make([]*Row, 0, h+oldRows), s.history.rows...), s.rows...),
	}
	track := func(row, col int) *point {
		p := &point{row, col}
		z.points = append(z.points, p)
		return p
	}
	z.cursor = track(h+s.cur.y, s.cur.x)
	var saved *point
	if s.saved != nil {
		saved = track(h+min(s.saved.y, oldRows-1), min(s.saved.x, oldCols-1))
	}
	var pins []*point
	for _, p := range s.pins {
		pins = append(pins, track(int(p.Line-s.dropped), p.Col))
	}
	var anchors []*point
	for _, p := range s.images.list {
		anchors = append(anchors, track(int(p.line-s.dropped), p.col))
	}
	if s.prompt > 0 {
		pins = append(pins, track(int(s.prompt-1-s.dropped), 0))
	}

	switch {
	case !reflow:
		z.cut(t.cols)
		z.setRows(t.rows)
	case t.cols > oldCols:
		z.reflow(t.cols)
		z.setRows(t.rows)
	default:
		z.setRows(t.rows)
		z.reflow(t.cols)
	}

	top := z.top()
	s.rows = make([]*Row, t.rows)
	copy(s.rows, z.lines[top:])
	for i, r := range s.rows {
		if r == nil {
			s.rows[i] = t.newRow()
			continue
		}
		t.fit(r)
	}
	lines := z.lines[:top:top]
	for _, r := range lines {
		if n := r.used(); cap(r.Cells) > n+n/4+8 {
			r.Cells = append(make([]Cell, 0, n), r.Cells[:n]...)
		} else {
			r.Cells = r.Cells[:n]
		}
	}
	if extra := len(lines) - s.history.max; extra > 0 {
		lines = append([]*Row(nil), lines[extra:]...)
		s.dropped += int64(extra)
		for _, p := range z.points {
			p.row -= extra
		}
		top -= extra
	}
	s.history.rows = lines

	place := func(p *point, pending *bool) (x, y int) {
		if p.row < top {
			*pending = false
			return 0, 0
		}
		x, y = min(p.col, t.cols-1), min(p.row-top, t.rows-1)
		if *pending && x != t.cols-1 {
			*pending = false
			x++
		}
		return x, y
	}
	s.cur.x, s.cur.y = place(z.cursor, &s.cur.pending)
	if saved != nil {
		s.saved.x, s.saved.y = place(saved, &s.saved.pending)
	}
	if s.prompt > 0 {
		p := pins[len(pins)-1]
		s.prompt = s.dropped + int64(p.row) + 1
	}
	for i, p := range s.pins {
		p.Line, p.Col = s.dropped+int64(pins[i].row), min(pins[i].col, t.cols-1)
	}
	for i, p := range s.images.list {
		p.line, p.col = s.dropped+int64(anchors[i].row), min(anchors[i].col, t.cols-1)
	}
}

// fit gives a row of the screen as many cells as there are columns.
func (t *Terminal) fit(r *Row) {
	if n := len(r.Cells); n < t.cols {
		if cap(r.Cells) >= t.cols {
			r.Cells = r.Cells[:t.cols]
			clear(r.Cells[n:])
		} else {
			r.Cells = append(make([]Cell, 0, t.cols), r.Cells...)[:t.cols]
		}
	}
}

func (r *Row) hasText() bool {
	for i := range r.Cells {
		if !r.Cells[i].empty() {
			return true
		}
	}
	return false
}

// cut changes the width without wrapping lines.
func (z *resizer) cut(cols int) {
	if cols == z.cols {
		return
	}
	for _, r := range z.lines {
		if n := len(r.Cells); n == z.cols && r.Cells[n-1].Width() == SpacerHead {
			r.Cells[n-1].setWidth(Narrow)
		}
		r.Wrap = false
		if len(r.Cells) > cols {
			if r.Cells[cols].Width() == SpacerTail {
				r.Cells[cols-1] = Cell{}
			}
			r.Cells = r.Cells[:cols:cols]
		}
		z.t.touch(r)
	}
	z.cols = cols
}

func (z *resizer) grow(n int) {
	for range n {
		z.lines = append(z.lines, &Row{Version: z.t.version()})
	}
}

// setRows changes the height.
func (z *resizer) setRows(rows int) {
	old := z.rows
	cursorRow := z.cursor.row - z.top()
	z.rows = rows
	if rows < old {
		// Blank lines at the end go first.
		for range old - rows {
			last := len(z.lines) - 1
			if z.lines[last].hasText() || z.pinned(last) {
				break
			}
			z.lines = z.lines[:last]
		}
		return
	}
	if !z.pull || cursorRow < old-1 {
		// What is on the screen stays where it is.
		z.grow(rows - old)
		return
	}
	z.grow(rows - len(z.lines))
}

func (z *resizer) pinned(row int) bool {
	for _, p := range z.points {
		if p.row == row {
			return true
		}
	}
	return false
}

// wraps counts the lines from the top of the screen to the cursor that
// continue the one before.
func (z *resizer) wraps() int {
	n := 0
	for i := max(z.top(), 1); i <= z.cursor.row && i < len(z.lines); i++ {
		if z.lines[i-1].Wrap {
			n++
		}
	}
	return n
}

// reflow changes the width and wraps the lines that were wrapped or are too
// long now.
func (z *resizer) reflow(cols int) {
	if cols == z.cols {
		return
	}
	t := z.t
	below := max(z.rows-(z.cursor.row-z.top())-1, 0)
	wraps := z.wraps()
	oldTop := &point{row: z.top()}
	z.points = append(z.points, oldTop)

	byRow := make(map[int][]*point, len(z.points))
	for _, p := range z.points {
		byRow[p.row] = append(byRow[p.row], p)
	}

	in := z.lines
	out := make([]*Row, 0, len(in))
	for i := 0; i < len(in); {
		end := i + 1
		for end < len(in) && in[end-1].Wrap {
			end++
		}
		if end == i+1 {
			// The usual case: a line that still fits.
			r := in[i]
			n := r.used()
			if z.cursor.row == i {
				n = max(n, z.cursor.col+1)
			}
			if n <= cols {
				r.Wrap = false
				if k := len(r.Cells) - 1; k >= 0 && r.Cells[k].Width() == SpacerHead {
					r.Cells[k].setWidth(Narrow)
				}
				if len(r.Cells) > cols {
					r.Cells = r.Cells[:cols:cols]
				}
				for _, p := range byRow[i] {
					p.row, p.col = len(out), min(p.col, cols-1)
				}
				out = append(out, r)
				i = end
				continue
			}
		}

		// Wrap the cells of all rows anew.
		row := &Row{Mark: in[i].Mark}
		add := func(r *Row) {
			r.Version = t.version()
			out = append(out, r)
		}
		next := Mark(0)
		if row.Mark&(MarkPrompt|MarkContinuation) != 0 {
			next = MarkContinuation
		}
		newLine := func() {
			row.Wrap = true
			add(row)
			row = &Row{Mark: next, Cells: make([]Cell, 0, cols)}
		}
		row.Cells = make([]Cell, 0, cols)
		for ; i < end; i++ {
			r := in[i]
			n := len(r.Cells)
			if !r.Wrap || i == end-1 {
				n = r.used()
			} else if n < z.cols {
				n = z.cols // blank cells of a trimmed row
			}
			points := byRow[i]
			text := n
			for _, p := range points {
				if p == z.cursor {
					n = max(n, min(p.col+1, z.cols))
				} else if p.col >= text {
					// Right of the text it need not go to the next row.
					p.col = min(p.col, cols-1-len(row.Cells)%cols)
				}
			}
			for x := range n {
				c := r.Cell(x)
				w := c.Width()
				if cols == 1 && w == Wide {
					c = Cell{BG: c.BG}
				}
				if w == SpacerHead {
					if x < z.cols-1 {
						c.setWidth(Narrow)
					} else {
						// The wide character may fit now.
						for _, p := range points {
							if p.col == x {
								p.row, p.col = -1-len(out), len(row.Cells)
								if p.col == cols {
									p.row, p.col = p.row-1, 0
								}
							}
						}
						continue
					}
				}
				if len(row.Cells) == cols {
					newLine()
				}
				if w == Wide && cols > 1 && len(row.Cells) == cols-1 {
					head := Cell{}
					head.setWidth(SpacerHead)
					row.Cells = append(row.Cells, head)
					newLine()
				}
				if w == SpacerTail && cols == 1 {
					for _, p := range points {
						if p.col == x && p.row == i {
							p.row, p.col = -1-len(out), max(len(row.Cells)-1, 0)
						}
					}
					continue
				}
				for _, p := range points {
					if p.col == x && p.row == i {
						p.row, p.col = -1-len(out), len(row.Cells)
					}
				}
				row.Cells = append(row.Cells, c)
			}
			for _, p := range points {
				if p.row == i { // to the right of the text
					p.row, p.col = -1-len(out), min(max(len(row.Cells)-1, 0)+p.col-max(n-1, 0), cols-1)
				}
			}
		}
		add(row)
	}
	for _, p := range z.points {
		if p.row < 0 {
			p.row = -1 - p.row
		}
	}
	z.cols = cols
	z.lines = out
	// Blank lines at the end are only there for the screen's height.
	for last := len(out) - 1; last > z.cursor.row && out[last].used() == 0; last-- {
		z.lines = out[:last]
	}
	z.grow(z.rows - len(z.lines))
	z.points = z.points[:len(z.points)-1]
	if !z.pull {
		z.grow(oldTop.row - z.top())
		return
	}
	if z.cursor.row < z.top() {
		return
	}
	// Keep as many lines below the cursor as there were, so that the text
	// does not jump to the bottom.
	below -= max(z.wraps()-wraps, 0)
	below -= z.rows - (z.cursor.row - z.top()) - 1
	z.grow(below)
}
