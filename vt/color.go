package vt

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/colornames"
)

// RGB is a color.
type RGB struct{ R, G, B uint8 }

func (c RGB) String() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// spec is the color as X11 writes it, in answers to a program.
func (c RGB) spec() string {
	return fmt.Sprintf("rgb:%02x%02x/%02x%02x/%02x%02x", c.R, c.R, c.G, c.G, c.B, c.B)
}

// Light reports whether dark text reads better on the color.
func (c RGB) Light() bool {
	return 299*int(c.R)+587*int(c.G)+114*int(c.B) > 128_000
}

// ParseColor parses a color as XParseColor does: #rgb, #rrggbb and longer,
// rgb:r/g/b, rgbi:r/g/b or a name.
func ParseColor(s string) (RGB, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	var c [3]uint8
	switch {
	case strings.HasPrefix(s, "#"):
		s = s[1:]
		n := len(s) / 3
		if n < 1 || n > 4 || len(s)%3 != 0 {
			return RGB{}, false
		}
		for i := range c {
			v, err := strconv.ParseUint(s[i*n:i*n+n], 16, 16)
			if err != nil {
				return RGB{}, false
			}
			// These are the high bits: #fff is not quite white.
			c[i] = uint8(v << (16 - 4*n) >> 8)
		}
	case strings.HasPrefix(s, "rgb:"), strings.HasPrefix(s, "rgbi:"):
		kind, s, _ := strings.Cut(s, ":")
		parts := strings.Split(s, "/")
		if len(parts) != 3 {
			return RGB{}, false
		}
		for i, part := range parts {
			if kind == "rgbi" {
				v, err := strconv.ParseFloat(part, 64)
				if err != nil || !(v >= 0 && v <= 1) {
					return RGB{}, false
				}
				c[i] = uint8(math.Round(v * 255))
				continue
			}
			v, err := strconv.ParseUint(part, 16, 16)
			if err != nil || len(part) > 4 {
				return RGB{}, false
			}
			c[i] = scale(v, len(part))
		}
	default:
		named, ok := colornames.Map[strings.ReplaceAll(s, " ", "")]
		return RGB{named.R, named.G, named.B}, ok
	}
	return RGB{c[0], c[1], c[2]}, true
}

// scale converts a value of n hexadecimal digits to 8 bits.
func scale(v uint64, n int) uint8 {
	top := uint64(1)<<(4*n) - 1
	return uint8((v*255 + top/2) / top)
}

// Theme is a set of colors.
type Theme struct {
	Foreground, Background RGB
	Cursor                 RGB
	// CursorText is the color of the text in a block cursor.
	CursorText RGB
	Selection  RGB
	Palette    [16]RGB
}

// Light reports whether the theme has a light background.
func (t *Theme) Light() bool { return t.Background.Light() }

// Dynamic colors of OSC 10 and up.
const (
	dynForeground = iota
	dynBackground
	dynCursor
	dynMouseFG
	dynMouseBG
	dynTekFG
	dynTekBG
	dynHighlight
	dynCount
)

// Colors are the colors in use: a theme with what a program changed.
type Colors struct {
	theme   Theme
	palette [256]RGB
	changed [256]bool
	dynamic [dynCount]*RGB
	version uint64
}

func (c *Colors) reset(theme Theme) {
	c.theme = theme
	c.resetPalette()
}

func (c *Colors) resetPalette() {
	c.version++
	c.changed = [256]bool{}
	for i := range c.palette {
		c.palette[i] = c.initial(uint8(i))
	}
}

func (c *Colors) resetDynamic() {
	c.version++
	c.dynamic = [dynCount]*RGB{}
}

// initial returns the palette color i of the theme. Above 15 the palette is
// the usual cube of 6×6×6 colors and 24 grays.
func (c *Colors) initial(i uint8) RGB {
	switch {
	case i < 16:
		return c.theme.Palette[i]
	case i >= 232:
		v := 8 + 10*(i-232)
		return RGB{v, v, v}
	}
	level := func(n uint8) uint8 {
		if n == 0 {
			return 0
		}
		return 55 + 40*n
	}
	i -= 16
	return RGB{level(i / 36), level(i / 6 % 6), level(i % 6)}
}

func (c *Colors) set(i uint8, v RGB) {
	c.version++
	c.palette[i], c.changed[i] = v, true
}

func (c *Colors) unset(i uint8) {
	c.version++
	c.palette[i], c.changed[i] = c.initial(i), false
}

func (c *Colors) dyn(i int) RGB {
	if v := c.dynamic[i]; v != nil {
		return *v
	}
	switch i {
	case dynBackground, dynMouseBG, dynTekBG:
		return c.theme.Background
	case dynCursor:
		return c.theme.Cursor
	case dynHighlight:
		return c.theme.Selection
	}
	return c.theme.Foreground
}

// Colors returns the colors in use. They stay valid until the next write.
func (t *Terminal) Colors() *Colors { return &t.colors }

// SetTheme changes the colors, except for those that a program set.
func (t *Terminal) SetTheme(theme Theme) {
	c := &t.colors
	light := c.theme.Light()
	c.theme = theme
	c.version++
	for i := range c.palette {
		if !c.changed[i] {
			c.palette[i] = c.initial(uint8(i))
		}
	}
	if t.modes[modeColorScheme] && light != theme.Light() {
		t.reportColorScheme()
	}
}

// Version changes whenever any of the colors does.
func (c *Colors) Version() uint64 { return c.version }

func (c *Colors) Foreground() RGB { return c.dyn(dynForeground) }
func (c *Colors) Background() RGB { return c.dyn(dynBackground) }
func (c *Colors) Cursor() RGB     { return c.dyn(dynCursor) }
func (c *Colors) Selection() RGB  { return c.dyn(dynHighlight) }

// CursorText returns the color of text in a block cursor.
func (c *Colors) CursorText() RGB {
	if c.dynamic[dynCursor] != nil {
		return c.Background()
	}
	return c.theme.CursorText
}

// Palette returns color i.
func (c *Colors) Palette(i uint8) RGB { return c.palette[i] }
