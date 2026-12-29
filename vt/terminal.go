package vt

import "math"

// Handler is what a program asks of the application around the terminal.
// Every function is optional. They are called from within Write.
type Handler struct {
	// Reply sends an answer to the program.
	Reply func(p []byte)
	Bell  func()
	// Title sets the title; "" is for the default one.
	Title func(title string)
	// Directory tells the working directory, as a path or a file URL.
	Directory func(dir string)
	Notify    func(title, body string)
	Progress  func(Progress)
	// SetClipboard is a write to the clipboard (OSC 52).
	SetClipboard func(text string)
	// Clipboard asks for its text. If the program may have it, what answer
	// returns for the text goes to the program, now or later.
	Clipboard func(answer func(text string) []byte)
	// Resize asks for a size in cells; 0 keeps the current one.
	Resize func(cols, rows int)
	// Command tells that a command finished (OSC 133;D).
	Command func(exitCode int)
}

// ProgressState is the state of a progress bar.
type ProgressState uint8

const (
	ProgressNone ProgressState = iota
	ProgressNormal
	ProgressError
	ProgressIndeterminate
	ProgressPaused
)

// Progress is a program's progress (OSC 9;4). Percent is -1 when the
// program gave none.
type Progress struct {
	State   ProgressState
	Percent int
}

// CursorShape is the shape of the cursor.
type CursorShape uint8

const (
	CursorBlock CursorShape = iota
	CursorUnderline
	CursorBar
)

// Options configure a terminal.
type Options struct {
	Cols, Rows int
	// CellWidth and CellHeight are the size of a cell in pixels.
	CellWidth, CellHeight int
	// Scrollback is the number of lines kept above the screen.
	Scrollback int
	Theme      Theme
	Cursor     CursorShape
	NoBlink    bool // the cursor's default
	// Name and Version identify the application (XTVERSION).
	Name, Version string
	// ConPTY adapts to a Windows pseudo console, which draws the screen
	// again after a resize and expects it to keep its place.
	ConPTY bool
	// Reports answers requests that could leak the screen's content into
	// the program's input: checksums and the title. Conformance tests need
	// them.
	Reports bool
	// Checksum is how to compute the checksums, as XTCHECKSUM sets it.
	Checksum int
	// ImageMemory limits the pixels held for images, in bytes. The default
	// is 320 MB, a negative value turns images off.
	ImageMemory int64
	// Files lets programs pass images by file name.
	Files bool
}

// Terminal is the state of a terminal: the screens, their scrollback, and
// everything a program set. It is not safe for concurrent use.
type Terminal struct {
	Handler Handler

	opts       Options
	cols, rows int
	scr        *screen
	main, alt  *screen

	// The scrolling region.
	top, bottom, left, right int

	tabs       []bool
	modes      [modeCount]bool
	savedModes [modeCount]bool
	mouse      MouseTracking
	mouseCode  mouseEncoding
	mouseCell  [2]int // reported last
	otherKeys  uint8  // modifyOtherKeys

	redraw   promptRedraw
	shape    CursorShape
	last     rune // printed last, for REP
	checksum int  // XTCHECKSUM

	title  string
	titles []string

	colors   Colors
	versions uint64
	spare    []Cell // of the row that left the history last

	clusters clusterTable
	appends  [256]appended
	joined   [256]joining
	extras   extraTable
	links    int
	resized  uint64 // counts the times when line numbers changed

	parser       parser
	imageVersion uint64
}

// New returns a terminal with an empty screen.
func New(opts Options) *Terminal {
	opts.Cols, opts.Rows = max(opts.Cols, 1), max(opts.Rows, 1)
	if opts.ImageMemory == 0 {
		opts.ImageMemory = 320 << 20
	}
	t := &Terminal{opts: opts, cols: opts.Cols, rows: opts.Rows}
	t.colors.reset(opts.Theme)
	t.reset()
	return t
}

// Size returns the size in cells.
func (t *Terminal) Size() (cols, rows int) { return t.cols, t.rows }

// reset is a full reset (RIS).
func (t *Terminal) reset() {
	t.main, t.alt = t.newScreen(max(t.opts.Scrollback, 0)), nil
	t.main.reflowing = true
	t.scr = t.main
	t.clusters, t.extras = clusterTable{}, extraTable{}
	t.appends, t.joined = [256]appended{}, [256]joining{}
	t.resetMargins()
	t.resetTabs()
	t.modes = defaultModes
	t.savedModes = t.modes
	t.modes[modeCursorBlink] = !t.opts.NoBlink
	t.mouse, t.mouseCode = MouseNone, mouseX10
	t.otherKeys, t.checksum = 0, t.opts.Checksum
	t.redraw = redrawAll
	t.shape = t.opts.Cursor
	t.last = 0
	t.titles = nil
	t.colors.resetPalette()
	t.colors.resetDynamic()
	if t.title != "" {
		t.setTitle("")
	}
}

// Reset does a full reset, as the program itself could.
func (t *Terminal) Reset() {
	t.parser = parser{}
	if t.modes[modeColumns] && t.Handler.Resize != nil {
		t.Handler.Resize(80, 0)
	}
	dropped := t.main.dropped + int64(t.main.history.len())
	t.reset()
	t.main.dropped = dropped
}

// softReset is DECSTR.
func (t *Terminal) softReset() {
	for _, m := range [...]mode{
		modeCursorVisible, modeInsert, modeOrigin, modeWrap, modeReverseWrap,
		modeReverseWrapExtended, modeKAM, modeCursorKeys, modeKeypad, modeMargins,
	} {
		t.modes[m] = defaultModes[m]
	}
	t.resetMargins()
	s := t.scr
	s.cur.pen = pen{}
	s.cur.charset = charsetState{}
	s.protect = protectOff
	s.saved = nil
	t.otherKeys, t.checksum = 0, t.opts.Checksum
	t.setCursorStyle(0)
	t.colors.resetPalette()
}

func (t *Terminal) resetTabs() {
	t.tabs = make([]bool, t.cols)
	for i := 8; i < t.cols; i += 8 {
		t.tabs[i] = true
	}
}

func (t *Terminal) setTitle(s string) {
	t.title = s
	if t.Handler.Title != nil {
		t.Handler.Title(s)
	}
}

// Title returns the title the program set.
func (t *Terminal) Title() string { return t.title }

func (t *Terminal) reply(s string) {
	if t.Handler.Reply != nil {
		t.Handler.Reply([]byte(s))
	}
}

// AltScreen reports whether a program uses the alternate screen, which has
// no scrollback.
func (t *Terminal) AltScreen() bool { return t.scr != t.main }

// Synchronized reports whether the program is in the middle of an update
// that must not show yet (mode 2026).
func (t *Terminal) Synchronized() bool { return t.modes[modeSynchronized] }

// EndSynchronized shows an update that takes too long.
func (t *Terminal) EndSynchronized() { t.modes[modeSynchronized] = false }

// FocusReports reports whether the program wants to know about the focus.
func (t *Terminal) FocusReports() bool { return t.modes[modeFocus] }

// Focus tells the program that the terminal got or lost the focus.
func (t *Terminal) Focus(focused bool) {
	if !t.modes[modeFocus] {
		return
	}
	if focused {
		t.reply("\x1b[I")
	} else {
		t.reply("\x1b[O")
	}
}

// Cursor is the state of the cursor.
type Cursor struct {
	Line    int64
	Col     int
	Visible bool
	Shape   CursorShape
	Blink   bool
}

// Cursor returns the cursor, on the first half of a wide character.
func (t *Terminal) Cursor() Cursor {
	c := &t.scr.cur
	x := c.x
	if x > 0 && t.row().Cells[x].Width() == SpacerTail {
		x--
	}
	return Cursor{
		Line: t.Top() + int64(c.y), Col: x,
		Visible: t.modes[modeCursorVisible],
		Shape:   t.shape, Blink: t.modes[modeCursorBlink],
	}
}

// First returns the number of the oldest line there is. Line numbers stay
// with a line for as long as it exists and only a resize changes them.
func (t *Terminal) First() int64 { return t.scr.dropped }

// Top returns the number of the screen's first line.
func (t *Terminal) Top() int64 { return t.scr.dropped + int64(t.scr.history.len()) }

// End returns the number after the last line.
func (t *Terminal) End() int64 { return t.Top() + int64(t.rows) }

// Line returns a line of the screen or the scrollback, nil for one that does
// not exist (anymore). The row is only valid until the next write.
func (t *Terminal) Line(n int64) *Row {
	i := n - t.scr.dropped
	h := int64(t.scr.history.len())
	switch {
	case i < 0 || i >= h+int64(t.rows):
		return nil
	case i < h:
		return t.scr.history.at(int(i))
	}
	return t.scr.rows[i-h]
}

// Text returns the characters of a cell, "" for a blank one.
func (t *Terminal) Text(c Cell) string {
	if c.ch&clusterFlag != 0 {
		return t.clusters.list[c.ch&runeMask]
	}
	if c.empty() {
		return ""
	}
	return string(rune(c.ch & runeMask))
}

// UnderlineColor returns the color of a cell's underline; the default one
// is the text's.
func (t *Terminal) UnderlineColor(c Cell) Color {
	if c.ext == 0 {
		return 0
	}
	return t.extras.list[c.ext].underline
}

// Link returns the cell's hyperlink, nil for none.
func (t *Terminal) Link(c Cell) *Link {
	if c.ext == 0 {
		return nil
	}
	return t.extras.list[c.ext].link
}

func sat(a, b int) int {
	if a > math.MaxInt32-b {
		return math.MaxInt32
	}
	return a + b
}

func (t *Terminal) cursorUp(n int) {
	c := &t.scr.cur
	limit := 0
	if c.y >= t.top {
		limit = t.top
	}
	c.pending = false
	c.y = max(limit, c.y-max(n, 1))
}

func (t *Terminal) cursorDown(n int) {
	c := &t.scr.cur
	limit := t.rows - 1
	if c.y <= t.bottom {
		limit = t.bottom
	}
	c.pending = false
	c.y = min(limit, sat(c.y, max(n, 1)))
}

func (t *Terminal) cursorRight(n int) {
	c := &t.scr.cur
	limit := t.cols - 1
	if c.x <= t.right {
		limit = t.right
	}
	c.pending = false
	c.x = min(limit, sat(c.x, max(n, 1)))
}

// cursorLeft moves the cursor left, and up along a wrapped line in the
// reverse wrap modes.
func (t *Terminal) cursorLeft(n int) {
	c := &t.scr.cur
	n = max(n, 1)
	left := 0
	if c.x >= t.left {
		left = t.left
	}
	extended := t.modes[modeReverseWrapExtended]
	if !t.modes[modeWrap] || !extended && !t.modes[modeReverseWrap] {
		c.x = max(left, c.x-n)
		c.pending = false
		return
	}
	if c.pending {
		c.pending = false
		if n--; n == 0 {
			return
		}
	}
	if c.x == left && !extended && c.y <= t.top {
		c.y = t.top
		return
	}
	for {
		step := min(c.x-left, n)
		c.x -= step
		if n -= step; n == 0 {
			return
		}
		if c.y == t.top {
			if !extended {
				return
			}
			c.x, c.y = t.right, t.bottom
			n--
			n %= (t.bottom - t.top + 1) * (t.right - left + 1)
			continue
		}
		if c.y == 0 || !extended && !t.scr.rows[c.y-1].Wrap {
			return
		}
		c.x = t.right
		c.y--
		n--
	}
}

func (t *Terminal) carriageReturn() {
	c := &t.scr.cur
	c.pending = false
	if t.modes[modeOrigin] || c.x >= t.left {
		c.x = t.left
	} else {
		c.x = 0
	}
}

func (t *Terminal) lineFeed() {
	t.index()
	if t.modes[modeNewLine] {
		t.carriageReturn()
	}
}

// setCursorPos moves the cursor to a row and column counted from 1, from the
// scrolling region's corner in origin mode.
func (t *Terminal) setCursorPos(row, col int) {
	c := &t.scr.cur
	c.pending = false
	row, col = max(row, 1), max(col, 1)
	if t.modes[modeOrigin] {
		c.x = min(sat(col-1, t.left), t.right)
		c.y = min(sat(row-1, t.top), t.bottom)
		return
	}
	c.x = min(col, t.cols) - 1
	c.y = min(row, t.rows) - 1
}

// cursorPos returns the cursor's position in the terms of setCursorPos.
func (t *Terminal) cursorPos() (row, col int) {
	c := &t.scr.cur
	if t.modes[modeOrigin] {
		return max(c.y-t.top, 0) + 1, max(c.x-t.left, 0) + 1
	}
	return c.y + 1, c.x + 1
}

func (t *Terminal) setMargins(top, bottom int) {
	if bottom == 0 || bottom > t.rows {
		bottom = t.rows
	}
	if top = max(top, 1); top >= bottom {
		return
	}
	t.top, t.bottom = top-1, bottom-1
	t.setCursorPos(1, 1)
}

func (t *Terminal) setSideMargins(left, right int) {
	if right == 0 || right > t.cols {
		right = t.cols
	}
	if left = max(left, 1); left >= right {
		return
	}
	t.left, t.right = left-1, right-1
	t.setCursorPos(1, 1)
}

func (t *Terminal) tab(n int) {
	c := &t.scr.cur
	if c.pending && t.modes[modeMoreFix] {
		t.wrap()
	}
	for range min(max(n, 1), t.cols) {
		for c.x < t.right {
			c.x++
			if t.tabs[c.x] {
				break
			}
		}
	}
}

// tabBack is CBT. As in xterm, it does not take back that the next character
// wraps.
func (t *Terminal) tabBack(n int) {
	c := &t.scr.cur
	limit := 0
	if t.modes[modeOrigin] {
		limit = t.left
	}
	for range min(max(n, 1), t.cols) {
		for c.x > limit {
			c.x--
			if t.tabs[c.x] {
				break
			}
		}
	}
}

func (t *Terminal) saveCursor() {
	t.scr.saved = &savedCursor{cursor: t.scr.cur, origin: t.modes[modeOrigin]}
}

func (t *Terminal) restoreCursor() {
	var saved savedCursor
	if t.scr.saved != nil {
		saved = *t.scr.saved
	}
	c := &t.scr.cur
	link := c.pen.link // not part of what is saved
	*c = saved.cursor
	c.x, c.y = min(c.x, t.cols-1), min(c.y, t.rows-1)
	c.pen.link = link
	t.updateExtra()
	t.modes[modeOrigin] = saved.origin
}

// setCursorStyle is DECSCUSR.
func (t *Terminal) setCursorStyle(n int) {
	switch n {
	case 0:
		t.shape, t.modes[modeCursorBlink] = t.opts.Cursor, !t.opts.NoBlink
	case 1, 2:
		t.shape, t.modes[modeCursorBlink] = CursorBlock, n == 1
	case 3, 4:
		t.shape, t.modes[modeCursorBlink] = CursorUnderline, n == 3
	case 5, 6:
		t.shape, t.modes[modeCursorBlink] = CursorBar, n == 5
	}
}

// SetCursor changes the default cursor.
func (t *Terminal) SetCursor(shape CursorShape, blink bool) {
	isDefault := t.shape == t.opts.Cursor && t.modes[modeCursorBlink] == !t.opts.NoBlink
	t.opts.Cursor, t.opts.NoBlink = shape, !blink
	if isDefault {
		t.setCursorStyle(0)
	}
}

// SetScrollback changes how many lines are kept.
func (t *Terminal) SetScrollback(n int) {
	n = max(n, 0)
	t.opts.Scrollback = n
	h := &t.main.history
	h.straighten()
	if extra := len(h.rows) - n; extra > 0 {
		h.rows = append([]*Row(nil), h.rows[extra:]...)
		t.main.dropped += int64(extra)
	}
	h.max = n
}

// ClearScrollback forgets the lines above the screen.
func (t *Terminal) ClearScrollback() { t.eraseDisplay(eraseScrollback, false) }

// switchScreen changes to the alternate screen or back.
func (t *Terminal) switchScreen(alt bool) (old *screen) {
	if alt == t.AltScreen() {
		return nil
	}
	old = t.scr
	old.cur.pen.link = nil
	t.updateExtra()
	if alt {
		if t.alt == nil {
			t.alt = t.newScreen(0)
		}
		t.scr = t.alt
	} else {
		t.scr = t.main
	}
	t.scr.cur.charset = old.cur.charset
	return old
}

// eraseScreen blanks the screen for the next program, protected cells too.
func (t *Terminal) eraseScreen() {
	for _, r := range t.scr.rows {
		t.resetRow(r)
	}
	t.scr.cur.pending = false
	t.scr.images.clearFrom(t, t.Top())
}

// altScreenMode is one of the modes 47, 1047 and 1049. What they do besides
// switching is what xterm does.
func (t *Terminal) altScreenMode(m mode, on bool) {
	switch {
	case m == modeAltScreen1047 && !on && t.AltScreen():
		t.eraseScreen()
	case m == modeAltScreen1049 && on:
		t.saveCursor()
	}
	old := t.switchScreen(on)
	if old != nil && (on || m != modeAltScreen1049) {
		t.scr.cur = old.cur
	}
	if m == modeAltScreen1049 {
		if on {
			t.eraseScreen()
		} else {
			t.restoreCursor()
		}
	}
}

// columnMode is DECCOLM.
func (t *Terminal) columnMode(on bool) {
	if !t.modes[modeAllowColumns] {
		return
	}
	t.modes[modeColumns] = on
	t.resetMargins()
	if !t.modes[modeKeepScreen] {
		t.eraseScreen()
	}
	t.setCursorPos(1, 1)
	if t.Handler.Resize != nil {
		if on {
			t.Handler.Resize(132, 0)
		} else {
			t.Handler.Resize(80, 0)
		}
	}
}

// ReverseColors reports whether the default colors are swapped (DECSCNM).
func (t *Terminal) ReverseColors() bool { return t.modes[modeReverseColors] }
