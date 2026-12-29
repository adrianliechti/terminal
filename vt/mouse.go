package vt

import (
	"fmt"
	"unicode/utf8"
)

// MouseTracking is what mouse events a program wants.
type MouseTracking uint8

const (
	MouseNone   MouseTracking = iota
	MouseX10                  // presses
	MouseNormal               // and releases
	MouseButton               // and movements with a button held
	MouseAny                  // and all others
)

type mouseEncoding uint8

const (
	mouseX10 mouseEncoding = iota
	mouseUTF8
	mouseSGR
	mouseURXVT
	mousePixels
)

// Button is a mouse button. The wheel counts as buttons, too.
type Button uint8

const (
	ButtonNone Button = iota
	ButtonLeft
	ButtonMiddle
	ButtonRight
	WheelUp
	WheelDown
	WheelLeft
	WheelRight
	ButtonBack
	ButtonForward
)

// MouseEvent is an event of the mouse over the screen.
type MouseEvent struct {
	Button Button // for a movement the one held
	Action Action // Repeat for a movement
	Mods   Mods
	// X and Y are the position in pixels.
	X, Y int
}

// Mouse returns which mouse events the program wants. Until it wants some,
// the mouse is for selecting text.
func (t *Terminal) Mouse() MouseTracking { return t.mouse }

// EncodeMouse returns what a mouse event sends to the program, nil for
// nothing.
func (t *Terminal) EncodeMouse(e MouseEvent) []byte {
	moved := e.Action == Repeat
	wheel := e.Button >= WheelUp && e.Button <= WheelRight
	switch t.mouse {
	case MouseNone:
		return nil
	case MouseX10:
		if e.Action != Press || e.Button < ButtonLeft || e.Button > ButtonRight {
			return nil
		}
	case MouseNormal:
		if moved {
			return nil
		}
	case MouseButton:
		if e.Button == ButtonNone {
			return nil
		}
	}
	if wheel && e.Action == Release {
		return nil
	}
	cw, ch := max(t.opts.CellWidth, 1), max(t.opts.CellHeight, 1)
	px, py := min(max(e.X, 0), t.cols*cw-1), min(max(e.Y, 0), t.rows*ch-1)
	x, y := px/cw, py/ch
	if moved && t.mouseCode != mousePixels && t.mouseCell == [2]int{x, y} {
		return nil
	}
	t.mouseCell = [2]int{x, y}

	sgr := t.mouseCode == mouseSGR || t.mouseCode == mousePixels
	var code int
	switch {
	case e.Button == ButtonNone, e.Action == Release && !sgr:
		code = 3
	case wheel:
		code = 64 + int(e.Button-WheelUp)
	case e.Button >= ButtonBack:
		code = 128 + int(e.Button-ButtonBack)
	default:
		code = int(e.Button - ButtonLeft)
	}
	if t.mouse != MouseX10 {
		code += int(e.Mods&ModShift)<<2 + int(e.Mods&ModAlt)<<2 + int(e.Mods&ModCtrl)<<2
	}
	if moved {
		code += 32
	}
	switch t.mouseCode {
	case mouseX10:
		if x > 222 || y > 222 {
			return nil
		}
		return []byte{0x1b, '[', 'M', byte(32 + code), byte(33 + x), byte(33 + y)}
	case mouseUTF8:
		b := utf8.AppendRune([]byte("\x1b[M"), rune(32+code))
		return utf8.AppendRune(utf8.AppendRune(b, rune(33+x)), rune(33+y))
	case mouseURXVT:
		return fmt.Appendf(nil, "\x1b[%d;%d;%dM", 32+code, x+1, y+1)
	case mousePixels:
		x, y = px, py
	}
	final := 'M'
	if e.Action == Release {
		final = 'm'
	}
	return fmt.Appendf(nil, "\x1b[<%d;%d;%d%c", code, x+1, y+1, final)
}

// EncodeWheel returns what scrolling by lines (up for a negative number)
// sends to a program on the alternate screen that does not know about the
// mouse: arrow keys. nil is for scrolling the terminal itself.
func (t *Terminal) EncodeWheel(lines int) []byte {
	if !t.AltScreen() || !t.modes[modeAltScroll] || t.mouse != MouseNone {
		return nil
	}
	key := "ArrowDown"
	if lines < 0 {
		key, lines = "ArrowUp", -lines
	}
	one := legacyKeys[key].encode(0, t.modes[modeCursorKeys])
	var b []byte
	for range min(lines, t.rows) {
		b = append(b, one...)
	}
	return b
}
