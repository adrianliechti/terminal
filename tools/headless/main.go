//go:build unix

// Command headless runs a program in the terminal without a window and prints
// what is on the screen when it ends. It answers all requests, which
// conformance tests like esctest need:
//
//	go run ./tools/headless -- python3 esctest.py --expected-terminal=xterm
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/adrianliechti/go-cli/pty"

	"github.com/adrianliechti/terminal/vt"
)

func main() {
	cols := flag.Int("cols", 80, "columns")
	rows := flag.Int("rows", 25, "rows")
	keys := flag.String("input", "", "file with what to type: parts of raw input, each after a line with its delay")
	record := flag.String("record", "", "file for all that the program writes")
	flag.Parse()

	const width, height = 10, 20
	cmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor", "LANG=C.UTF-8")
	size := func(cols, rows int) *pty.Winsize {
		return &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols), X: uint16(cols * width), Y: uint16(rows * height)}
	}
	tty, err := pty.StartWithSize(cmd, size(*cols, *rows))
	if err != nil {
		log.Fatal(err)
	}
	t := vt.New(vt.Options{
		Cols: *cols, Rows: *rows, CellWidth: width, CellHeight: height,
		Scrollback: 1000, Name: "Terminal", Version: "dev", Reports: true,
		Checksum: 23, // as esctest wants them
		Theme:    vt.Theme{Foreground: vt.RGB{R: 0xff, G: 0xff, B: 0xff}},
	})
	replies := make(chan []byte, 1000)
	go func() {
		for b := range replies {
			tty.Write(b)
		}
	}()
	t.Handler = vt.Handler{
		Reply: func(b []byte) { replies <- append([]byte(nil), b...) },
		Resize: func(c, r int) {
			oldCols, oldRows := t.Size()
			if c <= 0 {
				c = oldCols
			}
			if r <= 0 {
				r = oldRows
			}
			pty.Setsize(tty, size(c, r))
			t.Resize(c, r, width, height)
		},
	}
	if *keys != "" {
		input, err := os.ReadFile(*keys)
		if err != nil {
			log.Fatal(err)
		}
		go func() {
			for part := range strings.SplitSeq(string(input), "\n") {
				delay, text, _ := strings.Cut(part, " ")
				d, _ := time.ParseDuration(delay)
				time.Sleep(d)
				tty.Write([]byte(text))
			}
		}()
	}
	var raw *os.File
	if *record != "" {
		if raw, err = os.Create(*record); err != nil {
			log.Fatal(err)
		}
		defer raw.Close()
	}
	var mu sync.Mutex
	buf := make([]byte, 64<<10)
	for {
		n, err := tty.Read(buf)
		mu.Lock()
		if raw != nil {
			raw.Write(buf[:n])
		}
		t.Write(buf[:n])
		mu.Unlock()
		if err != nil {
			break
		}
	}
	cmd.Wait()
	c, r := t.Size()
	fmt.Println(t.Copy(vt.Point{Line: t.Top()}, vt.Point{Line: t.Top() + int64(r) - 1, Col: c}, false, true))
}
