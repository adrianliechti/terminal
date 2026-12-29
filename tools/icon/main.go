// Command icon draws the application's icon, build/icon.png: a window with a
// tab, a prompt and a cursor. Its corners are round for Windows; macOS puts
// its own shape over them.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const (
	size   = 1024
	sample = 4 // per pixel and direction
)

// A shape has the points whose distance from it is not positive.
type shape func(x, y float64) float64

func box(x0, y0, x1, y1, radius float64) shape {
	return func(x, y float64) float64 {
		dx := max(x0+radius-x, x-x1+radius, 0)
		dy := max(y0+radius-y, y-y1+radius, 0)
		return math.Hypot(dx, dy) - radius
	}
}

// stroke is a line with round ends and corners.
func stroke(width float64, points ...[2]float64) shape {
	return func(x, y float64) float64 {
		d := math.Inf(1)
		for i := 1; i < len(points); i++ {
			a, b := points[i-1], points[i]
			vx, vy := b[0]-a[0], b[1]-a[1]
			t := min(max(((x-a[0])*vx+(y-a[1])*vy)/(vx*vx+vy*vy), 0), 1)
			d = min(d, math.Hypot(x-a[0]-t*vx, y-a[1]-t*vy))
		}
		return d - width/2
	}
}

func union(shapes ...shape) shape {
	return func(x, y float64) float64 {
		d := math.Inf(1)
		for _, s := range shapes {
			d = min(d, s(x, y))
		}
		return d
	}
}

// foot rounds the corner between a tab and what is below it.
func foot(x, y, radius, side float64) shape {
	return func(px, py float64) float64 {
		dx, dy := (px-x)*side, py-y
		if dx < 0 || dx > radius || dy < 0 || dy > radius {
			return 1
		}
		return radius - math.Hypot(dx, dy)
	}
}

type layer struct {
	shape    shape
	from, to color.RGBA // at y0 and y1
	y0, y1   float64
	alpha    float64
}

func rgb(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

func main() {
	const top, left, right, line = 96, 156, 536, 252
	layers := []layer{
		{box(16, 16, 1008, 1008, 200), rgb(0x757d89), rgb(0x4b515a), 16, line, 1},
		{box(618, 118, 806, 182, 32), rgb(0xffffff), rgb(0xffffff), 0, 1, 0.22},
		{union(
			box(left, top, right, line+80, 72), box(-100, line, 1124, 1124, 0),
			foot(left-48, line-48, 48, 1), foot(right+48, line-48, 48, -1),
		), rgb(0x343940), rgb(0x121417), top, 1008, 1},
		{stroke(100, [2]float64{292, 436}, [2]float64{506, 624}, [2]float64{292, 812}), rgb(0xffffff), rgb(0xd3d9e0), 380, 860, 1},
		{box(622, 500, 774, 856, 34), rgb(0x6ee7b7), rgb(0x10b981), 500, 856, 1},
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for py := range size {
		for px := range size {
			var r, g, b, face float64
			for i := range sample * sample {
				x := float64(px) + (float64(i%sample)+0.5)/sample
				y := float64(py) + (float64(i/sample)+0.5)/sample
				if layers[0].shape(x, y) > 0 {
					continue
				}
				face++
				var c [3]float64
				for _, l := range layers {
					if l.shape(x, y) > 0 {
						continue
					}
					t := min(max((y-l.y0)/(l.y1-l.y0), 0), 1)
					mix := func(old float64, from, to uint8) float64 {
						return old*(1-l.alpha) + l.alpha*(float64(from)*(1-t)+float64(to)*t)
					}
					c = [3]float64{mix(c[0], l.from.R, l.to.R), mix(c[1], l.from.G, l.to.G), mix(c[2], l.from.B, l.to.B)}
				}
				r, g, b = r+c[0], g+c[1], b+c[2]
			}
			if face > 0 {
				img.SetNRGBA(px, py, color.NRGBA{
					R: uint8(r/face + 0.5), G: uint8(g/face + 0.5), B: uint8(b/face + 0.5), A: uint8(255*face/(sample*sample) + 0.5),
				})
			}
		}
	}
	if err := os.MkdirAll("build", 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("build/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}
