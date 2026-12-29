package pane

import (
	"math"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/adrianliechti/terminal/vt"
)

// openKey is held to open links.
var openKey = map[bool]vt.Mods{true: vt.ModSuper, false: vt.ModCtrl}[runtime.GOOS == "darwin"]

// typed sends input of the user.
func (p *Pane) typed(b []byte) {
	if len(b) == 0 {
		return
	}
	p.send(b)
	p.blink = time.Now()
	if p.selection.active && !p.selection.dragging {
		p.deselect()
	}
	if p.config.SnapOnInput && !p.follow {
		p.follow = true
		p.redraw()
	}
}

func (p *Pane) key(m *message) {
	e := vt.KeyEvent{
		Key: m.Key, Code: m.Code, VirtualKey: m.KeyCode, Mods: m.Mods, OnlyRight: m.OnlyRight, AltGraph: m.AltGraph,
	}
	if r, n := utf8.DecodeRuneInString(m.Base); n > 0 && n == len(m.Base) {
		e.Unshifted = r
	}
	switch m.Action {
	case "down":
		e.Action = vt.Press
	case "repeat":
		e.Action = vt.Repeat
	case "up":
		e.Action = vt.Release
	default:
		return
	}
	if p.exited {
		// The page starts it again, or closes the pane.
		if again := m.Key == "Enter"; m.Action == "down" && (again || m.Key == "d" && m.Mods&vt.ModCtrl != 0) {
			p.event(map[string]any{"type": "exitKey", "close": !again})
		}
		return
	}
	if m.Mods&vt.ModSuper != 0 && !p.term.KittyKeyboard() {
		return // shortcuts of the system and of the application
	}
	if runtime.GOOS != "darwin" && m.Key == "c" && m.Mods&^(vt.ModCapsLock|vt.ModNumLock) == vt.ModCtrl && e.Action != vt.Release && p.hasSelection() {
		// With something selected, this copies. The next one interrupts.
		p.copySelection()
		p.deselect()
		return
	}
	b := p.term.EncodeKey(e)
	if e.Action == vt.Release || strings.HasPrefix(m.Key, "Shift") || m.Key == "Control" || m.Key == "Alt" || m.Key == "Meta" || m.Key == "CapsLock" {
		// Programs can get these, but the user did not type something.
		p.send(b)
		return
	}
	if e.Key == "Enter" && p.term.AtPrompt() {
		p.running = time.Now()
	}
	p.typed(b)
}

const (
	largePaste = 5 << 10
	barWidth   = 14 // of the area where the mouse gets the scroll bar
)

// paste types text from the clipboard, after asking if it could do harm.
func (p *Pane) paste(text string, confirmed bool) {
	if text == "" || p.exited {
		return
	}
	if p.config.TrimPaste && !p.term.BracketedPaste() {
		text = strings.TrimRight(text, " \t\r\n")
	}
	if !confirmed {
		lines := strings.Count(strings.TrimRight(text, "\r\n"), "\n")
		several := p.config.WarnLines && lines > 0 && !p.term.BracketedPaste()
		large := p.config.WarnSize && len(text) > largePaste
		if several || large {
			p.event(map[string]any{"type": "confirmPaste", "text": text, "lines": lines + 1, "large": large && !several})
			return
		}
	}
	p.typed(p.term.EncodePaste(text))
	p.follow = p.follow || p.config.SnapOnInput
	p.redraw()
}

func (p *Pane) pasteClipboard() {
	if p.opts.Paste == nil {
		p.event(map[string]any{"type": "paste"})
		return
	}
	go func() {
		text, err := p.opts.Paste()
		if err != nil {
			return
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		if !p.closed {
			p.paste(text, false)
		}
	}()
}

// copySelection copies what is selected and reports whether there is
// something.
func (p *Pane) copySelection() bool {
	text := p.selectedText()
	if text == "" {
		return false
	}
	p.copyText(text)
	return true
}

func (p *Pane) mouse(m *message) {
	p.last = mouse{x: m.MouseX, y: m.MouseY, mods: m.Mods, in: m.Action != "leave"}
	button := map[int]vt.Button{0: vt.ButtonLeft, 1: vt.ButtonMiddle, 2: vt.ButtonRight, 3: vt.ButtonBack, 4: vt.ButtonForward}[m.Button]
	hover := p.barAt(m.MouseX, m.MouseY)
	if m.Action != "move" || m.Button >= 0 {
		hover = hover && p.barHover // no longer once a button is down
	}
	if hover != p.barHover {
		p.barHover = hover
		p.barUntil = time.Now().Add(barTime)
		p.redraw()
	}
	p.updateHover()
	track := p.term.Mouse() != vt.MouseNone && m.Mods&vt.ModShift == 0

	switch m.Action {
	case "down":
		if button == vt.ButtonLeft && p.barAt(m.MouseX, m.MouseY) {
			p.barStart(m.MouseY)
			return
		}
		if p.hover.uri != "" && button == vt.ButtonLeft {
			p.event(map[string]any{"type": "open", "uri": p.hover.uri})
			return
		}
		if track {
			p.press = button
			p.sendMouse(button, vt.Press, m)
			return
		}
		switch button {
		case vt.ButtonLeft:
			if m.Mods&vt.ModShift != 0 && p.selection.base[0] != nil && p.selection.alt == p.term.AltScreen() {
				p.selection.dragging = true
				p.selectTo(m.MouseX, m.MouseY)
				return
			}
			p.selectStart(m.MouseX, m.MouseY, m.Clicks, m.Mods&vt.ModAlt != 0)
		case vt.ButtonRight:
			if p.config.RightClick == "paste" {
				if p.copySelection() {
					p.deselect()
				} else {
					p.pasteClipboard()
				}
				return
			}
			p.event(map[string]any{
				"type": "menu", "selected": p.hasSelection(), "link": p.linkAt(m.MouseX, m.MouseY).uri,
			})
		case vt.ButtonMiddle:
			if runtime.GOOS == "linux" {
				p.pasteClipboard()
			}
		}
	case "move":
		switch {
		case p.barDrag:
			p.barMove(m.MouseY)
		case p.selection.dragging:
			p.selectTo(m.MouseX, m.MouseY)
			if m.MouseY < 0 || m.MouseY > p.size.Height {
				p.autoscroll()
			}
		case p.press != vt.ButtonNone:
			p.sendMouse(p.press, vt.Repeat, m)
		case track && m.Button < 0:
			p.sendMouse(vt.ButtonNone, vt.Repeat, m)
		}
	case "up", "cancel":
		if p.barDrag {
			p.barDrag = false
			p.barUntil = time.Now().Add(barTime)
			p.redraw()
			return
		}
		if p.selection.dragging {
			p.selection.dragging = false
			// Without a selection it stays the start of one, for a click
			// with Shift.
			if p.selection.active && p.config.CopyOnSelect && m.Action == "up" {
				p.copySelection()
			}
			return
		}
		if p.press != vt.ButtonNone {
			b := p.press
			p.press = vt.ButtonNone
			p.sendMouse(b, vt.Release, m)
		}
	}
}

// sendMouse tells the program about the mouse.
func (p *Pane) sendMouse(b vt.Button, a vt.Action, m *message) {
	at := p.device(m.MouseX, m.MouseY).Sub(p.view.Origin())
	cols, rows := p.term.Size()
	f := p.view.Fonts()
	x := min(max(at.X, 0), cols*f.Width-1)
	y := min(max(at.Y, 0), rows*f.Height-1)
	p.send(p.term.EncodeMouse(vt.MouseEvent{Button: b, Action: a, Mods: m.Mods &^ vt.ModSuper, X: x, Y: y}))
}

// wheel scrolls the text, or tells the program to.
func (p *Pane) wheel(m *message) {
	h := float64(p.view.Fonts().Height)
	unit := p.size.Ratio
	if m.Lines {
		unit = h
	}
	speed := p.config.Scroll
	if speed <= 0 {
		speed = 1
	}
	dy, dx := m.DY*unit*speed, m.DX*unit*speed
	// What is less than a line, or a pixel, waits for more.
	if p.velocity != 0 && math.Signbit(p.velocity) != math.Signbit(dy) {
		p.velocity = 0
	}
	track := p.term.Mouse() != vt.MouseNone && m.Mods&vt.ModShift == 0
	if !track && !p.term.AltScreen() {
		// A wheel with steps moves whole lines.
		step := 1.0
		if m.Lines {
			step = h
		}
		p.velocity += dy
		whole := math.Trunc(p.velocity/step+math.Copysign(1e-6, p.velocity)) * step
		p.velocity -= whole
		p.scrollBy(int(whole))
		return
	}
	p.velocity += dy
	lines := int(p.velocity / h)
	p.velocity -= float64(lines) * h
	if track {
		button := vt.WheelDown
		if lines < 0 {
			button, lines = vt.WheelUp, -lines
		}
		for range min(lines, 100) {
			p.sendMouse(button, vt.Press, m)
		}
		if n := int(dx / h); n != 0 && math.Abs(dx) > math.Abs(dy) {
			button = vt.WheelRight
			if n < 0 {
				button, n = vt.WheelLeft, -n
			}
			for range min(n, 100) {
				p.sendMouse(button, vt.Press, m)
			}
		}
		return
	}
	if lines != 0 {
		p.send(p.term.EncodeWheel(lines))
	}
}

// The scroll bar.

func (p *Pane) barAt(x, y float64) bool {
	_, rows := p.term.Size()
	return p.config.Scrollbar && !p.term.AltScreen() && p.term.End()-p.term.First() > int64(rows) &&
		p.selectionIdle() && x >= p.size.Width-barWidth && x < p.size.Width && y >= 0 && y < p.size.Height
}

func (p *Pane) selectionIdle() bool { return !p.selection.dragging && p.press == vt.ButtonNone }

// barStart holds the bar where the mouse is, or moves it there.
func (p *Pane) barStart(y float64) {
	p.barDrag = true
	total, rows, h := p.barSize()
	top, _ := p.origin()
	at := float64(top-p.term.First()) / max(total-rows, 1) * (p.size.Height - h)
	if p.barGrab = y - at; p.barGrab < 0 || p.barGrab > h {
		p.barGrab = h / 2
		p.barMove(y)
	}
	p.redraw()
}

func (p *Pane) barMove(y float64) {
	total, rows, h := p.barSize()
	share := (y - p.barGrab) / max(p.size.Height-h, 1)
	line := min(max(share, 0), 1) * (total - rows)
	whole := math.Floor(line)
	p.scrollTo(p.term.First()+int64(whole), int((line-whole)*float64(p.view.Fonts().Height)))
}

func (p *Pane) barSize() (total, rows, height float64) {
	_, r := p.term.Size()
	total, rows = float64(p.term.End()-p.term.First()), float64(r)
	return total, rows, max(p.size.Height*rows/max(total, 1), 1.5*barWidth)
}

func (p *Pane) startSearch(q vt.Query) {
	if q == p.query && p.search != nil {
		return
	}
	p.query, p.search, p.current = q, nil, -1
	if q.Text != "" {
		s, err := vt.NewSearch(q)
		if err != nil {
			p.event(map[string]any{"type": "badQuery", "message": err.Error()})
		} else {
			p.search, p.jump = s, true
		}
	}
	p.redraw()
}

// command does something that has a name.
func (p *Pane) command(m *message) {
	_, rows := p.term.Size()
	h := p.view.Fonts().Height
	switch m.Name {
	case "copy":
		if !p.copySelection() && m.Text != "" {
			// Ctrl+C without a selection is for the program.
			p.typed([]byte(m.Text))
		}
	case "copyText":
		p.copyText(m.Text)
	case "paste":
		p.pasteClipboard()
	case "allowPaste":
		p.answerPaste()
	case "denyPaste":
		p.answer = nil
	case "selectAll":
		p.selectAll()
	case "selectOutput":
		top, _ := p.origin()
		line := p.term.End() - 1
		if !p.follow {
			line = top
		}
		if from, to, ok := p.term.Output(line); ok {
			p.selectText(from, to)
			p.reveal(from.Line)
		}
	case "deselect":
		p.deselect()
	case "clear":
		p.deselect()
		p.follow = true
		if p.term.AltScreen() {
			return
		}
		p.term.ClearScrollback()
		// The shell draws its prompt again at the top.
		p.typed([]byte("\x0c"))
		p.redraw()
	case "reset":
		p.deselect()
		p.term.Reset()
		p.follow = true
		p.redraw()
	case "scroll":
		p.scrollBy(m.Dir * h)
	case "page":
		p.scrollBy(m.Dir * h * max(rows-1, 1))
	case "top":
		p.scrollTo(p.term.First(), 0)
	case "bottom":
		p.scrollTo(p.term.Top(), 0)
	case "prompt":
		top, _ := p.origin()
		if line, ok := p.term.Prompt(top, m.Dir); ok {
			p.scrollTo(line, 0)
		} else if m.Dir > 0 {
			p.scrollTo(p.term.Top(), 0)
		}
	case "match":
		p.step(m.Dir)
	case "zoom":
		if m.Dir == 0 {
			p.zoom = 1
		} else {
			size := p.config.Font.Size
			p.zoom = min(max(math.Round(size*p.zoom)+float64(m.Dir), 5), 120) / size
		}
		p.layout()
		p.redraw()
	}
}
