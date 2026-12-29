package render

import (
	"image"
	"image/color"
	"math"
	"unicode/utf8"

	"github.com/adrianliechti/terminal/vt"
)

// cell is a cell with its colors settled.
type cell struct {
	r        rune   // 0 for none
	cluster  string // instead of r
	fg, bg   vt.RGB
	ul       vt.RGB
	attr     vt.Attr
	cols     uint8 // 0 for the second half of a wide character
	filled   bool  // it has a background of its own
	underlay bool  // the background is a selection's, above images
}

type rowData struct {
	cells []cell
}

// resolver turns colors of cells into the ones to draw.
type resolver struct {
	t          *vt.Terminal
	colors     *vt.Colors
	fg, bg     vt.RGB
	boldBright bool
	reverse    bool
}

func (r *resolver) color(c vt.Color, def vt.RGB, bright bool) vt.RGB {
	if rgb, ok := c.RGB(); ok {
		return rgb
	}
	if i, ok := c.Index(); ok {
		if bright && i < 8 {
			i += 8
		}
		return r.colors.Palette(i)
	}
	return def
}

var (
	matchBG   = vt.RGB{R: 0xf5, G: 0xd0, B: 0x5a}
	currentBG = vt.RGB{R: 0xff, G: 0x96, B: 0x32}
	black     = vt.RGB{}
	white     = vt.RGB{R: 0xff, G: 0xff, B: 0xff}
)

// row takes the visible part of a row.
func (r *resolver) row(row *vt.Row, line int64, s State) rowData {
	n := row.Used()
	from, to := 0, 0
	if s.Selected != nil {
		if a, b, ok := s.Selected(line); ok {
			from, to = a, b
		}
	}
	n = max(n, to)
	for _, m := range s.Matches {
		if m.Line == line {
			n = max(n, m.To)
		}
	}
	cells := make([]cell, n)
	for x := range cells {
		c := row.Cell(x)
		out := &cells[x]
		out.attr = c.Attr
		switch c.Width() {
		case vt.Wide:
			out.cols = 2
		case vt.SpacerTail:
			out.cols = 0
		default:
			out.cols = 1
		}
		if ch, ok := c.Rune(); ok {
			out.r = ch
		} else {
			out.cluster = r.t.Text(c)
		}
		out.fg = r.color(c.FG, r.fg, r.boldBright && c.Attr&vt.Bold != 0)
		out.bg = r.color(c.BG, r.bg, false)
		out.filled = !c.BG.IsDefault()
		if c.Attr&vt.Inverse != 0 {
			out.fg, out.bg = out.bg, out.fg
			out.filled = true
		}
		if c.Attr&vt.Faint != 0 {
			out.fg = mix(out.fg, out.bg, 0.5)
		}
		out.ul = out.fg
		if ul := r.t.UnderlineColor(c); !ul.IsDefault() {
			out.ul = r.color(ul, out.fg, false)
		}
		if c.Attr&vt.Invisible != 0 || c.Attr&vt.Blink != 0 && s.BlinkOff {
			out.r, out.cluster = 0, ""
			out.attr &= vt.Bold | vt.Italic
		}
	}
	paint := func(from, to int, bg vt.RGB, fg func(vt.RGB) vt.RGB) {
		for x := max(from, 0); x < min(to, n); x++ {
			c := &cells[x]
			c.bg, c.filled, c.underlay = bg, true, true
			c.fg, c.ul = fg(c.fg), fg(c.ul)
		}
	}
	for i, m := range s.Matches {
		if m.Line != line {
			continue
		}
		bg := matchBG
		if i == s.Current {
			bg = currentBG
		}
		paint(m.From, m.To, bg, func(vt.RGB) vt.RGB { return black })
	}
	if to > from {
		bg := r.colors.Selection()
		paint(from, to, bg, func(fg vt.RGB) vt.RGB { return readable(fg, bg) })
	}
	for _, m := range s.Hover {
		if m.Line == line {
			for x := max(m.From, 0); x < min(m.To, n); x++ {
				if cells[x].attr.Underline() == vt.UnderlineNone {
					cells[x].attr = cells[x].attr.WithUnderline(vt.UnderlineSingle)
				}
			}
		}
	}
	return rowData{cells}
}

func mix(a, b vt.RGB, k float64) vt.RGB {
	f := func(a, b uint8) uint8 { return uint8(math.Round(float64(a)*(1-k) + float64(b)*k)) }
	return vt.RGB{R: f(a.R, b.R), G: f(a.G, b.G), B: f(a.B, b.B)}
}

func luminance(c vt.RGB) float64 {
	f := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
}

// readable returns a color for text that can be told from its background.
func readable(fg, bg vt.RGB) vt.RGB {
	a, b := luminance(fg)+0.05, luminance(bg)+0.05
	if max(a, b)/min(a, b) >= 2.5 {
		return fg
	}
	if b > 0.23 {
		return black
	}
	return white
}

func nrgba(c vt.RGB) color.NRGBA { return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 0xff} }

func (c *cell) style() uint8 {
	s := uint8(0)
	if c.attr&vt.Bold != 0 {
		s |= styleBold
	}
	if c.attr&vt.Italic != 0 {
		s |= styleItalic
	}
	return s
}

func (c *cell) empty() bool { return c.cluster == "" && (c.r == 0 || c.r == ' ') }

// drawRow draws a row as wide as it needs to be.
func (f *Fonts) drawRow(row *rowData, images []picture, bg vt.RGB) *image.RGBA {
	cells := row.cells
	width := len(cells) * f.Width
	for _, p := range images {
		width = max(width, p.clip.Max.X)
	}
	// Italics and symbols can go beyond their cells.
	width += f.Width
	m := image.NewRGBA(image.Rect(0, 0, min(width, 16384), f.Height))
	fill(m, m.Rect, bg)

	i := 0
	for ; i < len(images) && images[i].z < -1<<30; i++ {
		images[i].draw(m)
	}
	f.drawBackgrounds(m, cells, false)
	for ; i < len(images) && images[i].z < 0; i++ {
		images[i].draw(m)
	}
	if i > 0 {
		f.drawBackgrounds(m, cells, true)
	}
	f.drawLines(m, cells, false)
	f.drawText(m, cells)
	f.drawLines(m, cells, true)
	for ; i < len(images); i++ {
		images[i].draw(m)
	}
	return m
}

func (f *Fonts) drawBackgrounds(m *image.RGBA, cells []cell, selected bool) {
	for x := 0; x < len(cells); {
		c := &cells[x]
		end := x + 1
		if !c.filled || selected && !c.underlay {
			x = end
			continue
		}
		for end < len(cells) && cells[end].filled && cells[end].bg == c.bg && (!selected || cells[end].underlay) {
			end++
		}
		fill(m, image.Rect(x*f.Width, 0, end*f.Width, f.Height), c.bg)
		x = end
	}
}

// drawText draws the characters.
func (f *Fonts) drawText(m *image.RGBA, cells []cell) {
	var run []byte
	for x := 0; x < len(cells); {
		c := &cells[x]
		if c.empty() || c.cols == 0 {
			x++
			continue
		}
		if c.cluster == "" && isSprite(c.r) {
			g := f.spriteGlyph(c.r, int(c.cols))
			drawMask(m, g.mask, image.Pt(x*f.Width, 0), c.fg)
			x += int(c.cols)
			continue
		}
		style := c.style()
		if c.cluster != "" || c.cols != 1 || !f.draws(style, c.r) {
			text := c.cluster
			if text == "" {
				text = string(c.r)
			}
			f.drawPlaced(m, f.shape(style, int(max(c.cols, 1)), text), x, cells[x:x+1])
			x += int(max(c.cols, 1))
			continue
		}
		// A run of characters in the same style, for ligatures.
		run = run[:0]
		end := x
		for end < len(cells) {
			n := &cells[end]
			if n.cluster != "" || n.cols != 1 || n.empty() || isSprite(n.r) || n.style() != style ||
				end > x && !f.ligatures || end > x && !f.draws(style, n.r) {
				break
			}
			run = utf8.AppendRune(run, n.r)
			end++
		}
		f.drawPlaced(m, f.shape(style, 0, string(run)), x, cells[x:end])
		x = end
	}
}

func (f *Fonts) drawPlaced(m *image.RGBA, glyphs []placed, x int, cells []cell) {
	for _, p := range glyphs {
		fg := cells[min(p.cell, len(cells)-1)].fg
		g := f.glyph(p, nrgba(fg))
		at := image.Pt((x+p.cell)*f.Width+int(math.Round(p.x)), f.baseline+int(math.Round(p.y))).Add(g.off)
		if g.img != nil {
			drawOver(m, g.img, at)
		} else if g.mask != nil {
			drawMask(m, g.mask, at, fg)
		}
	}
}

// drawLines draws the lines at the text: the ones below it, or the one
// through it.
func (f *Fonts) drawLines(m *image.RGBA, cells []cell, strike bool) {
	for x := range cells {
		c := &cells[x]
		x0, x1 := x*f.Width, (x+1)*f.Width
		if strike {
			if c.attr&vt.Strikethrough != 0 {
				fill(m, image.Rect(x0, f.strike, x1, f.strike+f.line), c.fg)
			}
			continue
		}
		if c.attr&vt.Overline != 0 {
			fill(m, image.Rect(x0, f.overline, x1, f.overline+f.line), c.fg)
		}
		y := f.underline
		switch c.attr.Underline() {
		case vt.UnderlineSingle:
			fill(m, image.Rect(x0, y, x1, y+f.line), c.ul)
		case vt.UnderlineDouble:
			y = min(y, f.Height-3*f.line)
			fill(m, image.Rect(x0, y, x1, y+f.line), c.ul)
			fill(m, image.Rect(x0, y+2*f.line, x1, y+3*f.line), c.ul)
		case vt.UnderlineDotted:
			for d := x0; d < x1; d++ {
				if d/f.line%2 == 0 {
					fill(m, image.Rect(d, y, d+1, y+f.line), c.ul)
				}
			}
		case vt.UnderlineDashed:
			w := f.Width / 4
			fill(m, image.Rect(x0, y, x0+w, y+f.line), c.ul)
			fill(m, image.Rect(x1-w, y, x1, y+f.line), c.ul)
		case vt.UnderlineCurly:
			f.curly(m, x0, x1, c.ul)
		}
	}
}

func (f *Fonts) curly(m *image.RGBA, x0, x1 int, c vt.RGB) {
	thick := float64(f.line)
	height := min(max(thick*1.5, 1.5), float64(f.Height-f.baseline)/2-thick/2)
	height = max(height, 0.5)
	mid := min(float64(f.underline)+thick/2+height/2, float64(f.Height)-height-thick/2)
	for x := x0; x < x1; x++ {
		phase := (float64(x-x0) + 0.5) / float64(x1-x0) * 2 * math.Pi
		center := mid - height*math.Sin(phase)
		// The line is thinner across where it is steep.
		slope := height * 2 * math.Pi / float64(x1-x0) * math.Cos(phase)
		half := thick / 2 * math.Sqrt(1+slope*slope)
		for y := int(center - half - 1); y <= int(center+half+1); y++ {
			cover := min(center+half, float64(y+1)) - max(center-half, float64(y))
			if cover > 0 && y >= 0 && y < f.Height {
				blendPixel(m.Pix[m.PixOffset(x, y):], c, uint32(min(cover, 1)*255))
			}
		}
	}
}

func fill(m *image.RGBA, r image.Rectangle, c vt.RGB) {
	r = r.Intersect(m.Rect)
	if r.Empty() {
		return
	}
	first := m.Pix[m.PixOffset(r.Min.X, r.Min.Y):][:4*r.Dx()]
	for i := 0; i < len(first); i += 4 {
		first[i], first[i+1], first[i+2], first[i+3] = c.R, c.G, c.B, 0xff
	}
	for y := r.Min.Y + 1; y < r.Max.Y; y++ {
		copy(m.Pix[m.PixOffset(r.Min.X, y):], first)
	}
}

func blendPixel(d []uint8, c vt.RGB, a uint32) {
	rest := 255 - a
	d[0] = uint8((uint32(c.R)*a + uint32(d[0])*rest + 127) / 255)
	d[1] = uint8((uint32(c.G)*a + uint32(d[1])*rest + 127) / 255)
	d[2] = uint8((uint32(c.B)*a + uint32(d[2])*rest + 127) / 255)
	d[3] = uint8(a + (uint32(d[3])*rest+127)/255)
}

// drawMask draws coverage in a color.
func drawMask(m *image.RGBA, mask *image.Alpha, at image.Point, c vt.RGB) {
	r := mask.Rect.Add(at).Intersect(m.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		src := mask.Pix[mask.PixOffset(r.Min.X-at.X, y-at.Y):][:r.Dx()]
		dst := m.Pix[m.PixOffset(r.Min.X, y):][:4*r.Dx()]
		for i, a := range src {
			switch a {
			case 0:
			case 0xff:
				d := dst[4*i : 4*i+4 : 4*i+4]
				d[0], d[1], d[2], d[3] = c.R, c.G, c.B, 0xff
			default:
				blendPixel(dst[4*i:4*i+4:4*i+4], c, uint32(a))
			}
		}
	}
}

// drawOver draws a premultiplied picture.
func drawOver(m, src *image.RGBA, at image.Point) {
	r := src.Rect.Sub(src.Rect.Min).Add(at).Intersect(m.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		s := src.Pix[src.PixOffset(src.Rect.Min.X+r.Min.X-at.X, src.Rect.Min.Y+y-at.Y):][:4*r.Dx()]
		d := m.Pix[m.PixOffset(r.Min.X, y):][:4*r.Dx()]
		for i := 0; i < len(s); i += 4 {
			switch a := uint32(s[i+3]); a {
			case 0:
			case 0xff:
				copy(d[i:i+4], s[i:i+4])
			default:
				for k := range 4 {
					d[i+k] = uint8(min(uint32(s[i+k])+(uint32(d[i+k])*(255-a)+127)/255, 255))
				}
			}
		}
	}
}

type cursorKind uint8

const (
	cursorNone cursorKind = iota
	cursorBlock
	cursorHollow
	cursorUnderline
	cursorBar
	cursorPreedit
)

// cursorKey is all that the picture of the cursor depends on.
type cursorKey struct {
	kind   cursorKind
	cells  int
	text   string
	style  uint8
	fg, bg vt.RGB // of the text in it, and its color
}

func (v *View) cursorOf(res *resolver, t *vt.Terminal, c vt.Cursor, s State) cursorKey {
	k := cursorKey{cells: 1, bg: res.colors.Cursor(), fg: res.colors.CursorText()}
	under := cell{cols: 1}
	if row := t.Line(c.Line); row != nil {
		at := row.Cell(c.Col)
		under.attr = at.Attr
		if at.Width() == vt.Wide {
			k.cells = 2
		}
		k.text = t.Text(at)
	}
	switch {
	case !s.Focused:
		k.kind = cursorHollow
	case c.Shape == vt.CursorBar:
		k.kind = cursorBar
	case c.Shape == vt.CursorUnderline:
		k.kind = cursorUnderline
	default:
		k.kind = cursorBlock
		k.style = under.style()
		if under.attr&vt.Invisible != 0 {
			k.text = ""
		}
	}
	if k.kind != cursorBlock {
		k.text, k.fg = "", vt.RGB{}
	}
	return k
}

func (f *Fonts) drawCursor(k cursorKey) *image.RGBA {
	w := k.cells * f.Width
	switch k.kind {
	case cursorBar:
		m := image.NewRGBA(image.Rect(0, 0, max(f.line*3/2, f.Width/8, 1), f.Height))
		fill(m, m.Rect, k.bg)
		return m
	case cursorUnderline:
		m := image.NewRGBA(image.Rect(0, 0, w, f.Height))
		h := max(f.line*3/2, 2)
		fill(m, image.Rect(0, f.Height-h, w, f.Height), k.bg)
		return m
	case cursorHollow:
		m := image.NewRGBA(image.Rect(0, 0, w, f.Height))
		fill(m, image.Rect(0, 0, w, f.line), k.bg)
		fill(m, image.Rect(0, f.Height-f.line, w, f.Height), k.bg)
		fill(m, image.Rect(0, 0, f.line, f.Height), k.bg)
		fill(m, image.Rect(w-f.line, 0, w, f.Height), k.bg)
		return m
	case cursorPreedit:
		var cells []cell
		for _, r := range k.text {
			c := cell{r: r, fg: k.fg, bg: k.bg, ul: k.fg, attr: vt.Attr(0).WithUnderline(vt.UnderlineSingle), cols: uint8(max(vt.RuneWidth(r), 1))}
			cells = append(cells, c)
			if c.cols == 2 {
				c.r, c.cols = 0, 0
				cells = append(cells, c)
			}
		}
		m := image.NewRGBA(image.Rect(0, 0, len(cells)*f.Width, f.Height))
		fill(m, m.Rect, k.bg)
		f.drawLines(m, cells, false)
		f.drawText(m, cells)
		return m
	}
	m := image.NewRGBA(image.Rect(0, 0, w, f.Height))
	fill(m, m.Rect, k.bg)
	if k.text != "" && k.text != " " {
		c := cell{cluster: k.text, fg: k.fg, cols: uint8(k.cells)}
		if r, n := utf8.DecodeRuneInString(k.text); n == len(k.text) {
			c.r, c.cluster = r, ""
		}
		if k.style&styleBold != 0 {
			c.attr |= vt.Bold
		}
		if k.style&styleItalic != 0 {
			c.attr |= vt.Italic
		}
		f.drawText(m, []cell{c})
	}
	return m
}
