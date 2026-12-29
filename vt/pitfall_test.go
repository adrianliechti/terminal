package vt

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The tests here are for what other terminals got wrong at some time. The
// numbers are those of Ghostty (GT) and Windows Terminal (WT).

func heap() uint64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func apc(control string, data []byte) string {
	return "\x1b_G" + control + ";" + base64.StdEncoding.EncodeToString(data) + "\x1b\\"
}

func deflate(data []byte) []byte {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write(data)
	w.Close()
	return b.Bytes()
}

// hugePNG says that it has 60000 × 60000 pixels, and has none.
func hugePNG() []byte {
	head := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32([]byte("IHDR"), 60000), 60000)
	head = append(head, 8, 6, 0, 0, 0)
	out := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), head...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(head))
}

// TestHostile writes what a file with bad intentions, or just random bytes,
// could have. Nothing may take long or a lot of memory (GT 9962, GT 13160,
// WT 5540).
func TestHostile(t *testing.T) {
	bomb := deflate(make([]byte, 200<<20))
	many := func(n int, f func(i int) string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(f(i))
		}
		return b.String()
	}
	for name, in := range map[string]string{
		"counts": many(300, func(i int) string {
			return "\x1b[2147483647" + string("@ABCDEFGHIJKLMPSTXZ`abcdefghlmnrst"[i%34])
		}),
		"repeat":       many(200, func(int) string { return "x\x1b[2147483647b漢\x1b[2147483647b" }),
		"parameters":   "\x1b[" + strings.Repeat("1;", 1<<20) + "m",
		"title":        "\x1b]2;" + strings.Repeat("title", 4<<20),
		"no end":       "\x1bP" + strings.Repeat("x", 32<<20),
		"picture":      "\x1b_Gf=32,s=1,v=1;" + strings.Repeat("AAAA", 8<<20),
		"titles":       many(200_000, func(i int) string { return fmt.Sprintf("\x1b]2;%d\x07\x1b[22t", i) }),
		"keyboards":    many(200_000, func(int) string { return "\x1b[>1u" }),
		"links":        many(200_000, func(i int) string { return fmt.Sprintf("\x1b]8;;http://example.com/%d\x07x", i) }),
		"long links":   many(300, func(i int) string { return fmt.Sprintf("\x1b]8;;http://%d%s\x07x", i, strings.Repeat("x", 100_000)) }),
		"colors":       many(300_000, func(i int) string { return fmt.Sprintf("\x1b[4;58;2;%d;%d;%dmx", i&255, i>>8&255, i>>16) }),
		"clusters":     many(300_000, func(i int) string { return string(rune(0x4e00+i%20000)) + string(rune(0x300+i/20000)) }),
		"tall cluster": "e" + strings.Repeat("\u0301", 4<<20),
		"joined":       strings.Repeat("👩\u200d", 200_000),
		"flags":        strings.Repeat("🇨🇭", 200_000),
		"sixel repeat": "\x1bPq" + strings.Repeat("!2147483647~-", 2000) + "\x1b\\",
		"sixel size":   "\x1bPq\"1;1;2147483647;2147483647~\x1b\\",
		"sixel colors": "\x1bPq" + many(100_000, func(i int) string { return fmt.Sprintf("#%d;2;1;2;3~", i) }) + "\x1b\\",
		"picture size": apc("a=T,f=32,s=2147483647,v=2147483647", []byte("x")),
		"picture bomb": apc("a=T,f=32,s=10000,v=5000,o=z", bomb),
		"larger bomb":  apc("a=T,f=32,s=1,v=1,o=z", bomb),
		"png":          apc("a=T,f=100", hugePNG()),
		"pictures":     many(30_000, func(i int) string { return apc(fmt.Sprintf("a=T,f=24,s=1,v=1,i=%d", i+1), []byte{1, 2, 3}) }),
		"placements":   apc("a=t,f=24,s=1,v=1,i=1", []byte{1, 2, 3}) + many(100_000, func(i int) string { return fmt.Sprintf("\x1b_Ga=p,i=1,p=%d\x1b\\", i+1) }),
		"huge place":   apc("a=T,f=24,s=1,v=1,c=2147483647,r=2147483647", []byte{1, 2, 3}),
		"frames":       apc("a=t,f=24,s=100,v=100,i=1", make([]byte, 30_000)) + many(3_000, func(i int) string { return apc("a=f,f=24,s=100,v=100,i=1", make([]byte, 30_000)) }),
		"relative":     apc("a=T,f=24,s=1,v=1,i=1,p=1", []byte{1, 2, 3}) + many(20_000, func(i int) string { return fmt.Sprintf("\x1b_Ga=p,i=1,p=%d,P=1,Q=%d,H=1\x1b\\", i+2, i+1) }),
		"rectangles": many(2000, func(int) string {
			return "\x1b[120;1;1;50;120$x\x1b[1;1;50;120;1;2;2;1$v\x1b[1;1;50;120;1;7$r\x1b[1;1;1;1;50;120*y"
		}),
		"scrolling":     many(30_000, func(int) string { return "\x1b[50S\x1b[50T\x1b[50L\x1b[50M" }),
		"screens":       many(50_000, func(int) string { return "\x1b[?1049hx\x1b[?1049l" }),
		"132 columns":   many(3000, func(int) string { return "\x1b[?40h\x1b[?3h\x1b[?3l" }),
		"marks":         many(200_000, func(int) string { return "\x1b]133;A\x07$ \x1b]133;B\x07\x1b]133;C\x07\r\n\x1b]133;D;1\x07" }),
		"notifications": many(100_000, func(i int) string { return fmt.Sprintf("\x1b]99;i=%d:d=0;part\x1b\\", i) }),
		"palette":       "\x1b]4;" + strings.Repeat("1;?;", 500_000) + "\x07",
		"replies":       strings.Repeat("\x1b[c\x1b[6n\x1b[?u\x1b[18t", 100_000),
		"tabs":          strings.Repeat("\x1b[2147483647I\x1bH\x1b[2147483647Z\x1b[3g\x1b[?5W", 50_000),
		"bytes": string(func() []byte {
			r := rand.New(rand.NewPCG(3, 4))
			b := make([]byte, 4<<20)
			for i := range b {
				b[i] = byte(r.Uint32())
			}
			return b
		}()),
	} {
		t.Run(name, func(t *testing.T) {
			before := heap()
			term := New(Options{Cols: 120, Rows: 50, Scrollback: 1000, CellWidth: 10, CellHeight: 20, Reports: true})
			start := time.Now()
			for p := []byte(in); len(p) > 0; {
				n := min(len(p), 64<<10)
				term.Write(p[:n])
				p = p[n:]
			}
			if d := time.Since(start); d > 15*time.Second {
				t.Errorf("it took %v", d)
			} else if d > 500*time.Millisecond {
				t.Logf("it took %v", d)
			}
			limit := uint64(100 << 20)
			if name == "frames" || name == "sixel repeat" {
				limit = 330 << 20 // what pictures may need
			}
			if after := heap(); after > before+limit {
				t.Errorf("it needs %d MB", (after-before)>>20)
			} else if after > before+(20<<20) {
				t.Logf("it needs %d MB", (after-before)>>20)
			}
			if err := term.check(); err != nil {
				t.Error(err)
			}
			// It still works.
			term.Write([]byte("\x18\x1b\\\x1bcfine"))
			if s := term.Text(term.Line(term.Top()).Cells[0]); s != "f" {
				t.Errorf("then it shows %q", s)
			}
		})
	}
}

// TestReplies checks that a program cannot make the terminal type something
// of its choice, such as a command. Many had to fix that: CVE-2003-0063
// (xterm), CVE-2022-45063 (xterm), CVE-2024-38396 (iTerm2), CVE-2024-56803
// (Ghostty).
func TestReplies(t *testing.T) {
	var got []byte
	term := New(Options{Cols: 80, Rows: 24, CellWidth: 10, CellHeight: 20})
	term.Handler.Reply = func(b []byte) { got = append(got, b...) }
	const evil = "\rtouch /tmp/evil\r\n;touch /tmp/evil"
	plain := regexp.MustCompile(`touch|evil`)
	for _, in := range []string{
		"\x1b]2;%s\x07\x1b[21t", "\x1b]1;%s\x07\x1b[20t", "\x1b]0;%s\x07\x1b[21t", "\x1b]l%s\x1b\\\x1b[21t",
		"\x1bP$q%s\x1b\\", "\x1bP$q%sm\x1b\\", "\x1bP+q%s\x1b\\", "\x1bP+q" + fmt.Sprintf("%x", evil) + "\x1b\\",
		"\x1b]50;%s\x07\x1b]50;?\x07", "\x1b]4;1;%s\x07\x1b]4;1;?\x07", "\x1b]10;%s\x07\x1b]10;?\x07", "\x1b]7;file:///%s\x07",
		"\x1b_Gi=1,a=q,%s;AAAA\x1b\\", "\x1b_Gi=1,a=T,f=100;%s\x1b\\", "\x1b_Gi=1,a=T,t=f,f=100;" + base64.StdEncoding.EncodeToString([]byte("/tmp/"+evil)) + "\x1b\\",
		"\x1b]52;c;%s\x07\x1b]52;c;?\x07", "\x1b]52;%s;?\x07", "\x1b]99;i=%s:p=?;x\x1b\\", "\x1b]133;A;%s\x07", "\x1b]66;%s\x1b\\", "\x05", "\x1b[%sn", "\x1b]%s\x07",
		"\x1b]21;%s=?\x07", "\x1b]22;?%s\x07", "\x1b]1337;ReportVariable=%s\x07", "\x1b]1337;SetMark=%s\x07",
	} {
		got = nil
		term.Write([]byte(strings.ReplaceAll(in, "%s", evil)))
		if plain.Match(got) {
			t.Errorf("%q makes it reply %q", in, got)
		}
		for _, b := range got {
			// The reply to a status report may be printable, never a line.
			if b == '\r' || b == '\n' {
				t.Errorf("%q makes it reply a line: %q", in, got)
				break
			}
		}
		term.Write([]byte("\x18\x1b\\\x1bc"))
	}
}

// TestMemory writes a lot of everything. What has left the history has to
// leave the memory too (GT 9962: gigabytes with a program that uses many
// clusters and links).
func TestMemory(t *testing.T) {
	term := New(Options{Cols: 100, Rows: 40, Scrollback: 2000, CellWidth: 10, CellHeight: 20})
	write := func(from, to int) {
		var b strings.Builder
		for i := from; i < to; i++ {
			fmt.Fprintf(&b, "\x1b]8;id=%d;http://example.com/%d\x07\x1b[4;58;5;%dm%c%c e%c 👩‍👩‍👧\x1b[0m\x1b]8;;\x07", i, i, i&255, 0x4e00+i%9000, 0x300+i%90, 0x300+i/90%60)
			if i%10 == 0 {
				b.WriteString("\x1b]133;A\x07\r\n" + apc("a=T,f=24,s=8,v=8,c=2,r=1", bytes.Repeat([]byte{byte(i)}, 8*8*3)))
			}
			if b.Len() > 1<<20 {
				term.Write([]byte(b.String()))
				b.Reset()
			}
		}
		term.Write([]byte(b.String()))
	}
	write(0, 15_000)
	before := heap()
	write(15_000, 60_000)
	if after := heap(); after > before+before/4+(2<<20) {
		t.Errorf("it grew from %d to %d KB", before>>10, after>>10)
	}
	if err := term.check(); err != nil {
		t.Error(err)
	}
}

// TestReflow changes the size many times. The text stays the same, the
// cursor stays at its character, and so do pins (GT 12298, WT 4200, and
// everyone else).
func TestReflow(t *testing.T) {
	words := strings.Fields("the quick 漢字 fox 👩‍👩‍👧 e\u0301clair x ─── a-very-long-word-that-does-not-fit-on-narrow-screens 🇨🇭 hello")
	for seed := range uint64(200) {
		r := rand.New(rand.NewPCG(seed, 9))
		cols := r.IntN(70) + 10
		term := New(Options{Cols: cols, Rows: r.IntN(20) + 3, Scrollback: 100_000, CellWidth: 10, CellHeight: 20})
		var b strings.Builder
		for range r.IntN(60) + 1 {
			for range r.IntN(20) {
				b.WriteString(words[r.IntN(len(words))] + strings.Repeat(" ", r.IntN(3)/2+1))
			}
			if r.IntN(5) == 0 {
				b.WriteString("\t\x1b[41m colored to the end\x1b[K\x1b[0m")
			}
			b.WriteString("\r\n")
		}
		term.Write([]byte(b.String() + "$ at the prompt"))
		text := func() string { from, to := term.All(); return term.Copy(from, to, false, true) }
		// The character, in the text without the blanks: they may come and
		// go at the ends of lines.
		at := func(p Point) string {
			s := term.Copy(Point{term.First(), 0}, p, false, true)
			return strings.Join(strings.Fields(s), "")
		}
		want := text()
		type mark struct {
			pin    *Pin
			before string
		}
		var marks []mark
		for range 5 {
			line := term.First() + int64(r.IntN(int(term.End()-term.First())))
			if used := term.Line(line).Used(); used > 0 {
				pin := term.Pin(line, r.IntN(used))
				marks = append(marks, mark{pin, at(Point{pin.Line, pin.Col})})
			}
		}
		cursor := at(term.cursorPoint())
		var sizes []string
		for range 12 {
			w, h := r.IntN(100)+2, r.IntN(30)+1
			sizes = append(sizes, fmt.Sprintf("%dx%d", w, h))
			term.Resize(w, h, 10, 20)
			if err := term.check(); err != nil {
				t.Fatalf("seed %d after %v: %v", seed, sizes, err)
			}
			if got := text(); got != want {
				t.Fatalf("seed %d after %v:\n%s\nwas\n%s", seed, sizes, got, want)
			}
			if got := at(term.cursorPoint()); got != cursor {
				t.Fatalf("seed %d after %v: the cursor is after %q, was after %q", seed, sizes, got, cursor)
			}
			for _, m := range marks {
				if got := at(Point{m.pin.Line, m.pin.Col}); m.pin.Gone || got != m.before {
					t.Fatalf("seed %d after %v: a mark is after %q, was after %q", seed, sizes, got, m.before)
				}
			}
		}
	}
}

func (t *Terminal) cursorPoint() Point {
	c := t.Cursor()
	if t.scr.cur.pending {
		c.Col++
	}
	return Point{c.Line, c.Col}
}

// TestSmall has all sizes that a window can shrink to, with what programs
// do at that moment (WT 2630, a split of nothing, a minimized window).
func TestSmall(t *testing.T) {
	term := New(Options{Cols: 0, Rows: -3, Scrollback: 10})
	for _, size := range [][4]int{{0, 0, 0, 0}, {1, 1, 0, 0}, {-1, 5, 1, 1}, {2, 1, 10, 20}, {1, 2, 10, 20}, {1 << 30, 2, 10, 20}, {2, 1 << 30, 10, 20}, {80, 24, 10, 20}, {1, 1, 1000, 1000}} {
		term.Resize(size[0], size[1], size[2], size[3])
		for _, b := range corpus(t) {
			term.Write(b)
			if err := term.check(); err != nil {
				t.Fatalf("%v: %v", size, err)
			}
			term.Write([]byte("\x18\x1b\\"))
		}
	}
}

// TestGhosttyIssues has the smaller ones of them.
func TestGhosttyIssues(t *testing.T) {
	for _, c := range []struct {
		name       string
		cols, rows int
		in, want   string
	}{
		{"12581: a mark at the end of a line", 2, 2, "xå\u0332", "xå\u0332"},
		{"12596: a selector after a joiner", 10, 2, "\x1b[?2027h\U0001F3F4\u200d\u2620\ufe0fx", "\U0001F3F4\u200d\u2620\ufe0fx"},
		{"2817: half of a wide character erased", 30, 1, "x食べて下さい\x1b[1;6H\x1b[4X", "x食べ    さい"},
		{"5930: all in one sequence", 10, 1, "\x1b[4:3;38;2;51;51;51;48;2;170;170;170;58;2;255;97;136mx", "x"},
		{"wide characters around the end of a line", 8, 3, ".......😀abcde😀......", ".......😀abcde😀......"},
		{"a wide character on one column", 1, 3, "漢x", " x"},
		{"a tab in the last column", 5, 2, "abcd\t\tx", "abcdx"},
		{"no break after a full line and CR LF", 5, 3, "abcde\r\nx", "abcde\nx"},
		{"backspace after a full line", 5, 2, "abcde\bX", "abcXe"},
		{"a half of UTF-8", 9, 1, "a\xe6\xbcb\xffc\xed\xa0\x80d", "a�b�c���d"},
	} {
		term := New(Options{Cols: c.cols, Rows: c.rows, Scrollback: 10, CellWidth: 10, CellHeight: 20})
		for _, b := range []byte(c.in) { // as slowly as a program can
			term.Write([]byte{b})
		}
		from, to := term.All()
		if got := term.Copy(from, to, false, true); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// TestSearchAfterClear goes on with a search after the text is gone (GT
// 11957).
func TestSearchAfterClear(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2, Scrollback: 1000, CellWidth: 10, CellHeight: 20})
	term.Write([]byte(strings.Repeat("error\r\n", 500) + "error"))
	s, _ := NewSearch(Query{Text: "error"})
	finish := func() int {
		for !s.Update(term, 50) {
		}
		return len(s.Matches)
	}
	if n := finish(); n != 501 {
		t.Errorf("%d matches", n)
	}
	for in, want := range map[string]int{"\x1b[3J": 2, "\x1b[H\x1b[2J\x1b[3J": 0} {
		term.Write([]byte("\x1bc" + strings.Repeat("error\r\n", 500) + "error"))
		s.Update(term, 50) // half of it
		term.Write([]byte(in))
		if n := finish(); n != want {
			t.Errorf("%d matches after %q", n, in)
		}
	}
	term.Write([]byte("error\x1b[?1049h"))
	finish()
	term.Resize(3, 1, 10, 20)
	finish()
}
