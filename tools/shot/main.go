//go:build unix

// Command shot runs a program in the terminal without a window and saves a
// picture of it:
//
//	go run ./tools/shot -o shot.png -keys 'ls\r' -wait 2s -- bash
//
// The keys are typed one after the other, with Go's escapes; {300ms} waits.
package main

import (
	"flag"
	"image"
	"image/png"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/adrianliechti/go-cli/pty"

	"github.com/adrianliechti/terminal/render"
	"github.com/adrianliechti/terminal/vt"
)

var theme = vt.Theme{
	Foreground: vt.RGB{R: 0xee, G: 0xee, B: 0xec}, Background: vt.RGB{R: 0x19, G: 0x19, B: 0x19},
	Cursor: vt.RGB{R: 0xee, G: 0xee, B: 0xec}, CursorText: vt.RGB{R: 0x19, G: 0x19, B: 0x19},
	Selection: vt.RGB{R: 0x41, G: 0x41, B: 0x41},
	Palette: [16]vt.RGB{
		{R: 0x1c, G: 0x1c, B: 0x1c}, {R: 0xf8, G: 0x71, B: 0x71}, {R: 0x34, G: 0xd3, B: 0x99}, {R: 0xfb, G: 0xbf, B: 0x24},
		{R: 0x60, G: 0xa5, B: 0xfa}, {R: 0xa7, G: 0x8b, B: 0xfa}, {R: 0x22, G: 0xd3, B: 0xee}, {R: 0xd4, G: 0xd4, B: 0xd4},
		{R: 0x52, G: 0x52, B: 0x52}, {R: 0xfc, G: 0xa5, B: 0xa5}, {R: 0x6e, G: 0xe7, B: 0xb7}, {R: 0xfc, G: 0xd3, B: 0x4d},
		{R: 0x93, G: 0xc5, B: 0xfd}, {R: 0xc4, G: 0xb5, B: 0xfd}, {R: 0x67, G: 0xe8, B: 0xf9}, {R: 0xfa, G: 0xfa, B: 0xfa},
	},
}

func main() {
	out := flag.String("o", "shot.png", "the picture")
	cols := flag.Int("cols", 100, "columns")
	rows := flag.Int("rows", 30, "rows")
	size := flag.Float64("size", 28, "font size in pixels")
	family := flag.String("font", "Cascadia Code", "font family")
	ligatures := flag.Bool("ligatures", true, "use ligatures")
	keys := flag.String("keys", "", "what to type")
	wait := flag.Duration("wait", time.Second, "how long to wait before the picture")
	padding := flag.Int("padding", 16, "space around")
	flag.Parse()

	fonts := render.NewFonts(render.FontOptions{Family: *family, Size: *size, Ligatures: *ligatures})
	view := render.NewView(fonts)
	view.SetSize(image.Pt(*cols*fonts.Width+2**padding, *rows*fonts.Height+2**padding), image.Pt(*padding, *padding))

	cmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor", "TERM_PROGRAM=Terminal", "LANG=C.UTF-8")
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: uint16(*rows), Cols: uint16(*cols),
		X: uint16(*cols * fonts.Width), Y: uint16(*rows * fonts.Height),
	})
	if err != nil {
		log.Fatal(err)
	}
	var mu sync.Mutex
	t := vt.New(vt.Options{
		Cols: *cols, Rows: *rows, CellWidth: fonts.Width, CellHeight: fonts.Height,
		Scrollback: 1000, Theme: theme, Name: "Terminal", Version: "dev",
	})
	t.Handler = vt.Handler{Reply: func(b []byte) {
		b = append([]byte(nil), b...)
		go tty.Write(b)
	}}
	go func() {
		buf := make([]byte, 64<<10)
		for {
			n, err := tty.Read(buf)
			mu.Lock()
			t.Write(buf[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	time.Sleep(300 * time.Millisecond)
	pause := regexp.MustCompile(`\{\w+\}`)
	text := *keys
	for text != "" {
		loc := pause.FindStringIndex(text)
		part := text
		if loc != nil {
			part = text[:loc[0]]
		}
		if part != "" {
			s, err := strconv.Unquote(`"` + strings.ReplaceAll(part, `"`, `\"`) + `"`)
			if err != nil {
				log.Fatal(err)
			}
			tty.Write([]byte(s))
			time.Sleep(50 * time.Millisecond)
		}
		if loc == nil {
			break
		}
		if d, err := time.ParseDuration(text[loc[0]+1 : loc[1]-1]); err == nil {
			time.Sleep(d)
		}
		text = text[loc[1]:]
	}
	time.Sleep(*wait)
	mu.Lock()
	frame := view.Prepare(t, render.State{Top: t.Top(), Focused: true, Current: -1})
	mu.Unlock()
	m := render.Compose(image.Pt(*cols*fonts.Width+2**padding, *rows*fonts.Height+2**padding), view.Draw(frame))
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, m); err != nil {
		log.Fatal(err)
	}
	f.Close()
	cmd.Process.Kill()
}
