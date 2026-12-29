package pane

import (
	"errors"
	"image"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/render"
)

// Native returns surfaces above the page of a window of go-shell.
func Native(renderer *shell.Renderer) (Surface, error) {
	if renderer == nil {
		return nil, errors.New("the window has no renderer")
	}
	s, err := renderer.NewSurface()
	if err != nil {
		return nil, err
	}
	return &native{surface: s, known: map[uint64]bool{}}, nil
}

type native struct {
	surface interface {
		Present(image.Rectangle, []shell.Layer) error
		Close()
	}
	known map[uint64]bool // the pictures that the surface has
	list  []shell.Layer
}

func (n *native) Present(bounds image.Rectangle, layers []render.Layer) error {
	n.list = n.list[:0]
	known := make(map[uint64]bool, len(layers))
	for _, l := range layers {
		if l.Bounds.Empty() || known[l.ID] {
			continue
		}
		out := shell.Layer{ID: l.ID, Bounds: l.Bounds, Size: l.Image.Rect.Size()}
		if !n.known[l.ID] {
			out.Updates = []*image.RGBA{l.Image}
		}
		known[l.ID] = true
		n.list = append(n.list, out)
	}
	n.known = known
	return n.surface.Present(bounds, n.list)
}

func (n *native) Close() { n.surface.Close() }
