package render

import (
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/adrianliechti/terminal/vt"
)

// Layer is a picture on the screen. A picture never changes: another one has
// another ID.
type Layer struct {
	ID     uint64
	Bounds image.Rectangle // in the view; the picture is scaled to it
	Image  *image.RGBA     // premultiplied
}

var lastID atomic.Uint64

func newID() uint64 { return lastID.Add(1) }

// Range is a part of a line: the columns From up to To, without To.
type Range struct {
	Line     int64
	From, To int
}

// State is what a view shows besides the content of the terminal.
type State struct {
	// Top is the first line that shows, and Offset how many of its pixels
	// are above the view.
	Top    int64
	Offset int

	Focused bool
	// Off hides what blinks: the cursor, text.
	CursorOff, BlinkOff bool
	// Cursor overrides the shape of the cursor.
	Selected func(line int64) (from, to int, ok bool)
	Matches  []Range
	Current  int     // the match that is the current one, -1 for none
	Hover    []Range // the link under the mouse
	Preedit  string  // text of the input method

	// BoldBright shows bold text in the bright variant of its color.
	BoldBright bool
	// Dim is how much the view fades into the background, up to 1.
	Dim float64
	// Flash is how strong the visual bell is, up to 1.
	Flash float64
	// Scrollbar is how visible the scroll bar is, up to 1.
	Scrollbar float64
	// Marks shows the prompts of failed commands at the scroll bar.
	Marks bool
}

// View draws one terminal. Draw may run while another goroutine uses the
// methods that are not Prepare.
type View struct {
	fonts   *Fonts
	size    image.Point
	padding image.Point // of all sides

	// Prepare and Draw use what follows.
	drawn *Fonts // the font of the tiles
	tiles map[uint64]*tile
	frame uint64

	flats   map[color.RGBA]Layer
	cursor  cursorKey
	cursors Layer
}

// tile is the picture of a row, up to its last column that has something.
type tile struct {
	layer Layer
	used  uint64 // the frame that showed it last
}

func NewView(f *Fonts) *View {
	return &View{fonts: f, tiles: map[uint64]*tile{}, flats: map[color.RGBA]Layer{}}
}

// SetFonts changes the font.
func (v *View) SetFonts(f *Fonts) { v.fonts = f }

// Fonts returns the font in use.
func (v *View) Fonts() *Fonts { return v.fonts }

// SetSize sets the size in pixels and the least space around the text.
func (v *View) SetSize(size, padding image.Point) { v.size, v.padding = size, padding }

// Grid returns how many cells fit.
func (v *View) Grid() (cols, rows int) {
	return max((v.size.X-2*v.padding.X)/v.fonts.Width, 1), max((v.size.Y-2*v.padding.Y)/v.fonts.Height, 1)
}

// Origin returns where the first cell is.
func (v *View) Origin() image.Point { return v.padding }

// Cell returns the line and column at a point, which can be outside of the
// text. right is set for the right half of the cell.
func (v *View) Cell(p image.Point, s State) (line int64, col int, right bool) {
	p = p.Sub(v.padding)
	y := p.Y + s.Offset
	line = s.Top + int64(math.Floor(float64(y)/float64(v.fonts.Height)))
	col = int(math.Floor(float64(p.X) / float64(v.fonts.Width)))
	return line, col, p.X-col*v.fonts.Width >= v.fonts.Width/2
}

// job is a row to draw.
type job struct {
	key    uint64
	y      int
	row    rowData
	images []picture
}

// Frame is what one frame needs from the terminal, for it to be drawn while
// the program goes on.
type Frame struct {
	fonts         *Fonts
	size, padding image.Point

	state   State
	bg      vt.RGB
	jobs    []job
	rows    []shown
	cursor  cursorKey
	at      image.Point
	bar     image.Rectangle
	barFG   vt.RGB
	flash   vt.RGB
	marks   []int
	preedit bool
}

type shown struct {
	key uint64
	y   int
}

// Prepare takes from the terminal what a frame needs. The terminal must not
// change in the meantime.
func (v *View) Prepare(t *vt.Terminal, s State) *Frame {
	colors := t.Colors()
	res := resolver{t: t, colors: colors, boldBright: s.BoldBright, reverse: t.ReverseColors()}
	res.fg, res.bg = colors.Foreground(), colors.Background()
	if res.reverse {
		res.fg, res.bg = res.bg, res.fg
	}
	f := &Frame{state: s, bg: res.bg, flash: res.fg, fonts: v.fonts, size: v.size, padding: v.padding}
	if v.drawn != v.fonts {
		v.drawn = v.fonts
		clear(v.tiles)
		v.cursor = cursorKey{}
	}

	height := v.fonts.Height
	last := s.Top + int64((v.size.Y+s.Offset)/height) + 1
	placements := t.Placements(s.Top, last)
	for line := s.Top; line < last; line++ {
		row := t.Line(line)
		if row == nil {
			continue
		}
		y := v.padding.Y + int(line-s.Top)*height - s.Offset
		if y >= v.size.Y {
			break
		}
		images := rowImages(t, row, line, placements, height)
		key, empty := v.rowKey(&res, row, line, s, images)
		if empty {
			continue
		}
		f.rows = append(f.rows, shown{key, y})
		if v.tiles[key] == nil {
			f.jobs = append(f.jobs, job{key: key, row: res.row(row, line, s), images: pictures(images, v.fonts)})
		}
	}

	f.barFG = res.fg
	if total := t.End() - t.First(); s.Scrollbar > 0 && total > 0 {
		_, rows := v.Grid()
		if total > int64(rows) {
			w := max(v.fonts.Width/2, 4)
			track := float64(v.size.Y - 2*v.line())
			h := max(track*float64(rows)/float64(total), float64(3*w))
			pos := float64(s.Top-t.First()) + float64(s.Offset)/float64(height)
			y := float64(v.line()) + (track-h)*pos/float64(total-int64(rows))
			f.bar = image.Rect(v.size.X-w-v.line(), int(y), v.size.X-v.line(), int(y+h))
		}
	}

	c := t.Cursor()
	line := c.Line
	if y := v.padding.Y + int(line-s.Top)*height - s.Offset; line >= s.Top && line < last {
		f.at = image.Pt(v.padding.X+c.Col*v.fonts.Width, y)
		if s.Preedit != "" {
			f.cursor = cursorKey{text: s.Preedit, fg: res.fg, bg: res.bg, cells: 1, kind: cursorPreedit}
		} else if c.Visible && !(s.CursorOff && s.Focused) {
			f.cursor = v.cursorOf(&res, t, c, s)
		}
	}
	return f
}

func (v *View) line() int { return max(v.fonts.line, 1) }

// rowKey identifies the picture of a row. empty is set if there is none.
func (v *View) rowKey(res *resolver, row *vt.Row, line int64, s State, images []vt.Placement) (key uint64, empty bool) {
	h := fnv.New64a()
	var buf [8]byte
	add := func(n int64) {
		for i := range buf {
			buf[i] = byte(n >> (8 * i))
		}
		h.Write(buf[:])
	}
	empty = row.Used() == 0 && len(images) == 0
	add(int64(row.Version))
	add(int64(res.colors.Version()))
	if res.reverse {
		add(1)
	}
	if s.BoldBright {
		add(2)
	}
	if s.BlinkOff && row.Blinks() {
		add(3)
	}
	if s.Selected != nil {
		if from, to, ok := s.Selected(line); ok && to > from {
			add(4)
			add(int64(from)<<32 | int64(to))
			empty = false
		}
	}
	for i, m := range s.Matches {
		if m.Line == line {
			add(5)
			add(int64(m.From)<<32 | int64(m.To))
			if i == s.Current {
				add(6)
			}
			empty = false
		}
	}
	for _, m := range s.Hover {
		if m.Line == line {
			add(7)
			add(int64(m.From)<<32 | int64(m.To))
		}
	}
	for _, p := range images {
		_, version := p.Image.Pixels()
		add(int64(version))
		add(int64(p.Z))
		add(p.Line)
		add(int64(p.Col)<<32 | int64(p.DX)<<16 | int64(p.DY))
		add(int64(p.Width)<<32 | int64(p.Height))
		add(int64(p.Source.Min.X)<<32 | int64(p.Source.Min.Y))
		add(int64(p.Source.Max.X)<<32 | int64(p.Source.Max.Y))
		add(int64(p.From)<<32 | int64(p.To))
	}
	return h.Sum64(), empty
}

// rowImages returns the images that reach into a row, with their lines
// relative to it.
func rowImages(t *vt.Terminal, row *vt.Row, line int64, all []vt.Placement, height int) []vt.Placement {
	var out []vt.Placement
	for _, p := range all {
		top := int(p.Line-line)*height + p.DY
		if top < height && top+p.Height > 0 {
			out = append(out, p)
		}
	}
	out = append(out, t.Placeholders(line, row)...)
	for i := range out {
		out[i].Line -= line
	}
	return out
}

// Draw returns the layers of a frame, the lowest first.
func (v *View) Draw(f *Frame) []Layer {
	v.frame++
	made := make([]*tile, len(f.jobs))
	var next atomic.Int64
	work := func() {
		for {
			i := int(next.Add(1)) - 1
			if i >= len(f.jobs) {
				return
			}
			j := &f.jobs[i]
			m := f.fonts.drawRow(&j.row, j.images, f.bg)
			made[i] = &tile{layer: Layer{ID: newID(), Image: m}}
		}
	}
	if n := min(runtime.GOMAXPROCS(0), (len(f.jobs)+3)/4); n <= 1 {
		work()
	} else {
		var wg sync.WaitGroup
		for range n {
			wg.Go(work)
		}
		wg.Wait()
	}
	for i := range f.jobs {
		v.tiles[f.jobs[i].key] = made[i]
	}

	layers := []Layer{v.flat(f.bg, 1, image.Rectangle{Max: f.size})}
	for _, r := range f.rows {
		t := v.tiles[r.key]
		t.used = v.frame
		if t.layer.Image == nil {
			continue
		}
		l := t.layer
		l.Bounds = l.Image.Rect.Add(image.Pt(f.padding.X, r.y))
		layers = append(layers, l)
	}
	if f.cursor.kind != cursorNone {
		if f.cursor != v.cursor {
			v.cursor = f.cursor
			v.cursors = Layer{ID: newID(), Image: f.fonts.drawCursor(f.cursor)}
		}
		l := v.cursors
		l.Bounds = l.Image.Rect.Add(f.at)
		if over := l.Bounds.Max.X - f.size.X; f.cursor.kind == cursorPreedit && over > 0 {
			l.Bounds = l.Bounds.Sub(image.Pt(min(over, l.Bounds.Min.X), 0))
		}
		layers = append(layers, l)
	}
	if !f.bar.Empty() {
		layers = append(layers, v.flat(f.barFG, 0.35*f.state.Scrollbar, f.bar))
	}
	if f.state.Dim > 0 {
		layers = append(layers, v.flat(f.bg, f.state.Dim, image.Rectangle{Max: f.size}))
	}
	if f.state.Flash > 0 {
		layers = append(layers, v.flat(f.flash, 0.25*f.state.Flash, image.Rectangle{Max: f.size}))
	}

	// Keep some rows that do not show, for scrolling back and forth.
	if len(v.tiles) > 3*len(f.rows)+64 {
		for key, t := range v.tiles {
			if t.used+30 < v.frame {
				delete(v.tiles, key)
			}
		}
	}
	return layers
}

// flat returns a layer of one color.
func (v *View) flat(c vt.RGB, alpha float64, r image.Rectangle) Layer {
	a := uint32(math.Round(min(max(alpha, 0), 1) * 255))
	key := color.RGBA{uint8(uint32(c.R) * a / 255), uint8(uint32(c.G) * a / 255), uint8(uint32(c.B) * a / 255), uint8(a)}
	l, ok := v.flats[key]
	if !ok {
		if len(v.flats) > 64 {
			clear(v.flats)
		}
		m := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for i := 0; i < len(m.Pix); i += 4 {
			m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = key.R, key.G, key.B, key.A
		}
		l = Layer{ID: newID(), Image: m}
		v.flats[key] = l
	}
	l.Bounds = r
	return l
}

// Compose draws layers into one picture.
func Compose(size image.Point, layers []Layer) *image.RGBA {
	out := image.NewRGBA(image.Rectangle{Max: size})
	for _, l := range layers {
		over(out, l)
	}
	return out
}

func over(dst *image.RGBA, l Layer) {
	r := l.Bounds.Intersect(dst.Rect)
	sw, sh := l.Image.Rect.Dx(), l.Image.Rect.Dy()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		sy := (y - l.Bounds.Min.Y) * sh / l.Bounds.Dy()
		d := dst.Pix[dst.PixOffset(r.Min.X, y):]
		for x := r.Min.X; x < r.Max.X; x++ {
			sx := (x - l.Bounds.Min.X) * sw / l.Bounds.Dx()
			s := l.Image.Pix[l.Image.PixOffset(sx, sy):]
			a := 255 - uint32(s[3])
			for k := range 4 {
				d[k] = uint8(uint32(s[k]) + (uint32(d[k])*a+127)/255)
			}
			d = d[4:]
		}
	}
}
