package vt

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// check tests what is always true of a terminal.
func (t *Terminal) check() error {
	s := t.scr
	if s.cur.x < 0 || s.cur.x >= t.cols || s.cur.y < 0 || s.cur.y >= t.rows {
		return fmt.Errorf("the cursor is at %d,%d of %d,%d", s.cur.x, s.cur.y, t.cols, t.rows)
	}
	if len(s.rows) != t.rows {
		return fmt.Errorf("it has %d rows, not %d", len(s.rows), t.rows)
	}
	if t.top < 0 || t.bottom >= t.rows || t.top >= t.bottom && t.rows > 1 || t.left < 0 || t.right >= t.cols {
		return fmt.Errorf("the margins are %d-%d, %d-%d of %d,%d", t.top, t.bottom, t.left, t.right, t.cols, t.rows)
	}
	versions := map[uint64]int64{}
	for n := t.First(); n < t.End(); n++ {
		r := t.Line(n)
		if n >= t.Top() && len(r.Cells) != t.cols || len(r.Cells) > t.cols {
			return fmt.Errorf("line %d has %d cells", n, len(r.Cells))
		}
		if m, ok := versions[r.Version]; ok && r.Version != 0 {
			return fmt.Errorf("lines %d and %d have the same version", m, n)
		}
		versions[r.Version] = n
		for x := range r.Cells {
			c := r.Cells[x]
			switch c.Width() {
			case Wide:
				if x+1 >= len(r.Cells) || r.Cells[x+1].Width() != SpacerTail {
					return fmt.Errorf("the wide character at %d in line %d has no second cell", x, n)
				}
			case SpacerTail:
				if x == 0 || r.Cells[x-1].Width() != Wide {
					return fmt.Errorf("the second cell at %d in line %d has no character", x, n)
				}
			case SpacerHead:
				if x != t.cols-1 || !r.Wrap {
					return fmt.Errorf("a cell at %d in line %d is reserved for the next line", x, n)
				}
			}
			t.Text(c) // finds its text
			t.Link(c)
		}
	}
	return nil
}

// dump is everything one can see.
func (t *Terminal) dump() string {
	var b strings.Builder
	for n := t.First(); n < t.End(); n++ {
		r := t.Line(n)
		fmt.Fprintf(&b, "%d %v %v:", n, r.Wrap, r.Mark)
		for i := range r.Cells[:r.Used()] {
			c := r.Cells[i]
			fmt.Fprintf(&b, " %q%d/%x/%x/%x", t.Text(c), c.Width(), c.Attr, c.FG, c.BG)
			if l := t.Link(c); l != nil {
				b.WriteString(l.URI)
			}
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "%+v %v %d-%d %d-%d\n%s", t.Cursor(), t.scr.cur.pending, t.top, t.bottom, t.left, t.right, describeImages(t))
	return b.String()
}

func corpus(tb testing.TB) [][]byte {
	var out [][]byte
	files, _ := filepath.Glob("testdata/xterm.js/*.in")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			tb.Fatal(err)
		}
		out = append(out, b)
	}
	for _, s := range []string{
		"漢字かな交じり文 e\u0301 👩‍👩‍👧 🇨🇭 \x1b[31mred\x1b[0m\r\n",
		"\x1b[?69h\x1b[3;9s\x1b[2;5r漢漢漢\x1b[M\x1b[L\x1b[@\x1b[P\x1b['}\x1b['~",
		"\x1b[?1049h\x1b[2J\x1b[Hvim\x1b[?1049l",
		"\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\\x1b]133;A\x07$ \x1b]133;B\x07ls\x1b]133;C\x07",
		"\x1b_Ga=T,f=24,s=1,v=1,c=3,r=2;/wAA\x1b\\\x1b_Ga=T,U=1,i=7,f=24,s=1,v=1,c=2,r=1;/wAA\x1b\\\U0010EEEE\u0305\u0305",
		"\x1bP0;1q\"1;1;8;6#1;2;100;0;0!8~-!8~\x1b\\",
		"\x1b[>31u\x1b[=5;2u\x1b[<9u\x1b[?u\x1b[>4;2m",
		"\x1b[5b\x1b[999999999b\x1b[999999999@\x1b[999999999L\x1b[999999999S\x1b[999999999T\x1b[999999999X",
		"\x1b[?45h\x1b[?1045h\b\b\b\b\b\x1b[?7l" + strings.Repeat("x", 100),
		"\x1b#3\x1b#6\x1b#8\x1b(0lqk\x1b(B\x0e\x0f\x1bN\x1bO",
		"\x1bP+q544e\x1b\\\x1bP$qm\x1b\\\x1b[?1;2;3$p\x1b]4;1;?\x07\x1b]10;?\x07\x1b[c\x1b[>c\x1b[6n",
	} {
		out = append(out, []byte(s))
	}
	return out
}

// FuzzTerminal writes something in one piece and byte by byte to terminals of
// different sizes. Both have to see the same, and nothing may break.
func FuzzTerminal(f *testing.F) {
	for i, b := range corpus(f) {
		f.Add(b, uint8(i*7), uint8(i*3), uint8(i*5))
	}
	f.Fuzz(func(t *testing.T, in []byte, w, h, w2 uint8) {
		if len(in) > 4096 {
			in = in[:4096]
		}
		options := Options{Cols: int(w)%90 + 1, Rows: int(h)%30 + 1, Scrollback: 50, CellWidth: 9, CellHeight: 19, ConPTY: h&1 == 1}
		one, two := New(options), New(options)
		stuck := time.AfterFunc(10*time.Second, func() { panic(fmt.Sprintf("stuck with %q in %+v, then %d", in, options, w2)) })
		defer stuck.Stop()
		start := time.Now()
		one.Write(in)
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("it took %v", d)
		}
		for i := range in {
			two.Write(in[i : i+1])
		}
		if err := one.check(); err != nil {
			t.Fatal(err)
		}
		if a, b := one.dump(), two.dump(); a != b {
			t.Fatalf("in one piece\n%s\nbyte by byte\n%s", a, b)
		}
		one.Resize(int(w2)%90+1, int(h)%17+1, 9, 19)
		if err := one.check(); err != nil {
			t.Fatalf("after a resize: %v", err)
		}
		one.Write(in)
		if err := one.check(); err != nil {
			t.Fatalf("after a resize and more output: %v", err)
		}
		one.Copy(Point{one.First(), 0}, Point{one.End(), 0}, false, true)
	})
}

// TestRandom mixes pieces of the corpus, which comes further than random
// bytes.
func TestRandom(t *testing.T) {
	all := corpus(t)
	seqs := []string{"\x1b[", "\x1b]", "\x1b\\", "\x07", "\x1bP", "\x1b_G", "\x18", "\x9b", "漢", "\u200d", "\ufe0f", "\u0301", "\r", "\n", "\t", "\b", "\x1bM", "\x1bD", "\x1b7", "\x1b8", "\x1b[?1049h", "\x1b[?1049l", "\x1b[!p", "\x1bc"}
	finals := "@ABCDEFGHIJKLMPSTXZ`abcdefghlmnrstux"
	seeds := uint64(300)
	if s := os.Getenv("SEEDS"); s != "" {
		fmt.Sscan(s, &seeds)
	}
	for seed := range seeds {
		r := rand.New(rand.NewPCG(seed, 1))
		cols, rows := r.IntN(60)+1, r.IntN(20)+1
		term := New(Options{Cols: cols, Rows: rows, Scrollback: r.IntN(40), CellWidth: 10, CellHeight: 20})
		var pins []*Pin
		for range 60 {
			var in []byte
			switch r.IntN(8) {
			case 0, 1:
				b := all[r.IntN(len(all))]
				from := r.IntN(len(b))
				in = b[from:min(len(b), from+r.IntN(200))]
			case 2, 3, 4:
				in = fmt.Appendf(nil, "\x1b[%d;%d%c", r.IntN(rows+3), r.IntN(cols+3), finals[r.IntN(len(finals))])
			case 5:
				in = []byte(seqs[r.IntN(len(seqs))])
			case 6:
				in = []byte(strings.Repeat("ab漢", r.IntN(cols)+1))
			case 7:
				cols, rows = r.IntN(60)+1, r.IntN(20)+1
				term.Resize(cols, rows, 10, 20)
				if len(pins) < 20 {
					pins = append(pins, term.Pin(term.First()+int64(r.IntN(int(term.End()-term.First()))), r.IntN(cols)))
				}
			}
			term.Write(in)
			if err := term.check(); err != nil {
				t.Fatalf("seed %d after %q: %v", seed, in, err)
			}
			term.Placements(term.First(), term.End()-1)
		}
	}
}
