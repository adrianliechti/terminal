package vt

// Color is a cell color: the default one, an entry of the 256-color palette
// or a direct RGB color.
type Color uint32

const (
	colorIndexed Color = 1 << 24
	colorDirect  Color = 2 << 24
	colorKind    Color = 0xff << 24
)

// Indexed returns the palette color i.
func Indexed(i uint8) Color { return colorIndexed | Color(i) }

// Direct returns an RGB color.
func Direct(c RGB) Color {
	return colorDirect | Color(c.R)<<16 | Color(c.G)<<8 | Color(c.B)
}

// IsDefault reports whether c is the terminal's default color.
func (c Color) IsDefault() bool { return c&colorKind == 0 }

// Index returns the palette index of c; ok is false for other colors.
func (c Color) Index() (i uint8, ok bool) { return uint8(c), c&colorKind == colorIndexed }

// RGB returns a direct color; ok is false for other colors.
func (c Color) RGB() (rgb RGB, ok bool) {
	return RGB{uint8(c >> 16), uint8(c >> 8), uint8(c)}, c&colorKind == colorDirect
}

// Attr is a set of text attributes with an underline style.
type Attr uint16

const (
	Bold Attr = 1 << iota
	Faint
	Italic
	Blink
	Inverse
	Invisible
	Strikethrough
	Overline
	protected // DECSCA, SPA

	underlineShift      = 12
	underlineMask  Attr = 7 << underlineShift
)

// Underline is the style of an underline.
type Underline uint8

const (
	UnderlineNone Underline = iota
	UnderlineSingle
	UnderlineDouble
	UnderlineCurly
	UnderlineDotted
	UnderlineDashed
)

// Underline returns the underline style.
func (a Attr) Underline() Underline { return Underline(a & underlineMask >> underlineShift) }

// WithUnderline returns the attributes with another underline.
func (a Attr) WithUnderline(u Underline) Attr {
	return a&^underlineMask | Attr(u)<<underlineShift
}

// Width tells how a cell takes part in a wide character.
type Width uint8

const (
	Narrow     Width = iota
	Wide             // the left half of a wide character
	SpacerTail       // its right half
	SpacerHead       // the last column, left empty since a wide character wrapped
)

// content packs a rune, or the index of a cluster of several, with the
// cell's width.
type content uint32

const (
	runeMask     content = 1<<21 - 1
	clusterFlag  content = 1 << 21
	widthShift           = 22
	widthMask    content = 3 << widthShift
	contentText          = runeMask | clusterFlag
	maxClusterID         = int(runeMask)
)

// Cell is one column of a row. Its zero value is blank.
type Cell struct {
	ch     content
	FG, BG Color
	Attr   Attr
	ext    uint16 // index of an extra, 0 for none
}

// Width returns the cell's part in a wide character.
func (c *Cell) Width() Width { return Width(c.ch & widthMask >> widthShift) }

func (c *Cell) setWidth(w Width) { c.ch = c.ch&^widthMask | content(w)<<widthShift }

// Rune returns the cell's character, 0 for a blank one. ok is false when the
// cell holds a cluster of several (Terminal.Text).
func (c *Cell) Rune() (r rune, ok bool) { return rune(c.ch & runeMask), c.ch&clusterFlag == 0 }

func (c *Cell) empty() bool { return c.ch&contentText == 0 }

// blank reports whether the cell draws nothing on a default background.
func (c *Cell) blank() bool {
	return c.ch == 0 && c.BG == 0 && c.Attr&(Inverse|underlineMask|Strikethrough|Overline) == 0
}

// Link is a hyperlink (OSC 8).
type Link struct {
	ID  string // given by the program, "" for none
	URI string
}

// extra is what few cells have. Cells refer to them by index.
type extra struct {
	underline Color
	link      *Link
}

// Mark is what shell integration (OSC 133) says about a row.
type Mark uint8

const (
	MarkPrompt       Mark = 1 << iota // a prompt starts here
	MarkContinuation                  // a prompt goes on
	MarkOutput                        // a command's output starts here
	MarkSuccess                       // the prompt's command succeeded
	MarkFailure                       // the prompt's command failed
)

// Row is a line of the screen or the scrollback. A row of the scrollback
// can have fewer cells than the terminal has columns, the rest being blank.
type Row struct {
	Cells []Cell
	Wrap  bool // the line continues on the next row
	Mark  Mark
	// Version identifies the row's content. It changes with the row, moves
	// with it when the screen scrolls, and no other row has the same.
	Version uint64
}

// Cell returns the cell in column x.
func (r *Row) Cell(x int) Cell {
	if x < 0 || x >= len(r.Cells) {
		return Cell{}
	}
	return r.Cells[x]
}

// Used returns the number of cells up to the last that draws something.
func (r *Row) Used() int {
	n := len(r.Cells)
	for n > 0 && r.Cells[n-1].blank() {
		n--
	}
	return n
}

// Blinks reports whether some of the text blinks.
func (r *Row) Blinks() bool {
	for i := range r.Cells {
		if r.Cells[i].Attr&Blink != 0 {
			return true
		}
	}
	return false
}

// used returns the number of cells up to the last that is not zero.
func (r *Row) used() int {
	n := len(r.Cells)
	for n > 0 && r.Cells[n-1] == (Cell{}) {
		n--
	}
	return n
}
