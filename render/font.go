// Package render draws a terminal: rows of text with their decorations and
// images, as pictures that an application puts on the screen in layers.
package render

import (
	"image"
	"image/color"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/adrianliechti/scout/layout/font"
	"golang.org/x/image/vector"

	"github.com/adrianliechti/terminal/fonts"
)

// FontOptions choose the font of a terminal.
type FontOptions struct {
	Family     string  // the first one of a comma separated list that exists
	Size       float64 // in pixels of the screen
	Weight     int     // 400 is normal
	BoldWeight int     // 700 is bold
	Ligatures  bool
	LineHeight float64 // a factor, 1 is normal
	CellWidth  float64 // a factor, 1 is normal
}

const (
	styleBold = 1 << iota
	styleItalic
)

// face is a font with what has to be made up for it to have a style.
type face struct {
	font          *font.Font
	bold, oblique bool
}

// Fonts sets text in one font at one size. It can be used by any number of
// goroutines.
type Fonts struct {
	opts FontOptions
	// Width and Height are the size of a cell.
	Width, Height int

	size       float64
	baseline   int
	line       int // the thickness of a light line
	underline  int // the top of the underline
	strike     int
	overline   int
	xHeight    float64
	faces      [4]face
	composites [4]*font.Font // with fallback fonts for other scripts
	ligatures  bool

	mu      sync.Mutex
	glyphs  map[glyphKey]*glyph
	shapes  map[shapeKey][]placed
	sprites map[spriteKey]*glyph
}

type glyphKey struct {
	font          *font.Font
	id            uint16
	bold, oblique bool
	size          float32
	color         color.NRGBA // of a color glyph with parts in the text's color
}

// glyph is a picture of a glyph: coverage, or colors.
type glyph struct {
	mask *image.Alpha
	img  *image.RGBA
	off  image.Point // its corner from the pen on the baseline
}

type shapeKey struct {
	style uint8
	cells uint8 // 0 for a run of one cell per character
	text  string
}

type spriteKey struct {
	r    rune
	cols uint8
}

// placed is a glyph of a shaped text.
type placed struct {
	cell  int // of the text
	font  *font.Font
	id    uint16
	bold  bool
	slant bool
	size  float64
	x, y  float64 // from the cell's left edge and the baseline
}

// bundled returns whether a family is one that comes with the application.
func bundled(family string) (ligatures, ok bool) {
	name := strings.ToLower(strings.Join(strings.Fields(family), " "))
	name = strings.TrimSuffix(strings.TrimSuffix(name, " nf"), " pl")
	return name == "cascadia code", name == "cascadia code" || name == "cascadia mono"
}

var embedded = sync.OnceValue(func() (f [2]*font.Font) {
	f[0], _ = font.Parse(fonts.Regular, "Cascadia")
	f[1], _ = font.Parse(fonts.Italic, "Cascadia Italic")
	return f
})

// Families are the fixed-width fonts to choose from, of the ones that are
// installed and the bundled ones.
func Families() []string {
	out := []string{"Cascadia Mono", "Cascadia Code"}
	for _, name := range []string{
		"SF Mono", "Menlo", "Monaco", "Consolas", "Lucida Console", "Courier New",
		"JetBrains Mono", "JetBrainsMono Nerd Font", "Fira Code", "FiraCode Nerd Font", "Fira Mono",
		"Hack", "Hack Nerd Font", "Source Code Pro", "Iosevka", "Iosevka Term", "IBM Plex Mono",
		"MesloLGS NF", "Meslo LG M", "Inconsolata", "Ubuntu Mono", "DejaVu Sans Mono",
		"Liberation Mono", "Geist Mono", "Berkeley Mono", "Maple Mono", "Monaspace Neon",
		"Noto Sans Mono", "Roboto Mono", "Victor Mono", "Commit Mono", "Departure Mono",
	} {
		if installed(name) != nil {
			out = append(out, name)
		}
	}
	return out
}

func installed(family string) []*font.InstalledFace {
	if family == "" {
		return nil
	}
	return font.Installed(family)
}

// sfMono finds Apple's font for terminals, which is not installed for others
// to use by name.
var sfMono = sync.OnceValue(func() (f [2]*font.Font) {
	if runtime.GOOS != "darwin" {
		return f
	}
	f[0] = parseFile("/System/Library/Fonts/SFNSMono.ttf")
	f[1] = parseFile("/System/Library/Fonts/SFNSMonoItalic.ttf")
	return f
})

// variable returns a font at a weight, and whether it can be that bold.
func variable(f *font.Font, weight int) (*font.Font, bool) {
	for _, a := range f.Axes() {
		if a.Tag == "wght" {
			w := min(max(float64(weight), a.Min), a.Max)
			return f.Instance(map[string]float64{"wght": w}), true
		}
	}
	return f, false
}

// pick finds the face of a family.
func pick(family string, weight int, italic bool) (face, bool) {
	pair := [2]*font.Font{}
	if _, ok := bundled(family); ok {
		pair = embedded()
	} else if strings.EqualFold(family, "SF Mono") && installed(family) == nil {
		pair = sfMono()
	}
	if pair[0] != nil {
		f, oblique := pair[0], italic
		if italic && pair[1] != nil {
			f, oblique = pair[1], false
		}
		f, _ = variable(f, weight)
		return face{font: f, oblique: oblique}, true
	}
	var best *font.InstalledFace
	distance := math.Inf(1)
	for _, f := range installed(family) {
		d := 0.0
		if weight < f.Weight[0] {
			d = float64(f.Weight[0] - weight)
		} else if weight > f.Weight[1] {
			d = float64(weight - f.Weight[1])
		}
		if f.Italic != italic {
			d += 10_000
		}
		if f.Stretch[0] > 100 || f.Stretch[1] < 100 {
			d += 1000
		}
		if d < distance {
			best, distance = f, d
		}
	}
	if best == nil {
		return face{}, false
	}
	f := best.Font()
	if f == nil {
		return face{}, false
	}
	f, _ = variable(f, weight)
	return face{font: f, bold: weight >= 600 && best.Weight[1] < 600, oblique: italic && !best.Italic}, true
}

// NewFonts loads the fonts for a terminal.
func NewFonts(o FontOptions) *Fonts {
	if o.Weight == 0 {
		o.Weight = 400
	}
	if o.BoldWeight == 0 {
		o.BoldWeight = 700
	}
	if o.LineHeight <= 0 {
		o.LineHeight = 1
	}
	if o.CellWidth <= 0 {
		o.CellWidth = 1
	}
	o.Size = min(max(o.Size, 4), 400)
	f := &Fonts{
		opts: o, size: o.Size, ligatures: o.Ligatures,
		glyphs:  map[glyphKey]*glyph{},
		shapes:  map[shapeKey][]placed{},
		sprites: map[spriteKey]*glyph{},
	}
	family := "Cascadia Mono"
	for _, name := range strings.Split(o.Family, ",") {
		name = strings.Trim(strings.TrimSpace(name), `"'`)
		if _, ok := pick(name, o.Weight, false); ok {
			family = name
			break
		}
	}
	for style := range f.faces {
		weight := o.Weight
		if style&styleBold != 0 {
			weight = max(o.BoldWeight, o.Weight)
		}
		f.faces[style], _ = pick(family, weight, style&styleItalic != 0)
		f.composites[style] = font.WithFallback(f.faces[style].font, f.faces[style].oblique)
	}

	main := f.faces[0].font
	m := main.Metrics(1000)
	k := o.Size / 1000
	f.Width = max(int(math.Round(main.Advance('0', 1000)*k*o.CellWidth)), 1)
	natural := (m.Ascent + m.Descent + m.LineGap) * k
	f.Height = max(int(math.Round(natural*o.LineHeight)), 1)
	extra := (float64(f.Height) - natural + m.LineGap*k) / 2
	f.baseline = int(math.Round(extra + m.Ascent*k))
	f.xHeight = m.XHeight * k

	pos, thick := main.Underline(1000)
	if thick == 0 {
		pos, thick = 100, 50
	}
	f.line = max(int(math.Ceil(thick*k-0.1)), 1)
	f.underline = min(f.baseline+max(int(math.Round(pos*k)), 1), f.Height-f.line)
	f.strike = f.baseline - int(math.Round(f.xHeight/2)) - f.line/2
	f.overline = 0
	return f
}

// single returns the glyph for a character that is on its own in cols cells.
func (f *Fonts) spriteGlyph(r rune, cols int) *glyph {
	key := spriteKey{r, uint8(cols)}
	f.mu.Lock()
	g := f.sprites[key]
	f.mu.Unlock()
	if g != nil {
		return g
	}
	g = &glyph{mask: sprite(r, f.Width*cols, f.Height, f.line)}
	f.mu.Lock()
	f.sprites[key] = g
	f.mu.Unlock()
	return g
}

const maxShapes = 8192

// shape sets a text of one cell per character (cells is 0), or a single
// character of one or two cells.
func (f *Fonts) shape(style uint8, cells int, text string) []placed {
	key := shapeKey{style, uint8(cells), text}
	f.mu.Lock()
	p, ok := f.shapes[key]
	f.mu.Unlock()
	if ok {
		return p
	}
	if cells == 0 {
		p = f.shapeRun(style, text)
	} else {
		p = f.shapeCluster(style, cells, text)
	}
	f.mu.Lock()
	if len(f.shapes) >= maxShapes {
		clear(f.shapes)
	}
	key.text = strings.Clone(text)
	f.shapes[key] = p
	f.mu.Unlock()
	return p
}

// shapeRun sets a run of characters that the font has, with ligatures.
func (f *Fonts) shapeRun(style uint8, text string) (out []placed) {
	face := f.faces[style]
	run := face.font.NewRun(f.size)
	run.NoKern = true
	shift := f.center(face.font.Advance('0', f.size), 1)
	cell := 0
	var glyphs []font.Glyph
	for len(text) > 0 {
		gs, n, _, _ := run.Glyphs(text, glyphs[:0])
		for _, g := range gs {
			out = append(out, placed{
				cell: cell, font: g.Font, id: g.ID,
				bold: g.Bold || face.bold, slant: g.Oblique || face.oblique,
				size: g.At(f.size), x: shift + g.X, y: g.Y,
			})
		}
		glyphs = gs
		cell += utf8.RuneCountInString(text[:n])
		text = text[n:]
	}
	return out
}

// center returns how far to move something to be in the middle of cells.
func (f *Fonts) center(width float64, cells int) float64 {
	return math.Round((float64(f.Width*cells) - width) / 2)
}

// shapeCluster sets a character that can consist of several.
func (f *Fonts) shapeCluster(style uint8, cells int, text string) (out []placed) {
	face := f.faces[style]
	set := func(size float64) (gs []font.Glyph, width float64) {
		run := f.composites[style].NewRun(size)
		run.NoKern = true
		for rest := text; len(rest) > 0; {
			from := len(gs)
			more, n, _, adv := run.Glyphs(rest, gs)
			gs = more
			for i := from; i < len(gs); i++ {
				gs[i].X += width
			}
			width += adv
			rest = rest[n:]
		}
		return gs, width
	}
	size := f.size
	gs, width := set(size)
	if len(gs) == 0 {
		return nil
	}
	room := float64(f.Width * cells)
	own := gs[0].Font == face.font
	if !own {
		switch {
		case gs[0].Font != nil && gs[0].Font.HasColorGlyph(gs[0].ID):
			// Emoji are as large as they can be.
			size *= room / max(width, 1)
			if tall := float64(f.Height); size > tall {
				size = tall
			}
			gs, width = set(size)
		case width > room+0.5:
			size *= room / width
			gs, width = set(size)
		}
	}
	shift := f.center(width, cells)
	if own && width > room {
		shift = 0
	}
	for _, g := range gs {
		if g.Font == nil {
			continue
		}
		mine := g.Font == face.font
		p := placed{
			font: g.Font, id: g.ID, size: g.At(size), x: shift + g.X, y: g.Y,
			bold:  g.Bold || face.bold && mine || !mine && style&styleBold != 0 && !g.Font.Bold(),
			slant: g.Oblique || face.oblique && mine,
		}
		if g.Font.HasColorGlyph(g.ID) {
			p.bold = false
			// In the middle of the line instead of on the baseline.
			if _, y0, _, y1, ok := g.Font.ColorBounds(g.ID, p.size); ok {
				p.y = float64(f.Height)/2 - (y0+y1)/2 - float64(f.baseline)
			}
		}
		out = append(out, p)
	}
	return out
}

// draws reports whether the font has a character itself.
func (f *Fonts) draws(style uint8, r rune) bool { return f.faces[style].font.HasGlyph(r) }

func (f *Fonts) glyph(p placed, fg color.NRGBA) *glyph {
	key := glyphKey{p.font, p.id, p.bold, p.slant, float32(p.size), color.NRGBA{}}
	colored := p.font.HasColorGlyph(p.id)
	if colored {
		key.color = fg
	}
	f.mu.Lock()
	g := f.glyphs[key]
	f.mu.Unlock()
	if g != nil {
		return g
	}
	if colored {
		if c, ok := p.font.ColorGlyph(p.id, p.size, 0, fg, p.slant); ok {
			g = &glyph{img: c.Img, off: c.Off}
		}
	}
	if g == nil {
		g = rasterize(p.font, p.id, p.size, p.bold, p.slant)
	}
	f.mu.Lock()
	if len(f.glyphs) >= maxShapes {
		clear(f.glyphs)
	}
	f.glyphs[key] = g
	f.mu.Unlock()
	return g
}

const slant = 0.2 // of a made up italic

// rasterize draws the outline of a glyph.
func rasterize(f *font.Font, id uint16, size float64, bold, oblique bool) (g *glyph) {
	defer func() {
		if recover() != nil { // a broken font
			g = &glyph{}
		}
	}()
	segments := f.Outline(id)
	if len(segments) == 0 {
		return &glyph{}
	}
	k := float32(size / f.UnitsPerEm())
	at := func(p [2]float32) (x, y float32) {
		x, y = p[0]*k, p[1]*k
		if oblique {
			x -= y * slant
		}
		return x, y
	}
	x0, y0 := float32(math.Inf(1)), float32(math.Inf(1))
	x1, y1 := -x0, -y0
	points := [...]int{font.MoveTo: 1, font.LineTo: 1, font.QuadTo: 2, font.CubicTo: 3}
	for _, s := range segments {
		for _, p := range s.P[:points[s.Op]] {
			x, y := at(p)
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	offsets := []float32{0}
	if bold {
		d := float32(size) / 24
		offsets = []float32{-d / 2, 0, d / 2}
		x0, x1 = x0-d/2, x1+d/2
	}
	floor := func(v float32) int { return int(math.Floor(float64(v))) }
	left, top := floor(x0), floor(y0)
	w, h := floor(x1)+1-left, floor(y1)+1-top
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 {
		return &glyph{}
	}
	var z vector.Rasterizer
	z.Reset(w, h)
	for _, dx := range offsets {
		dx -= float32(left)
		dy := -float32(top)
		p := func(q [2]float32) (float32, float32) {
			x, y := at(q)
			return x + dx, y + dy
		}
		for _, s := range segments {
			switch s.Op {
			case font.MoveTo:
				z.ClosePath()
				z.MoveTo(p(s.P[0]))
			case font.LineTo:
				z.LineTo(p(s.P[0]))
			case font.QuadTo:
				ax, ay := p(s.P[0])
				bx, by := p(s.P[1])
				z.QuadTo(ax, ay, bx, by)
			case font.CubicTo:
				ax, ay := p(s.P[0])
				bx, by := p(s.P[1])
				cx, cy := p(s.P[2])
				z.CubeTo(ax, ay, bx, by, cx, cy)
			}
		}
		z.ClosePath()
	}
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	z.Draw(m, m.Rect, image.Opaque, image.Point{})
	return &glyph{mask: m, off: image.Pt(left, top)}
}

func parseFile(name string) *font.Font {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	f, err := font.Parse(data, "")
	if err != nil {
		return nil
	}
	return f
}
