package vt

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Mods are the modifiers held with a key or mouse button. Their values are
// the ones of the kitty protocol.
type Mods uint8

const (
	ModShift Mods = 1 << iota
	ModAlt
	ModCtrl
	ModSuper
	_
	_
	ModCapsLock
	ModNumLock

	modLocks = ModCapsLock | ModNumLock
)

// Action is what happened to a key.
type Action uint8

const (
	Press Action = iota + 1
	Repeat
	Release
)

// KeyEvent is an event of the keyboard. Key and Code are the ones of the
// UI Events specification of the web: what the key means in the keyboard
// layout and where it is on the keyboard.
type KeyEvent struct {
	Key  string // "a", "Enter", "ArrowUp"
	Code string // "KeyA", "Numpad4"
	// Unshifted is the character of the key without modifiers, 0 if it is
	// not known.
	Unshifted rune
	// VirtualKey is the key code of Windows.
	VirtualKey int
	Mods       Mods
	Action     Action
	// AltGraph is set when the character has Ctrl and Alt in it, by AltGr or
	// by Option on macOS. Mods can have them nevertheless, to tell programs.
	AltGraph bool
	// OnlyRight tells which modifiers are held at the right side only.
	OnlyRight Mods
}

// text returns the character of a key that has one.
func (e *KeyEvent) text() string {
	if e.Key == "" || len(e.Key) > 1 && e.Key[0] < 0x80 {
		return ""
	}
	return e.Key
}

// mods returns the modifiers that are not in the character.
func (e *KeyEvent) mods() Mods {
	m := e.Mods &^ modLocks
	if e.AltGraph && e.text() != "" {
		m &^= ModCtrl | ModAlt
	}
	return m
}

func (e *KeyEvent) rune() rune {
	s := e.text()
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 || n < len(s) {
		return 0
	}
	return r
}

// base returns the character that the key has on a US keyboard.
func (e *KeyEvent) base() rune {
	if c, ok := strings.CutPrefix(e.Code, "Key"); ok && len(c) == 1 {
		return rune(c[0] | 0x20)
	}
	if c, ok := strings.CutPrefix(e.Code, "Digit"); ok && len(c) == 1 {
		return rune(c[0])
	}
	switch e.Code {
	case "Space":
		return ' '
	case "Minus":
		return '-'
	case "Equal":
		return '='
	case "BracketLeft":
		return '['
	case "BracketRight":
		return ']'
	case "Backslash", "IntlBackslash":
		return '\\'
	case "Semicolon":
		return ';'
	case "Quote":
		return '\''
	case "Backquote":
		return '`'
	case "Comma":
		return ','
	case "Period":
		return '.'
	case "Slash":
		return '/'
	}
	return 0
}

// unshifted returns the character of the key without modifiers.
func (e *KeyEvent) unshifted() rune {
	if e.Unshifted != 0 {
		return e.Unshifted
	}
	r := e.rune()
	if r == 0 {
		return e.base()
	}
	if e.Mods&(ModShift|ModCapsLock) != 0 {
		if l := unicode.ToLower(r); l != r {
			return l
		}
		if b := e.base(); b != 0 && r < 0x80 && !unicode.IsLetter(r) {
			return b
		}
	}
	return r
}

// kittyStack is the stack of kitty keyboard flags.
type kittyStack struct {
	stack [8]uint8
	n     int // the current one
}

// The flags of the kitty keyboard protocol,
// https://sw.kovidgoyal.net/kitty/keyboard-protocol/
const (
	kittyDisambiguate = 1 << iota
	kittyEvents
	kittyAlternates
	kittyAll
	kittyText

	kittyFlags = 1<<iota - 1
)

func (k *kittyStack) flags() uint8 { return k.stack[k.n] }

func (k *kittyStack) push(flags uint8) {
	if k.n == len(k.stack)-1 {
		copy(k.stack[:], k.stack[1:])
		k.n--
	}
	k.n++
	k.stack[k.n] = flags & kittyFlags
}

func (k *kittyStack) pop(n int) {
	for range min(n, len(k.stack)) {
		k.stack[k.n] = 0
		if k.n > 0 {
			k.n--
		}
	}
}

func (k *kittyStack) set(flags uint8, how int) {
	flags &= kittyFlags
	switch how {
	case 1:
		k.stack[k.n] = flags
	case 2:
		k.stack[k.n] |= flags
	case 3:
		k.stack[k.n] &^= flags
	}
}

// functional is how a key without a character is encoded: CSI number ; mods
// final. A number of 1 is left out along with the modifiers.
type functional struct {
	number int
	final  byte
}

var legacyKeys = map[string]functional{
	"ArrowUp": {1, 'A'}, "ArrowDown": {1, 'B'}, "ArrowRight": {1, 'C'}, "ArrowLeft": {1, 'D'},
	"Clear": {1, 'E'}, "Home": {1, 'H'}, "End": {1, 'F'},
	"Insert": {2, '~'}, "Delete": {3, '~'}, "PageUp": {5, '~'}, "PageDown": {6, '~'},
	"F1": {1, 'P'}, "F2": {1, 'Q'}, "F3": {1, 'R'}, "F4": {1, 'S'},
	"F5": {15, '~'}, "F6": {17, '~'}, "F7": {18, '~'}, "F8": {19, '~'},
	"F9": {20, '~'}, "F10": {21, '~'}, "F11": {23, '~'}, "F12": {24, '~'},
	"F13": {25, '~'}, "F14": {26, '~'}, "F15": {28, '~'}, "F16": {29, '~'},
	"F17": {31, '~'}, "F18": {32, '~'}, "F19": {33, '~'}, "F20": {34, '~'},
	"F21": {42, '~'}, "F22": {43, '~'}, "F23": {44, '~'}, "F24": {45, '~'},
	"Help": {28, '~'}, "ContextMenu": {29, '~'},
}

var kittyKeys = map[string]functional{
	"Escape": {27, 'u'}, "Enter": {13, 'u'}, "Tab": {9, 'u'}, "Backspace": {127, 'u'},
	"F3":       {13, '~'},
	"CapsLock": {57358, 'u'}, "ScrollLock": {57359, 'u'}, "NumLock": {57360, 'u'},
	"PrintScreen": {57361, 'u'}, "Pause": {57362, 'u'}, "ContextMenu": {57363, 'u'},
	"F13": {57376, 'u'}, "F14": {57377, 'u'}, "F15": {57378, 'u'}, "F16": {57379, 'u'},
	"F17": {57380, 'u'}, "F18": {57381, 'u'}, "F19": {57382, 'u'}, "F20": {57383, 'u'},
	"F21": {57384, 'u'}, "F22": {57385, 'u'}, "F23": {57386, 'u'}, "F24": {57387, 'u'},
}

// kittyCodes are the keys told apart by where they are.
var kittyCodes = map[string]int{
	"NumpadDecimal": 57409, "NumpadDivide": 57410, "NumpadMultiply": 57411,
	"NumpadSubtract": 57412, "NumpadAdd": 57413, "NumpadEnter": 57414,
	"NumpadEqual": 57415, "NumpadComma": 57416,
	"ShiftLeft": 57441, "ControlLeft": 57442, "AltLeft": 57443, "MetaLeft": 57444,
	"ShiftRight": 57447, "ControlRight": 57448, "AltRight": 57449, "MetaRight": 57450,
}

var kittyNumpad = map[string]int{
	"ArrowLeft": 57417, "ArrowRight": 57418, "ArrowUp": 57419, "ArrowDown": 57420,
	"PageUp": 57421, "PageDown": 57422, "Home": 57423, "End": 57424,
	"Insert": 57425, "Delete": 57426, "Clear": 57427,
}

func (e *KeyEvent) isModifier() bool {
	switch e.Key {
	case "Shift", "Control", "Alt", "Meta", "CapsLock", "NumLock", "ScrollLock", "AltGraph", "OS":
		return true
	}
	return false
}

// KittyKeyboard returns whether the program uses the kitty keyboard protocol.
func (t *Terminal) KittyKeyboard() bool { return t.scr.keyboard.flags() != 0 }

// EncodeKey returns what a key sends to the program, nil for nothing.
func (t *Terminal) EncodeKey(e KeyEvent) []byte {
	switch {
	case t.modes[modeKAM]:
		return nil
	case t.scr.keyboard.flags() != 0:
		return t.kittyKey(&e)
	case t.modes[modeWin32Input] && t.opts.ConPTY:
		return win32Key(&e)
	case e.Action == Release:
		return nil
	}
	return t.legacyKey(&e)
}

// legacyKey encodes a key like xterm.
func (t *Terminal) legacyKey(e *KeyEvent) []byte {
	mods := e.mods()
	numpad := strings.HasPrefix(e.Code, "Numpad")
	other := t.otherKeys == 2 && mods != 0 && (!numpad || e.Key == "Enter")
	alt := ""
	if mods&ModAlt != 0 {
		alt = "\x1b"
	}
	modified := func(r rune) []byte { return fmt.Appendf(nil, "\x1b[27;%d;%d~", mods+1, r) }
	switch e.Key {
	case "Enter":
		if numpad && t.modes[modeKeypad] && !t.modes[modeIgnoreNumLock] {
			return []byte(alt + "\x1bOM")
		}
		if other {
			return modified('\r')
		}
		if t.modes[modeNewLine] {
			return []byte(alt + "\r\n")
		}
		return []byte(alt + "\r")
	case "Tab":
		if other && mods != ModShift {
			return modified('\t')
		}
		if mods&ModShift != 0 {
			return []byte(alt + "\x1b[Z")
		}
		return []byte(alt + "\t")
	case "Escape":
		if other {
			return modified('\x1b')
		}
		return []byte(alt + "\x1b")
	case "Backspace":
		if other && mods != ModCtrl {
			return modified('\x7f')
		}
		if (mods&ModCtrl != 0) != t.modes[modeBackarrow] {
			return []byte(alt + "\b")
		}
		return []byte(alt + "\x7f")
	}
	if f, ok := legacyKeys[e.Key]; ok {
		return f.encode(mods, t.modes[modeCursorKeys])
	}
	if numpad && t.modes[modeKeypad] && !t.modes[modeIgnoreNumLock] {
		const keys, finals = "0123456789./*-+,=", "pqrstuvwxynojmklX"
		if i := strings.IndexRune(keys, e.rune()); i >= 0 {
			if mods != 0 {
				return fmt.Appendf(nil, "\x1bO%d%c", mods+1, finals[i])
			}
			return []byte{0x1b, 'O', finals[i]}
		}
	}

	text := e.text()
	if text == "" || mods&ModSuper != 0 {
		return nil
	}
	r := e.rune()
	if other && r != 0 && (mods != ModShift || r == ' ' || r >= 0x40 && r < 0x7f) {
		return modified(r)
	}
	if mods&ModCtrl != 0 {
		c, ok := ctrlByte(r)
		if b := e.base(); !ok && (r >= 0x80 || r == 0) && b >= 'a' && b <= 'z' {
			// Not a Latin layout: go by the position of the key.
			c, ok = ctrlByte(b)
		}
		if ok {
			return append([]byte(alt), c)
		}
		if r >= 0x80 {
			return fmt.Appendf(nil, "\x1b[%d;%du", e.unshifted(), mods+1)
		}
	}
	return []byte(alt + text)
}

func (f functional) encode(mods Mods, application bool) []byte {
	switch {
	case mods != 0:
		return fmt.Appendf(nil, "\x1b[%d;%d%c", f.number, mods+1, f.final)
	case f.final >= 'P' && f.final <= 'S', application && f.number == 1:
		return []byte{0x1b, 'O', f.final}
	case f.number == 1:
		return []byte{0x1b, '[', f.final}
	}
	return fmt.Appendf(nil, "\x1b[%d%c", f.number, f.final)
}

// ctrlByte returns the control character that Ctrl makes of a character.
func ctrlByte(r rune) (byte, bool) {
	switch {
	case r >= 'a' && r <= 'z', r >= '@' && r <= '_':
		return byte(r & 0x1f), true
	}
	switch r {
	case ' ', '2', '`':
		return 0, true
	case '3', '4', '5', '6', '7':
		return byte(r-'3') + 0x1b, true
	case '~':
		return 0x1e, true
	case '/', '-':
		return 0x1f, true
	case '8', '?':
		return 0x7f, true
	}
	return 0, false
}

// kittyKey encodes a key as in the kitty keyboard protocol.
func (t *Terminal) kittyKey(e *KeyEvent) []byte {
	flags := t.scr.keyboard.flags()
	all := flags&kittyAll != 0
	mods := e.mods()
	text := e.text()
	if e.Action == Release {
		if flags&kittyEvents == 0 {
			return nil
		}
		switch e.Key {
		case "Enter", "Tab", "Backspace":
			if !all {
				return nil
			}
		}
	}
	if !all {
		if e.isModifier() {
			return nil
		}
		if mods == 0 && e.Code != "NumpadEnter" {
			switch e.Key {
			case "Enter":
				return []byte{'\r'}
			case "Tab":
				return []byte{'\t'}
			case "Backspace":
				return []byte{0x7f}
			}
		}
		if text != "" && mods&^ModShift == 0 && e.Action != Release {
			return []byte(text)
		}
	}

	number, final := 0, byte('u')
	numpad := strings.HasPrefix(e.Code, "Numpad")
	if n := kittyCodes[e.Code]; n != 0 && (text != "" || e.isModifier() || e.Key == "Enter") {
		number = n
	} else if numpad && text != "" && text[0] >= '0' && text[0] <= '9' {
		number = 57399 + int(text[0]-'0')
	} else if n := kittyNumpad[e.Key]; numpad && n != 0 {
		number = n
	} else if f, ok := kittyKeys[e.Key]; ok {
		number, final = f.number, f.final
	} else if f, ok := legacyKeys[e.Key]; ok {
		number, final = f.number, f.final
	} else if r := e.unshifted(); r != 0 && text != "" || e.Key == "Dead" && r != 0 {
		number = int(r)
	} else if e.Action != Release {
		return []byte(text)
	}
	if number == 0 {
		return nil
	}

	m := strconv.Itoa(int(e.Mods) + 1)
	event := ""
	if flags&kittyEvents != 0 && e.Action != Press {
		event = ":" + strconv.Itoa(int(e.Action))
	}
	if final != 'u' && final != '~' {
		if flags&kittyEvents != 0 {
			return []byte("\x1b[1;" + m + ":" + strconv.Itoa(int(e.Action)) + string(final))
		}
		if e.Mods == 0 {
			return []byte{0x1b, '[', final}
		}
		return []byte("\x1b[1;" + m + string(final))
	}

	var b strings.Builder
	b.WriteString("\x1b[" + strconv.Itoa(number))
	if flags&kittyAlternates != 0 && final == 'u' && number >= ' ' && number != 0x7f && number < 57344 {
		r := e.rune()
		shifted, base := "", ""
		if r != 0 && int(r) != number && e.Mods&ModShift != 0 {
			shifted = strconv.Itoa(int(r))
		}
		if l := e.base(); l != 0 && int(l) != number {
			base = ":" + strconv.Itoa(int(l))
		}
		if shifted != "" || base != "" {
			b.WriteString(":" + shifted + base)
		}
	}
	hasMods := e.Mods != 0 || event != ""
	if hasMods {
		b.WriteString(";" + m + event)
	}
	if flags&kittyText != 0 && e.Action != Release && mods&^ModShift == 0 && text != "" {
		if !hasMods {
			b.WriteString(";")
		}
		sep := ";"
		for _, r := range text {
			b.WriteString(sep + strconv.Itoa(int(r)))
			sep = ":"
		}
	}
	b.WriteByte(final)
	return []byte(b.String())
}

// scanCodes are the scan codes of PC keyboards. An extended one has 0xe000
// added.
var scanCodes = map[string]int{
	"Escape": 0x01, "Digit1": 0x02, "Digit2": 0x03, "Digit3": 0x04, "Digit4": 0x05,
	"Digit5": 0x06, "Digit6": 0x07, "Digit7": 0x08, "Digit8": 0x09, "Digit9": 0x0a,
	"Digit0": 0x0b, "Minus": 0x0c, "Equal": 0x0d, "Backspace": 0x0e, "Tab": 0x0f,
	"KeyQ": 0x10, "KeyW": 0x11, "KeyE": 0x12, "KeyR": 0x13, "KeyT": 0x14, "KeyY": 0x15,
	"KeyU": 0x16, "KeyI": 0x17, "KeyO": 0x18, "KeyP": 0x19, "BracketLeft": 0x1a,
	"BracketRight": 0x1b, "Enter": 0x1c, "ControlLeft": 0x1d,
	"KeyA": 0x1e, "KeyS": 0x1f, "KeyD": 0x20, "KeyF": 0x21, "KeyG": 0x22, "KeyH": 0x23,
	"KeyJ": 0x24, "KeyK": 0x25, "KeyL": 0x26, "Semicolon": 0x27, "Quote": 0x28,
	"Backquote": 0x29, "ShiftLeft": 0x2a, "Backslash": 0x2b,
	"KeyZ": 0x2c, "KeyX": 0x2d, "KeyC": 0x2e, "KeyV": 0x2f, "KeyB": 0x30, "KeyN": 0x31,
	"KeyM": 0x32, "Comma": 0x33, "Period": 0x34, "Slash": 0x35, "ShiftRight": 0x36,
	"NumpadMultiply": 0x37, "AltLeft": 0x38, "Space": 0x39, "CapsLock": 0x3a,
	"F1": 0x3b, "F2": 0x3c, "F3": 0x3d, "F4": 0x3e, "F5": 0x3f, "F6": 0x40, "F7": 0x41,
	"F8": 0x42, "F9": 0x43, "F10": 0x44, "F11": 0x57, "F12": 0x58,
	"Pause": 0x45, "ScrollLock": 0x46, "NumLock": 0xe045,
	"Numpad7": 0x47, "Numpad8": 0x48, "Numpad9": 0x49, "NumpadSubtract": 0x4a,
	"Numpad4": 0x4b, "Numpad5": 0x4c, "Numpad6": 0x4d, "NumpadAdd": 0x4e,
	"Numpad1": 0x4f, "Numpad2": 0x50, "Numpad3": 0x51, "Numpad0": 0x52, "NumpadDecimal": 0x53,
	"IntlBackslash": 0x56, "NumpadEnter": 0xe01c, "ControlRight": 0xe01d,
	"NumpadDivide": 0xe035, "PrintScreen": 0xe037, "AltRight": 0xe038,
	"Home": 0xe047, "ArrowUp": 0xe048, "PageUp": 0xe049, "ArrowLeft": 0xe04b,
	"ArrowRight": 0xe04d, "End": 0xe04f, "ArrowDown": 0xe050, "PageDown": 0xe051,
	"Insert": 0xe052, "Delete": 0xe053, "MetaLeft": 0xe05b, "MetaRight": 0xe05c,
	"ContextMenu": 0xe05d,
}

// win32Key encodes a key as the console host of Windows wants it (mode
// 9001): with all that a program for the Windows console can ask about.
// https://github.com/microsoft/terminal/blob/main/doc/specs/%234999%20-%20Improved%20keyboard%20handling%20in%20Conpty.md
func win32Key(e *KeyEvent) []byte {
	scan := scanCodes[e.Code]
	vk := e.VirtualKey
	if vk == 0 {
		vk = virtualKeys[e.Key]
	}
	r := e.rune()
	if vk == 0 && r != 0 {
		if b := e.base(); b >= 'a' && b <= 'z' || b >= '0' && b <= '9' {
			vk = int(unicode.ToUpper(b))
		}
	}
	text := e.text()
	if vk == 0 || text != "" && r == 0 {
		// Text of no key, or of several characters.
		if e.Action == Release {
			return nil
		}
		return []byte(text)
	}
	state := 0
	side := func(m Mods, left, right int) {
		if e.Mods&m == 0 {
			return
		}
		if e.OnlyRight&m != 0 {
			state |= right
		} else {
			state |= left
		}
	}
	side(ModAlt, 2, 1)
	side(ModCtrl, 8, 4)
	if e.AltGraph {
		state |= 1 | 8
	}
	for _, m := range [...]struct {
		mod Mods
		bit int
	}{{ModShift, 0x10}, {ModNumLock, 0x20}, {ModCapsLock, 0x80}} {
		if e.Mods&m.mod != 0 {
			state |= m.bit
		}
	}
	if scan >= 0xe000 {
		state |= 0x100
		scan &= 0xff
	}
	if e.Mods&ModCtrl != 0 {
		switch {
		case e.Key == "Pause": // Ctrl+Break
			vk, scan, r = 3, 0x46, 3
			state |= 0x100
		case e.Mods&ModAlt != 0:
			r = 0
		case vk >= 'A' && vk <= 'Z':
			r = rune(vk - 0x40)
		case r == ' ':
		case r != 0:
			c, ok := ctrlByte(e.base())
			if r = 0; ok && c >= 0x1b && c <= 0x1d && e.Mods&ModShift == 0 && e.base() >= '[' {
				r = rune(c)
			}
		}
	}
	switch e.Key {
	case "Enter":
		if r = '\r'; e.Mods&ModCtrl != 0 {
			r = '\n'
		}
	case "Tab":
		r = '\t'
	case "Backspace":
		if r = '\b'; e.Mods&ModCtrl != 0 {
			r = 0x7f
		}
	case "Escape":
		r = 0x1b
	}
	down := 1
	if e.Action == Release {
		down = 0
	}
	units := []rune{r}
	if r > 0xffff {
		units = []rune{0xd800 + (r-0x10000)>>10, 0xdc00 + (r-0x10000)&0x3ff}
	}
	var b []byte
	for _, u := range units {
		b = fmt.Appendf(b, "\x1b[%d;%d;%d;%d;%d;1_", vk, scan, u, down, state)
	}
	return b
}

// virtualKeys are the key codes of Windows for keys without a character.
var virtualKeys = map[string]int{
	"Backspace": 8, "Tab": 9, "Clear": 12, "Enter": 13, "Shift": 16, "Control": 17, "Alt": 18,
	"Pause": 19, "CapsLock": 20, "Escape": 27, " ": 32, "PageUp": 33, "PageDown": 34,
	"End": 35, "Home": 36, "ArrowLeft": 37, "ArrowUp": 38, "ArrowRight": 39, "ArrowDown": 40,
	"PrintScreen": 44, "Insert": 45, "Delete": 46, "Help": 47, "Meta": 91, "ContextMenu": 93,
	"F1": 112, "F2": 113, "F3": 114, "F4": 115, "F5": 116, "F6": 117, "F7": 118, "F8": 119,
	"F9": 120, "F10": 121, "F11": 122, "F12": 123, "NumLock": 144, "ScrollLock": 145,
}

// EncodeText returns what text sends that the user typed other than with a
// single key, like with an input method.
func (t *Terminal) EncodeText(s string) []byte { return []byte(s) }

// unsafe are the characters that pasted text must not have: they could
// control the program. It is xterm's list.
const unsafe = "\x00\x03\x04\x05\x08\x0f\x11\x12\x13\x15\x16\x17\x1a\x1b\x1c\x7f"

// EncodePaste returns what pasting text sends.
func (t *Terminal) EncodePaste(s string) []byte {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return '\r'
		case r < 0x80 && strings.IndexByte(unsafe, byte(r)) >= 0, r >= 0x80 && r < 0xa0:
			return ' '
		}
		return r
	}, s)
	if t.modes[modeBracketedPaste] {
		s = "\x1b[200~" + s + "\x1b[201~"
	}
	return []byte(s)
}

// BracketedPaste reports whether the program can tell pasted text from
// typed text.
func (t *Terminal) BracketedPaste() bool { return t.modes[modeBracketedPaste] }
