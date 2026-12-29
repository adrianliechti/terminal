package vt

import (
	"fmt"
	"strconv"
	"strings"
)

func itoa(n int) string { return strconv.Itoa(n) }

const (
	byPrivate = 8
	byInter   = 16
)

// csi executes a control sequence.
func (t *Terminal) csi() {
	p := &t.parser
	s := t.scr
	c := &s.cur
	n := p.param(0, 1)
	if p.final != 'b' {
		t.last = 0
	}
	switch uint32(p.final) | uint32(p.private)<<byPrivate | uint32(p.intermediate())<<byInter {
	case '@':
		t.insertBlanks(n)
	case ' '<<byInter | '@':
		t.scrollLeft(n)
	case 'A', 'k':
		t.cursorUp(n)
	case ' '<<byInter | 'A':
		t.scrollRight(n)
	case 'B':
		t.cursorDown(n)
	case 'C':
		t.cursorRight(n)
	case 'D', 'j':
		t.cursorLeft(n)
	case 'E':
		t.cursorDown(n)
		t.carriageReturn()
	case 'F':
		t.cursorUp(n)
		t.carriageReturn()
	case 'G', '`':
		row, _ := t.cursorPos()
		t.setCursorPos(row, n)
	case 'H', 'f':
		t.setCursorPos(n, p.param(1, 1))
	case 'I':
		t.tab(n)
	case 'J':
		t.eraseInDisplay(p.arg(0), false)
	case '?'<<byPrivate | 'J':
		t.eraseInDisplay(p.arg(0), true)
	case 'K':
		t.eraseInLine(p.arg(0), false)
	case '?'<<byPrivate | 'K':
		t.eraseInLine(p.arg(0), true)
	case 'L':
		t.insertLines(n)
	case 'M':
		t.deleteLines(n)
	case 'P':
		t.deleteChars(n)
	case 'S':
		t.scrollUp(n)
	case '?'<<byPrivate | 'S':
		t.graphicsAttributes()
	case 'T', '^':
		// More parameters, or a 0, are for tracking the mouse.
		if p.n == 1 && (p.final == '^' || p.params[0] != 0) {
			t.scrollDown(n)
		}
	case '?'<<byPrivate | 'W':
		if p.arg(0) == 5 {
			t.resetTabs()
		}
	case 'W': // CTC
		switch p.arg(0) {
		case 0:
			t.tabs[c.x] = true
		case 2:
			t.tabs[c.x] = false
		case 5:
			clear(t.tabs)
		}
	case 'X':
		t.eraseChars(n)
	case 'Z':
		t.tabBack(n)
	case 'a':
		row, col := t.cursorPos()
		t.setCursorPos(row, col+n)
	case 'b':
		t.repeat(n)
	case 'c':
		if p.arg(0) == 0 {
			t.deviceAttributes(0)
		}
	case '>'<<byPrivate | 'c', '='<<byPrivate | 'c':
		if p.arg(0) == 0 {
			t.deviceAttributes(p.private)
		}
	case 'd':
		_, col := t.cursorPos()
		t.setCursorPos(n, col)
	case 'e':
		row, col := t.cursorPos()
		t.setCursorPos(row+n, col)
	case 'g':
		switch p.arg(0) {
		case 0:
			t.tabs[c.x] = false
		case 3:
			clear(t.tabs)
		}
	case 'h', 'l':
		for i := range p.n {
			t.setMode(ansiMode(p.arg(i)), p.final == 'h')
		}
	case '?'<<byPrivate | 'h', '?'<<byPrivate | 'l':
		for i := range p.n {
			t.setMode(decModes[p.arg(i)], p.final == 'h')
		}
	case '?'<<byPrivate | 's': // XTSAVE
		for i := range p.n {
			if m := decModes[p.arg(i)]; m != modeNone {
				t.savedModes[m] = t.modes[m]
			}
		}
	case '?'<<byPrivate | 'r': // XTRESTORE
		for i := range p.n {
			if m := decModes[p.arg(i)]; m != modeNone {
				t.setMode(m, t.savedModes[m])
			}
		}
	case '$'<<byInter | 'p':
		t.reportMode(p.arg(0), true)
	case '?'<<byPrivate | '$'<<byInter | 'p':
		t.reportMode(p.arg(0), false)
	case 'm':
		t.sgr()
	case '>'<<byPrivate | 'm': // XTMODKEYS
		if a := p.arg(0); a == 4 || a == 0 {
			t.otherKeys = uint8(min(p.arg(1), 2))
		}
	case '>'<<byPrivate | 'n':
		if p.arg(0) == 4 {
			t.otherKeys = 0
		}
	case '?'<<byPrivate | 'm': // XTQMODKEYS
		if p.arg(0) == 4 {
			t.reply("\x1b[>4;" + itoa(int(t.otherKeys)) + "m")
		}
	case 'n':
		switch p.arg(0) {
		case 5:
			t.reply("\x1b[0n")
		case 6:
			row, col := t.cursorPos()
			t.reply(fmt.Sprintf("\x1b[%d;%dR", row, col))
		}
	case '?'<<byPrivate | 'n':
		t.deviceStatus(p.arg(0))
	case '!'<<byInter | 'p':
		t.softReset()
	case '"'<<byInter | 'p': // DECSCL
	case '"'<<byInter | 'q': // DECSCA
		if p.arg(0) == 1 {
			c.pen.attr |= protected
			s.protect = protectDEC
		} else {
			c.pen.attr &^= protected
		}
	case ' '<<byInter | 'q':
		t.setCursorStyle(p.arg(0))
	case '>'<<byPrivate | 'q': // XTVERSION
		if p.arg(0) == 0 {
			t.reply("\x1bP>|" + strings.TrimSpace(t.opts.Name+" "+t.opts.Version) + "\x1b\\")
		}
	case 'r':
		t.setMargins(p.arg(0), p.arg(1))
	case 's':
		if t.modes[modeMargins] {
			t.setSideMargins(p.arg(0), p.arg(1))
		} else if p.n == 1 && p.arg(0) == 0 {
			t.saveCursor()
		}
	case 'u':
		t.restoreCursor()
	case '?'<<byPrivate | 'u':
		t.reply("\x1b[?" + itoa(int(s.keyboard.flags())) + "u")
	case '>'<<byPrivate | 'u':
		s.keyboard.push(uint8(p.arg(0)))
	case '<'<<byPrivate | 'u':
		s.keyboard.pop(n)
	case '='<<byPrivate | 'u':
		s.keyboard.set(uint8(p.arg(0)), p.param(1, 1))
	case 't':
		t.windowOps()
	case '\''<<byInter | '}':
		t.insertColumns(n)
	case '\''<<byInter | '~':
		t.deleteColumns(n)
	case '$'<<byInter | 'x', '$'<<byInter | 'z', '$'<<byInter | '{',
		'$'<<byInter | 'v', '$'<<byInter | 'r', '$'<<byInter | 't':
		t.rectangle()
	case '*'<<byInter | 'x': // DECSACE
		s.attrStream = p.arg(0) != 2
	case '*'<<byInter | 'y': // DECRQCRA
		if t.opts.Reports {
			t.checksumReport()
		}
	case '#'<<byInter | '|': // XTREPORTSGR
		t.reportRendition()
	case '#'<<byInter | 'y':
		t.checksum = p.arg(0)
	}
}

func (t *Terminal) eraseInDisplay(n int, selective bool) {
	switch n {
	case 0, 1, 2, 3:
		t.eraseDisplay(eraseMode(n), selective)
		if n == int(eraseAll) {
			t.scr.images.clearFrom(t, t.Top())
		}
	case 22: // (kitty)
		if !t.AltScreen() {
			t.scrollClear()
		}
		t.eraseDisplay(eraseAll, selective)
	}
}

func (t *Terminal) eraseInLine(n int, selective bool) {
	if n <= 2 {
		t.eraseLine(eraseMode(n), selective)
	}
}

func (t *Terminal) deviceAttributes(kind byte) {
	switch kind {
	case 0:
		// A VT500 with sixel (4), selective erase (6), windowing (18),
		// horizontal scrolling (21), color (22), rectangles (28) and the
		// clipboard (52).
		t.reply("\x1b[?65;4;6;18;21;22;28;52c")
	case '>':
		// Vim takes 277 and up for an xterm that knows SGR mouse reports.
		t.reply("\x1b[>1;277;0c")
	case '=':
		t.reply("\x1bP!|00000000\x1b\\")
	}
}

func (t *Terminal) deviceStatus(n int) {
	switch n {
	case 6:
		row, col := t.cursorPos()
		t.reply(fmt.Sprintf("\x1b[?%d;%d;1R", row, col))
	case 15: // printer
		t.reply("\x1b[?13n")
	case 25: // user-defined keys
		t.reply("\x1b[?21n")
	case 26: // keyboard
		t.reply("\x1b[?27;1;0;0n")
	case 53, 55: // locator
		t.reply("\x1b[?50n")
	case 56:
		t.reply("\x1b[?57;0n")
	case 62: // space for macros
		t.reply("\x1b[0*{")
	case 63: // checksum of macros
		t.reply(fmt.Sprintf("\x1bP%d!~0000\x1b\\", t.parser.arg(1)))
	case 75: // data integrity
		t.reply("\x1b[?70n")
	case 85: // sessions
		t.reply("\x1b[?83n")
	case 996:
		t.reportColorScheme()
	}
}

func (t *Terminal) reportColorScheme() {
	n := 1 // dark
	if t.colors.theme.Light() {
		n = 2
	}
	t.reply("\x1b[?997;" + itoa(n) + "n")
}

func (t *Terminal) reportSize() {
	t.reply(fmt.Sprintf("\x1b[48;%d;%d;%d;%dt", t.rows, t.cols,
		t.rows*t.opts.CellHeight, t.cols*t.opts.CellWidth))
}

const maxTitles = 10

// windowOps is XTWINOPS.
func (t *Terminal) windowOps() {
	p := &t.parser
	switch op := p.arg(0); op {
	case 8:
		if t.Handler.Resize != nil {
			t.Handler.Resize(p.arg(2), p.arg(1))
		}
	case 14:
		t.reply(fmt.Sprintf("\x1b[4;%d;%dt", t.rows*t.opts.CellHeight, t.cols*t.opts.CellWidth))
	case 16:
		t.reply(fmt.Sprintf("\x1b[6;%d;%dt", t.opts.CellHeight, t.opts.CellWidth))
	case 18, 19:
		t.reply(fmt.Sprintf("\x1b[%d;%d;%dt", op-10, t.rows, t.cols))
	case 20, 21:
		if t.opts.Reports {
			t.reply("\x1b]" + string("Ll"[op-20]) + t.title + "\x1b\\")
		}
	case 22:
		if p.arg(1) == 1 {
			return // the icon's
		}
		if len(t.titles) == maxTitles {
			t.titles = t.titles[1:]
		}
		t.titles = append(t.titles, t.title)
	case 23:
		if n := len(t.titles) - 1; n >= 0 && p.arg(1) != 1 {
			t.setTitle(t.titles[n])
			t.titles = t.titles[:n]
		}
	default:
		if op >= 24 && t.Handler.Resize != nil { // DECSLPP
			t.Handler.Resize(0, op)
		}
	}
}

// rect returns the rectangle of parameters i.. as columns x0 up to x1 and
// rows y0 up to y1.
func (t *Terminal) rect(i int) (x0, y0, x1, y1 int, ok bool) {
	p := &t.parser
	dx, dy, cols, rows := 0, 0, t.cols, t.rows
	if t.modes[modeOrigin] {
		dx, dy, cols, rows = t.left, t.top, t.right+1, t.bottom+1
	}
	y0, x0 = p.param(i, 1)+dy-1, p.param(i+1, 1)+dx-1
	y1, x1 = min(p.param(i+2, maxParam)+dy, rows), min(p.param(i+3, maxParam)+dx, cols)
	return x0, y0, x1, y1, x0 < x1 && y0 < y1
}

// rectangle is one of the operations on a rectangle.
func (t *Terminal) rectangle() {
	p := &t.parser
	i := 0
	var ch rune
	if p.final == 'x' { // DECFRA
		i = 1
		ch = rune(p.arg(0))
		if ch < 0x20 || ch >= 0x7f && ch < 0xa0 || ch > 0xff {
			return
		}
		cs := t.scr.cur.charset
		ch = cs.g[cs.gl].translate(ch)
	}
	x0, y0, x1, y1, ok := t.rect(i)
	if !ok {
		return
	}
	switch p.final {
	case 'v':
		t.copyRect(x0, y0, x1, y1)
		return
	case 'r', 't':
		t.changeAttrs(x0, y0, x1, y1)
		return
	}
	pn := t.scr.cur.pen
	for y := y0; y < y1; y++ {
		r := t.scr.rows[y]
		t.split(y, x0)
		t.split(y, x1)
		switch p.final {
		case 'x':
			for x := x0; x < x1; x++ {
				r.Cells[x] = Cell{ch: content(ch), FG: pn.fg, BG: pn.bg, Attr: pn.attr, ext: pn.ext}
			}
			t.touch(r)
		case 'z': // DECERA
			t.erase(r, x0, x1, t.scr.protect == protectISO)
		case '{': // DECSERA keeps the attributes
			for x := x0; x < x1; x++ {
				if c := &r.Cells[x]; c.Attr&protected == 0 || t.scr.protect == protectISO {
					c.ch = 0
				}
			}
			t.touch(r)
		}
	}
}

// copyRect is DECCRA.
func (t *Terminal) copyRect(x0, y0, x1, y1 int) {
	p := &t.parser
	dy, dx := p.param(5, 1)-1, p.param(6, 1)-1
	cols, rows := t.cols, t.rows
	if t.modes[modeOrigin] {
		dy, dx, cols, rows = dy+t.top, dx+t.left, t.right+1, t.bottom+1
	}
	w, h := min(x1-x0, cols-dx), min(y1-y0, rows-dy)
	if w <= 0 || h <= 0 {
		return
	}
	buf := make([]Cell, 0, w*h)
	for y := range h {
		buf = append(buf, t.scr.rows[y0+y].Cells[x0:x0+w]...)
	}
	for y := range h {
		r := t.scr.rows[dy+y]
		t.split(dy+y, dx)
		t.split(dy+y, dx+w)
		cells := r.Cells[dx : dx+w]
		copy(cells, buf[y*w:])
		// Halves of wide characters do not come along.
		if cells[0].Width() == SpacerTail {
			cells[0] = Cell{BG: cells[0].BG}
		}
		if last := &cells[w-1]; last.Width() == Wide || last.Width() == SpacerHead {
			*last = Cell{BG: last.BG}
		}
		t.touch(r)
	}
}

// changeAttrs is DECCARA, which sets attributes, and DECRARA, which flips
// them.
func (t *Terminal) changeAttrs(x0, y0, x1, y1 int) {
	p := &t.parser
	var set, reset Attr
	if p.n <= 4 {
		reset = Bold | Blink | Inverse | Invisible | underlineMask
	}
	single := Attr(0).WithUnderline(UnderlineSingle)
	for i := 4; i < p.n; i++ {
		on := func(a, mask Attr) { set, reset = set&^mask|a, reset|mask }
		switch p.arg(i) {
		case 0:
			set, reset = 0, Bold|Blink|Inverse|Invisible|underlineMask
			if p.final == 't' {
				set = Bold | Blink | Inverse | single
			}
		case 1:
			on(Bold, Bold)
		case 4:
			on(single, underlineMask)
		case 5:
			on(Blink, Blink)
		case 7:
			on(Inverse, Inverse)
		case 8:
			on(Invisible, Invisible)
		case 22:
			on(0, Bold)
		case 24:
			on(0, underlineMask)
		case 25:
			on(0, Blink)
		case 27:
			on(0, Inverse)
		case 28:
			on(0, Invisible)
		}
	}
	for y := y0; y < y1; y++ {
		from, to := x0, x1
		if t.scr.attrStream {
			// All between the first and the last position.
			if y > y0 {
				from = 0
			}
			if y < y1-1 {
				to = t.cols
			}
		}
		r := t.scr.rows[y]
		for x := from; x < to; x++ {
			c := &r.Cells[x]
			if p.final == 'r' {
				c.Attr = c.Attr&^reset | set
			} else {
				flip := set
				if u := c.Attr & underlineMask; u != 0 && set&underlineMask != 0 {
					flip = set&^underlineMask | u // of any style
				}
				c.Attr ^= flip
			}
		}
		t.touch(r)
	}
}

// The bits of XTCHECKSUM.
const (
	sumPositive = 1 << iota
	sumNoAttributes
	sumNoTrim
	sumUndrawn
	sumFull
)

// reportRendition is XTREPORTSGR: what the cells of a rectangle have in
// common.
func (t *Terminal) reportRendition() {
	x0, y0, x1, y1, ok := t.rect(0)
	if !ok {
		return
	}
	first := t.scr.rows[y0].Cells[x0]
	common := pen{fg: first.FG, bg: first.BG, underline: t.UnderlineColor(first), attr: first.Attr}
	for y := y0; y < y1; y++ {
		for _, c := range t.scr.rows[y].Cells[x0:x1] {
			if c.FG != common.fg {
				common.fg = 0
			}
			if c.BG != common.bg {
				common.bg = 0
			}
			if t.UnderlineColor(c) != common.underline {
				common.underline = 0
			}
			if c.Attr.Underline() != common.attr.Underline() {
				common.attr &^= underlineMask
			}
			common.attr &= c.Attr | underlineMask
		}
	}
	t.reply("\x1b[" + common.sgrReport() + "m")
}

// checksumReport is DECRQCRA. The checksum is xterm's.
func (t *Terminal) checksumReport() {
	p := &t.parser
	flags := t.checksum
	var sum uint16
	if x0, y0, x1, y1, ok := t.rect(2); ok {
		first := true
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				c := t.scr.rows[y].Cells[x]
				text := []rune(t.Text(c))
				var ch uint16
				switch {
				case c.Width() == SpacerTail:
					if flags&sumFull != 0 {
						continue
					}
					ch = 0x1b
				case len(text) == 0:
					if flags&(sumNoTrim|sumUndrawn) == 0 {
						continue
					}
					ch = ' '
				case flags&sumFull != 0 || text[0] >= ' ' && text[0] < 0x7f:
					ch = uint16(text[0])
				case text[0] == 0xff:
				case text[0] > 0xa0 && text[0] < 0xff:
					ch = uint16(text[0]) & 0x7f
				default:
					ch = 0x1b
				}
				if flags&sumNoAttributes == 0 {
					for i, a := range [...]Attr{protected, Invisible, underlineMask, Inverse, Blink, Bold} {
						if c.Attr&a != 0 {
							ch += 4 << i
						}
					}
				}
				extended := c.Attr&(Faint|Italic|Strikethrough) != 0 || c.Attr.Underline() == UnderlineDouble
				switch {
				case flags&sumNoTrim != 0:
					sum += ch
					if flags&sumFull == 0 && len(text) > 1 {
						for _, r := range text[1:] {
							sum += uint16(r)
						}
					}
				case first || ch != ' ' || extended:
					sum += ch
				}
				first = flags&sumNoTrim != 0
			}
			if flags&sumNoTrim == 0 {
				first = false
			}
		}
	}
	if flags&sumPositive == 0 {
		sum = -sum
	}
	t.reply(fmt.Sprintf("\x1bP%d!~%04X\x1b\\", p.arg(0), sum))
}
