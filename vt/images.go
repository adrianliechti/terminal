package vt

import (
	"bytes"
	"cmp"
	"compress/zlib"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// This is the kitty graphics protocol,
// https://sw.kovidgoyal.net/kitty/graphics-protocol/. Where the text leaves
// something open, the behavior is what Ghostty and kitty do.

const (
	maxImageSize = 10000 // pixels in either direction
	defaultGap   = 40    // milliseconds
	maxAncestors = 8
)

// Image is a picture that a program sent.
type Image struct {
	id, number uint32
	implicit   bool // the program does not know its ID
	size       image.Point
	frames     []frame
	age        uint64
	version    uint64

	// The animation.
	current int
	state   uint8 // see the constants below
	loops   int   // to play, 0 for no end
	loop    int
	shown   time.Time // when the current frame appeared
}

const (
	animStopped uint8 = iota
	animLoading       // waits for more frames at the last one
	animRunning
)

type frame struct {
	pix []byte // with straight alpha
	gap int    // milliseconds, 0 for one that is never shown
}

func (m *Image) bytes() int64 { return 4 * int64(m.size.X) * int64(m.size.Y) * int64(len(m.frames)) }

func (m *Image) frame(i int) *image.NRGBA {
	return &image.NRGBA{
		Pix: m.frames[i].pix, Stride: 4 * m.size.X, Rect: image.Rectangle{Max: m.size},
	}
}

// imageVersions counts the versions of images of all terminals.
var imageVersions atomic.Uint64

// Pixels returns what the image currently shows. The version identifies it
// among the images of all terminals.
func (m *Image) Pixels() (pix *image.NRGBA, version uint64) {
	return m.frame(m.current), m.version
}

// placement is an image on the screen.
type placement struct {
	image *Image
	id    uint32 // 0 for one without a name
	line  int64
	col   int
	// The part of the image, in pixels. A size of 0 is up to the end.
	x, y, w, h int
	dx, dy     int // offset in the first cell
	cols, rows int // 0 for the size of the image
	z          int32
	virtual    bool // only a prototype for placeholder characters

	parent *placement
	hoff   int
	voff   int
}

// placements are the images of a screen.
type placements struct {
	images       map[uint32]*Image
	list         []*placement
	bytes        int64
	age          uint64
	loading      *loading
	cleared      int64  // the line that nothing is before
	lastImplicit uint32 // the last ID of an image without one
}

// loading is an image that arrives in chunks.
type loading struct {
	cmd  graphicsCommand // the first chunk's
	data []byte
	// target is set for a frame of an animation.
	target *Image
}

// graphicsCommand holds the values of the keys. All keys are single letters.
type graphicsCommand struct {
	values [128]int64
	set    [128]bool
}

func (c *graphicsCommand) get(key byte) int { return int(c.values[key]) }

func (c *graphicsCommand) letter(key, def byte) byte {
	if !c.set[key] {
		return def
	}
	return byte(c.values[key])
}

func parseGraphics(s string) (c graphicsCommand, ok bool) {
	if s == "" {
		return c, true
	}
	for _, kv := range strings.Split(s, ",") {
		key, value, ok := strings.Cut(kv, "=")
		if !ok {
			return c, false
		}
		if len(key) != 1 || key[0] >= 128 || len(value) > 11 || value == "" {
			continue
		}
		k := key[0]
		switch k {
		case 'a', 't', 'd', 'o':
			if len(value) != 1 {
				return c, false
			}
			c.values[k] = int64(value[0])
		case 'z', 'H', 'V':
			n, err := strconv.ParseInt(value, 10, 32)
			if err != nil {
				return c, false
			}
			c.values[k] = n
		default:
			n, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				return c, false
			}
			c.values[k] = int64(n)
		}
		c.set[k] = true
	}
	return c, true
}

// graphicsReply is an answer. Without an ID or number there is none.
type graphicsReply struct {
	id, number, placement, frame uint32
	message                      string // "" for OK
}

func (r graphicsReply) encode() string {
	var keys []string
	for _, k := range [...]struct {
		key   string
		value uint32
	}{{"i=", r.id}, {"I=", r.number}, {"p=", r.placement}, {"r=", r.frame}} {
		if k.value != 0 {
			keys = append(keys, k.key+strconv.FormatUint(uint64(k.value), 10))
		}
	}
	return "\x1b_G" + strings.Join(keys, ",") + ";" + cmp.Or(r.message, "OK") + "\x1b\\"
}

func (t *Terminal) kittyGraphics(p []byte) {
	if t.opts.ImageMemory < 0 {
		return
	}
	control, payload, _ := bytes.Cut(p, []byte(";"))
	cmd, ok := parseGraphics(string(control))
	if !ok {
		return
	}
	s := &t.scr.images
	if s.images == nil {
		s.images = map[uint32]*Image{}
	}
	quiet := cmd.get('q')
	action := cmd.letter('a', 't')
	r := cmd.reply()
	switch {
	case r.id != 0 && r.number != 0:
		r.message = "EINVAL: image ID and number are mutually exclusive"
	case action == 'q':
		if r.id == 0 {
			return
		}
		data, err := t.loadData(&cmd, payload)
		if err == nil {
			_, _, err = t.decodeImage(&cmd, data, false)
		}
		r.fail(err)
	case action == 't' || action == 'T' || action == 'f':
		if s.loading != nil && cmd.letter('t', 'd') != 'd' {
			t.abandonImage()
		}
		if l := s.loading; l != nil {
			// Later chunks can only make it more quiet.
			if quiet == 0 {
				quiet = l.cmd.get('q')
			}
			l.cmd.values['q'] = int64(quiet)
		}
		r = t.transmit(&cmd, payload, r)
	case action == 'p':
		r = t.place(&cmd, r)
	case action == 'd':
		t.abandonImage()
		t.deleteImages(&cmd)
		return
	case action == 'a':
		r = t.animate(&cmd, r)
	case action == 'c':
		r = t.composeFrames(&cmd, r)
	default:
		return
	}
	if r.id == 0 && r.number == 0 || quiet >= 2 || quiet == 1 && r.message == "" {
		return
	}
	t.reply(r.encode())
}

func (c *graphicsCommand) reply() graphicsReply {
	return graphicsReply{id: uint32(c.get('i')), number: uint32(c.get('I')), placement: uint32(c.get('p'))}
}

var (
	errNoSpace   = errors.New("ENOMEM: out of memory")
	errNoImage   = errors.New("ENOENT: image not found")
	errNeedsID   = errors.New("EINVAL: image ID or number required")
	errData      = errors.New("EINVAL: invalid data")
	errShort     = errors.New("ENODATA: insufficient data")
	errMedium    = errors.New("EINVAL: unsupported medium")
	errFormat    = errors.New("EINVAL: unsupported format")
	errNoSize    = errors.New("EINVAL: dimensions required")
	errTooLarge  = errors.New("EINVAL: dimensions too large")
	errInflate   = errors.New("EINVAL: decompression failed")
	errTempFile  = errors.New("EINVAL: temporary file not in temp dir")
	errTempName  = errors.New("EINVAL: temporary file not named correctly")
	errNoParent  = errors.New("ENOPARENT: parent image not found")
	errNoParentP = errors.New("ENOPARENT: parent placement not found")
)

func (r *graphicsReply) fail(err error) {
	if err != nil {
		r.message = err.Error()
	}
}

// loadData returns the data that a command sends or refers to.
func (t *Terminal) loadData(cmd *graphicsCommand, payload []byte) ([]byte, error) {
	switch f := cmd.get('f'); f {
	case 0, 24, 32, 100:
	default:
		return nil, errFormat
	}
	data, ok := decodeBase64(string(payload))
	if !ok {
		return nil, errData
	}
	medium := cmd.letter('t', 'd')
	switch medium {
	case 'd':
		if int64(len(data)) > t.opts.ImageMemory {
			return nil, errNoSpace
		}
		return data, nil
	case 'f', 't':
		if !t.opts.Files {
			return nil, errMedium
		}
		return t.loadFile(string(data), medium == 't', int64(cmd.get('O')), int64(cmd.get('S')))
	}
	return nil, errMedium
}

// loadFile reads a file with an image. A temporary one is deleted.
func (t *Terminal) loadFile(name string, temp bool, offset, size int64) ([]byte, error) {
	if name == "" || strings.ContainsRune(name, 0) || strings.HasPrefix(name, `\\`) || strings.HasPrefix(name, "//") {
		return nil, errData
	}
	path, err := filepath.Abs(name)
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return nil, errData
	}
	for _, dir := range [...]string{"/proc/", "/sys/", "/dev/"} {
		if strings.HasPrefix(path, dir) && !strings.HasPrefix(path, "/dev/shm/") {
			return nil, errData
		}
	}
	if temp {
		if !strings.Contains(filepath.Base(path), "tty-graphics-protocol") {
			return nil, errTempName
		}
		if !inTempDir(path) {
			return nil, errTempFile
		}
	}
	// Opening anything but a file could have an effect or block.
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errData
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errData
	}
	defer f.Close()
	if temp {
		defer os.Remove(path)
	}
	if size == 0 {
		size = max(info.Size()-offset, 0)
	}
	if size > t.opts.ImageMemory {
		return nil, errNoSpace
	}
	data := make([]byte, size)
	if n, err := f.ReadAt(data, offset); n < len(data) && err != nil {
		return nil, errShort
	}
	return data, nil
}

func inTempDir(path string) bool {
	for _, dir := range [...]string{os.TempDir(), "/tmp", "/var/tmp", "/dev/shm"} {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			if rel, err := filepath.Rel(real, path); err == nil && filepath.IsLocal(rel) {
				return true
			}
		}
	}
	return false
}

// decodeImage converts data to pixels. More data than needed is an error
// unless trunc is set.
func (t *Terminal) decodeImage(cmd *graphicsCommand, data []byte, trunc bool) (pix []byte, size image.Point, err error) {
	if cmd.letter('o', 0) == 'z' {
		if data, err = t.inflate(data); err != nil {
			return nil, size, err
		}
	} else if cmd.set['o'] {
		return nil, size, errData
	}
	if cmd.get('f') == 100 {
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, size, errData
		}
		size = image.Pt(config.Width, config.Height)
		if err := t.checkSize(size); err != nil {
			return nil, size, err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, size, errData
		}
		return straight(img), size, nil
	}
	size = image.Pt(cmd.get('s'), cmd.get('v'))
	if err := t.checkSize(size); err != nil {
		return nil, size, err
	}
	depth := 4
	if cmd.get('f') == 24 {
		depth = 3
	}
	n := size.X * size.Y
	if len(data) < n*depth && trunc {
		return nil, size, errShort
	}
	if len(data) < n*depth || len(data) > n*depth && !trunc {
		return nil, size, errData
	}
	data = data[:n*depth]
	if depth == 4 {
		return data, size, nil
	}
	pix = make([]byte, 4*n)
	for i := range n {
		p := pix[4*i : 4*i+4 : 4*i+4]
		p[0], p[1], p[2], p[3] = data[3*i], data[3*i+1], data[3*i+2], 0xff
	}
	return pix, size, nil
}

func (t *Terminal) checkSize(size image.Point) error {
	switch {
	case size.X <= 0 || size.Y <= 0:
		return errNoSize
	case size.X > maxImageSize || size.Y > maxImageSize:
		return errTooLarge
	case 4*int64(size.X)*int64(size.Y) > t.opts.ImageMemory:
		return errNoSpace
	}
	return nil
}

func (t *Terminal) inflate(data []byte) ([]byte, error) {
	z, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, errInflate
	}
	out, err := io.ReadAll(io.LimitReader(z, t.opts.ImageMemory+1))
	if err != nil {
		return nil, errInflate
	}
	if int64(len(out)) > t.opts.ImageMemory {
		return nil, errNoSpace
	}
	return out, nil
}

// straight returns the pixels of an image as RGBA with straight alpha.
func straight(m image.Image) []byte {
	b := m.Bounds()
	if m, ok := m.(*image.NRGBA); ok && m.Stride == 4*b.Dx() {
		return m.Pix[:4*b.Dx()*b.Dy()]
	}
	out := image.NewNRGBA(image.Rectangle{Max: b.Size()})
	draw.Draw(out, out.Rect, m, b.Min, draw.Src)
	return out.Pix
}

// replaces returns the image that a transmission takes the place of.
func (s *placements) replaces(cmd *graphicsCommand) *Image {
	if cmd.letter('a', 't') == 'f' {
		return nil
	}
	return s.images[uint32(cmd.get('i'))]
}

// abandonImage forgets the image that arrives in chunks, and the one it
// replaces.
func (t *Terminal) abandonImage() {
	s := &t.scr.images
	if s.loading == nil {
		return
	}
	old := s.replaces(&s.loading.cmd)
	s.loading = nil
	t.dropImage(old)
}

func (t *Terminal) transmit(cmd *graphicsCommand, payload []byte, r graphicsReply) graphicsReply {
	s := &t.scr.images
	l := s.loading
	first := l == nil
	if first {
		l = &loading{cmd: *cmd}
		if cmd.letter('a', 't') == 'f' {
			r.frame = uint32(cmd.get('r'))
			if r.id == 0 && r.number == 0 {
				return r // which nobody could read
			}
			if l.target = s.find(r.id, r.number); l.target == nil {
				r.fail(errNoImage)
				return r
			}
			r.id = l.target.id
		}
	} else {
		r = l.cmd.reply()
		if l.target != nil {
			r.id, r.frame = l.target.id, uint32(l.cmd.get('r'))
		}
	}
	data, err := t.loadData(&graphicsCommand{values: cmd.values, set: cmd.set}, payload)
	if !first && errors.Is(err, errFormat) {
		err = nil // only the first chunk's counts
	}
	if err == nil && int64(len(l.data)+len(data)) > t.opts.ImageMemory {
		err = errNoSpace
	}
	if err != nil {
		if first {
			t.dropImage(s.replaces(cmd))
		} else if errors.Is(err, errNoSpace) {
			t.abandonImage()
		} else {
			t.dropImage(s.replaces(&l.cmd))
		}
		r.fail(err)
		return r
	}
	l.data = append(l.data, data...)
	if cmd.get('m') != 0 && cmd.letter('t', 'd') == 'd' {
		s.loading = l
		return graphicsReply{}
	}
	s.loading = nil
	if l.target != nil {
		return t.addFrame(l, r)
	}

	pix, size, err := t.decodeImage(&l.cmd, l.data, false)
	t.dropImage(s.replaces(&l.cmd))
	if err != nil {
		r.fail(err)
		return r
	}
	m := &Image{id: r.id, number: r.number, size: size, frames: []frame{{pix: pix}}}
	if m.id == 0 {
		m.implicit = m.number == 0
		m.id = s.freeID(m.implicit)
	}
	if !t.addImage(m) {
		r.fail(errNoSpace)
		return r
	}
	r.id = m.id
	if l.cmd.letter('a', 't') == 'T' {
		place := l.cmd
		place.values['i'], place.values['I'] = int64(m.id), 0
		number := r.number
		r = t.place(&place, r)
		r.number = number
	}
	if m.implicit {
		if !s.used(m) {
			t.dropImage(m)
		}
		return graphicsReply{}
	}
	return r
}

func (t *Terminal) addImage(m *Image) bool {
	s := &t.scr.images
	s.clearBefore(t, t.First())
	if s.images == nil {
		s.images = map[uint32]*Image{}
	}
	if !t.makeRoom(m.bytes(), nil) {
		return false
	}
	s.age++
	m.age = s.age
	m.version = imageVersions.Add(1)
	s.images[m.id] = m
	s.bytes += m.bytes()
	return true
}

// More than these make everything slow, and no program needs them.
const maxImages, maxPlacements = 10_000, 10_000

// makeRoom evicts images until there is room for n more bytes: first the
// oldest that are nowhere on the screen.
func (t *Terminal) makeRoom(n int64, except *Image) bool {
	s := &t.scr.images
	limit := maxImages
	if len(s.images) >= limit {
		limit = limit / 4 * 3 // not again for the next one
	}
	bytes, count := s.bytes, len(s.images)
	fits := func() bool { return bytes+n <= t.opts.ImageMemory && count < limit }
	if fits() {
		return true
	}
	used := map[*Image]bool{}
	for _, p := range s.list {
		used[p.image] = true
	}
	victims := make([]*Image, 0, len(s.images))
	for _, m := range s.images {
		if m != except {
			victims = append(victims, m)
		}
	}
	slices.SortFunc(victims, func(a, b *Image) int {
		if used[a] != used[b] {
			if used[a] {
				return 1
			}
			return -1
		}
		return cmp.Compare(a.age, b.age)
	})
	gone := map[*Image]bool{}
	for _, m := range victims {
		if fits() {
			break
		}
		gone[m] = true
		bytes -= m.bytes()
		count--
	}
	t.dropImages(gone)
	return s.bytes+n <= t.opts.ImageMemory
}

func (s *placements) used(m *Image) bool {
	return slices.ContainsFunc(s.list, func(p *placement) bool { return p.image == m })
}

// freeID returns an ID no image has. The ones for images without a name are
// far from what programs choose.
func (s *placements) freeID(implicit bool) uint32 {
	id := uint32(1)
	if implicit {
		id = max(s.lastImplicit+1, math.MaxInt32)
	}
	for s.images[id] != nil {
		id++
	}
	if implicit {
		s.lastImplicit = id
	}
	return id
}

// find returns an image by its ID or the newest one with a number.
func (s *placements) find(id, number uint32) *Image {
	if id != 0 {
		return s.images[id]
	}
	var found *Image
	for _, m := range s.images {
		if number != 0 && m.number == number && (found == nil || m.age > found.age) {
			found = m
		}
	}
	return found
}

// dropImage deletes an image with everything that shows it.
func (t *Terminal) dropImage(m *Image) {
	if m != nil {
		t.dropImages(map[*Image]bool{m: true})
	}
}

func (t *Terminal) dropImages(gone map[*Image]bool) {
	s := &t.scr.images
	for m := range gone {
		if s.images[m.id] == m {
			delete(s.images, m.id)
			s.bytes -= m.bytes()
		}
	}
	for _, other := range s.remove(func(p *placement) bool { return gone[p.image] }) {
		// One that was relative to it.
		if !gone[other] && !s.used(other) {
			t.dropImage(other)
		}
	}
	t.imagesChanged()
}

// imagesChanged makes the rows with placeholders draw again.
func (t *Terminal) imagesChanged() { t.imageVersion++ }

// remove deletes placements and the ones that are relative to them. It
// returns the images that lost one.
func (s *placements) remove(which func(*placement) bool) (images []*Image) {
	gone := map[*placement]bool{}
	for _, p := range s.list {
		if which(p) {
			gone[p] = true
		}
	}
	if len(gone) == 0 {
		return nil
	}
	s.list = slices.DeleteFunc(s.list, func(p *placement) bool {
		for a := p; a != nil; a = a.parent {
			if gone[a] {
				images = append(images, p.image)
				return true
			}
		}
		return false
	})
	return images
}

func (s *placements) dropAnonymous() {
	for id, m := range s.images {
		if m.implicit && !s.used(m) {
			delete(s.images, id)
			s.bytes -= m.bytes()
		}
	}
}

// source returns the part of the image that shows.
func (p *placement) source() image.Rectangle {
	size := p.image.size
	x, y := min(p.x, size.X), min(p.y, size.Y)
	return image.Rect(x, y,
		x+min(cmp.Or(p.w, size.X), size.X-x),
		y+min(cmp.Or(p.h, size.Y), size.Y-y))
}

// pixels returns the placement's size in pixels and the offset in its first
// cell.
func (t *Terminal) pixels(p *placement) (w, h, dx, dy int) {
	cw, ch := t.opts.CellWidth, t.opts.CellHeight
	dx, dy = min(p.dx, max(cw-1, 0)), min(p.dy, max(ch-1, 0))
	src := p.source().Size()
	scale := func(a, b, c int) int { // a*b/c
		if c == 0 {
			return 0
		}
		return int(min((int64(a)*int64(b)+int64(c)/2)/int64(c), math.MaxInt32))
	}
	switch {
	case p.cols == 0 && p.rows == 0:
		w, h = src.X, src.Y
	case p.rows == 0:
		w = max(p.cols*cw-dx, 0)
		h = scale(w, src.Y, src.X)
	case p.cols == 0:
		h = max(p.rows*ch-dy, 0)
		w = scale(h, src.X, src.Y)
	default:
		w, h = max(p.cols*cw-dx, 0), max(p.rows*ch-dy, 0)
	}
	return w, h, dx, dy
}

// grid returns the placement's size in cells.
func (t *Terminal) grid(p *placement) (cols, rows int) {
	if p.cols > 0 && p.rows > 0 {
		return p.cols, p.rows
	}
	if t.opts.CellWidth <= 0 || t.opts.CellHeight <= 0 {
		return p.cols, p.rows
	}
	w, h, dx, dy := t.pixels(p)
	return (w + dx + t.opts.CellWidth - 1) / t.opts.CellWidth, (h + dy + t.opts.CellHeight - 1) / t.opts.CellHeight
}

// place shows an image.
func (t *Terminal) place(cmd *graphicsCommand, r graphicsReply) graphicsReply {
	s := &t.scr.images
	if r.id == 0 && r.number == 0 {
		return r
	}
	virtual, parentID := cmd.get('U') != 0, uint32(cmd.get('P'))
	if virtual && parentID != 0 {
		r.message = "EINVAL: virtual placement cannot refer to a parent"
		return r
	}
	s.clearBefore(t, t.First())
	if len(s.list) >= maxPlacements {
		oldest := map[*placement]bool{}
		for _, p := range s.list[:maxPlacements/4] {
			oldest[p] = true
		}
		s.remove(func(p *placement) bool { return oldest[p] })
	}
	m := s.find(r.id, r.number)
	if m == nil {
		r.fail(errNoImage)
		return r
	}
	r.id = m.id
	c := &t.scr.cur
	dim := func(key byte) int { return min(cmd.get(key), math.MaxInt16) }
	p := &placement{
		image: m, id: r.placement,
		line: t.Top() + int64(c.y), col: c.x,
		x: cmd.get('x'), y: cmd.get('y'), w: cmd.get('w'), h: cmd.get('h'),
		cols: dim('c'), rows: dim('r'),
		dx: cmd.get('X'), dy: cmd.get('Y'),
		z: int32(cmd.get('z')), virtual: virtual,
	}
	if parentID != 0 {
		parent, err := s.parent(p, parentID, uint32(cmd.get('Q')))
		if err != nil {
			r.fail(err)
			return r
		}
		p.parent, p.hoff, p.voff = parent, cmd.get('H'), cmd.get('V')
	}
	known := false
	if p.id != 0 {
		// The same again only moves it, with what depends on it.
		for i, old := range s.list {
			if old.image == m && old.id == p.id {
				*old = *p
				p, known = old, true
				s.list = append(append(s.list[:i:i], s.list[i+1:]...), old)
				break
			}
		}
	}
	if !known {
		s.list = append(s.list, p)
	}
	if virtual {
		t.imagesChanged()
	}
	if virtual || p.parent != nil || cmd.get('C') == 1 {
		return r
	}

	cols, rows := t.grid(p)
	x := p.col + cols
	wraps := x >= t.cols
	down := max(rows-1, 0)
	if wraps {
		down++
	}
	limit := t.rows
	if t.inRegion() {
		limit += t.bottom - c.y
	}
	for range min(down, limit) {
		t.index()
	}
	c.pending = false
	if c.x = x; wraps {
		c.x = 0
	}
	return r
}

// parent resolves the parent that p is to be placed relative to.
func (s *placements) parent(p *placement, image, id uint32) (*placement, error) {
	m := s.images[image]
	if m == nil {
		return nil, errNoParent
	}
	var parent *placement
	for _, q := range s.list {
		if q.image != m || id != 0 && q.id != id {
			continue
		}
		if parent == nil || q.id != 0 && (parent.id == 0 || q.id < parent.id) {
			parent = q
		}
	}
	if parent == nil {
		return nil, errNoParentP
	}
	same := func(q *placement) bool { return p.id != 0 && q.image == p.image && q.id == p.id }
	if same(parent) {
		return nil, errors.New("EINVAL: placement cannot be its own parent")
	}
	depth := 1
	for a := parent.parent; a != nil; a = a.parent {
		if same(a) {
			return nil, errors.New("ECYCLE: parent chain creates a cycle")
		}
		if depth++; depth > maxAncestors {
			return nil, errors.New("ETOODEEP: parent chain too deep")
		}
	}
	return parent, nil
}

func (t *Terminal) deleteImages(cmd *graphicsCommand) {
	s := &t.scr.images
	s.clearBefore(t, t.First())
	kind := cmd.letter('d', 'a')
	free := kind < 'a' // the data, too
	kind |= 0x20
	id, number, pid := uint32(cmd.get('i')), uint32(cmd.get('I')), uint32(cmd.get('p'))
	covers := func(p *placement, x int, line int64) bool {
		if p.virtual || p.parent != nil {
			return false
		}
		cols, rows := t.grid(p)
		return x >= p.col && x < p.col+cols && line >= p.line && line < p.line+int64(rows)
	}
	cell := func(z bool) func(p *placement) bool {
		x, y := cmd.get('x')-1, cmd.get('y')-1
		return func(p *placement) bool {
			return covers(p, x, t.Top()+int64(y)) && (!z || p.z == int32(cmd.get('z')))
		}
	}
	var which func(p *placement) bool
	var also []*Image // to free if nothing shows them
	switch kind {
	case 'a':
		which = func(p *placement) bool { return t.onScreen(p) }
	case 'i', 'n':
		var m *Image
		if kind == 'i' {
			m = s.images[id]
		} else {
			m = s.find(0, number)
		}
		if m == nil {
			return
		}
		which = func(p *placement) bool { return p.image == m && (pid == 0 || p.id == pid) }
		if pid == 0 {
			also = append(also, m)
		}
	case 'c':
		c := &t.scr.cur
		x, line := c.x, t.Top()+int64(c.y)
		which = func(p *placement) bool { return covers(p, x, line) }
	case 'p':
		which = cell(false)
	case 'q':
		which = cell(true)
	case 'x':
		x := cmd.get('x') - 1
		which = func(p *placement) bool { return covers(p, x, p.line) }
	case 'y':
		line := t.Top() + int64(cmd.get('y')) - 1
		which = func(p *placement) bool { return covers(p, p.col, line) }
	case 'z':
		which = func(p *placement) bool { return !p.virtual && p.z == int32(cmd.get('z')) }
	case 'r':
		from, to := uint32(cmd.get('x')), uint32(cmd.get('y'))
		if to == 0 || from > to {
			return
		}
		in := func(m *Image) bool { return m.id >= from && m.id <= to }
		which = func(p *placement) bool { return in(p.image) }
		for _, m := range s.images {
			if in(m) {
				also = append(also, m)
			}
		}
	case 'f':
		t.deleteFrame(s.find(id, number), cmd.get('r'), free)
		return
	default:
		return
	}
	lost := s.remove(which)
	if free {
		for _, m := range append(lost, also...) {
			if !s.used(m) {
				t.dropImage(m)
			}
		}
	}
	s.dropAnonymous()
	t.imagesChanged()
}

// onScreen reports whether some of the placement is on the screen (and not
// in the scrollback).
func (t *Terminal) onScreen(p *placement) bool {
	if p.virtual || p.parent != nil {
		return false
	}
	_, rows := t.grid(p)
	return p.line+int64(max(rows, 1)) > t.Top()
}

// clearFrom deletes the images on lines from there on, and all that nothing
// shows.
func (s *placements) clearFrom(t *Terminal, line int64) {
	if len(s.images) == 0 {
		return
	}
	s.remove(func(p *placement) bool {
		if p.virtual || p.parent != nil {
			return false
		}
		_, rows := t.grid(p)
		return p.line+int64(max(rows, 1)) > line
	})
	for _, m := range s.images {
		if !s.used(m) {
			t.dropImage(m)
		}
	}
}

// clearBefore deletes the images that are only on lines before that one.
func (s *placements) clearBefore(t *Terminal, line int64) {
	if len(s.list) == 0 || line == s.cleared {
		return
	}
	s.cleared = line
	gone := s.remove(func(p *placement) bool {
		if p.virtual || p.parent != nil || p.line >= line {
			return false
		}
		_, rows := t.grid(p)
		return p.line+int64(max(rows, 1)) <= line
	})
	if len(gone) > 0 {
		s.dropAnonymous()
	}
}

// scroll moves the images within the scrolling region by n lines, and cuts
// off what leaves it. Images across its margins stay.
func (s *placements) scroll(t *Terminal, n int) {
	if len(s.list) == 0 {
		return
	}
	top, bottom := t.Top()+int64(t.top), t.Top()+int64(t.bottom)
	s.remove(func(p *placement) bool {
		if p.virtual || p.parent != nil {
			return false
		}
		cols, rows := t.grid(p)
		if rows <= 0 || cols <= 0 || p.line < top || p.line+int64(rows)-1 > bottom ||
			p.col < t.left || min(p.col+cols, t.cols)-1 > t.right {
			return false
		}
		line := p.line + int64(n)
		above := int(top - line)
		below := int(line + int64(rows) - 1 - bottom)
		if above >= rows || below >= rows {
			return true
		}
		src := p.source()
		_, h, _, dy := t.pixels(p)
		if h <= 0 {
			return true
		}
		// The rows that stay visible, in pixels of the image.
		y0, y1 := 0, h
		if above > 0 {
			y0 = above*t.opts.CellHeight - dy
			line, p.dy = top, 0
		}
		if below > 0 {
			y1 = (rows-below)*t.opts.CellHeight - dy
		}
		if above > 0 || below > 0 {
			from, to := src.Dy()*y0/h, min(src.Dy()*y1/h, src.Dy())
			if from >= to {
				return true
			}
			p.x, p.w = src.Min.X, src.Dx()
			p.y, p.h = src.Min.Y+from, to-from
			if p.rows > 0 {
				p.rows -= max(above, 0) + max(below, 0)
			}
		}
		p.line = line
		return false
	})
	s.dropAnonymous()
}

// Placement is an image on the screen.
type Placement struct {
	Image  *Image
	Source image.Rectangle // the part of the image
	// The position: a cell and an offset in pixels.
	Line   int64
	Col    int
	DX, DY int
	// The size on the screen in pixels.
	Width, Height int
	// Z orders images. The text is above the negative ones, and cells with
	// a background color are above the ones from -1<<30 down.
	Z int32
	// Placeholder is set for the part of an image that placeholder characters in
	// the cells From up to To of that line show. It must not draw anywhere
	// else.
	Placeholder bool
	From, To    int
}

// Placements returns the images that touch lines first up to last, from the
// lowest to the topmost.
func (t *Terminal) Placements(first, last int64) []Placement {
	s := &t.scr.images
	if len(s.list) == 0 {
		return nil
	}
	var out []Placement
	oldest := t.First()
	for _, p := range s.list {
		if p.virtual {
			continue
		}
		root, col, voff, visible := p, 0, 0, true
		for root.parent != nil {
			col, voff = col+root.hoff, voff+root.voff
			root = root.parent
		}
		if root.virtual {
			continue
		}
		line := root.line + int64(voff)
		_, rootRows := t.grid(root)
		visible = root.line+int64(rootRows) > oldest
		w, h, dx, dy := t.pixels(p)
		ch := int64(max(t.opts.CellHeight, 1))
		if !visible || w <= 0 || h <= 0 || line >= last || line+(int64(dy)+int64(h)+ch-1)/ch <= first {
			continue
		}
		out = append(out, Placement{
			Image: p.image, Source: p.source(), Line: line, Col: root.col + col,
			DX: dx, DY: dy, Width: w, Height: h, Z: p.z,
		})
	}
	slices.SortStableFunc(out, func(a, b Placement) int {
		return cmp.Or(cmp.Compare(a.Z, b.Z), cmp.Compare(a.Image.id, b.Image.id))
	})
	return out
}

const placeholder = '\U0010eeee'

// Placeholders returns the parts of images that placeholder characters of a
// row stand for.
func (t *Terminal) Placeholders(line int64, r *Row) []Placement {
	s := &t.scr.images
	if len(s.images) == 0 {
		return nil
	}
	var out []Placement
	type spot struct {
		id, placement uint32
		row, col      int
	}
	var prev spot
	inRun := false
	for x := range r.Cells {
		c := r.Cells[x]
		var text []rune
		if one, ok := c.Rune(); ok {
			if one != placeholder {
				inRun = false
				continue
			}
		} else if text = []rune(t.Text(c)); text[0] != placeholder {
			inRun = false
			continue
		} else {
			text = text[1:]
		}
		mark := func(i int) int {
			if i < len(text) {
				if n, ok := slices.BinarySearch(diacritics[:], text[i]); ok {
					return n
				}
			}
			return -1
		}
		row, col, high := mark(0), mark(1), mark(2)
		low := colorID(c.FG)
		pid := colorID(t.UnderlineColor(c))
		// What is left out goes on from the cell to the left.
		follows := inRun && prev.id&0xffffff == low && prev.placement == pid &&
			(row < 0 || row == prev.row) && (col < 0 || col == prev.col+1) &&
			(high < 0 || uint32(high) == prev.id>>24)
		if follows {
			prev.col++
			out[len(out)-1].To++
			continue
		}
		prev = spot{id: low | uint32(max(high, 0))<<24, placement: pid, row: max(row, 0), col: max(col, 0)}
		inRun = true
		out = append(out, Placement{Placeholder: true, From: x, To: x + 1,
			Line: line - int64(prev.row), Col: x - prev.col})
		p := &out[len(out)-1]
		if q := s.prototype(prev.id, pid); q != nil {
			t.contain(p, q)
		}
	}
	return slices.DeleteFunc(out, func(p Placement) bool { return p.Image == nil || p.Width <= 0 || p.Height <= 0 })
}

func colorID(c Color) uint32 {
	if c.IsDefault() {
		return 0
	}
	return uint32(c &^ colorKind)
}

// prototype returns the virtual placement for a placeholder.
func (s *placements) prototype(id, placement uint32) *placement {
	for _, p := range s.list {
		if p.virtual && p.image.id == id && (placement == 0 || p.id == placement) {
			return p
		}
	}
	return nil
}

// contain centers the image of a virtual placement in its cells.
func (t *Terminal) contain(out *Placement, p *placement) {
	cols, rows := t.grid(p)
	w, h := cols*t.opts.CellWidth, rows*t.opts.CellHeight
	size := p.image.size
	if w <= 0 || h <= 0 {
		return
	}
	out.Image, out.Source, out.Z = p.image, image.Rectangle{Max: size}, p.z
	out.Width, out.Height = w, h
	if size.X*h > size.Y*w {
		out.Height = max(size.Y*w/size.X, 1)
		out.DY = (h - out.Height) / 2
	} else {
		out.Width = max(size.X*h/size.Y, 1)
		out.DX = (w - out.Width) / 2
	}
}

// ImagesVersion changes when images that placeholders stand for do.
func (t *Terminal) ImagesVersion() uint64 { return t.imageVersion }
