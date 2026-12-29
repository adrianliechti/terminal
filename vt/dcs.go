package vt

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// dcs executes a device control string.
func (t *Terminal) dcs(data []byte) {
	p := &t.parser
	if p.private != 0 {
		return
	}
	switch inter := p.intermediate(); {
	case inter == 0 && p.final == 'q':
		t.sixel(data)
	case inter == '$' && p.final == 'q':
		t.requestStatus(string(data))
	case inter == '+' && p.final == 'q':
		t.requestTermcap(string(data))
	}
}

// requestStatus is DECRQSS.
func (t *Terminal) requestStatus(what string) {
	answer := ""
	s := t.scr
	switch what {
	case "m":
		answer = s.cur.pen.sgrReport() + "m"
	case "r":
		answer = fmt.Sprintf("%d;%dr", t.top+1, t.bottom+1)
	case "s":
		if t.modes[modeMargins] {
			answer = fmt.Sprintf("%d;%ds", t.left+1, t.right+1)
		}
	case " q":
		n := 2 * int(t.shape)
		if !t.modes[modeCursorBlink] {
			n++
		}
		answer = itoa(n+1) + " q"
	case "\"q":
		n := 0
		if s.cur.pen.attr&protected != 0 {
			n = 1
		}
		answer = itoa(n) + "\"q"
	case "\"p":
		answer = "65;1\"p"
	case "t":
		answer = itoa(t.rows) + "t"
	case "$|":
		answer = itoa(t.cols) + "$|"
	case "*|":
		answer = itoa(t.rows) + "*|"
	case "*x":
		n := 2
		if s.attrStream {
			n = 1
		}
		answer = itoa(n) + "*x"
	case ">4m":
		answer = ">4;" + itoa(int(t.otherKeys)) + "m"
	}
	if answer == "" {
		t.reply("\x1bP0$r\x1b\\")
		return
	}
	t.reply("\x1bP1$r" + answer + "\x1b\\")
}

// termcap has what programs ask for that the terminfo entry of
// xterm-256color does not tell.
var termcap = map[string]string{
	"TN":     "xterm-256color",
	"Co":     "256",
	"colors": "256",
	"RGB":    "8",
	"Tc":     "",
	"Su":     "",
	"Smulx":  "\x1b[4:%p1%dm",
	"Setulc": "\x1b[58:2::%p1%{65536}%/%d:%p1%{256}%/%{255}%&%d:%p1%{255}%&%d%;m",
	"Ss":     "\x1b[%p1%d q",
	"Se":     "\x1b[0 q",
	"Ms":     "\x1b]52;%p1%s;%p2%s\a",
	"Sync":   "\x1b[?2026%?%p1%{1}%-%tl%eh%;",
	"smxx":   "\x1b[9m",
	"rmxx":   "\x1b[29m",
	"BE":     "\x1b[?2004h",
	"BD":     "\x1b[?2004l",
	"fe":     "\x1b[?1004h",
	"fd":     "\x1b[?1004l",
}

// requestTermcap is XTGETTCAP.
func (t *Terminal) requestTermcap(names string) {
	for _, name := range strings.Split(names, ";") {
		key, err := hex.DecodeString(name)
		if err != nil || len(key) == 0 {
			continue
		}
		name = strings.ToUpper(name)
		value, ok := termcap[string(key)]
		switch {
		case !ok:
			t.reply("\x1bP0+r" + name + "\x1b\\")
		case value == "":
			t.reply("\x1bP1+r" + name + "\x1b\\")
		default:
			t.reply("\x1bP1+r" + name + "=" + strings.ToUpper(hex.EncodeToString([]byte(value))) + "\x1b\\")
		}
	}
}
