package vt

type mode uint8

const (
	modeNone mode = iota
	modeKAM
	modeInsert
	modeSRM
	modeNewLine

	modeCursorKeys
	modeColumns
	modeSlowScroll
	modeReverseColors
	modeOrigin
	modeWrap
	modeAutoRepeat
	modeMouseX10
	modeCursorBlink
	modeCursorVisible
	modeAllowColumns
	modeMoreFix
	modeKeepScreen
	modeReverseWrap
	modeAltScreen47
	modeKeypad
	modeBackarrow
	modeMargins
	modeMouseNormal
	modeMouseButton
	modeMouseAny
	modeFocus
	modeMouseUTF8
	modeMouseSGR
	modeAltScroll
	modeMouseURXVT
	modeMousePixels
	modeIgnoreNumLock
	modeMetaEscape
	modeAltEscape
	modeReverseWrapExtended
	modeAltScreen1047
	modeSaveCursor
	modeAltScreen1049
	modeBracketedPaste
	modeSynchronized
	modeGraphemes
	modeColorScheme
	modeInBandSize
	modeSixelNoScroll
	modeWin32Input

	modeCount
)

func init() {
	for i := range modeCount {
		if n := i.number(); n != 0 {
			decModes[n] = i
		}
	}
}

var decModes = map[int]mode{}

// number returns the DEC private number of a mode, 0 for an ANSI one.
func (m mode) number() int { return modeNumbers[m] }

var modeNumbers = [modeCount]int{
	modeCursorKeys:          1,
	modeColumns:             3,
	modeSlowScroll:          4,
	modeReverseColors:       5,
	modeOrigin:              6,
	modeWrap:                7,
	modeAutoRepeat:          8,
	modeMouseX10:            9,
	modeCursorBlink:         12,
	modeCursorVisible:       25,
	modeAllowColumns:        40,
	modeMoreFix:             41,
	modeReverseWrap:         45,
	modeAltScreen47:         47,
	modeKeypad:              66,
	modeBackarrow:           67,
	modeMargins:             69,
	modeSixelNoScroll:       80,
	modeKeepScreen:          95,
	modeMouseNormal:         1000,
	modeMouseButton:         1002,
	modeMouseAny:            1003,
	modeFocus:               1004,
	modeMouseUTF8:           1005,
	modeMouseSGR:            1006,
	modeAltScroll:           1007,
	modeMouseURXVT:          1015,
	modeMousePixels:         1016,
	modeIgnoreNumLock:       1035,
	modeMetaEscape:          1036,
	modeAltEscape:           1039,
	modeReverseWrapExtended: 1045,
	modeAltScreen1047:       1047,
	modeSaveCursor:          1048,
	modeAltScreen1049:       1049,
	modeBracketedPaste:      2004,
	modeSynchronized:        2026,
	modeGraphemes:           2027,
	modeColorScheme:         2031,
	modeInBandSize:          2048,
	modeWin32Input:          9001,
}

var defaultModes = [modeCount]bool{
	modeSRM:           true,
	modeWrap:          true,
	modeAutoRepeat:    true,
	modeCursorBlink:   true,
	modeCursorVisible: true,
	modeAltScroll:     true,
	modeIgnoreNumLock: true,
	modeMetaEscape:    true,
	modeGraphemes:     true,
}

func ansiMode(n int) mode {
	switch n {
	case 2:
		return modeKAM
	case 4:
		return modeInsert
	case 12:
		return modeSRM
	case 20:
		return modeNewLine
	}
	return modeNone
}

func (t *Terminal) setMode(m mode, on bool) {
	if m == modeNone {
		return
	}
	if m == modeColumns {
		t.columnMode(on)
		return
	}
	t.modes[m] = on
	switch m {
	case modeOrigin:
		t.setCursorPos(1, 1)
	case modeMargins:
		if !on {
			t.left, t.right = 0, t.cols-1
		}
	case modeAltScreen47, modeAltScreen1047, modeAltScreen1049:
		t.altScreenMode(m, on)
	case modeSaveCursor:
		if on {
			t.saveCursor()
		} else {
			t.restoreCursor()
		}
	case modeMouseX10, modeMouseNormal, modeMouseButton, modeMouseAny:
		t.mouse = MouseNone
		if on {
			t.mouse = map[mode]MouseTracking{
				modeMouseX10: MouseX10, modeMouseNormal: MouseNormal,
				modeMouseButton: MouseButton, modeMouseAny: MouseAny,
			}[m]
		}
	case modeMouseUTF8, modeMouseSGR, modeMouseURXVT, modeMousePixels:
		t.mouseCode = mouseX10
		if on {
			t.mouseCode = map[mode]mouseEncoding{
				modeMouseUTF8: mouseUTF8, modeMouseSGR: mouseSGR,
				modeMouseURXVT: mouseURXVT, modeMousePixels: mousePixels,
			}[m]
		}
	case modeInBandSize:
		if on {
			t.reportSize()
		}
	case modeReverseColors:
		t.colors.version++
	}
}

// reportMode is DECRQM.
func (t *Terminal) reportMode(n int, ansi bool) {
	m, prefix := decModes[n], "?"
	if ansi {
		m, prefix = ansiMode(n), ""
	}
	state := 0
	if m != modeNone {
		on := t.modes[m]
		switch m {
		case modeAltScreen47, modeAltScreen1047, modeAltScreen1049:
			on = t.AltScreen()
		}
		if state = 2; on {
			state = 1
		}
	}
	if ansi {
		switch n {
		case 1, 5, 7, 10, 11, 13, 14, 15, 16, 17, 18, 19:
			state = 4 // always off
		}
	}
	t.reply("\x1b[" + prefix + itoa(n) + ";" + itoa(state) + "$y")
}
