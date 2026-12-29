package pane

import (
	"cmp"
	"math"
	"sort"
	"time"

	"github.com/adrianliechti/terminal/render"
	"github.com/adrianliechti/terminal/vt"
)

const (
	frameTime   = 7 * time.Millisecond   // between two frames, at least
	blinkTime   = 530 * time.Millisecond // for the cursor to go or come
	flashTime   = 180 * time.Millisecond
	barTime     = 900 * time.Millisecond // the scroll bar stays that long
	barFade     = 250 * time.Millisecond
	syncTimeout = time.Second // for a synchronized update
)

// draw shows frames until the pane closes.
func (p *Pane) draw() {
	timer := time.NewTimer(time.Hour)
	var last time.Time
	for {
		select {
		case <-p.wake:
		case <-timer.C:
		case <-p.done:
			return
		}
		if wait := frameTime - time.Since(last); wait > 0 {
			time.Sleep(wait)
		}
		last = time.Now()
		next := p.frame(last)
		timer.Reset(next)
	}
}

// frame draws what there is now, and returns when something else changes by
// itself.
func (p *Pane) frame(now time.Time) (next time.Duration) {
	next = time.Hour
	soon := func(d time.Duration) { next = min(next, max(d, time.Millisecond)) }

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return next
	}
	if p.term.Synchronized() {
		if p.syncSince.IsZero() {
			p.syncSince = now
		}
		if left := syncTimeout - now.Sub(p.syncSince); left > 0 {
			p.report()
			p.mu.Unlock()
			return left
		}
		p.term.EndSynchronized()
	}
	p.syncSince = time.Time{}
	p.find(&next)
	p.report()
	if !p.size.Visible || p.size.Width <= 0 || p.client == nil {
		p.mu.Unlock()
		return next
	}
	if d := p.term.Animate(now); d > 0 {
		soon(d)
	}
	if d := p.reflect(now); d > 0 {
		soon(d)
	}

	s := render.State{
		Focused: p.size.Focused, BoldBright: p.config.BoldBright, Current: -1,
		Selected: p.selected, Preedit: p.preedit, Hover: p.hover.rows,
	}
	s.Top, s.Offset = p.origin()
	if p.size.Dim && p.config.Dim {
		s.Dim = 0.35
	}
	phase := now.Sub(p.blink)
	if c := p.term.Cursor(); c.Blink && c.Visible && s.Focused && s.Preedit == "" && !p.exited {
		s.CursorOff = phase/blinkTime%2 == 1
		soon(blinkTime - phase%blinkTime)
	}
	if blinks := p.blinks(s.Top); blinks {
		s.BlinkOff = phase/blinkTime%2 == 1
		soon(blinkTime - phase%blinkTime)
	}
	if d := now.Sub(p.flash); d < flashTime {
		s.Flash = 1 - float64(d)/float64(flashTime)
		soon(16 * time.Millisecond)
	}
	if p.config.Scrollbar && !p.term.AltScreen() {
		if p.barDrag || p.barHover {
			s.Scrollbar = 1.6
		} else if d := p.barUntil.Sub(now); d > -barFade {
			s.Scrollbar = min(1, 1+float64(d)/float64(barFade))
			if d > 0 {
				soon(d)
			} else {
				soon(16 * time.Millisecond)
			}
		}
	}
	if p.search != nil {
		p.visibleMatches(&s)
	}
	frame := p.view.Prepare(p.term, s)
	bounds := p.bounds()
	surface, c := p.target()
	view := p.view
	p.mu.Unlock()

	layers := view.Draw(frame)
	if surface != nil {
		if err := surface.Present(bounds, layers); err != nil {
			// The window is gone, or its device failed.
			p.mu.Lock()
			if p.surface == surface {
				p.surface = nil
				p.noNative = true
			}
			p.mu.Unlock()
			surface.Close()
			soon(16 * time.Millisecond)
		}
		return next
	}
	if c != nil {
		c.present(bounds.Size(), layers)
	}
	return next
}

// target returns where to draw to: a surface, or a client with a canvas.
func (p *Pane) target() (Surface, *client) {
	if p.size.Canvas || p.noNative || p.opts.Surface == nil {
		return nil, p.client
	}
	if p.surface == nil {
		s, err := p.opts.Surface(p.window)
		if err != nil {
			p.noNative = true
			return nil, p.client
		}
		p.surface = s
	}
	return p.surface, nil
}

// blinks reports whether some of the text that shows blinks.
func (p *Pane) blinks(top int64) bool {
	_, rows := p.term.Size()
	for n := top; n <= top+int64(rows); n++ {
		if r := p.term.Line(n); r != nil && r.Blinks() {
			return true
		}
	}
	return false
}

// visibleMatches adds what the search found to a frame.
func (p *Pane) visibleMatches(s *render.State) {
	cols, rows := p.term.Size()
	list := p.search.Matches
	end := s.Top + int64(rows) + 1
	i := sort.Search(len(list), func(i int) bool { return list[i].To.Line >= s.Top })
	for ; i < len(list) && list[i].From.Line < end; i++ {
		list[i].Rows(cols, func(line int64, from, to int) {
			if i == p.current {
				s.Current = len(s.Matches)
			}
			s.Matches = append(s.Matches, render.Range{Line: line, From: from, To: to})
		})
	}
}

// find goes on with the search, and tells the page what it found.
func (p *Pane) find(next *time.Duration) {
	if p.search == nil {
		return
	}
	var at vt.Match
	if p.current >= 0 && p.current < len(p.search.Matches) {
		at = p.search.Matches[p.current]
	} else {
		p.current = -1
	}
	done := p.search.Update(p.term, 20_000)
	if !done {
		*next = time.Millisecond
	}
	list := p.search.Matches
	if p.current >= 0 {
		// The same one can have another number now.
		i := sort.Search(len(list), func(i int) bool { return !list[i].From.Before(at.From) })
		p.current = min(i, len(list)-1)
	}
	if done && p.jump && len(list) > 0 {
		// Begin with the last one that shows, or else the one before.
		_, rows := p.term.Size()
		top, _ := p.origin()
		p.current = max(sort.Search(len(list), func(i int) bool { return list[i].From.Line >= top+int64(rows) })-1, 0)
		p.reveal(list[p.current].From.Line)
	}
	if done {
		p.jump = false
	}
}

// step goes to another match.
func (p *Pane) step(dir int) {
	if p.search == nil || len(p.search.Matches) == 0 {
		return
	}
	n := len(p.search.Matches)
	p.current = ((max(p.current, 0)+dir)%n + n) % n
	p.reveal(p.search.Matches[p.current].From.Line)
	p.redraw()
}

// state is what the page knows about the pane.
type state struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Dir      string `json:"dir"`
	Progress int    `json:"progress"` // -1 for one without percent
	Bar      string `json:"bar"`      // "", normal, error, paused or busy
	Matches  int    `json:"matches"`
	More     bool   `json:"more"`
	Current  int    `json:"current"` // from 1 on
	Cursor   string `json:"cursor"`  // of the mouse
	Selected bool   `json:"selected"`
	Exited   bool   `json:"exited"`
	Cols     int    `json:"cols"`
	Rows     int    `json:"rows"`
	Bells    int    `json:"bells"`
	Alt      bool   `json:"alt"`
	Light    bool   `json:"light"` // the background
	Color    string `json:"color"`
}

// mirror is the text that shows, for a page that wants to have it: screen
// readers do not see pictures.
type mirror struct {
	on   bool
	text string
	at   time.Time
}

// reflect sends the text if it changed, a few times a second. It returns when
// to look again.
func (p *Pane) reflect(now time.Time) time.Duration {
	const pause = 100 * time.Millisecond
	if !p.mirror.on {
		return 0
	}
	if wait := pause - now.Sub(p.mirror.at); wait > 0 {
		return wait
	}
	cols, rows := p.term.Size()
	top, _ := p.origin()
	text := p.term.Copy(vt.Point{Line: top}, vt.Point{Line: top + int64(rows) - 1, Col: cols}, false, true)
	if text != p.mirror.text {
		p.mirror.text, p.mirror.at = text, now
		p.client.send(map[string]any{"type": "screen", "text": text})
	}
	return 0
}

type caret struct {
	Type   string  `json:"type"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Height float64 `json:"height"`
}

// report tells the page what changed.
func (p *Pane) report() {
	if p.client == nil || p.opts.Remote && p.resized.IsZero() {
		return // a page with a program would tell it the wrong size
	}
	s := state{
		Type: "state", Title: p.title, Dir: p.dir, Exited: p.exited, Bells: p.bells, Alt: p.term.AltScreen(),
		Selected: p.hasSelection(), Current: p.current + 1, Progress: p.progress.Percent,
	}
	s.Cols, s.Rows = p.term.Size()
	s.Bar = [...]string{"", "normal", "error", "busy", "paused"}[p.progress.State]
	if p.search != nil {
		s.Matches, s.More = len(p.search.Matches), p.search.More
	}
	switch {
	case p.barHover || p.barDrag:
		s.Cursor = "default"
	case p.hover.uri != "":
		s.Cursor = "pointer"
	case p.term.Mouse() != vt.MouseNone && p.last.mods&vt.ModShift == 0:
		s.Cursor = "default"
	default:
		s.Cursor = "text"
	}
	bg := p.term.Colors().Background()
	s.Light, s.Color = bg.Light(), bg.String()
	if s != p.sent {
		p.sent = s
		p.client.send(s)
	}
	if !p.size.Focused {
		return
	}
	f, cur, o := p.view.Fonts(), p.term.Cursor(), p.view.Origin()
	top, offset := p.origin()
	ratio := cmp.Or(p.size.Ratio, 1)
	c := caret{
		Type: "caret", Height: float64(f.Height) / ratio,
		X: math.Round(float64(o.X+cur.Col*f.Width) / ratio),
		Y: math.Round(float64(o.Y+int(cur.Line-top)*f.Height-offset) / ratio),
	}
	if c != p.sentCaret {
		p.sentCaret = c
		p.client.send(c)
	}
}
