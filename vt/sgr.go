package vt

import (
	"fmt"
	"strings"
)

// sgr changes the pen (SGR).
func (t *Terminal) sgr() {
	p := &t.parser
	pn := &t.scr.cur.pen
	for i := 0; i < p.n; {
		// A parameter and the ones that belong to it, separated by colons.
		end := i + 1
		for end < p.n && p.sub(end) {
			end++
		}
		a := p.arg(i)
		switch a {
		case 38, 48, 58:
			color, next, ok := p.color(i, end)
			end = next
			if !ok {
				break
			}
			switch a {
			case 38:
				pn.fg = color
			case 48:
				pn.bg = color
			case 58:
				pn.underline = color
				t.updateExtra()
			}
		case 4:
			switch {
			case end == i+1:
				pn.attr = pn.attr.WithUnderline(UnderlineSingle)
			case end == i+2:
				u := Underline(p.arg(i + 1))
				if p.arg(i+1) > int(UnderlineDashed) {
					u = UnderlineSingle
				}
				pn.attr = pn.attr.WithUnderline(u)
			}
		default:
			if end == i+1 {
				t.setAttr(a)
			}
		}
		i = end
	}
}

// color reads the color of parameter i (38, 48 or 58), whose group ends
// before end. It returns where the next group begins.
func (p *parser) color(i, end int) (c Color, next int, ok bool) {
	if end > i+1 {
		// 38:5:n, 38:2:r:g:b or 38:2:space:r:g:b, and maybe a tolerance
		switch p.arg(i + 1) {
		case 5:
			if end > i+2 {
				return Indexed(uint8(p.arg(i + 2))), end, true
			}
		case 2:
			rgb := i + 2
			if end > i+5 {
				rgb++
			}
			if end >= rgb+3 {
				return p.rgb(rgb), end, true
			}
		}
		return 0, end, false
	}
	if i+1 >= p.n {
		return 0, end, false
	}
	switch p.arg(i + 1) {
	case 5:
		if i+2 < p.n {
			return Indexed(uint8(p.arg(i + 2))), i + 3, true
		}
	case 2:
		if i+4 < p.n {
			return p.rgb(i + 2), i + 5, true
		}
	default:
		return 0, end, false
	}
	return 0, p.n, false
}

func (p *parser) rgb(i int) Color {
	return Direct(RGB{uint8(p.arg(i)), uint8(p.arg(i + 1)), uint8(p.arg(i + 2))})
}

func (t *Terminal) setAttr(a int) {
	pn := &t.scr.cur.pen
	switch a {
	case 0:
		pn.fg, pn.bg = 0, 0
		pn.attr &= protected
		if pn.underline != 0 {
			pn.underline = 0
			t.updateExtra()
		}
	case 1:
		pn.attr |= Bold
	case 2:
		pn.attr |= Faint
	case 3:
		pn.attr |= Italic
	case 5, 6:
		pn.attr |= Blink
	case 7:
		pn.attr |= Inverse
	case 8:
		pn.attr |= Invisible
	case 9:
		pn.attr |= Strikethrough
	case 21:
		pn.attr = pn.attr.WithUnderline(UnderlineDouble)
	case 22:
		pn.attr &^= Bold | Faint
	case 23:
		pn.attr &^= Italic
	case 24:
		pn.attr &^= underlineMask
	case 25:
		pn.attr &^= Blink
	case 27:
		pn.attr &^= Inverse
	case 28:
		pn.attr &^= Invisible
	case 29:
		pn.attr &^= Strikethrough
	case 39:
		pn.fg = 0
	case 49:
		pn.bg = 0
	case 53:
		pn.attr |= Overline
	case 55:
		pn.attr &^= Overline
	case 59:
		pn.underline = 0
		t.updateExtra()
	default:
		switch {
		case a >= 30 && a <= 37:
			pn.fg = Indexed(uint8(a - 30))
		case a >= 40 && a <= 47:
			pn.bg = Indexed(uint8(a - 40))
		case a >= 90 && a <= 97:
			pn.fg = Indexed(uint8(a - 90 + 8))
		case a >= 100 && a <= 107:
			pn.bg = Indexed(uint8(a - 100 + 8))
		}
	}
}

// sgrReport returns the parameters that make up the pen (DECRQSS).
func (p *pen) sgrReport() string {
	var b strings.Builder
	b.WriteString("0")
	for _, a := range [...]struct {
		attr Attr
		code string
	}{
		{Bold, "1"}, {Faint, "2"}, {Italic, "3"}, {underlineMask, "4"}, {Overline, "53"},
		{Blink, "5"}, {Inverse, "7"}, {Invisible, "8"}, {Strikethrough, "9"},
	} {
		if p.attr&a.attr == 0 {
			continue
		}
		u := p.attr.Underline()
		if a.attr == underlineMask && u == UnderlineDouble {
			b.WriteString(";21")
			continue
		}
		b.WriteString(";" + a.code)
		if a.attr == underlineMask && u != UnderlineSingle {
			fmt.Fprintf(&b, ":%d", u)
		}
	}
	color := func(c Color, base int) {
		if rgb, ok := c.RGB(); ok {
			fmt.Fprintf(&b, ";%d:2::%d:%d:%d", base+8, rgb.R, rgb.G, rgb.B)
		} else if i, ok := c.Index(); ok {
			switch {
			case i < 8 && base != 50:
				fmt.Fprintf(&b, ";%d", base+int(i))
			case i < 16 && base != 50:
				fmt.Fprintf(&b, ";%d", base+60+int(i)-8)
			default:
				fmt.Fprintf(&b, ";%d:5:%d", base+8, i)
			}
		}
	}
	color(p.fg, 30)
	color(p.bg, 40)
	color(p.underline, 50)
	return b.String()
}
