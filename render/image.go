package render

import (
	"image"
	"sync"

	"golang.org/x/image/draw"

	"github.com/adrianliechti/terminal/vt"
)

// picture is an image, or a part of it, at its size and place in a row.
type picture struct {
	img  *image.RGBA
	at   image.Point
	clip image.Rectangle
	z    int32
}

func (p *picture) draw(m *image.RGBA) {
	drawOver(m.SubImage(p.clip.Intersect(m.Rect)).(*image.RGBA), p.img, p.at)
}

// pictures scales images for a row, unless they are at hand. It needs the
// terminal not to change.
func pictures(list []vt.Placement, f *Fonts) []picture {
	var out []picture
	for _, p := range list {
		// Nothing draws images that are larger than any screen.
		if p.Width <= 0 || p.Height <= 0 || p.Source.Empty() || p.Width > 16384 || p.Height > 16384 {
			continue
		}
		size := image.Pt(p.Width, p.Height)
		at := image.Pt(p.Col*f.Width+p.DX, int(p.Line)*f.Height+p.DY)
		q := picture{img: scale(p.Image, p.Source, size), at: at, clip: image.Rectangle{at, at.Add(size)}, z: p.Z}
		if p.Placeholder {
			q.clip = image.Rect(p.From*f.Width, 0, p.To*f.Width, f.Height)
		}
		out = append(out, q)
	}
	return out
}

type scaledKey struct {
	version uint64
	source  image.Rectangle
	size    image.Point
}

// scaled are images at the size they show in.
var scaled struct {
	sync.Mutex
	list  map[scaledKey]*image.RGBA
	bytes int
}

const maxScaled = 128 << 20

// scale returns a part of an image at a size.
func scale(m *vt.Image, source image.Rectangle, size image.Point) *image.RGBA {
	src, version := m.Pixels()
	key := scaledKey{version, source, size}
	scaled.Lock()
	defer scaled.Unlock()
	if s := scaled.list[key]; s != nil {
		return s
	}
	out := image.NewRGBA(image.Rectangle{Max: size})
	var by draw.Interpolator = draw.CatmullRom
	if source.Size() == size {
		by = draw.NearestNeighbor
	} else if size.X > 2*source.Dx() || size.X*size.Y > 1<<22 {
		by = draw.ApproxBiLinear
	}
	by.Scale(out, out.Rect, src, source, draw.Src, nil)
	if scaled.list == nil || scaled.bytes+len(out.Pix) > maxScaled {
		scaled.list, scaled.bytes = map[scaledKey]*image.RGBA{}, 0
	}
	scaled.list[key] = out
	scaled.bytes += len(out.Pix)
	return out
}
