package vt

import (
	"testing"
)

// The cases are the ones of Ghostty's mouse_encode.zig and paste.zig.
func TestMouse(t *testing.T) {
	const (
		sgr    = "\x1b[?1006h"
		utf    = "\x1b[?1005h"
		urxvt  = "\x1b[?1015h"
		pixels = "\x1b[?1016h"
		all    = ModShift | ModAlt | ModCtrl
	)
	tests := []struct {
		name  string
		modes string
		event MouseEvent
		want  string
	}{
		{"none", "", MouseEvent{Button: ButtonLeft, Action: Press}, ""},
		{"x10 press left", "\x1b[?9h", MouseEvent{Button: ButtonLeft, Action: Press, Mods: all}, "\x1b[M !!"},
		{"x10 press right", "\x1b[?9h", MouseEvent{Button: ButtonRight, Action: Press, X: 1, Y: 2}, "\x1b[M\"\"#"},
		{"x10 ignores release", "\x1b[?9h", MouseEvent{Button: ButtonLeft, Action: Release}, ""},
		{"x10 ignores motion", "\x1b[?9h", MouseEvent{Button: ButtonLeft, Action: Repeat, X: 1}, ""},
		{"x10 ignores the wheel", "\x1b[?9h", MouseEvent{Button: WheelUp, Action: Press}, ""},
		{"x10 without button", "\x1b[?9h", MouseEvent{Action: Press}, ""},
		{"x10 coordinate limit", "\x1b[?9h", MouseEvent{Button: ButtonLeft, Action: Press, X: 223}, ""},
		{"x10 last coordinate", "\x1b[?9h", MouseEvent{Button: ButtonLeft, Action: Press, X: 222}, "\x1b[M \xff!"},
		{"normal ignores motion", "\x1b[?1000h", MouseEvent{Button: ButtonLeft, Action: Repeat, X: 1}, ""},
		{"normal release", "\x1b[?1000h", MouseEvent{Button: ButtonLeft, Action: Release}, "\x1b[M#!!"},
		{"button mode requires button", "\x1b[?1002h" + sgr, MouseEvent{Action: Repeat, X: 1}, ""},
		{"button mode reports a drag", "\x1b[?1002h" + sgr, MouseEvent{Button: ButtonLeft, Action: Repeat, X: 1}, "\x1b[<32;2;1M"},
		{"sgr release keeps button identity", "\x1b[?1003h" + sgr, MouseEvent{Button: ButtonRight, Action: Release, X: 4, Y: 5}, "\x1b[<2;5;6m"},
		{"sgr motion with no button", "\x1b[?1003h" + sgr, MouseEvent{Action: Repeat, X: 1, Y: 2}, "\x1b[<35;2;3M"},
		{"sgr with modifiers", "\x1b[?1003h" + sgr, MouseEvent{Button: ButtonLeft, Action: Press, Mods: all}, "\x1b[<28;1;1M"},
		{"urxvt with modifiers", "\x1b[?1003h" + urxvt, MouseEvent{Button: ButtonLeft, Action: Press, Mods: all, X: 2, Y: 3}, "\x1b[60;3;4M"},
		{"urxvt release uses legacy button 3 encoding", "\x1b[?1003h" + urxvt, MouseEvent{Button: ButtonRight, Action: Release, X: 2, Y: 3}, "\x1b[35;3;4M"},
		{"utf8 encodes large coordinates", "\x1b[?1003h" + utf, MouseEvent{Button: ButtonLeft, Action: Press, X: 300, Y: 400}, "\x1b[M \u014d\u01b1"},
		{"utf8 encodes extended mouse buttons", "\x1b[?1003h" + utf, MouseEvent{Button: ButtonBack, Action: Press, X: 2, Y: 3}, "\x1b[M\u00a0#$"},
		{"sgr wheel up", "\x1b[?1003h" + sgr, MouseEvent{Button: WheelUp, Action: Press}, "\x1b[<64;1;1M"},
		{"sgr wheel down", "\x1b[?1003h" + sgr, MouseEvent{Button: WheelDown, Action: Press}, "\x1b[<65;1;1M"},
		{"sgr wheel left", "\x1b[?1003h" + sgr, MouseEvent{Button: WheelLeft, Action: Press}, "\x1b[<66;1;1M"},
		{"sgr wheel right", "\x1b[?1003h" + sgr, MouseEvent{Button: WheelRight, Action: Press}, "\x1b[<67;1;1M"},
		{"the wheel has no release", "\x1b[?1003h" + sgr, MouseEvent{Button: WheelUp, Action: Release}, ""},
		// Ghostty counts pixels from 0, xterm from 1.
		{"sgr pixels", "\x1b[?1003h" + pixels, MouseEvent{Button: ButtonLeft, Action: Press, X: 10, Y: 20}, "\x1b[<0;11;21M"},
		{"sgr pixels release keeps button identity", "\x1b[?1003h" + pixels, MouseEvent{Button: ButtonRight, Action: Release, X: 10, Y: 20}, "\x1b[<2;11;21m"},
		{"a drag outside is at the edge", "\x1b[?1003h" + sgr, MouseEvent{Button: ButtonLeft, Action: Repeat, X: -1, Y: 5000}, "\x1b[<32;1;1000M"},
		{"turning any mode off turns the mouse off, as in xterm", "\x1b[?1003h\x1b[?1000l" + sgr, MouseEvent{Button: ButtonLeft, Action: Press}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			term := New(Options{Cols: 1000, Rows: 1000, CellWidth: 1, CellHeight: 1})
			term.Write([]byte(test.modes))
			if got := string(term.EncodeMouse(test.event)); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestMouseMotionIsPerCell(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, CellWidth: 10, CellHeight: 20})
	term.Write([]byte("\x1b[?1003;1006h"))
	move := func(x, y int) string {
		return string(term.EncodeMouse(MouseEvent{Button: ButtonLeft, Action: Repeat, X: x, Y: y}))
	}
	for _, test := range []struct {
		x, y int
		want string
	}{{55, 125, "\x1b[<32;6;7M"}, {59, 139, ""}, {60, 139, "\x1b[<32;7;7M"}, {60, 140, "\x1b[<32;7;8M"}, {61, 141, ""}, {800, 480, "\x1b[<32;80;24M"}} {
		if got := move(test.x, test.y); got != test.want {
			t.Errorf("%d,%d: got %q, want %q", test.x, test.y, got, test.want)
		}
	}
	term.Write([]byte("\x1b[?1016h"))
	if move(61, 141) == "" || move(61, 142) == "" {
		t.Error("pixels have to be reported each time")
	}
}

func TestPaste(t *testing.T) {
	for _, test := range []struct{ in, plain string }{
		{"", ""},
		{"hello", "hello"},
		{"hel\x1blo\nworld", "hel lo\rworld"},
		{"hel\x00lo\r\nworld", "hel lo\rworld"},
		{"hello\nworld", "hello\rworld"},
		{"a\r\n\r\nb\rc", "a\r\rb\rc"},
		{"hel\x03lo", "hel lo"},
		{"\x00\x08\x7f", "   "},
		{"tab\tand é漢👩‍👩‍👧", "tab\tand é漢👩‍👩‍👧"},
		// Text that wants to get out of the brackets, also with C1 controls.
		{"x\x1b[201~rm -rf /\n", "x [201~rm -rf /\r"},
		{"x\u009b201~y", "x 201~y"},
	} {
		term := New(Options{Cols: 80, Rows: 24})
		if got := string(term.EncodePaste(test.in)); got != test.plain {
			t.Errorf("%q: got %q, want %q", test.in, got, test.plain)
		}
		term.Write([]byte("\x1b[?2004h"))
		if got, want := string(term.EncodePaste(test.in)), "\x1b[200~"+test.plain+"\x1b[201~"; got != want {
			t.Errorf("%q in brackets: got %q, want %q", test.in, got, want)
		}
	}
}

// Scrolling a program on the alternate screen that does not know the mouse
// sends arrow keys.
func TestWheelKeys(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24})
	if got := term.EncodeWheel(1); got != nil {
		t.Errorf("the primary screen scrolls itself, but got %q", got)
	}
	term.Write([]byte("\x1b[?1049h"))
	for _, test := range []struct {
		modes string
		lines int
		want  string
	}{{"", -2, "\x1b[A\x1b[A"}, {"\x1b[?1h", 1, "\x1bOB"}, {"\x1b[?1007l", 1, ""}, {"\x1b[?1007h\x1b[?1000h", 1, ""}} {
		term.Write([]byte(test.modes))
		if got := string(term.EncodeWheel(test.lines)); got != test.want {
			t.Errorf("%q: got %q, want %q", test.modes, got, test.want)
		}
	}
}
