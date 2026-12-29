package vt

import (
	"unicode/utf8"
)

type parserState uint8

const (
	stateGround parserState = iota
	stateEscape
	stateEscapeInter
	stateCSI
	stateCSIIgnore
	stateOSC
	stateDCSHeader
	stateDCSIgnore
	stateDCS
	stateAPC
	stateIgnore // SOS, PM and strings that are too long
)

const (
	maxParams = 32
	maxParam  = 65535
	// maxString limits what OSC, DCS and APC sequences collect. Images and
	// the clipboard need some room.
	maxString = 64 << 20
)

// parser splits the program's output into characters and sequences. It
// follows the state machine of the VT500 series (https://vt100.net/emu/),
// with strings and the text decoded as UTF-8.
type parser struct {
	state parserState

	// CSI and DCS
	params  [maxParams]int32 // -1 for one left out
	subs    uint32           // bit i: parameter i follows a colon
	n       int              // number of parameters
	private byte             // < = > or ?
	inter   [2]byte
	inters  int
	final   byte

	str []byte // OSC, DCS, APC

	// UTF-8, as https://encoding.spec.whatwg.org/#utf-8-decoder
	needed, seen uint8
	lower, upper byte
	char         rune
}

func (p *parser) begin(s parserState) {
	p.state = s
	p.params[0], p.subs, p.n = -1, 0, 1
	p.private, p.inters = 0, 0
	p.str = p.str[:0]
}

// param returns parameter i, or def when it is missing or 0.
func (p *parser) param(i, def int) int {
	if i >= p.n || p.params[i] <= 0 {
		return def
	}
	return int(p.params[i])
}

// arg returns parameter i, 0 for a missing one.
func (p *parser) arg(i int) int { return p.param(i, 0) }

// sub reports whether parameter i belongs to the one before (4:3).
func (p *parser) sub(i int) bool { return p.subs&(1<<i) != 0 }

func (p *parser) digit(b byte) {
	v := &p.params[p.n-1]
	if *v < 0 {
		*v = 0
	}
	*v = min(*v*10+int32(b-'0'), maxParam)
}

// next starts another parameter. ok is false when there are too many.
func (p *parser) next(colon bool) (ok bool) {
	if p.n == maxParams {
		return false
	}
	p.params[p.n] = -1
	if colon {
		p.subs |= 1 << p.n
	}
	p.n++
	return true
}

func (p *parser) collect(b byte) {
	if p.inters < len(p.inter) {
		p.inter[p.inters] = b
	}
	p.inters++
}

// intermediate returns the only intermediate byte, 0 for none and 0xff for
// several.
func (p *parser) intermediate() byte {
	switch p.inters {
	case 0:
		return 0
	case 1:
		return p.inter[0]
	}
	return 0xff
}

// Write processes output of the program. It always takes all of p.
func (t *Terminal) Write(p []byte) (int, error) {
	n := len(p)
	ps := &t.parser
	for i := 0; i < len(p); {
		switch ps.state {
		case stateGround:
			i += t.ground(p[i:])
		case stateOSC, stateDCS, stateAPC, stateIgnore:
			i += t.collectString(p[i:])
		default:
			t.sequence(p[i])
			i++
		}
	}
	return n, nil
}

// ground processes text and returns how much of p it took.
func (t *Terminal) ground(p []byte) int {
	ps := &t.parser
	if ps.needed > 0 {
		return t.continuation(p[0])
	}
	b := p[0]
	switch {
	case b >= 0x20 && b < 0x7f:
		n := 1
		for n < len(p) && p[n] >= 0x20 && p[n] < 0x7f {
			n++
		}
		t.printASCII(p[:n])
		return n
	case b < 0x20:
		if b == 0x1b {
			ps.begin(stateEscape)
		} else {
			t.control(b)
		}
		return 1
	case b == 0x7f:
		return 1
	}
	if r, n := utf8.DecodeRune(p); n > 1 {
		t.char(r)
		return n
	}
	ps.lower, ps.upper = 0x80, 0xbf
	switch {
	case b >= 0xc2 && b <= 0xdf:
		ps.needed, ps.char = 1, rune(b&0x1f)
	case b >= 0xe0 && b <= 0xef:
		if b == 0xe0 {
			ps.lower = 0xa0
		} else if b == 0xed {
			ps.upper = 0x9f
		}
		ps.needed, ps.char = 2, rune(b&0xf)
	case b >= 0xf0 && b <= 0xf4:
		if b == 0xf0 {
			ps.lower = 0x90
		} else if b == 0xf4 {
			ps.upper = 0x8f
		}
		ps.needed, ps.char = 3, rune(b&7)
	default:
		t.print(utf8.RuneError)
	}
	return 1
}

// continuation goes on with a character that began in a previous write or
// that is broken.
func (t *Terminal) continuation(b byte) int {
	ps := &t.parser
	if b < ps.lower || b > ps.upper {
		ps.needed, ps.seen = 0, 0
		t.print(utf8.RuneError)
		return 0
	}
	ps.lower, ps.upper = 0x80, 0xbf
	ps.char = ps.char<<6 | rune(b&0x3f)
	if ps.seen++; ps.seen == ps.needed {
		ps.needed, ps.seen = 0, 0
		t.char(ps.char)
	}
	return 1
}

func (t *Terminal) char(r rune) {
	if r >= 0x80 && r < 0xa0 {
		// A C1 control is the same as ESC and the character 0x40 below.
		t.parser.begin(stateEscape)
		t.sequence(byte(r - 0x40))
		return
	}
	t.print(r)
}

// sequence processes a byte within an escape sequence, up to where a string
// begins.
func (t *Terminal) sequence(b byte) {
	ps := &t.parser
	switch {
	case b == 0x1b:
		ps.begin(stateEscape)
		return
	case b == 0x18 || b == 0x1a:
		ps.state = stateGround
		return
	case b < 0x20:
		if ps.state < stateDCSHeader {
			t.control(b)
		}
		return
	case b == 0x7f:
		return
	case b >= 0x80:
		// Not part of any sequence.
		if ps.state < stateDCSHeader {
			ps.state = stateGround
			t.ground([]byte{b})
		}
		return
	}
	switch ps.state {
	case stateEscape, stateEscapeInter:
		if b < 0x30 {
			ps.collect(b)
			ps.state = stateEscapeInter
			return
		}
		if ps.state == stateEscape {
			switch b {
			case '[':
				ps.begin(stateCSI)
				return
			case ']':
				ps.begin(stateOSC)
				return
			case 'P':
				ps.begin(stateDCSHeader)
				return
			case '_':
				ps.begin(stateAPC)
				return
			case 'X', '^':
				ps.begin(stateIgnore)
				return
			}
		}
		ps.state = stateGround
		t.escape(b)
	case stateCSI, stateDCSHeader:
		ignore := stateCSIIgnore
		if ps.state == stateDCSHeader {
			ignore = stateDCSIgnore
		}
		switch {
		case b < 0x30:
			ps.collect(b)
		case b <= '9' && ps.inters == 0:
			ps.digit(b)
		case (b == ';' || b == ':') && ps.inters == 0:
			if !ps.next(b == ':') {
				ps.state = ignore
			}
		case b < 0x40:
			if b >= '<' && ps.private == 0 && ps.inters == 0 && ps.n == 1 && ps.params[0] < 0 {
				ps.private = b
			} else {
				ps.state = ignore
			}
		default:
			ps.final = b
			if ps.state == stateDCSHeader {
				ps.state = stateDCS
				return
			}
			ps.state = stateGround
			t.csi()
		}
	case stateCSIIgnore:
		if b >= 0x40 {
			ps.state = stateGround
		}
	case stateDCSIgnore:
		if b >= 0x40 {
			ps.state = stateIgnore
		}
	}
}

// collectString processes the content of a string and returns how much of p
// it took.
func (t *Terminal) collectString(p []byte) int {
	ps := &t.parser
	for i, b := range p {
		// A string ends with ESC \. With any other sequence it ends too.
		end := b == 0x1b || b == 0x18 || b == 0x1a || b == 0x07 && ps.state == stateOSC
		if !end {
			continue
		}
		t.addString(p[:i])
		state := ps.state
		ps.state = stateGround
		if b != 0x18 && b != 0x1a {
			t.endString(state, b == 0x07)
		}
		if b == 0x1b {
			ps.begin(stateEscape)
		}
		return i + 1
	}
	t.addString(p)
	return len(p)
}

func (t *Terminal) addString(p []byte) {
	ps := &t.parser
	if ps.state == stateIgnore {
		return
	}
	if len(ps.str)+len(p) > maxString {
		ps.state, ps.str = stateIgnore, nil
		return
	}
	ps.str = append(ps.str, p...)
}

func (t *Terminal) endString(state parserState, bell bool) {
	ps := &t.parser
	st := "\x1b\\"
	if bell {
		st = "\a"
	}
	switch state {
	case stateOSC:
		t.osc(ps.str, st)
	case stateDCS:
		t.dcs(ps.str)
	case stateAPC:
		if len(ps.str) > 0 && ps.str[0] == 'G' {
			t.kittyGraphics(ps.str[1:])
		}
	}
	if cap(ps.str) > 1<<20 {
		ps.str = nil
	}
}

// control executes a C0 control character.
func (t *Terminal) control(b byte) {
	t.last = 0
	c := &t.scr.cur
	switch b {
	case '\a':
		if t.Handler.Bell != nil {
			t.Handler.Bell()
		}
	case '\b':
		t.cursorLeft(1)
	case '\t':
		t.tab(1)
	case '\n', '\v', '\f':
		t.lineFeed()
	case '\r':
		t.carriageReturn()
	case 0x0e: // SO
		c.charset.gl = 1
	case 0x0f: // SI
		c.charset.gl = 0
	}
}

// escape executes an escape sequence.
func (t *Terminal) escape(final byte) {
	t.last = 0
	ps := &t.parser
	s := t.scr
	c := &s.cur
	switch inter := ps.intermediate(); inter {
	case 0:
	case '(', ')', '*', '+':
		t.designate(int(inter-'('), final, 0)
		return
	case '-', '.', '/':
		t.designate(int(inter-','), final, inter)
		return
	case '#':
		if final == '8' {
			t.alignmentTest()
		}
		return
	default:
		if ps.inters == 2 && ps.inter[0] >= '(' && ps.inter[0] <= '+' {
			// A set of two bytes, like DEC Supplemental (%5).
			t.designate(int(ps.inter[0]-'('), final, ps.inter[1])
		}
		return
	}
	switch final {
	case '6':
		t.backIndex()
	case '7':
		t.saveCursor()
	case '8':
		t.restoreCursor()
	case '9':
		t.forwardIndex()
	case '=':
		t.modes[modeKeypad] = true
	case '>':
		t.modes[modeKeypad] = false
	case 'D':
		t.index()
	case 'E':
		t.index()
		t.carriageReturn()
	case 'H':
		t.tabs[c.x] = true
	case 'M':
		t.reverseIndex()
	case 'N': // SS2
		c.charset.single = 3
	case 'O':
		c.charset.single = 4
	case 'V': // SPA
		c.pen.attr |= protected
		s.protect = protectISO
	case 'W':
		c.pen.attr &^= protected
	case 'Z':
		t.deviceAttributes(0)
	case 'c':
		t.Reset()
	case 'n': // LS2
		c.charset.gl = 2
	case 'o':
		c.charset.gl = 3
	}
}
