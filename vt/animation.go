package vt

import (
	"errors"
	"image"
	"time"
)

// addFrame adds or changes a frame of an animation (a=f).
func (t *Terminal) addFrame(l *loading, r graphicsReply) graphicsReply {
	s := &t.scr.images
	m := l.target
	if s.images[m.id] != m { // replaced in the meantime
		r.fail(errNoImage)
		return r
	}
	pix, size, err := t.decodeImage(&l.cmd, l.data, true)
	if err != nil {
		r.fail(err)
		return r
	}
	if size.X > m.size.X || size.Y > m.size.Y {
		r.message = "EINVAL: frame dimensions exceed image"
		return r
	}
	gap := l.cmd.get('z')
	n := l.cmd.get('r')
	if n == 0 || n > len(m.frames) {
		// A new frame, on top of another one or a color.
		n = len(m.frames) + 1
		r.frame = uint32(n)
		base := l.cmd.get('c')
		if base > len(m.frames) {
			r.message = "EINVAL: base frame not found"
			return r
		}
		bytes := 4 * int64(m.size.X) * int64(m.size.Y)
		if !t.makeRoom(bytes, m) {
			r.message = "ENOSPC: animation frame storage full"
			return r
		}
		canvas := make([]byte, bytes)
		if base > 0 {
			copy(canvas, m.frames[base-1].pix)
		} else if bg := uint32(l.cmd.get('Y')); bg != 0 {
			for i := 0; i < len(canvas); i += 4 {
				canvas[i], canvas[i+1], canvas[i+2], canvas[i+3] = byte(bg>>24), byte(bg>>16), byte(bg>>8), byte(bg)
			}
		}
		if gap == 0 {
			gap = defaultGap
		}
		m.frames = append(m.frames, frame{canvas, max(gap, 0)})
		s.bytes += bytes
	} else {
		r.frame = uint32(n)
		if gap != 0 {
			m.frames[n-1].gap = max(gap, 0)
		}
	}
	src := &image.NRGBA{Pix: pix, Stride: 4 * size.X, Rect: image.Rectangle{Max: size}}
	at := image.Pt(l.cmd.get('x'), l.cmd.get('y'))
	composePix(m.frame(n-1), src.Rect.Add(at), src, image.Point{}, l.cmd.get('X') == 1)
	if n-1 == m.current {
		t.showFrame(m, m.current)
	}
	return r
}

// showFrame makes i the frame that shows.
func (t *Terminal) showFrame(m *Image, i int) {
	m.current = i
	m.shown = time.Time{}
	m.version = imageVersions.Add(1)
	t.imagesChanged()
}

// composePix draws the part of src that begins at p into the rectangle r of
// dst.
func composePix(dst *image.NRGBA, r image.Rectangle, src *image.NRGBA, p image.Point, overwrite bool) {
	orig := r.Min
	r = r.Intersect(dst.Rect)
	p = p.Add(r.Min.Sub(orig))
	n := 4 * r.Dx()
	for y := range r.Dy() {
		d := dst.Pix[dst.PixOffset(r.Min.X, r.Min.Y+y):][:n]
		s := src.Pix[src.PixOffset(p.X, p.Y+y):][:n]
		if overwrite {
			copy(d, s)
			continue
		}
		for i := 0; i < n; i += 4 {
			blend(d[i:i+4:i+4], s[i:i+4:i+4])
		}
	}
}

// blend draws a pixel with straight alpha over another.
func blend(d, s []byte) {
	sa, da := uint32(s[3]), uint32(d[3])
	switch {
	case sa == 0:
		return
	case sa == 0xff || da == 0:
		copy(d, s)
		return
	}
	rest := da * (255 - sa) // of 255*255
	a := sa*255 + rest
	for i := range 3 {
		d[i] = uint8((uint32(s[i])*sa*255 + uint32(d[i])*rest + a/2) / a)
	}
	d[3] = uint8((a + 127) / 255)
}

// animate controls an animation (a=a). Only errors have an answer.
func (t *Terminal) animate(cmd *graphicsCommand, r graphicsReply) graphicsReply {
	if r.id == 0 && r.number == 0 {
		return r
	}
	m := t.scr.images.find(r.id, r.number)
	if m == nil {
		r.fail(errNoImage)
		return r
	}
	if n, gap := cmd.get('r'), cmd.get('z'); n > 0 && n <= len(m.frames) && gap != 0 {
		m.frames[n-1].gap = max(gap, 0)
	}
	if n := cmd.get('c'); n > 0 && n <= len(m.frames) && n-1 != m.current {
		t.showFrame(m, n-1)
	}
	if n := cmd.get('s'); n >= 1 && n <= 3 {
		state := uint8(n - 1)
		if m.state == animStopped {
			m.shown = time.Time{}
		}
		m.state, m.loop = state, 0
	}
	if n := cmd.get('v'); n > 0 {
		m.loops = n - 1
	}
	return graphicsReply{}
}

// composeFrames draws a part of a frame onto another one (a=c).
func (t *Terminal) composeFrames(cmd *graphicsCommand, r graphicsReply) graphicsReply {
	if r.id == 0 && r.number == 0 {
		return r
	}
	m := t.scr.images.find(r.id, r.number)
	if m == nil {
		r.fail(errNoImage)
		return r
	}
	r.id = m.id
	from, to := cmd.get('r'), cmd.get('c')
	if from < 1 || from > len(m.frames) {
		r.fail(errors.New("ENOENT: source frame not found"))
		return r
	}
	if to < 1 || to > len(m.frames) {
		r.fail(errors.New("ENOENT: destination frame not found"))
		return r
	}
	size := m.size
	if w := cmd.get('w'); w > 0 {
		size.X = w
	}
	if h := cmd.get('h'); h > 0 {
		size.Y = h
	}
	dst := image.Rectangle{Max: size}.Add(image.Pt(cmd.get('x'), cmd.get('y')))
	src := image.Rectangle{Max: size}.Add(image.Pt(cmd.get('X'), cmd.get('Y')))
	bounds := image.Rectangle{Max: m.size}
	switch {
	case !dst.In(bounds):
		r.message = "EINVAL: destination rectangle out of bounds"
		return r
	case !src.In(bounds):
		r.message = "EINVAL: source rectangle out of bounds"
		return r
	case from == to && src.Overlaps(dst):
		r.message = "EINVAL: source and destination rectangles overlap"
		return r
	}
	composePix(m.frame(to-1), dst, m.frame(from-1), src.Min, cmd.get('C') != 0)
	if to-1 == m.current {
		t.showFrame(m, m.current)
	}
	return r
}

// deleteFrame deletes a frame of an animation (d=f).
func (t *Terminal) deleteFrame(m *Image, n int, free bool) {
	if m == nil {
		return
	}
	if len(m.frames) == 1 {
		if free {
			t.dropImage(m)
		}
		return
	}
	i := max(min(n, len(m.frames)), 1) - 1
	m.frames = append(m.frames[:i:i], m.frames[i+1:]...)
	t.scr.images.bytes -= 4 * int64(m.size.X) * int64(m.size.Y)
	switch {
	case m.current >= len(m.frames):
		t.showFrame(m, len(m.frames)-1)
	case i == m.current:
		t.showFrame(m, i)
	case i < m.current:
		m.current--
	}
}

// Animate moves the animations on. It returns when to do so again, 0 for
// never as long as the program does not change them.
func (t *Terminal) Animate(now time.Time) (next time.Duration) {
	s := &t.scr.images
	for _, m := range s.images {
		if m.state == animStopped || len(m.frames) < 2 || m.loops > 0 && m.loop >= m.loops || !s.used(m) {
			continue
		}
		total := 0
		for _, f := range m.frames {
			total += f.gap
		}
		if total == 0 {
			continue
		}
		if m.shown.IsZero() || m.shown.After(now) {
			m.shown = now
		}
		gap := func() time.Duration { return time.Duration(m.frames[m.current].gap) * time.Millisecond }
		if now.Sub(m.shown) >= gap() && t.nextFrame(m) {
			m.shown = now
		}
		if wait := m.shown.Add(gap()).Sub(now); wait > 0 && (next == 0 || wait < next) {
			next = wait
		}
	}
	return next
}

// nextFrame shows the next frame there is, unless the animation is over.
func (t *Terminal) nextFrame(m *Image) bool {
	i := m.current
	for {
		if i = (i + 1) % len(m.frames); i == 0 {
			if m.state == animLoading {
				return false
			}
			if m.loop++; m.loops > 0 && m.loop >= m.loops {
				return false
			}
		}
		if m.frames[i].gap != 0 {
			t.showFrame(m, i)
			return true
		}
	}
}
