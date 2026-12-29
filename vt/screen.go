package vt

// pen is the style new cells get.
type pen struct {
	fg, bg    Color
	attr      Attr
	underline Color
	link      *Link
	ext       uint16 // the extra of underline and link
}

type cursor struct {
	x, y    int
	pending bool // the next character wraps first
	pen     pen
	charset charsetState
}

type savedCursor struct {
	cursor
	origin bool
}

// protection is the kind of protection asked for last. Erasing keeps cells
// protected the ISO way (SPA), and with the DEC one (DECSCA) only does so in
// a selective erase.
type protection uint8

const (
	protectOff protection = iota
	protectISO
	protectDEC
)

// screen is the main or the alternate screen.
type screen struct {
	rows    []*Row // the visible part
	history history
	// lines counts the rows that left the history. Together with the
	// position in history and rows it numbers a line for good.
	dropped int64

	cur       cursor
	saved     *savedCursor
	protect   protection
	keyboard  kittyStack
	semantic  semantic
	clearEOL  bool // the input ends with the line (OSC 133;I)
	reflowing bool // the main screen, whose lines wrap anew on resize
	// attrStream makes DECCARA and DECRARA work on the text between two
	// positions instead of a rectangle (DECSACE).
	attrStream bool
	prompt     int64 // the line of the last prompt, plus one
	images     placements
	pins       []*Pin
}

// history is a ring of the rows that scrolled off the screen, oldest first.
type history struct {
	rows  []*Row
	start int
	max   int
}

func (h *history) len() int { return len(h.rows) }

func (h *history) at(i int) *Row { return h.rows[(h.start+i)%len(h.rows)] }

// push appends r and returns the row that made way for it, nil for none.
func (h *history) push(r *Row) *Row {
	if len(h.rows) < h.max {
		if h.start != 0 {
			h.straighten()
		}
		h.rows = append(h.rows, r)
		return nil
	}
	old := h.rows[h.start]
	h.rows[h.start] = r
	h.start = (h.start + 1) % len(h.rows)
	return old
}

// pop removes and returns the newest row.
func (h *history) pop() *Row {
	h.straighten()
	n := len(h.rows) - 1
	r := h.rows[n]
	h.rows[n] = nil
	h.rows = h.rows[:n]
	return r
}

func (h *history) straighten() {
	if h.start == 0 {
		return
	}
	rows := make([]*Row, 0, len(h.rows))
	rows = append(append(rows, h.rows[h.start:]...), h.rows[:h.start]...)
	h.rows, h.start = rows, 0
}

func (h *history) clear() { h.rows, h.start = nil, 0 }

func (t *Terminal) newRow() *Row {
	return &Row{Cells: make([]Cell, t.cols), Version: t.version()}
}

func (t *Terminal) newScreen(maxHistory int) *screen {
	s := &screen{rows: make([]*Row, t.rows)}
	s.history.max = maxHistory
	for i := range s.rows {
		s.rows[i] = t.newRow()
	}
	return s
}

func (t *Terminal) version() uint64 {
	t.versions++
	return t.versions
}

// touch notes that the row changed.
func (t *Terminal) touch(r *Row) { r.Version = t.version() }

func (t *Terminal) row() *Row { return t.scr.rows[t.scr.cur.y] }

// blankCell is what erasing leaves: nothing on the current background.
func (t *Terminal) blankCell() Cell { return Cell{BG: t.scr.cur.pen.bg} }

func (t *Terminal) resetRow(r *Row) {
	blank := t.blankCell()
	for i := range r.Cells {
		r.Cells[i] = blank
	}
	r.Wrap, r.Mark = false, 0
	t.touch(r)
}

// erase blanks the cells x0 up to x1, keeping protected ones when asked to.
func (t *Terminal) erase(r *Row, x0, x1 int, keep bool) {
	blank := t.blankCell()
	for i := x0; i < x1; i++ {
		if keep && r.Cells[i].Attr&protected != 0 {
			continue
		}
		r.Cells[i] = blank
	}
	t.touch(r)
}

// split blanks a wide character that the boundary before column x cuts.
func (t *Terminal) split(y, x int) {
	r := t.scr.rows[y]
	if x <= 0 || x >= t.cols {
		if x >= t.cols && t.cols > 0 && r.Cells[t.cols-1].Width() == SpacerHead {
			// Nothing to its right keeps the head apart from a blank cell.
			r.Cells[t.cols-1].setWidth(Narrow)
			r.Wrap = false
		}
		return
	}
	if r.Cells[x].Width() != SpacerTail {
		return
	}
	blank := t.blankCell()
	r.Cells[x-1], r.Cells[x] = blank, blank
	t.touch(r)
	t.unhead(y, x-1)
}

// unhead forgets that a wide character at column x wrapped, once it is gone.
func (t *Terminal) unhead(y, x int) {
	if x > 1 || y == 0 {
		return
	}
	p := t.scr.rows[y-1]
	if c := &p.Cells[t.cols-1]; c.Width() == SpacerHead {
		c.setWidth(Narrow)
		t.touch(p)
	}
}

func (t *Terminal) fullWidth() bool { return t.left == 0 && t.right == t.cols-1 }

func (t *Terminal) inRegion() bool {
	c := &t.scr.cur
	return c.y >= t.top && c.y <= t.bottom && c.x >= t.left && c.x <= t.right
}

// shiftUp moves the rows from..to up by n and blanks the ones that become
// free. They keep their identity. The caller clamps n.
func (t *Terminal) shiftUp(from, to, n int) {
	rows := t.scr.rows[from : to+1]
	var buf [64]*Row
	free := append(buf[:0], rows[:n]...)
	copy(rows, rows[n:])
	copy(rows[len(rows)-n:], free)
	for _, r := range free {
		t.resetRow(r)
	}
	t.moved(from, to, -n)
}

func (t *Terminal) shiftDown(from, to, n int) {
	rows := t.scr.rows[from : to+1]
	var buf [64]*Row
	free := append(buf[:0], rows[len(rows)-n:]...)
	copy(rows[n:], rows)
	copy(rows, free)
	for _, r := range free {
		t.resetRow(r)
	}
	t.moved(from, to, n)
}

// scrollOff moves the first row into the history and the rows up to the
// bottom margin up by one.
func (t *Terminal) scrollOff() {
	s := t.scr
	r := s.rows[0]
	n := t.bottom
	if n < t.rows-1 {
		// The lines below stay on the screen, one line further from the
		// first one there ever was.
		defer t.renumber(n + 1)
	}
	if s.history.max == 0 {
		copy(s.rows[:n], s.rows[1:n+1])
		s.rows[n] = r
		t.resetRow(r)
		s.dropped++
		s.images.clearBefore(t, s.dropped)
		return
	}
	// The history keeps a copy of just the cells in use. The row itself
	// stays on the screen.
	used := r.used()
	keep := &Row{Wrap: r.Wrap, Mark: r.Mark, Version: r.Version}
	if t.spare != nil && cap(t.spare) >= used && cap(t.spare) <= 2*used+16 {
		keep.Cells = t.spare[:used]
	} else {
		keep.Cells = make([]Cell, used)
	}
	t.spare = nil
	copy(keep.Cells, r.Cells)
	if old := s.history.push(keep); old != nil {
		s.dropped++
		t.spare = old.Cells
		if s.dropped%64 == 0 {
			s.images.clearBefore(t, s.dropped)
		}
	}
	copy(s.rows[:n], s.rows[1:n+1])
	s.rows[n] = r
	t.resetRow(r)
}

// index moves the cursor down, scrolling at the bottom margin.
func (t *Terminal) index() {
	s := t.scr
	c := &s.cur
	c.pending = false
	switch {
	case c.y == t.bottom && c.x >= t.left && c.x <= t.right:
		if t.top == 0 && t.fullWidth() {
			t.scrollOff()
		} else {
			t.scrollUp(1)
		}
	case c.y < t.rows-1 && c.y != t.bottom:
		c.y++
	}
	if s.semantic == semanticOutput {
		return
	}
	if s.clearEOL {
		s.semantic, s.clearEOL = semanticOutput, false
	} else {
		s.rows[c.y].Mark |= MarkContinuation
	}
}

func (t *Terminal) reverseIndex() {
	c := &t.scr.cur
	if c.y != t.top || c.x < t.left || c.x > t.right {
		t.cursorUp(1)
		return
	}
	t.scrollDown(1)
}

func (t *Terminal) scrollUp(n int) {
	s := t.scr
	old := s.cur
	defer func() { s.cur.x, s.cur.y, s.cur.pending = old.x, old.y, old.pending }()
	if t.top == 0 && t.fullWidth() {
		for range min(n, t.bottom+1) {
			t.scrollOff()
		}
		return
	}
	s.images.scroll(t, -min(n, t.rows))
	s.cur.x, s.cur.y = t.left, t.top
	t.deleteLines(n)
}

func (t *Terminal) scrollDown(n int) {
	s := t.scr
	old := s.cur
	s.images.scroll(t, min(n, t.rows))
	s.cur.x, s.cur.y = t.left, t.top
	t.insertLines(n)
	s.cur.x, s.cur.y, s.cur.pending = old.x, old.y, old.pending
}

// cutMargins blanks wide characters across the left and right margins of a
// row about to move between them.
func (t *Terminal) cutMargins(r *Row) {
	if t.right == t.cols-1 || t.left < 2 {
		if end := &r.Cells[t.cols-1]; end.Width() == SpacerHead {
			end.setWidth(Narrow)
		}
	}
	if c := &r.Cells[t.left]; c.Width() == SpacerTail {
		r.Cells[t.left-1].ch, c.ch = 0, 0
	}
	if c := &r.Cells[t.right]; c.Width() == Wide {
		c.ch, r.Cells[t.right+1].ch = 0, 0
	}
}

func (t *Terminal) insertLines(n int) {
	if n <= 0 || !t.inRegion() {
		return
	}
	c := &t.scr.cur
	n = min(n, t.bottom-c.y+1)
	if t.fullWidth() {
		t.unwrap(c.y - 1)
		t.unwrap(t.bottom)
		if n <= t.bottom-c.y {
			t.unwrap(t.bottom - n)
		}
		t.shiftDown(c.y, t.bottom, n)
	} else {
		t.moveCells(c.y, t.bottom, n)
	}
	c.x, c.pending = t.left, false
}

func (t *Terminal) deleteLines(n int) {
	if n <= 0 || !t.inRegion() {
		return
	}
	c := &t.scr.cur
	n = min(n, t.bottom-c.y+1)
	if t.fullWidth() {
		t.unwrap(c.y - 1)
		t.unwrap(t.bottom)
		t.shiftUp(c.y, t.bottom, n)
	} else {
		t.moveCells(c.y, t.bottom, -n)
	}
	c.x, c.pending = t.left, false
}

// unwrap ends the line of row y there, once its neighbours no longer are.
func (t *Terminal) unwrap(y int) {
	if y < 0 {
		return
	}
	r := t.scr.rows[y]
	if !r.Wrap {
		return
	}
	r.Wrap = false
	if c := &r.Cells[t.cols-1]; c.Width() == SpacerHead {
		c.setWidth(Narrow)
	}
	t.touch(r)
}

// moveCells moves the cells between the left and right margins of rows
// from..to down by n (up for a negative n) and blanks the ones left behind.
func (t *Terminal) moveCells(from, to, n int) {
	rows := t.scr.rows
	for y := from; y <= to; y++ {
		t.cutMargins(rows[y])
	}
	at := func(y int) []Cell { return rows[y].Cells[t.left : t.right+1] }
	if n > 0 {
		for y := to; y >= from+n; y-- {
			copy(at(y), at(y-n))
			t.touch(rows[y])
		}
		to = from + n - 1
	} else {
		for y := from; y <= to+n; y++ {
			copy(at(y), at(y-n))
			t.touch(rows[y])
		}
		from = to + n + 1
	}
	for y := from; y <= to; y++ {
		t.erase(rows[y], t.left, t.right+1, false)
	}
}

func (t *Terminal) insertBlanks(n int) {
	c := &t.scr.cur
	c.pending = false
	if n <= 0 || c.x < t.left || c.x > t.right {
		return
	}
	r := t.row()
	t.split(c.y, c.x)
	if r.Cells[t.right].Width() == Wide {
		t.split(c.y, t.right+1)
	}
	n = min(n, t.right-c.x+1)
	if end := t.right - n; end >= c.x && r.Cells[end].Width() == Wide {
		t.split(c.y, end+1)
	}
	if r.Cells[t.right].Width() == SpacerHead {
		r.Cells[t.right].setWidth(Narrow)
	}
	copy(r.Cells[c.x+n:t.right+1], r.Cells[c.x:])
	t.erase(r, c.x, c.x+n, false)
}

func (t *Terminal) deleteChars(n int) {
	c := &t.scr.cur
	if n <= 0 || c.x < t.left || c.x > t.right {
		return
	}
	r := t.row()
	n = min(n, t.right-c.x+1)
	t.split(c.y, c.x)
	t.split(c.y, c.x+n)
	t.split(c.y, t.right+1)
	copy(r.Cells[c.x:t.right+1], r.Cells[c.x+n:t.right+1])
	t.erase(r, t.right+1-n, t.right+1, false)
	t.endWrap()
}

// endWrap ends the line at the cursor's row, whose end changed.
func (t *Terminal) endWrap() {
	t.scr.cur.pending = false
	t.unwrap(t.scr.cur.y)
}

func (t *Terminal) insertColumns(n int) {
	if !t.inRegion() {
		return
	}
	c := &t.scr.cur
	y := c.y
	for c.y = t.top; c.y <= t.bottom; c.y++ {
		t.insertBlanks(n)
	}
	c.y = y
}

func (t *Terminal) deleteColumns(n int) {
	if !t.inRegion() {
		return
	}
	c := &t.scr.cur
	y := c.y
	for c.y = t.top; c.y <= t.bottom; c.y++ {
		t.deleteChars(n)
	}
	c.y = y
}

// scrollLeft and scrollRight move the columns of the scrolling region
// (SL, SR), wherever the cursor is.
func (t *Terminal) scrollLeft(n int) {
	if !t.inRegion() {
		return
	}
	c := &t.scr.cur
	old := *c
	c.x, c.y = t.left, t.top
	t.deleteColumns(n)
	c.x, c.y, c.pending = old.x, old.y, old.pending
}

func (t *Terminal) scrollRight(n int) {
	if !t.inRegion() {
		return
	}
	c := &t.scr.cur
	old := *c
	c.x, c.y = t.left, t.top
	t.insertColumns(n)
	c.x, c.y, c.pending = old.x, old.y, old.pending
}

func (t *Terminal) backIndex() {
	c := &t.scr.cur
	c.pending = false
	if c.x == t.left {
		t.insertColumns(1)
	} else if c.x > 0 {
		c.x--
	}
}

func (t *Terminal) forwardIndex() {
	c := &t.scr.cur
	c.pending = false
	if c.x == t.right {
		if c.y >= t.top && c.y <= t.bottom {
			t.scrollLeft(1)
		}
	} else if c.x < t.cols-1 {
		c.x++
	}
}

func (t *Terminal) eraseChars(n int) {
	c := &t.scr.cur
	r := t.row()
	n = min(max(n, 1), t.cols-c.x)
	if c.x+n < t.cols && r.Cells[c.x+n-1].Width() == Wide {
		n++
	}
	t.split(c.y, c.x)
	t.split(c.y, c.x+n)
	t.unhead(c.y, c.x)
	c.pending = false
	t.endWrap()
	t.erase(r, c.x, c.x+n, t.scr.protect == protectISO)
}

type eraseMode int

const (
	eraseRight eraseMode = iota // and below
	eraseLeft                   // and above
	eraseAll
	eraseScrollback
)

func (t *Terminal) eraseLine(mode eraseMode, selective bool) {
	c := &t.scr.cur
	r := t.row()
	x0, x1 := 0, t.cols
	switch mode {
	case eraseRight:
		x0 = c.x
		if x0 > 0 && r.Cells[x0].Width() == SpacerTail {
			x0--
		}
		t.unhead(c.y, x0)
		t.endWrap()
	case eraseLeft:
		x1 = c.x + 1
		if x1 < t.cols && r.Cells[c.x].Width() == Wide {
			x1++
		}
	case eraseAll:
		t.endWrap()
	default:
		return
	}
	c.pending = false
	t.erase(r, x0, x1, selective || t.scr.protect == protectISO)
}

func (t *Terminal) eraseDisplay(mode eraseMode, selective bool) {
	s := t.scr
	keep := selective || s.protect == protectISO
	clear := func(from, to int) {
		for _, r := range s.rows[from:to] {
			if keep {
				t.erase(r, 0, t.cols, true)
			} else {
				t.resetRow(r)
			}
		}
	}
	switch mode {
	case eraseRight:
		t.eraseLine(eraseRight, selective)
		clear(s.cur.y+1, t.rows)
	case eraseLeft:
		t.eraseLine(eraseLeft, selective)
		clear(0, s.cur.y)
	case eraseAll:
		if s == t.main && s.semantic != semanticOutput && t.lastRowsArePrompt() {
			// A shell clearing the screen at its prompt (Ctrl+L): keep the
			// output in the scrollback.
			t.scrollClear()
		}
		clear(0, t.rows)
		s.cur.pending = false
	case eraseScrollback:
		s.images.clearBefore(t, t.Top())
		s.dropped += int64(s.history.len())
		s.history.clear()
	}
}

// lastRowsArePrompt reports whether nothing but the prompt is at the end.
func (t *Terminal) lastRowsArePrompt() bool {
	for y := t.rows - 1; y >= 0; y-- {
		r := t.scr.rows[y]
		if r.Mark&(MarkPrompt|MarkContinuation) != 0 {
			return true
		}
		for i := range r.Cells {
			if !r.Cells[i].empty() {
				return false
			}
		}
	}
	return false
}

// scrollClear moves the screen's content into the scrollback (ED 22).
func (t *Terminal) scrollClear() {
	s := t.scr
	last := t.rows - 1
	for last >= 0 && s.rows[last].used() == 0 {
		last--
	}
	top, bottom, left, right := t.top, t.bottom, t.left, t.right
	t.top, t.bottom, t.left, t.right = 0, t.rows-1, 0, t.cols-1
	for range last + 1 {
		t.scrollOff()
	}
	t.top, t.bottom, t.left, t.right = top, bottom, left, right
	s.cur.pending = false
}

func (t *Terminal) resetMargins() {
	t.top, t.bottom, t.left, t.right = 0, t.rows-1, 0, t.cols-1
}

// alignmentTest fills the screen with E (DECALN).
func (t *Terminal) alignmentTest() {
	p := &t.scr.cur.pen
	t.resetMargins()
	t.modes[modeOrigin] = false
	t.setCursorPos(1, 1)
	for _, r := range t.scr.rows {
		t.resetRow(r)
		for i := range r.Cells {
			r.Cells[i] = Cell{ch: 'E', FG: p.fg, BG: p.bg}
		}
	}
}

// renumber moves pins and images on the rows from y on, whose line numbers
// grew by one.
func (t *Terminal) renumber(y int) {
	s := t.scr
	from := t.Top() + int64(y) - 1
	s.images.cleared = 0
	for _, p := range s.pins {
		if p.Line >= from {
			p.Line++
		}
	}
	for _, p := range s.images.list {
		// One that began above and reaches below the margin stays, too.
		if _, rows := t.grid(p); p.line+int64(max(rows, 1)) > from && p.line >= t.Top()-1 {
			p.line++
		}
	}
}
