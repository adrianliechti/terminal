package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/adrianliechti/terminal/vt"
)

// Color is a color in the form #RRGGBB or #RGB, "" for none.
type Color string

// RGB returns the color, or another one if there is none.
func (c Color) RGB(or vt.RGB) vt.RGB {
	s := strings.TrimPrefix(string(c), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		return or
	}
	return vt.RGB{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n)}
}

func (c *Color) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != "" && Color(s).RGB(vt.RGB{}) != Color(s).RGB(vt.RGB{R: 1}) {
		return fmt.Errorf("%q is not a color", s)
	}
	*c = Color(s)
	return nil
}

// Scheme is a color scheme, in the format of Windows Terminal.
type Scheme struct {
	Name         string `json:"name"`
	Foreground   Color  `json:"foreground"`
	Background   Color  `json:"background"`
	Cursor       Color  `json:"cursorColor,omitempty"`
	CursorText   Color  `json:"cursorText,omitempty"`
	Selection    Color  `json:"selectionBackground,omitempty"`
	Black        Color  `json:"black"`
	Red          Color  `json:"red"`
	Green        Color  `json:"green"`
	Yellow       Color  `json:"yellow"`
	Blue         Color  `json:"blue"`
	Purple       Color  `json:"purple"`
	Cyan         Color  `json:"cyan"`
	White        Color  `json:"white"`
	BrightBlack  Color  `json:"brightBlack"`
	BrightRed    Color  `json:"brightRed"`
	BrightGreen  Color  `json:"brightGreen"`
	BrightYellow Color  `json:"brightYellow"`
	BrightBlue   Color  `json:"brightBlue"`
	BrightPurple Color  `json:"brightPurple"`
	BrightCyan   Color  `json:"brightCyan"`
	BrightWhite  Color  `json:"brightWhite"`
}

//go:embed schemes.json
var schemesJSON []byte

var builtin = sync.OnceValue(func() (list []Scheme) {
	if err := json.Unmarshal(schemesJSON, &list); err != nil {
		panic(err)
	}
	return list
})

// Builtin returns the schemes that come with the application.
func Builtin() []Scheme { return append([]Scheme(nil), builtin()...) }

// Theme returns the colors for a terminal.
func (s Scheme) Theme() vt.Theme {
	base := builtin()[0]
	fg := s.Foreground.RGB(base.Foreground.RGB(vt.RGB{}))
	bg := s.Background.RGB(base.Background.RGB(vt.RGB{}))
	cursor := s.Cursor.RGB(fg)
	t := vt.Theme{Foreground: fg, Background: bg, Cursor: cursor}
	t.CursorText = s.CursorText.RGB(bg)
	mix := vt.RGB{
		R: uint8((int(fg.R) + 3*int(bg.R)) / 4),
		G: uint8((int(fg.G) + 3*int(bg.G)) / 4),
		B: uint8((int(fg.B) + 3*int(bg.B)) / 4),
	}
	t.Selection = s.Selection.RGB(mix)
	for i, c := range [16]Color{
		s.Black, s.Red, s.Green, s.Yellow, s.Blue, s.Purple, s.Cyan, s.White,
		s.BrightBlack, s.BrightRed, s.BrightGreen, s.BrightYellow, s.BrightBlue, s.BrightPurple, s.BrightCyan, s.BrightWhite,
	} {
		t.Palette[i] = c.RGB(fg)
	}
	return t
}
