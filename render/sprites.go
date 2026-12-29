package render

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/vector"
)

// boxLines are the box drawing characters from U+2500: the lines up, right,
// down and left from the middle. 1 is a light one, 2 a heavy one, 3 a double
// one. The ones that are drawn in another way have none.
const boxLines = "" +
	"0101 0202 1010 2020 0000 0000 0000 0000 0000 0000 0000 0000 0110 0210 0120 0220 " +
	"0011 0012 0021 0022 1100 1200 2100 2200 1001 1002 2001 2002 1110 1210 2110 1120 " +
	"2120 2210 1220 2220 1011 1012 2011 1021 2021 2012 1022 2022 0111 0112 0211 0212 " +
	"0121 0122 0221 0222 1101 1102 1201 1202 2101 2102 2201 2202 1111 1112 1211 1212 " +
	"2111 1121 2121 2112 2211 1122 1221 2212 1222 2122 2221 2222 0000 0000 0000 0000 " +
	"0303 3030 0310 0130 0330 0013 0031 0033 1300 3100 3300 1003 3001 3003 1310 3130 " +
	"3330 1013 3031 3033 0313 0131 0333 1303 3101 3303 1313 3131 3333 0000 0000 0000 " +
	"0000 0000 0000 0000 0001 1000 0100 0010 0002 2000 0200 0020 0201 1020 0102 2010 "

// isSprite reports whether r is drawn here instead of with a font. These
// characters have to meet the ones in the cells around them.
func isSprite(r rune) bool {
	switch {
	case r < 0x2500:
		return false
	case r <= 0x259f: // box drawing, blocks
		return true
	case r >= 0x2800 && r <= 0x28ff: // braille
		return true
	case r >= 0xe0b0 && r <= 0xe0bf: // powerline
		return true
	case r == 0xe0d2, r == 0xe0d4:
		return true
	case r >= 0x1fb00 && r <= 0x1fb3b: // sextants
		return true
	case r >= 0x1fb3c && r <= 0x1fb6f: // wedges
		return true
	case r >= 0x1fb70 && r <= 0x1fb8b, r == 0x1fb95: // eighths
		return true
	case r >= 0x1cd00 && r <= 0x1cde5: // octants
		return true
	}
	return false
}

// canvas draws a sprite as coverage.
type canvas struct {
	m    *image.Alpha
	w, h int
	line int // the width of a light line
	z    vector.Rasterizer
}

// sprite draws a character that fills cols cells.
func sprite(r rune, w, h, line int) *image.Alpha {
	c := &canvas{m: image.NewAlpha(image.Rect(0, 0, w, h)), w: w, h: h, line: max(line, 1)}
	switch {
	case r <= 0x257f:
		c.box(r)
	case r <= 0x259f:
		c.block(r)
	case r <= 0x28ff:
		c.braille(uint8(r))
	case r <= 0xe0ff:
		c.powerline(r)
	case r <= 0x1cde5:
		c.grid(int(octants[r-0x1cd00]), 2, 4)
	case r <= 0x1fb3b:
		c.sextant(int(r - 0x1fb00))
	case r <= 0x1fb6f:
		c.wedge(int(r - 0x1fb3c))
	default:
		c.eighths(r)
	}
	return c.m
}

// fill fills a rectangle.
func (c *canvas) fill(x0, y0, x1, y1 int, cover uint8) {
	r := image.Rect(x0, y0, x1, y1).Intersect(c.m.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := c.m.Pix[y*c.m.Stride:]
		for x := r.Min.X; x < r.Max.X; x++ {
			row[x] = cover
		}
	}
}

type point struct{ x, y float64 }

// polygon fills a polygon.
func (c *canvas) polygon(p ...point) {
	c.z.Reset(c.w, c.h)
	c.z.MoveTo(float32(p[0].x), float32(p[0].y))
	for _, q := range p[1:] {
		c.z.LineTo(float32(q.x), float32(q.y))
	}
	c.z.ClosePath()
	c.flush()
}

func (c *canvas) flush() {
	c.z.DrawOp = draw.Over
	c.z.Draw(c.m, c.m.Rect, image.Opaque, image.Point{})
}

// stroke draws a line through points.
func (c *canvas) stroke(width float64, p ...point) {
	c.z.Reset(c.w, c.h)
	half := width / 2
	for i := 1; i < len(p); i++ {
		a, b := p[i-1], p[i]
		d := math.Hypot(b.x-a.x, b.y-a.y)
		if d == 0 {
			continue
		}
		nx, ny := (b.y-a.y)/d*half, (a.x-b.x)/d*half
		c.z.MoveTo(float32(a.x+nx), float32(a.y+ny))
		c.z.LineTo(float32(b.x+nx), float32(b.y+ny))
		c.z.LineTo(float32(b.x-nx), float32(b.y-ny))
		c.z.LineTo(float32(a.x-nx), float32(a.y-ny))
		c.z.ClosePath()
	}
	c.flush()
}

// middle returns where a line of a width goes to be in the middle of size.
func middle(size, width int) (from, to int) {
	from = (size - width) / 2
	return from, from + width
}

func (c *canvas) box(r rune) {
	light, heavy := c.line, 2*c.line
	switch r {
	case 0x2504, 0x2505:
		c.dashes(3, true, r&1 == 1)
		return
	case 0x2506, 0x2507:
		c.dashes(3, false, r&1 == 1)
		return
	case 0x2508, 0x2509:
		c.dashes(4, true, r&1 == 1)
		return
	case 0x250a, 0x250b:
		c.dashes(4, false, r&1 == 1)
		return
	case 0x254c, 0x254d:
		c.dashes(2, true, r&1 == 1)
		return
	case 0x254e, 0x254f:
		c.dashes(2, false, r&1 == 1)
		return
	case 0x256d, 0x256e, 0x256f, 0x2570:
		c.arc(r)
		return
	case 0x2571, 0x2572, 0x2573:
		w, h := float64(c.w), float64(c.h)
		// Go on beyond the corners for them to meet the next ones.
		dx, dy := w/2, h/2
		if r != 0x2572 {
			c.stroke(float64(light), point{w + dx, -dy}, point{-dx, h + dy})
		}
		if r != 0x2571 {
			c.stroke(float64(light), point{-dx, -dy}, point{w + dx, h + dy})
		}
		return
	}
	i := int(r-0x2500) * 5
	up, right, down, left := boxLines[i]-'0', boxLines[i+1]-'0', boxLines[i+2]-'0', boxLines[i+3]-'0'

	const single, thick, double = 1, 2, 3
	// Where the light and heavy lines are, and the outer edges of double
	// ones, which have light lines on both sides of where a light one is.
	hy0, hy1 := middle(c.h, light)
	hx0, hx1 := middle(c.w, light)
	ty0, ty1 := middle(c.h, heavy)
	tx0, tx1 := middle(c.w, heavy)
	dy0, dy1 := hy0-light, hy1+light
	dx0, dx1 := hx0-light, hx1+light

	// How far a line reaches into the middle depends on the ones across and
	// on whether it goes on at the other side.
	reach := func(a, b, self, opposite byte, light, heavy, double, before int) int {
		switch {
		case a == thick || b == thick:
			return heavy
		case a != b || self == opposite:
			if a == 3 || b == 3 {
				return double
			}
			return light
		case a == 0:
			return light
		}
		return before
	}
	upTo := reach(left, right, up, down, hy1, ty1, dy1, hy0)
	downFrom := reach(left, right, down, up, hy0, ty0, dy0, hy1)
	leftTo := reach(up, down, left, right, hx1, tx1, dx1, hx0)
	rightFrom := reach(up, down, right, left, hx0, tx0, dx0, hx1)
	either := func(across byte, yes, no int) int {
		if across == double {
			return yes
		}
		return no
	}
	switch up {
	case single:
		c.fill(hx0, 0, hx1, upTo, 0xff)
	case thick:
		c.fill(tx0, 0, tx1, upTo, 0xff)
	case double:
		c.fill(dx0, 0, hx0, either(left, hy0, upTo), 0xff)
		c.fill(hx1, 0, dx1, either(right, hy0, upTo), 0xff)
	}
	switch right {
	case single:
		c.fill(rightFrom, hy0, c.w, hy1, 0xff)
	case thick:
		c.fill(rightFrom, ty0, c.w, ty1, 0xff)
	case double:
		c.fill(either(up, hx1, rightFrom), dy0, c.w, hy0, 0xff)
		c.fill(either(down, hx1, rightFrom), hy1, c.w, dy1, 0xff)
	}
	switch down {
	case single:
		c.fill(hx0, downFrom, hx1, c.h, 0xff)
	case thick:
		c.fill(tx0, downFrom, tx1, c.h, 0xff)
	case double:
		c.fill(dx0, either(left, hy1, downFrom), hx0, c.h, 0xff)
		c.fill(hx1, either(right, hy1, downFrom), dx1, c.h, 0xff)
	}
	switch left {
	case single:
		c.fill(0, hy0, leftTo, hy1, 0xff)
	case thick:
		c.fill(0, ty0, leftTo, ty1, 0xff)
	case double:
		c.fill(0, dy0, either(up, hx0, leftTo), hy0, 0xff)
		c.fill(0, hy1, either(down, hx0, leftTo), dy1, 0xff)
	}
}

// dashes draws a line of n dashes with a gap at the end of each.
func (c *canvas) dashes(n int, horizontal, heavy bool) {
	width := c.line
	if heavy {
		width *= 2
	}
	size := c.h
	if horizontal {
		size = c.w
	}
	gap := max(size/(3*n), 1)
	for i := range n {
		from, to := i*size/n+gap/2, (i+1)*size/n-(gap-gap/2)
		if horizontal {
			y0, y1 := middle(c.h, width)
			c.fill(from, y0, to, y1, 0xff)
		} else {
			x0, x1 := middle(c.w, width)
			c.fill(x0, from, x1, to, 0xff)
		}
	}
}

// arc draws a rounded corner, whose ends meet straight lines.
func (c *canvas) arc(r rune) {
	x0, x1 := middle(c.w, c.line)
	y0, y1 := middle(c.h, c.line)
	mx, my := float64(x0+x1)/2, float64(y0+y1)/2
	w, h := float64(c.w), float64(c.h)
	radius := min(w, h) / 2
	// The curve from the vertical line to the horizontal one, for a corner
	// down and right.
	sx, sy, ex, ey := 1.0, 1.0, w, h
	switch r {
	case 0x256e:
		sx, ex = -1, 0
	case 0x256f:
		sx, sy, ex, ey = -1, -1, 0, 0
	case 0x2570:
		sy, ey = -1, 0
	}
	p := []point{{mx, ey}}
	for i := 0; i <= 24; i++ {
		a := float64(i) / 24 * math.Pi / 2
		p = append(p, point{mx + sx*radius*(1-math.Cos(a)), my + sy*radius*(1-math.Sin(a))})
	}
	p = append(p, point{ex, my})
	c.path(float64(c.line), p)
}

// path is a stroke whose segments join without gaps.
func (c *canvas) path(width float64, p []point) {
	half := width / 2
	normal := func(i int) (x, y float64) {
		a, b := p[max(i-1, 0)], p[min(i+1, len(p)-1)]
		d := math.Hypot(b.x-a.x, b.y-a.y)
		return (b.y - a.y) / d * half, (a.x - b.x) / d * half
	}
	// Leave out points that are the same.
	q := p[:1]
	for _, v := range p[1:] {
		if last := q[len(q)-1]; math.Hypot(v.x-last.x, v.y-last.y) > 0.01 {
			q = append(q, v)
		}
	}
	p = q
	c.z.Reset(c.w, c.h)
	for i := range p {
		x, y := normal(i)
		if i == 0 {
			c.z.MoveTo(float32(p[i].x+x), float32(p[i].y+y))
		} else {
			c.z.LineTo(float32(p[i].x+x), float32(p[i].y+y))
		}
	}
	for i := len(p) - 1; i >= 0; i-- {
		x, y := normal(i)
		c.z.LineTo(float32(p[i].x-x), float32(p[i].y-y))
	}
	c.z.ClosePath()
	c.flush()
}

// part returns i n-ths of size as a whole number of pixels.
func part(size, i, n int) int { return (size*i + n/2) / n }

// rows fills the eighths from up to to from above, at least one pixel. All
// parts end at the same pixels, so that they meet those of other cells.
func (c *canvas) rows(from, to int) {
	y := min(part(c.h, from, 8), c.h-1)
	c.fill(0, y, c.w, max(part(c.h, to, 8), y+1), 0xff)
}

func (c *canvas) cols(from, to int) {
	x := min(part(c.w, from, 8), c.w-1)
	c.fill(x, 0, max(part(c.w, to, 8), x+1), c.h, 0xff)
}

func (c *canvas) block(r rune) {
	w, h := c.w, c.h
	switch {
	case r == 0x2580:
		c.rows(0, 4)
	case r <= 0x2588: // from below
		c.rows(int(0x2588-r), 8)
	case r <= 0x258f: // from the left
		c.cols(0, int(0x2590-r))
	case r == 0x2590:
		c.cols(4, 8)
	case r <= 0x2593: // shades
		c.fill(0, 0, w, h, uint8(0x40*int(r-0x2590)))
	case r == 0x2594:
		c.rows(0, 1)
	case r == 0x2595:
		c.cols(7, 8)
	default:
		const quadrants = "\x04\x08\x01\x0d\x09\x07\x0b\x02\x06\x0e"
		c.grid(int(quadrants[r-0x2596]), 2, 2)
	}
}

// grid fills parts of the cell, numbered by lines.
func (c *canvas) grid(bits, cols, rows int) {
	for i := range cols * rows {
		if bits&(1<<i) != 0 {
			x, y := i%cols, i/cols
			c.fill(part(c.w, x, cols), part(c.h, y, rows), part(c.w, x+1, cols), part(c.h, y+1, rows), 0xff)
		}
	}
}

func (c *canvas) sextant(i int) {
	// The ones that are half blocks are not among them.
	bits := i + 1
	if bits >= 0x15 {
		bits++
	}
	if bits >= 0x2a {
		bits++
	}
	c.grid(bits, 2, 3)
}

// braille draws a pattern of dots.
func (c *canvas) braille(bits uint8) {
	size := max(min(c.w/4, c.h/8), 1)
	x0 := part(c.w, 1, 4) - size/2
	x1 := part(c.w, 3, 4) - size/2
	for i := range 8 {
		if bits&(1<<i) == 0 {
			continue
		}
		x, y := x0, i%3
		switch {
		case i == 6:
			y = 3
		case i == 7:
			x, y = x1, 3
		case i >= 3:
			x = x1
		}
		top := part(c.h, 2*y+1, 8) - size/2
		if size < 4 {
			c.fill(x, top, x+size, top+size, 0xff)
			continue
		}
		c.ellipse(float64(x)+float64(size)/2, float64(top)+float64(size)/2, float64(size)/2, float64(size)/2)
	}
}

func (c *canvas) ellipse(x, y, rx, ry float64) {
	var p []point
	for i := range 48 {
		a := float64(i) / 48 * 2 * math.Pi
		p = append(p, point{x + rx*math.Cos(a), y + ry*math.Sin(a)})
	}
	c.polygon(p...)
}

func (c *canvas) powerline(r rune) {
	w, h := float64(c.w), float64(c.h)
	line := float64(c.line)
	round := func(right bool) (p []point) {
		for i := 0; i <= 32; i++ {
			a := float64(i) / 32 * math.Pi
			x, y := w*math.Sin(a), h/2*(1-math.Cos(a))
			if !right {
				x = w - x
			}
			p = append(p, point{x, y})
		}
		return p
	}
	switch r {
	case 0xe0b0:
		c.polygon(point{0, 0}, point{w, h / 2}, point{0, h})
	case 0xe0b1:
		c.stroke(line, point{-line, -line * h / 2 / w}, point{w - line/2, h / 2}, point{-line, h + line*h/2/w})
	case 0xe0b2:
		c.polygon(point{w, 0}, point{0, h / 2}, point{w, h})
	case 0xe0b3:
		c.stroke(line, point{w + line, -line * h / 2 / w}, point{line / 2, h / 2}, point{w + line, h + line*h/2/w})
	case 0xe0b4:
		c.polygon(round(true)...)
	case 0xe0b5:
		p := round(true)
		for i := range p {
			p[i].x -= line / 2 * p[i].x / w
		}
		c.path(line, p)
	case 0xe0b6:
		c.polygon(round(false)...)
	case 0xe0b7:
		p := round(false)
		for i := range p {
			p[i].x += line / 2 * (w - p[i].x) / w
		}
		c.path(line, p)
	case 0xe0b8:
		c.polygon(point{0, 0}, point{w, h}, point{0, h})
	case 0xe0b9, 0xe0bf:
		c.stroke(line, point{0, 0}, point{w, h})
	case 0xe0ba:
		c.polygon(point{w, 0}, point{w, h}, point{0, h})
	case 0xe0bb, 0xe0bd:
		c.stroke(line, point{w, 0}, point{0, h})
	case 0xe0bc:
		c.polygon(point{0, 0}, point{w, 0}, point{0, h})
	case 0xe0be:
		c.polygon(point{0, 0}, point{w, 0}, point{w, h})
	case 0xe0d2:
		c.polygon(point{0, 0}, point{w, 0}, point{w / 2, h/2 - line/2}, point{0, h/2 - line/2})
		c.polygon(point{0, h/2 + line/2}, point{w / 2, h/2 + line/2}, point{w, h}, point{0, h})
	case 0xe0d4:
		c.polygon(point{w, 0}, point{0, 0}, point{w / 2, h/2 - line/2}, point{w, h/2 - line/2})
		c.polygon(point{w, h/2 + line/2}, point{w / 2, h/2 + line/2}, point{0, h}, point{w, h})
	}
}

// wedges are the shapes of U+1FB3C up to U+1FB67 by the points they go
// through, which are numbered counterclockwise: the corners, the thirds of
// the sides and the middle of the bottom and the top. The table is made from
// Ghostty's (MIT License, see NOTICE).
var wedges = [...]uint16{
	0x1c, 0x2c, 0x1a, 0x2a, 0x19, 0x32a, 0x12a, 0x32c, 0x12c, 0x328, 0xac,
	0x70, 0x68, 0xb0, 0xa8, 0x130, 0x2a9, 0xa9, 0x269, 0x69, 0x229, 0x6a,
	0x135, 0x125, 0x133, 0x123, 0x131, 0x203, 0x103, 0x205, 0x105, 0x209, 0x185,
	0x159, 0x149, 0x199, 0x189, 0x119, 0x380, 0x181, 0x340, 0x141, 0x320, 0x143,
}

// octants are the parts of U+1CD00 up to U+1CDE5, numbered by lines. The
// table is made from Ghostty's, too.
var octants = [...]uint8{
	0x4, 0x6, 0x7, 0x8, 0x9, 0xb, 0xc, 0xd, 0xe, 0x10, 0x11, 0x12, 0x13, 0x15, 0x16, 0x17,
	0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f, 0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27,
	0x29, 0x2a, 0x2b, 0x2c, 0x2d, 0x2e, 0x2f, 0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38,
	0x39, 0x3a, 0x3b, 0x3c, 0x3d, 0x3e, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a,
	0x4b, 0x4c, 0x4d, 0x4e, 0x4f, 0x51, 0x52, 0x53, 0x54, 0x56, 0x57, 0x58, 0x59, 0x5b, 0x5c, 0x5d,
	0x5e, 0x60, 0x61, 0x62, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x6b, 0x6c, 0x6d, 0x6e,
	0x6f, 0x70, 0x71, 0x72, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x7b, 0x7c, 0x7d, 0x7e,
	0x7f, 0x81, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x8a, 0x8b, 0x8c, 0x8d, 0x8e, 0x8f,
	0x90, 0x91, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0x9b, 0x9c, 0x9d, 0x9e, 0x9f,
	0xa1, 0xa2, 0xa3, 0xa4, 0xa6, 0xa7, 0xa8, 0xa9, 0xab, 0xac, 0xad, 0xae, 0xb0, 0xb1, 0xb2, 0xb3,
	0xb4, 0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xbb, 0xbc, 0xbd, 0xbe, 0xbf, 0xc1, 0xc2, 0xc3, 0xc4,
	0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xcb, 0xcc, 0xcd, 0xce, 0xcf, 0xd0, 0xd1, 0xd2, 0xd3, 0xd4,
	0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xdb, 0xdc, 0xdd, 0xde, 0xdf, 0xe0, 0xe1, 0xe2, 0xe3, 0xe4,
	0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xeb, 0xec, 0xed, 0xee, 0xef, 0xf1, 0xf2, 0xf3, 0xf4, 0xf6,
	0xf7, 0xf8, 0xf9, 0xfb, 0xfd, 0xfe,
}

func (c *canvas) wedge(i int) {
	w, h := float64(c.w), float64(c.h)
	if i >= 0x2c { // triangles that meet in the middle
		m := point{w / 2, h / 2}
		corners := [...]point{{0, 0}, {w, 0}, {w, h}, {0, h}}
		// Left, upper, right and lower quarter.
		quarter := [...][2]int{{3, 0}, {0, 1}, {1, 2}, {2, 3}}
		i -= 0x2c
		if i >= 4 {
			q := quarter[i-4]
			c.polygon(m, corners[q[0]], corners[q[1]])
			return
		}
		for j, q := range quarter {
			if j != i {
				c.polygon(m, corners[q[0]], corners[q[1]])
			}
		}
		return
	}
	points := [...]point{
		{0, 0}, {0, h / 3}, {0, 2 * h / 3}, {0, h}, {w / 2, h},
		{w, h}, {w, 2 * h / 3}, {w, h / 3}, {w, 0}, {w / 2, 0},
	}
	var p []point
	for j, q := range points {
		if wedges[i]&(1<<j) != 0 {
			p = append(p, q)
		}
	}
	c.polygon(p...)
}

// eighths draws the lines and blocks of U+1FB70 on.
func (c *canvas) eighths(r rune) {
	w, h := c.w, c.h
	row := func(i int) { c.rows(i, i+1) }
	col := func(i int) { c.cols(i, i+1) }
	switch {
	case r <= 0x1fb75:
		col(int(r-0x1fb70) + 1)
	case r <= 0x1fb7b:
		row(int(r-0x1fb76) + 1)
	case r == 0x1fb7c:
		col(0)
		row(7)
	case r == 0x1fb7d:
		col(0)
		row(0)
	case r == 0x1fb7e:
		col(7)
		row(0)
	case r == 0x1fb7f:
		col(7)
		row(7)
	case r == 0x1fb80:
		row(0)
		row(7)
	case r == 0x1fb81:
		row(0)
		row(2)
		row(4)
		row(7)
	case r <= 0x1fb86: // from above
		c.rows(0, [...]int{2, 3, 5, 6, 7}[r-0x1fb82])
	case r <= 0x1fb8b: // from the right
		c.cols(8-[...]int{2, 3, 5, 6, 7}[r-0x1fb87], 8)
	case r == 0x1fb95: // a checker board
		for i := range 32 {
			if x, y := i%4, i/4; (x+y)%2 == 0 {
				c.fill(part(w, x, 4), part(h, y, 8), part(w, x+1, 4), part(h, y+1, 8), 0xff)
			}
		}
	}
}
