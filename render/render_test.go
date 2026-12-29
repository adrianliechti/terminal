package render

import (
	"fmt"
	"image"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/adrianliechti/terminal/config"
	"github.com/adrianliechti/terminal/vt"
)

func options(size float64) FontOptions {
	return FontOptions{Family: "Cascadia Mono", Size: size, Weight: 400, BoldWeight: 700, LineHeight: 1, CellWidth: 1}
}

func theme() vt.Theme {
	th := config.Builtin()[0].Theme()
	th.Foreground, th.Background = vt.RGB{R: 220, G: 220, B: 220}, vt.RGB{R: 20, G: 20, B: 30}
	return th
}

// sizes are those of cells that fonts and displays make.
var sizes = func() (list []image.Point) {
	for w := 3; w <= 40; w += 1 + w/12 {
		for _, h := range []int{w + 1, 2 * w, 2*w + 1, 2*w + 5} {
			list = append(list, image.Pt(w, h))
		}
	}
	return list
}()

func at(m *image.Alpha, x, y int) uint8 { return m.AlphaAt(x, y).A }

// arms are the lines of box drawing characters from the middle to the left,
// right, top and bottom: 1 is a light one, 2 heavy, 3 double.
var arms = map[rune][4]int{
	'─': {1, 1, 0, 0}, '━': {2, 2, 0, 0}, '│': {0, 0, 1, 1}, '┃': {0, 0, 2, 2},
	'┌': {0, 1, 0, 1}, '┐': {1, 0, 0, 1}, '└': {0, 1, 1, 0}, '┘': {1, 0, 1, 0},
	'├': {0, 1, 1, 1}, '┤': {1, 0, 1, 1}, '┬': {1, 1, 0, 1}, '┴': {1, 1, 1, 0}, '┼': {1, 1, 1, 1},
	'┏': {0, 2, 0, 2}, '┓': {2, 0, 0, 2}, '┗': {0, 2, 2, 0}, '┛': {2, 0, 2, 0}, '╋': {2, 2, 2, 2},
	'┠': {0, 1, 2, 2}, '┿': {2, 2, 1, 1}, '╂': {1, 1, 2, 2}, '╀': {1, 1, 2, 1}, '╼': {1, 2, 0, 0}, '╽': {0, 0, 1, 2},
	'═': {3, 3, 0, 0}, '║': {0, 0, 3, 3}, '╔': {0, 3, 0, 3}, '╗': {3, 0, 0, 3}, '╚': {0, 3, 3, 0}, '╝': {3, 0, 3, 0},
	'╠': {0, 3, 3, 3}, '╣': {3, 0, 3, 3}, '╦': {3, 3, 0, 3}, '╩': {3, 3, 3, 0}, '╬': {3, 3, 3, 3},
	'╒': {0, 3, 0, 1}, '╓': {0, 1, 0, 3}, '╪': {3, 3, 1, 1}, '╫': {1, 1, 3, 3},
	'╭': {0, 1, 0, 1}, '╮': {1, 0, 0, 1}, '╯': {1, 0, 1, 0}, '╰': {0, 1, 1, 0},
	'╴': {1, 0, 0, 0}, '╵': {0, 0, 1, 0}, '╶': {0, 1, 0, 0}, '╷': {0, 0, 0, 1},
}

// TestBoxes checks that lines meet at the edges of cells without a gap or a
// step, whatever the size.
func TestBoxes(t *testing.T) {
	straight := map[int][2]rune{1: {'─', '│'}, 2: {'━', '┃'}, 3: {'═', '║'}}
	for _, s := range sizes {
		for r, a := range arms {
			m := sprite(r, s.X, s.Y, 1)
			for side, kind := range a {
				var want *image.Alpha
				if kind > 0 {
					want = sprite(straight[kind][side/2], s.X, s.Y, 1)
				}
				length := s.Y
				if side >= 2 {
					length = s.X
				}
				for i := range length {
					p := [4]image.Point{{0, i}, {s.X - 1, i}, {i, 0}, {i, s.Y - 1}}[side]
					w, tiny := uint8(0), s.X < 8 || s.Y < 10 // lines reach every edge
					if want != nil {
						w = at(want, p.X, p.Y)
					}
					if got := at(m, p.X, p.Y); got != w && strings.ContainsRune("╭╮╯╰", r) {
						if d := int(got) - int(w); (d > 60 || d < -60) && !tiny {
							t.Fatalf("%c at %v: side %d has %d at %d, not %d\n%s", r, s, side, got, i, w, show(m))
						}
					} else if got < w || got > w && !tiny {
						t.Fatalf("%c at %v: side %d has %d at %d, not %d\n%s", r, s, side, got, i, w, show(m))
					}
				}
			}
		}
	}
}

func show(m *image.Alpha) string {
	var b strings.Builder
	for y := range m.Rect.Dy() {
		for x := range m.Rect.Dx() {
			b.WriteByte(" .:-=+*#%@"[int(at(m, x, y))*9/255])
		}
		b.WriteString("|\n")
	}
	return b.String()
}

// TestBlocks checks that the parts of a cell fill it together, and do not
// overlap.
func TestBlocks(t *testing.T) {
	for _, s := range sizes {
		for _, parts := range []string{"█", "▀▄", "▌▐", "▖▗▘▝", "▚▞", "▛▗", "▙▝", "▜▖", "▟▘"} {
			for y := range s.Y {
				for x := range s.X {
					sum := 0
					for _, r := range parts {
						sum += int(at(sprite(r, s.X, s.Y, 1), x, y))
					}
					if sum != 255 {
						t.Fatalf("%s at %v: %d at %d,%d", parts, s, sum, x, y)
					}
				}
			}
		}
		last := 0
		for _, list := range []string{"▁▂▃▄▅▆▇█", "▏▎▍▌▋▊▉█", " ░▒▓█"} {
			last = -1
			for _, r := range list {
				sum := 0
				if r != ' ' {
					for _, a := range sprite(r, s.X, s.Y, 1).Pix {
						sum += int(a)
					}
				}
				if sum < last || sum == last && s.X >= 8 && s.Y >= 8 {
					t.Fatalf("%c at %v is not more than the one before", r, s)
				}
				last = sum
			}
		}
	}
}

// TestPowerline checks that the separators reach the edges: a gap there
// is what everyone sees first.
func TestPowerline(t *testing.T) {
	for _, s := range sizes {
		right, left := sprite('\ue0b0', s.X, s.Y, 1), sprite('\ue0b2', s.X, s.Y, 1)
		if at(right, 0, s.Y/2) != 255 || at(left, s.X-1, s.Y/2) != 255 {
			t.Fatalf("%v: a gap in the middle\n%s\n%s", s, show(right), show(left))
		}
		for y := range s.Y {
			if y > 0 && y < s.Y-1 && at(right, 0, y) < 100 {
				t.Fatalf("%v: a gap in line %d\n%s", s, y, show(right))
			}
			for x := range s.X {
				if a, b := int(at(right, x, y)), int(at(left, s.X-1-x, y)); a-b > 2 || b-a > 2 {
					t.Fatalf("%v: they are no mirror images\n%s\n%s", s, show(right), show(left))
				}
			}
		}
		if at(right, s.X-1, s.Y/2) == 0 && s.X > 4 {
			t.Fatalf("%v: it does not reach the end\n%s", s, show(right))
		}
	}
}

// TestSprites draws all of them in all sizes. None may be empty or leave its
// cell.
func TestSprites(t *testing.T) {
	n := 0
	for r := rune(0x80); r < 0x1fc00; r++ {
		if !isSprite(r) {
			continue
		}
		n++
		for _, s := range []image.Point{{1, 1}, {1, 2}, {2, 3}, {7, 15}, {10, 21}, {33, 70}} {
			m := sprite(r, s.X, s.Y, max(s.Y/16, 1))
			if m == nil {
				t.Fatalf("%U is none", r)
			}
			if m.Rect != image.Rect(0, 0, s.X, s.Y) {
				t.Fatalf("%U at %v has %v", r, s, m.Rect)
			}
			some := false
			for _, a := range m.Pix {
				some = some || a > 0
			}
			if !some && s.X > 5 && r != '\u2800' {
				t.Fatalf("%U at %v is empty", r, s)
			}
		}
	}
	if n < 500 {
		t.Errorf("just %d sprites", n)
	}
}

// TestIncremental draws a session step by step, and everything anew after
// each step. Both have to be the same: rows that stay from the frame before
// must never show something old.
func TestIncremental(t *testing.T) {
	words := []string{
		"hello ", "漢字", "👩‍👩‍👧", "e\u0301", "\r\n", "\n", "\x1b[H", "\x1b[2J", "\x1b[K", "\x1b[1J", "\x1b[3;5r", "\x1b[r", "\x1b[L", "\x1b[M", "\x1b[S", "\x1b[T",
		"\x1b[31m", "\x1b[7m", "\x1b[0m", "\x1b[1;4:3;58;5;3m", "\x1b[5m", "\x1b[9;53m", "\x1b[44m", "\x1b[?5h", "\x1b[?5l", "\x1b[?25l", "\x1b[?25h", "\x1b[3 q", "\x1b[5 q", "\x1b[0 q",
		"\x1b[?1049h", "\x1b[?1049l", "\x1b]11;#203040\x07", "\x1b]111\x07", "\x1b]4;1;#00ff00\x07", "\x1b]104\x07", "\x1b]12;#ff0000\x07", "┌──┐", "\ue0b0", "\x1b(0lqk\x1b(B", "\x1b[3J", "\x1bc",
		"\x1b]8;;http://example.com\x07link\x1b]8;;\x07", "\x1b_Ga=T,f=24,s=2,v=2,c=4,r=2,i=1;/wAA/wAA/wAA/wAA\x1b\\", "\x1b_Ga=T,f=24,s=1,v=1,c=3,r=1,z=-1;AP8A\x1b\\", "\x1b_Ga=d\x1b\\",
		"\x1b_Ga=T,U=1,i=7,f=24,s=1,v=1,c=2,r=1,q=2;/wAA\x1b\\\x1b[38;5;7m\U0010EEEE\u0305\u0305\U0010EEEE\u0305\u030d\x1b[0m", "\x1b_Ga=d,d=I,i=7\x1b\\", "\x1bPq#1;2;100;0;0!9~-!9~\x1b\\", "\x1b#6", "\x1b[2;2H", "\x1b[10X", "\x1b[3@", "\x1b[3P",
	}
	seeds := uint64(25)
	if s := os.Getenv("SEEDS"); s != "" {
		fmt.Sscan(s, &seeds)
	}
	fonts := NewFonts(options(13))
	bigger := NewFonts(options(17))
	for seed := range seeds {
		r := rand.New(rand.NewPCG(seed, 5))
		f := fonts
		cols, rows := 22, 7
		term := vt.New(vt.Options{Cols: cols, Rows: rows, Scrollback: 30, CellWidth: f.Width, CellHeight: f.Height, Theme: theme()})
		size := image.Pt(cols*f.Width+9, rows*f.Height+11)
		view := NewView(f)
		view.SetSize(size, image.Pt(4, 4))
		var log []string
		from, to := vt.Point{}, vt.Point{}
		s := State{Focused: true, Current: -1}
		for step := range 60 {
			switch k := r.IntN(14); k {
			case 0:
				s.Focused = !s.Focused
			case 1:
				s.CursorOff, s.BlinkOff = r.IntN(2) == 0, r.IntN(2) == 0
			case 2:
				line := term.First() + int64(r.IntN(int(term.End()-term.First())))
				from, to = vt.Point{Line: line, Col: r.IntN(cols)}, vt.Point{Line: line + int64(r.IntN(4)), Col: r.IntN(cols + 1)}
			case 3:
				from, to = vt.Point{}, vt.Point{}
			case 4:
				s.Matches, s.Current = nil, -1
				for range r.IntN(3) {
					c := r.IntN(cols)
					s.Matches = append(s.Matches, Range{Line: term.Top() + int64(len(s.Matches)), From: c, To: min(c+3, cols)})
					s.Current = r.IntN(len(s.Matches)+1) - 1
				}
			case 5:
				s.Preedit = []string{"", "にほん", "abc"}[r.IntN(3)]
			case 6:
				s.Dim, s.Flash, s.Scrollbar = float64(r.IntN(2))*0.3, float64(r.IntN(2))*0.5, float64(r.IntN(2))
			case 7:
				if r.IntN(4) == 0 {
					if f = fonts; r.IntN(2) == 0 {
						f = bigger
					}
					cols, rows = r.IntN(25)+3, r.IntN(8)+1
					term.Resize(cols, rows, f.Width, f.Height)
					size = image.Pt(cols*f.Width+9, rows*f.Height+11)
					if view.Fonts() != f {
						view.SetFonts(f)
					}
					view.SetSize(size, image.Pt(4, 4))
					log = append(log, fmt.Sprintf("resize %dx%d", cols, rows))
				}
			default:
				w := words[r.IntN(len(words))]
				log = append(log, w)
				term.Write([]byte(w))
			}
			s.Top, s.Offset = term.Top(), 0
			if back := term.Top() - term.First(); back > 0 && r.IntN(4) == 0 {
				s.Top, s.Offset = term.First()+int64(r.IntN(int(back))), r.IntN(f.Height)
			}
			s.Selected = func(line int64) (int, int, bool) {
				if from == to || line < from.Line || line > to.Line {
					return 0, 0, false
				}
				a, b := 0, cols
				if line == from.Line {
					a = min(from.Col, cols)
				}
				if line == to.Line {
					b = min(to.Col, cols)
				}
				return a, b, a < b
			}
			got := Compose(size, view.Draw(view.Prepare(term, s)))
			fresh := NewView(f)
			fresh.SetSize(size, image.Pt(4, 4))
			want := Compose(size, fresh.Draw(fresh.Prepare(term, s)))
			for i := range got.Pix {
				if got.Pix[i] != want.Pix[i] {
					x, y := i%got.Stride/4, i/got.Stride
					t.Fatalf("seed %d step %d: the pixel at %d,%d (row %d) is %v, not %v; %+v\n%q", seed, step, x, y, (y-4)/f.Height,
						got.RGBAAt(x, y), want.RGBAAt(x, y), s, log)
				}
			}
		}
	}
}

// TestCells checks what is in which cell, with fonts of all sizes: nothing
// moves over long lines, and wide characters take two.
func TestCells(t *testing.T) {
	for _, size := range []float64{1, 5, 8, 11, 12.5, 14, 19.3, 28, 64} {
		f := NewFonts(options(size))
		if f.Width < 1 || f.Height < 1 {
			t.Fatalf("size %v has cells of %dx%d", size, f.Width, f.Height)
		}
		const cols = 60
		term := vt.New(vt.Options{Cols: cols, Rows: 3, CellWidth: f.Width, CellHeight: f.Height, Theme: theme()})
		term.Write([]byte("\x1b[?25l" + strings.Repeat("█ ", cols/2) + "\r\n漢\x1b[41m \x1b[0m \x1b[42m漢\x1b[0m\r\n\x1b[41mgjpqy|ÅÉ\x1b[0m"))
		v := NewView(f)
		full := image.Pt(cols*f.Width, 3*f.Height)
		v.SetSize(full, image.Point{})
		m := Compose(full, v.Draw(v.Prepare(term, State{Focused: true, Current: -1})))
		for x := range cols {
			c := m.RGBAAt(x*f.Width+f.Width/2, f.Height/2)
			if light := c.R > 200; light != (x%2 == 0) {
				t.Errorf("size %v: cell %d is %v", size, x, c)
				break
			}
		}
		for x, want := range map[int][3]bool{2: {true, false, false}, 3: {false, false, false}} {
			if c := m.RGBAAt(x*f.Width, f.Height); c.R > 100 != want[0] {
				t.Errorf("size %v: the background of cell %d is %v", size, x, c)
			}
		}
		// The rows below and above stay clean.
		for x := range 8 * f.Width {
			if c := m.RGBAAt(x, 2*f.Height-1); c.R > 100 && c.G < 60 {
				t.Errorf("size %v: the third row draws into the second", size)
				break
			}
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	f := NewFonts(options(28))
	term := vt.New(vt.Options{Cols: 200, Rows: 60, Scrollback: 1000, CellWidth: f.Width, CellHeight: f.Height, Theme: theme()})
	size := image.Pt(200*f.Width, 60*f.Height)
	line := "\x1b[32mfunc\x1b[0m main() { fmt.Println(\x1b[33m\"hello, 世界\"\x1b[0m) } // \x1b[2mcomment\x1b[0m ─────"
	for name, step := range map[string]func(i int){
		"all": func(i int) {
			fmt.Fprintf(writer{term}, "\x1b[H%s", strings.Repeat(fmt.Sprintf("%d %s\r\n", i, line), 59))
		},
		"scroll": func(i int) { fmt.Fprintf(writer{term}, "\r\n%d %s", i, line) },
		"typing": func(i int) { fmt.Fprintf(writer{term}, "\r%d", i) },
		"none":   func(int) {},
	} {
		b.Run(name, func(b *testing.B) {
			v := NewView(f)
			v.SetSize(size, image.Point{})
			for i := 0; b.Loop(); i++ {
				step(i)
				v.Draw(v.Prepare(term, State{Focused: true, Current: -1, Top: term.Top()}))
			}
		})
	}
}

type writer struct{ t *vt.Terminal }

func (w writer) Write(b []byte) (int, error) { w.t.Write(b); return len(b), nil }
