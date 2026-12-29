package vt

import (
	"bytes"
	"unicode/utf8"
)

// charset is a character set that replaces ASCII characters.
type charset uint8

const (
	charsetASCII charset = iota
	charsetBritish
	charsetDEC // special graphics: lines and boxes
	charsetDutch
	charsetFinnish
	charsetFrench
	charsetFrenchCanadian
	charsetGerman
	charsetItalian
	charsetNorwegian
	charsetSpanish
	charsetSwedish
	charsetSwiss
)

type charsetState struct {
	g      [4]charset
	gl     uint8
	single uint8 // the slot for just the next character, plus one
}

func (c charsetState) plain() bool { return c.single == 0 && c.g[c.gl] == charsetASCII }

const decGraphics = "◆▒␉␌␍␊°±␤␋┘┐┌└┼⎺⎻─⎼⎽├┤┴┬│≤≥π≠£·"

var decRunes = []rune(decGraphics)

// The national sets differ from ASCII in at most the positions
// # @ [ \ ] ^ _ ` { | } ~.
const nationalASCII = "#@[\\]^_`{|}~"

var nationalRunes = [...][]rune{
	charsetDutch:          []rune("£¾ĳ½|^_`¨ƒ¼´"),
	charsetFinnish:        []rune("#@ÄÖÅÜ_éäöåü"),
	charsetFrench:         []rune("£à°ç§^_`éùè¨"),
	charsetFrenchCanadian: []rune("#àâçêî_ôéùèû"),
	charsetGerman:         []rune("#§ÄÖÜ^_`äöüß"),
	charsetItalian:        []rune("£§°çé^_ùàòèì"),
	charsetNorwegian:      []rune("#ÄÆØÅÜ_äæøåü"),
	charsetSpanish:        []rune("£§¡Ñ¿^_`°ñç~"),
	charsetSwedish:        []rune("#ÉÄÖÅÜ_éäöåü"),
	charsetSwiss:          []rune("ùàéçêîèôäöüû"),
}

func (c charset) translate(r rune) rune {
	switch {
	case c == charsetASCII || r > '~':
	case c == charsetBritish:
		if r == '#' {
			return '£'
		}
	case c == charsetDEC:
		if r >= '`' {
			return decRunes[r-'`']
		}
	default:
		for i, a := range nationalASCII { // (all of one byte)
			if a == r {
				return nationalRunes[c][i]
			}
		}
	}
	return r
}

// designate is SCS: it puts a character set into slot g.
func (t *Terminal) designate(g int, final byte, inter byte) {
	set := charsetASCII
	switch final {
	case '0', '2':
		set = charsetDEC
	case 'A':
		set = charsetBritish
	case '4':
		set = charsetDutch
	case 'C', '5':
		set = charsetFinnish
	case 'R', 'f':
		set = charsetFrench
	case 'Q', '9':
		set = charsetFrenchCanadian
	case 'K':
		set = charsetGerman
	case 'Y':
		set = charsetItalian
	case '`', 'E', '6':
		set = charsetNorwegian
	case 'Z':
		set = charsetSpanish
	case 'H', '7':
		set = charsetSwedish
	case '=':
		set = charsetSwiss
	}
	if inter != 0 {
		set = charsetASCII
	}
	t.scr.cur.charset.g[g] = set
}

// limit returns the column after the last one the cursor prints into. Right
// of the scrolling region that is the end of the screen.
func (t *Terminal) limit() int {
	if t.scr.cur.x > t.right {
		return t.cols
	}
	return t.right + 1
}

// wrap continues on the next line.
func (t *Terminal) wrap() {
	s := t.scr
	c := &s.cur
	full := c.x == t.cols-1
	if full {
		t.row().Wrap = true
	}
	semantic, clearEOL := s.semantic, s.clearEOL
	mark := t.row().Mark
	t.index()
	c.x = t.left
	s.semantic, s.clearEOL = semantic, clearEOL
	r := t.row()
	r.Mark &^= MarkContinuation
	if semantic == semanticPrompt || semantic == semanticInput && mark&(MarkPrompt|MarkContinuation) != 0 {
		r.Mark |= MarkContinuation
	}
}

// printASCII prints a run of printable ASCII characters.
func (t *Terminal) printASCII(p []byte) {
	c := &t.scr.cur
	if !c.charset.plain() || t.modes[modeInsert] {
		for _, b := range p {
			t.print(rune(b))
		}
		t.last = rune(p[len(p)-1])
		return
	}
	wrap := t.modes[modeWrap]
	t.last = rune(p[len(p)-1])
	for len(p) > 0 {
		if c.pending {
			c.pending = false
			if wrap {
				t.wrap()
			}
		}
		limit := t.limit()
		n := min(limit-c.x, len(p))
		r := t.row()
		t.clearFor(r, c.x, c.x+n)
		cells := r.Cells[c.x : c.x+n]
		fg, bg, attr, ext := c.pen.fg, c.pen.bg, c.pen.attr, c.pen.ext
		for i, b := range p[:len(cells)] {
			// (One field after the other is much faster than a whole cell.)
			cell := &cells[i]
			cell.ch, cell.FG, cell.BG, cell.Attr, cell.ext = content(b), fg, bg, attr, ext
		}
		t.touch(r)
		c.x += n
		if c.x == limit {
			c.x--
			c.pending = true
			if !wrap {
				// Everything else ends up in the last column.
				cells[n-1].ch = content(p[len(p)-1])
				return
			}
		}
		p = p[n:]
	}
}

// clearFor prepares the cells x0 up to x1 of the cursor's row for being
// overwritten: half a wide character does not stay.
func (t *Terminal) clearFor(r *Row, x0, x1 int) {
	if r.Cells[x0].Width() == SpacerTail && x0 > 0 {
		r.Cells[x0-1] = t.blankCell()
	}
	if r.Cells[x1-1].Width() == Wide && x1 < t.cols {
		r.Cells[x1] = t.blankCell()
	}
	if x0 <= 1 {
		t.unhead(t.scr.cur.y, 0)
	}
}

// put writes one cell under the cursor.
func (t *Terminal) put(ch content, w Width) {
	c := &t.scr.cur
	r := t.row()
	if cell := &r.Cells[c.x]; cell.Width() != w {
		switch cell.Width() {
		case Wide:
			if c.x < t.cols-1 {
				r.Cells[c.x+1] = t.blankCell()
				t.unhead(c.y, c.x)
			}
		case SpacerTail:
			if c.x > 0 {
				r.Cells[c.x-1] = t.blankCell()
			}
			t.unhead(c.y, c.x)
		}
	}
	r.Cells[c.x] = Cell{
		ch: ch&^widthMask | content(w)<<widthShift,
		FG: c.pen.fg, BG: c.pen.bg, Attr: c.pen.attr, ext: c.pen.ext,
	}
	t.touch(r)
}

// before returns the column of the character that a combining one belongs
// to, and whether there is one.
func (t *Terminal) before(limit int) (x int, ok bool) {
	c := &t.scr.cur
	cells := t.row().Cells
	x = c.x - 1
	if t.modes[modeWrap] {
		if c.pending {
			x = c.x
		}
	} else if c.x == limit-1 && !cells[c.x].empty() {
		x = c.x
	}
	if x > 0 && cells[x].Width() == SpacerTail {
		x--
	}
	return x, x >= 0 && !cells[x].empty()
}

// print prints one character.
func (t *Terminal) print(r rune) {
	c := &t.scr.cur
	cs := &c.charset
	set := cs.g[cs.gl]
	if cs.single != 0 {
		set, cs.single = cs.g[cs.single-1], 0
	}
	if set != charsetASCII {
		r = set.translate(r)
	}
	limit := t.limit()
	width := runeWidth(r)

	if r > 0xff && (c.x > 0 || c.pending) {
		if x, ok := t.before(limit); ok && t.combine(x, limit, r, width) {
			return
		}
	}
	if width == 0 {
		return // nothing it could combine with
	}
	t.last = r
	if c.pending {
		c.pending = false
		if t.modes[modeWrap] {
			t.wrap()
			limit = t.right + 1
		}
	}
	if t.modes[modeInsert] && c.x+width < t.cols {
		t.insertBlanks(width)
	}
	if width == 1 {
		t.put(content(r), Narrow)
	} else if limit-t.left <= 1 {
		t.put(0, Narrow)
	} else {
		if c.x == limit-1 {
			if !t.modes[modeWrap] {
				return
			}
			t.head(limit)
			t.wrap()
			limit = t.right + 1
		}
		t.put(content(r), Wide)
		c.x++
		t.put(0, SpacerTail)
	}
	if c.x == limit-1 {
		c.pending = true
	} else {
		c.x++
	}
}

// head leaves the last column empty since a wide character does not fit.
func (t *Terminal) head(limit int) {
	if limit == t.cols {
		t.put(0, SpacerHead)
	} else {
		t.put(0, Narrow)
	}
}

// combine adds r to the character in column x when they belong together.
func (t *Terminal) combine(x, limit int, r rune, width int) bool {
	c := &t.scr.cur
	row := t.row()
	cell := &row.Cells[x]
	if !t.modes[modeGraphemes] {
		if width != 0 {
			return false
		}
		base, _ := utf8.DecodeRuneInString(t.Text(*cell))
		if (r == textSelector || r == emojiSelector) && !isVariationBase(base) {
			return true
		}
		t.append(cell, r)
		t.touch(row)
		return true
	}
	if one, ok := cell.Rune(); ok && one < 0x300 && width == 1 {
		return false // the common case
	}
	text := t.Text(*cell)
	if !t.joins(cell.ch&^widthMask, text, r) {
		if width != 0 {
			return false
		}
		// It has to go somewhere.
		t.append(cell, r)
		t.touch(row)
		return true
	}
	last, _ := utf8.DecodeLastRuneInString(text)
	effect := joinEffect(last, r)
	switch {
	case effect == dropRune:
		return true
	case effect == makeWide && cell.Width() != Wide:
		if x == limit-1 {
			// It no longer fits on this line.
			if !t.modes[modeWrap] {
				return true
			}
			old := *cell
			c.x = x
			t.head(limit)
			t.wrap()
			limit = t.right + 1
			if limit-t.left <= 1 {
				return true
			}
			t.put(old.ch, Wide)
			row = t.row()
			x = c.x
			cell = &row.Cells[x]
		} else {
			cell.setWidth(Wide)
		}
		c.x, c.pending = x+1, false
		t.put(0, SpacerTail)
		if c.x == limit-1 {
			c.pending = true
		} else {
			c.x++
		}
	case effect == makeNarrow && cell.Width() == Wide:
		cell.setWidth(Narrow)
		if x < t.cols-1 {
			row.Cells[x+1].setWidth(Narrow)
		}
		c.x, c.pending = min(x+1, limit-1), false
	}
	t.append(cell, r)
	t.touch(row)
	return true
}

// maxClusterLen limits the bytes of a cluster: programs can stack
// combining characters without an end.
const maxClusterLen = 256

func (t *Terminal) append(cell *Cell, r rune) {
	was := cell.ch &^ widthMask
	memo := &t.appends[(uint32(was)*31+uint32(r))%uint32(len(t.appends))]
	if memo.r != r || memo.to != was {
		text := t.Text(*cell)
		if len(text) >= maxClusterLen {
			return
		}
		id := t.cluster(text + string(r))
		was = cell.ch &^ widthMask // Making room may have given it a new number.
		*memo = appended{to: was, r: r, is: id}
	}
	cell.ch = cell.ch&widthMask | memo.is
}

// appended remembers what appending a character makes of a cell, since a
// program often writes the same clusters.
type appended struct {
	to, is content
	r      rune
}

// joining remembers whether a character joins with a cell.
type joining struct {
	to content
	r  rune
	is bool
}

func (t *Terminal) joins(ch content, text string, r rune) bool {
	memo := &t.joined[(uint32(ch)*31+uint32(r))%uint32(len(t.joined))]
	if memo.r != r || memo.to != ch {
		*memo = joining{to: ch, r: r, is: joins(text, r)}
	}
	return memo.is
}

// repeat is REP.
func (t *Terminal) repeat(n int) {
	if t.last == 0 {
		return
	}
	// More than fills the screen makes no difference.
	n = min(max(n, 1), t.cols*t.rows)
	if last := t.last; last >= 0x80 {
		for range n {
			t.print(last)
		}
	} else {
		t.printASCII(bytes.Repeat([]byte{byte(last)}, n))
	}
}
