package vt

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxTitleLen = 1024
	maxURLLen   = 4096
)

// osc executes an operating system command. st is the terminator that an
// answer has to end with, too.
func (t *Terminal) osc(p []byte, st string) {
	key, rest, more := bytes.Cut(p, []byte(";"))
	num, err := strconv.Atoi(string(key))
	if err != nil {
		return
	}
	if num == 1337 {
		t.iterm(rest)
		return
	}
	arg := string(rest)
	switch num {
	case 0, 2:
		if !utf8.ValidString(arg) {
			return
		}
		t.setTitle(plain(clip(arg, maxTitleLen)))
	case 4, 104:
		t.paletteColors(num == 104, arg, more, st)
	case 7:
		t.directory(arg)
	case 8:
		t.hyperlink(arg)
	case 9:
		t.osc9(arg)
	case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		t.dynamicColors(num-10, arg, st)
	case 21:
		t.kittyColors(arg, st)
	case 110, 111, 112, 113, 114, 115, 116, 117, 118, 119:
		if i := num - 110; i < dynCount {
			t.colors.dynamic[i] = nil
			t.colors.version++
		}
	case 52:
		t.clipboard(arg, st)
	case 133:
		t.shellMark(arg)
	case 777:
		if arg, ok := strings.CutPrefix(arg, "notify;"); ok {
			title, body, _ := strings.Cut(arg, ";")
			t.notify(title, body)
		}
	}
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// plain removes control characters.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r >= 0x7f && r < 0xa0 {
			return -1
		}
		return r
	}, s)
}

func (t *Terminal) notify(title, body string) {
	if t.Handler.Notify != nil && (title != "" || body != "") {
		t.Handler.Notify(plain(clip(title, maxTitleLen)), clip(body, maxURLLen))
	}
}

func (t *Terminal) directory(dir string) {
	if t.Handler.Directory != nil && len(dir) <= maxURLLen {
		t.Handler.Directory(dir)
	}
}

// osc9 is a notification, or one of ConEmu's extensions.
func (t *Terminal) osc9(arg string) {
	kind, rest, more := strings.Cut(arg, ";")
	switch kind {
	case "4":
		if t.setProgress(rest) {
			return
		}
	case "9":
		if more {
			t.directory(strings.Trim(rest, `"`))
			return
		}
	case "12":
		if !more {
			t.shellMark("A")
			return
		}
	case "1", "2", "3", "5", "6", "7", "8", "10", "11":
		if more {
			return // the ones nobody uses
		}
	}
	t.notify("", arg)
}

func (t *Terminal) setProgress(arg string) bool {
	state, percent, _ := strings.Cut(arg, ";")
	n, err := strconv.Atoi(state)
	if err != nil || n < 0 || n > int(ProgressPaused) {
		return false
	}
	p := Progress{State: ProgressState(n), Percent: -1}
	percent, _, _ = strings.Cut(percent, ";")
	if v, err := strconv.Atoi(percent); err == nil && v >= 0 {
		p.Percent = min(v, 100)
	} else if p.State == ProgressNormal {
		p.Percent = 0
	}
	if p.State == ProgressNone || p.State == ProgressIndeterminate {
		p.Percent = -1
	}
	if t.Handler.Progress != nil {
		t.Handler.Progress(p)
	}
	return true
}

func (t *Terminal) iterm(p []byte) {
	key, value, _ := strings.Cut(string(p), "=")
	switch key {
	case "CurrentDir":
		if value != "" {
			t.directory(value)
		}
	case "Copy":
		if value, ok := strings.CutPrefix(value, ":"); ok {
			t.copyBase64(value)
		}
	case "File":
		t.itermImage(value)
	}
}

func (t *Terminal) hyperlink(arg string) {
	params, uri, ok := strings.Cut(arg, ";")
	if !ok {
		return
	}
	p := &t.scr.cur.pen
	p.link = nil
	if uri != "" && len(uri) <= maxURLLen && utf8.ValidString(uri) {
		id := ""
		for _, kv := range strings.Split(params, ":") {
			if v, ok := strings.CutPrefix(kv, "id="); ok {
				id = v
			}
		}
		p.link = &Link{ID: clip(id, 256), URI: plain(uri)}
	}
	t.updateExtra()
}

// SameLink reports whether two cells belong to the same hyperlink.
func SameLink(a, b *Link) bool {
	return a == b || a != nil && b != nil && a.ID != "" && *a == *b
}

// special is where the OSC 4 numbers of OSC 5 colors begin.
const special = 256

func (t *Terminal) paletteColors(reset bool, arg string, more bool, st string) {
	if reset {
		if !more || arg == "" {
			t.colors.resetPalette()
			return
		}
		for _, s := range strings.Split(arg, ";") {
			if i, err := strconv.Atoi(s); err == nil && i >= 0 && i < special {
				t.colors.unset(uint8(i))
			}
		}
		return
	}
	parts := strings.Split(arg, ";")
	for ; len(parts) >= 2; parts = parts[2:] {
		i, err := strconv.Atoi(parts[0])
		if err != nil || i < 0 || i >= special {
			continue
		}
		if parts[1] == "?" {
			t.reply("\x1b]4;" + itoa(i) + ";" + t.colors.palette[i].spec() + st)
		} else if c, ok := ParseColor(parts[1]); ok {
			t.colors.set(uint8(i), c)
		}
	}
}

func (t *Terminal) dynamicColors(i int, arg, st string) {
	for _, s := range strings.Split(arg, ";") {
		if i < dynCount {
			if s == "?" {
				t.reply("\x1b]" + itoa(i+10) + ";" + t.colors.dyn(i).spec() + st)
			} else if c, ok := ParseColor(s); ok {
				t.colors.dynamic[i] = &c
				t.colors.version++
			}
		}
		i++
	}
}

// kittyColors is https://sw.kovidgoyal.net/kitty/color-stack/ (OSC 21).
func (t *Terminal) kittyColors(arg, st string) {
	names := map[string]int{
		"foreground": dynForeground, "background": dynBackground,
		"cursor": dynCursor, "selection_background": dynHighlight,
	}
	// A program may not choose what the terminal types, only names come back.
	isName := func(s string) bool {
		return s != "" && len(s) < 40 && strings.Trim(s, "abcdefghijklmnopqrstuvwxyz_0123456789") == ""
	}
	var answer strings.Builder
	for _, kv := range strings.Split(arg, ";") {
		key, value, hasValue := strings.Cut(kv, "=")
		key = strings.TrimSpace(key)
		dyn, isDyn := names[key]
		i, err := strconv.Atoi(key)
		isPalette := err == nil && i >= 0 && i < 256
		switch {
		case strings.TrimSpace(value) == "?":
			if !isName(key) {
				continue
			}
			answer.WriteString(";" + key + "=")
			if isDyn {
				answer.WriteString(shortSpec(t.colors.dyn(dyn)))
			} else if isPalette {
				answer.WriteString(shortSpec(t.colors.palette[i]))
			} else {
				answer.WriteString("?")
			}
		case !hasValue || strings.TrimSpace(value) == "":
			if isDyn {
				t.colors.dynamic[dyn] = nil
				t.colors.version++
			} else if isPalette {
				t.colors.unset(uint8(i))
			}
		default:
			c, ok := ParseColor(value)
			if ok && isDyn {
				t.colors.dynamic[dyn] = &c
				t.colors.version++
			} else if ok && isPalette {
				t.colors.set(uint8(i), c)
			}
		}
	}
	if answer.Len() > 0 {
		t.reply("\x1b]21" + answer.String() + st)
	}
}

func shortSpec(c RGB) string {
	return "rgb:" + hex.EncodeToString([]byte{c.R}) + "/" +
		hex.EncodeToString([]byte{c.G}) + "/" + hex.EncodeToString([]byte{c.B})
}

func decodeBase64(s string) ([]byte, bool) {
	// Some programs leave out the padding, some break the lines.
	s = strings.TrimRight(strings.NewReplacer("\n", "", "\r", "", " ", "").Replace(s), "=")
	p, err := base64.RawStdEncoding.DecodeString(s)
	return p, err == nil
}

func (t *Terminal) copyBase64(s string) {
	if p, ok := decodeBase64(s); ok && t.Handler.SetClipboard != nil {
		t.Handler.SetClipboard(strings.ToValidUTF8(string(p), "\ufffd"))
	}
}

func (t *Terminal) clipboard(arg, st string) {
	kind, data, ok := strings.Cut(arg, ";")
	if !ok {
		return
	}
	if data != "?" {
		if data != "" {
			t.copyBase64(data)
		}
		return
	}
	if t.Handler.Clipboard == nil {
		return
	}
	if kind == "" {
		kind = "c"
	}
	kind = clip(plain(kind), 8)
	t.Handler.Clipboard(func(text string) []byte {
		return []byte("\x1b]52;" + kind + ";" + base64.StdEncoding.EncodeToString([]byte(text)) + st)
	})
}

// semantic is what the shell currently prints, by its OSC 133 marks.
type semantic uint8

const (
	semanticOutput semantic = iota
	semanticPrompt
	semanticInput
)

// promptRedraw is what a shell draws anew after a resize.
type promptRedraw uint8

const (
	redrawAll promptRedraw = iota
	redrawLast
	redrawNone
)

// shellMark is one of the marks of semantic prompts,
// https://gitlab.freedesktop.org/Per_Bothner/specifications/blob/master/proposals/semantic-prompts.md
func (t *Terminal) shellMark(arg string) {
	kind, rest, _ := strings.Cut(arg, ";")
	s := t.scr
	c := &s.cur
	switch kind {
	case "L", "A", "N":
		left := t.left
		if c.x < t.left {
			left = 0
		}
		if c.x != left {
			t.carriageReturn()
			t.index()
		}
		if kind == "L" {
			return
		}
		if c.y > 0 && c.x == 0 {
			t.unwrap(c.y - 1)
		}
		fallthrough
	case "P":
		mark := MarkPrompt
		for _, opt := range strings.Split(rest, ";") {
			switch opt {
			case "k=c", "k=s":
				mark = MarkContinuation
			case "k=r":
				mark = 0
			case "redraw=0":
				t.redraw = redrawNone
			case "redraw=1":
				t.redraw = redrawAll
			case "redraw=last":
				t.redraw = redrawLast
			}
		}
		s.semantic, s.clearEOL = semanticPrompt, false
		r := t.row()
		if mark == 0 || mark == MarkContinuation && r.Mark&MarkPrompt != 0 {
			return
		}
		r.Mark = r.Mark&^(MarkPrompt|MarkContinuation|MarkOutput) | mark
		if mark == MarkPrompt {
			r.Mark &^= MarkSuccess | MarkFailure
			s.prompt = t.Top() + int64(c.y) + 1
		}
	case "B":
		s.semantic, s.clearEOL = semanticInput, false
	case "I":
		s.semantic, s.clearEOL = semanticInput, true
	case "C":
		s.semantic, s.clearEOL = semanticOutput, false
		if r := t.row(); c.x == 0 {
			// The line only counted as a continuation of the prompt.
			r.Mark = r.Mark&^(MarkPrompt|MarkContinuation) | MarkOutput
		}
	case "D":
		s.semantic, s.clearEOL = semanticOutput, false
		code, _, _ := strings.Cut(rest, ";")
		n, err := strconv.Atoi(code)
		if s.prompt > 0 {
			if r := t.Line(s.prompt - 1); r != nil && err == nil {
				if n == 0 {
					r.Mark = r.Mark&^MarkFailure | MarkSuccess
				} else {
					r.Mark = r.Mark&^MarkSuccess | MarkFailure
				}
			}
			s.prompt = 0
			if t.Handler.Command != nil {
				t.Handler.Command(n)
			}
		}
	}
}

// AtPrompt reports whether the shell waits for a command, as far as it
// says so.
func (t *Terminal) AtPrompt() bool {
	return !t.AltScreen() && (t.row().Mark&(MarkPrompt|MarkContinuation) != 0 || t.scr.semantic != semanticOutput)
}
