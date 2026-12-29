package vt

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// benchmarks are what programs write, about 1 MB of each. They are like the
// ones of vtebench and Ghostty's own.
func benchmarks() map[string][]byte {
	const size = 1 << 20
	r := rand.New(rand.NewPCG(1, 2))
	repeat := func(line func(b *strings.Builder, i int)) []byte {
		var b strings.Builder
		for i := 0; b.Len() < size; i++ {
			line(&b, i)
		}
		return []byte(b.String())
	}
	words := strings.Fields("func return error package terminal the quick brown fox jumps over lazy dog 42 0x1f if else")
	return map[string][]byte{
		"ascii": repeat(func(b *strings.Builder, i int) {
			for b.WriteString(fmt.Sprint(i)); r.IntN(12) > 0; {
				b.WriteString(" " + words[r.IntN(len(words))])
			}
			b.WriteString("\r\n")
		}),
		"color": repeat(func(b *strings.Builder, i int) {
			for range 8 {
				fmt.Fprintf(b, "\x1b[%d;38;5;%dm%s\x1b[0m ", r.IntN(2), r.IntN(256), words[r.IntN(len(words))])
			}
			b.WriteString("\r\n")
		}),
		"truecolor": repeat(func(b *strings.Builder, i int) {
			for x := range 40 {
				fmt.Fprintf(b, "\x1b[48;2;%d;%d;%dm\x1b[38;2;%d;%d;%dm▀", x*6, i&255, 99, 255-x*6, i&255, 40)
			}
			b.WriteString("\x1b[0m\r\n")
		}),
		"unicode": repeat(func(b *strings.Builder, i int) {
			b.WriteString("漢字かな交じり文 e\u0301 ñandú 👩‍👩‍👧 🇨🇭 ❤️ ─│┌┐ हिन्दी\r\n")
		}),
		"cursor": repeat(func(b *strings.Builder, i int) {
			fmt.Fprintf(b, "\x1b[%d;%dH%s\x1b[K", r.IntN(50)+1, r.IntN(120)+1, words[r.IntN(len(words))])
		}),
		"region": append([]byte("\x1b[?1049h\x1b[3;40r\x1b[40;1H"), repeat(func(b *strings.Builder, i int) {
			fmt.Fprintf(b, "\n\r%s %d", words[r.IntN(len(words))], i)
		})...),
	}
}

func BenchmarkWrite(b *testing.B) {
	for name, data := range benchmarks() {
		b.Run(name, func(b *testing.B) {
			t := New(Options{Cols: 120, Rows: 50, Scrollback: 10_000, CellWidth: 10, CellHeight: 20})
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for b.Loop() {
				for p := data; len(p) > 0; {
					n := min(len(p), 64<<10)
					t.Write(p[:n])
					p = p[n:]
				}
			}
		})
	}
	if dir := os.Getenv("BENCH_FILES"); dir != "" {
		for name, data := range benchmarks() {
			os.WriteFile(dir+"/"+name, data, 0o644)
		}
	}
}

func BenchmarkResize(b *testing.B) {
	t := New(Options{Cols: 120, Rows: 50, Scrollback: 10_000, CellWidth: 10, CellHeight: 20})
	t.Write(benchmarks()["color"])
	for i := 0; b.Loop(); i++ {
		t.Resize(80+i%2*40, 50, 10, 20)
	}
}

func BenchmarkCopy(b *testing.B) {
	t := New(Options{Cols: 120, Rows: 50, Scrollback: 10_000, CellWidth: 10, CellHeight: 20})
	t.Write(benchmarks()["ascii"])
	from, to := t.All()
	b.SetBytes(int64(len(t.Copy(from, to, false, true))))
	for b.Loop() {
		t.Copy(from, to, false, true)
	}
}
