package vt

import (
	"bytes"
	"image"
	"image/draw"
	"image/gif"
	_ "image/jpeg" // for iTerm2's images
	"strconv"
	"strings"
)

// graphicsAttributes answers XTSMGRAPHICS, by which programs learn how large
// a sixel image can be.
func (t *Terminal) graphicsAttributes() {
	p := &t.parser
	item, action := p.arg(0), p.arg(1)
	switch {
	case item == 1 && (action == 1 || action == 4):
		t.reply("\x1b[?1;0;256S")
	case item == 2 && (action == 1 || action == 4):
		t.reply("\x1b[?2;0;" + itoa(t.cols*t.opts.CellWidth) + ";" + itoa(t.rows*t.opts.CellHeight) + "S")
	default:
		t.reply("\x1b[?" + itoa(item) + ";3;0S")
	}
}

// sixel shows an image in the format of DEC's terminals.
func (t *Terminal) sixel(data []byte) {
	if t.opts.ImageMemory < 0 {
		return
	}
	transparent := t.parser.arg(1) == 1
	m := decodeSixel(data, transparent, t.colors.Background(), t.opts.ImageMemory)
	if m == nil || t.checkSize(m.Rect.Max) != nil {
		return
	}
	t.showImage([]frame{{pix: m.Pix}}, m.Rect.Max, 0, 0, t.modes[modeSixelNoScroll], true)
}

// sixelColors are the first ones of a VT340.
var sixelColors = [16]RGB{
	{0, 0, 0}, {51, 51, 204}, {204, 33, 33}, {51, 204, 51},
	{204, 51, 204}, {51, 204, 204}, {204, 204, 51}, {135, 135, 135},
	{66, 66, 66}, {84, 84, 153}, {153, 66, 66}, {84, 153, 84},
	{153, 84, 153}, {84, 153, 153}, {153, 153, 84}, {204, 204, 204},
}

func decodeSixel(data []byte, transparent bool, bg RGB, memory int64) *image.NRGBA {
	var palette [256]RGB
	copy(palette[:], sixelColors[:])
	for i := 16; i < 256; i++ {
		palette[i] = (&Colors{}).initial(uint8(i))
	}

	// The size is only known at the end, so begin with what is enough for
	// most images and let it grow.
	var pix []byte
	var stride, height int // allocated
	var w, h int           // used
	grow := func(x, y int) bool {
		if x > maxImageSize || y > maxImageSize {
			return false
		}
		if x <= stride && y <= height {
			return true
		}
		ns, nh := stride, height
		if x > ns {
			ns = min(max(x, 2*stride, 256), maxImageSize)
		}
		if y > nh {
			nh = min(max(y, 2*height, 96), maxImageSize)
		}
		if 4*int64(ns)*int64(nh) > memory {
			// As wide as needed, and as high as possible.
			ns = max(x, stride)
			nh = int(min(int64(nh), memory/4/int64(ns)))
			if nh < y || nh < height {
				return false
			}
		}
		next := make([]byte, 4*ns*nh)
		for i := range h {
			copy(next[4*ns*i:], pix[4*stride*i:4*(stride*i+w)])
		}
		pix, stride, height = next, ns, nh
		return true
	}

	i := 0
	number := func() (n int, ok bool) {
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			n = min(n*10+int(data[i]-'0'), 1<<20)
			i++
			ok = true
		}
		return n, ok
	}
	numbers := func() (list []int) {
		for {
			n, _ := number()
			list = append(list, n)
			if i >= len(data) || data[i] != ';' {
				return list
			}
			i++
		}
	}
	x, y, color, repeat := 0, 0, palette[0], 1
	for i < len(data) {
		b := data[i]
		i++
		switch {
		case b >= '?' && b <= '~':
			n := repeat
			repeat = 1
			bits := b - '?'
			if !grow(x+n, y+6) {
				if x+n > maxImageSize {
					n = maxImageSize - x
				}
				if n <= 0 || !grow(x+n, y+6) {
					continue
				}
			}
			for j := range 6 {
				if bits&(1<<j) == 0 {
					continue
				}
				h = max(h, y+j+1)
				w = max(w, x+n)
				p := pix[4*(stride*(y+j)+x):]
				for k := range n {
					p[4*k], p[4*k+1], p[4*k+2], p[4*k+3] = color.R, color.G, color.B, 0xff
				}
			}
			x += n
			w = max(w, x)
		case b == '!':
			n, _ := number()
			repeat = min(max(n, 1), maxImageSize)
		case b == '#':
			v := numbers()
			c := uint8(v[0])
			if len(v) >= 5 {
				if v[1] == 1 {
					palette[c] = sixelHLS(v[2], v[3], v[4])
				} else {
					scale := func(n int) uint8 { return uint8((min(n, 100)*255 + 50) / 100) }
					palette[c] = RGB{scale(v[2]), scale(v[3]), scale(v[4])}
				}
			}
			color = palette[c]
		case b == '"':
			// The aspect ratio and the size to fill with the background.
			if v := numbers(); len(v) >= 4 && v[2] > 0 && v[3] > 0 && grow(v[2], v[3]) {
				w, h = max(w, v[2]), max(h, v[3])
			}
		case b == '$':
			x = 0
		case b == '-':
			x = 0
			y += 6
		}
	}
	if w == 0 || h == 0 {
		return nil
	}
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		copy(m.Pix[4*w*y:4*w*(y+1)], pix[4*stride*y:])
	}
	if !transparent {
		for i := 0; i < len(m.Pix); i += 4 {
			if m.Pix[i+3] == 0 {
				m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = bg.R, bg.G, bg.B, 0xff
			}
		}
	}
	return m
}

// sixelHLS converts a color as DEC writes it, with blue at 0 degrees.
func sixelHLS(hue, light, sat int) RGB {
	h := float64((hue+240)%360) / 60
	l, s := float64(min(light, 100))/100, float64(min(sat, 100))/100
	c := (1 - abs(2*l-1)) * s
	mod := h - 2*float64(int(h/2))
	x := c * (1 - abs(mod-1))
	var r, g, b float64
	switch int(h) {
	case 0:
		r, g = c, x
	case 1:
		r, g = x, c
	case 2:
		g, b = c, x
	case 3:
		g, b = x, c
	case 4:
		r, b = x, c
	default:
		r, b = c, x
	}
	m := l - c/2
	to := func(v float64) uint8 { return uint8((v+m)*255 + 0.5) }
	return RGB{to(r), to(g), to(b)}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// showImage puts an image without a name at the cursor, in cells if a size
// is given. The cursor ends up below it or, for sixels, in its last line.
func (t *Terminal) showImage(frames []frame, size image.Point, cols, rows int, stay, sixel bool) {
	s := &t.scr.images
	m := &Image{size: size, frames: frames, implicit: true}
	if m.id = s.freeID(true); !t.addImage(m) {
		return
	}
	if len(frames) > 1 {
		m.state = animRunning
	}
	c := &t.scr.cur
	p := &placement{image: m, line: t.Top() + int64(c.y), col: c.x, cols: cols, rows: rows}
	if stay && sixel {
		p.line, p.col = t.Top(), 0
	}
	s.list = append(s.list, p)
	if stay {
		return
	}
	w, h := t.grid(p)
	x := c.x
	for range min(h-1, t.rows+t.bottom) {
		t.index()
	}
	c.x = x
	c.pending = false
	if !sixel {
		c.x = min(x+w, t.cols-1)
	}
}

// itermImage shows an image of iTerm2's protocol (OSC 1337;File=).
func (t *Terminal) itermImage(arg string) {
	if t.opts.ImageMemory < 0 {
		return
	}
	args, body, ok := strings.Cut(arg, ":")
	if !ok {
		return
	}
	opts := map[string]string{}
	for _, kv := range strings.Split(args, ";") {
		k, v, _ := strings.Cut(kv, "=")
		opts[k] = v
	}
	data, ok := decodeBase64(body)
	if opts["inline"] != "1" || !ok {
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	size := image.Pt(config.Width, config.Height)
	if err != nil || t.checkSize(size) != nil {
		return
	}
	var frames []frame
	if format == "gif" {
		frames = t.decodeGIF(data, size)
	} else if m, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		frames = []frame{{pix: straight(m)}}
	}
	if len(frames) == 0 {
		return
	}
	cw, ch := max(t.opts.CellWidth, 1), max(t.opts.CellHeight, 1)
	cells := func(s string, cell, total int) int {
		if v, ok := strings.CutSuffix(s, "px"); ok {
			n, _ := strconv.Atoi(v)
			return (max(n, 0) + cell - 1) / cell
		}
		if v, ok := strings.CutSuffix(s, "%"); ok {
			n, _ := strconv.Atoi(v)
			return max(n, 0) * total / 100
		}
		n, _ := strconv.Atoi(s) // 0 for auto
		return min(max(n, 0), 10*total)
	}
	cols, rows := cells(opts["width"], cw, t.cols), cells(opts["height"], ch, t.rows)
	if cols == 0 && rows == 0 && size.X > t.cols*cw {
		cols = t.cols
	}
	if cols > 0 && rows > 0 && opts["preserveAspectRatio"] != "0" {
		// The largest that fits.
		if size.X*rows*ch > size.Y*cols*cw {
			rows = 0
		} else {
			cols = 0
		}
	}
	t.showImage(frames, size, cols, rows, opts["doNotMoveCursor"] == "1", false)
}

func (t *Terminal) decodeGIF(data []byte, size image.Point) []frame {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(g.Image) == 0 {
		return nil
	}
	canvas := image.NewNRGBA(image.Rectangle{Max: size})
	var frames []frame
	for i, m := range g.Image {
		if int64(len(frames)+1)*int64(len(canvas.Pix)) > t.opts.ImageMemory {
			break
		}
		before := append([]byte(nil), canvas.Pix...)
		draw.Draw(canvas, m.Bounds(), m, m.Bounds().Min, draw.Over)
		gap := 10 * g.Delay[i]
		if gap < 20 {
			gap = 100 // what browsers do
		}
		frames = append(frames, frame{append([]byte(nil), canvas.Pix...), gap})
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(canvas, m.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(canvas.Pix, before)
		}
	}
	return frames
}
