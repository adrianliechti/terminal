package vt

// clusterTable holds the grapheme clusters of more than one rune. Cells
// refer to them by index. When it is full, the clusters no cell has anymore
// make room.
type clusterTable struct {
	list []string
	ids  map[string]int
	max  int
}

const minTable = 4096

// cluster returns the content for the text s of several runes.
func (t *Terminal) cluster(s string) content {
	c := &t.clusters
	if id, ok := c.ids[s]; ok {
		return clusterFlag | content(id)
	}
	if len(c.list) >= max(c.max, minTable) {
		t.sweepClusters()
	}
	if len(c.list) > maxClusterID {
		return content('\ufffd')
	}
	if c.ids == nil {
		c.ids = map[string]int{}
	}
	id := len(c.list)
	c.list = append(c.list, s)
	c.ids[s] = id
	return clusterFlag | content(id)
}

func (t *Terminal) eachCell(f func(*Cell)) {
	for _, s := range [...]*screen{t.main, t.alt} {
		if s == nil {
			continue
		}
		for _, rows := range [...][]*Row{s.history.rows, s.rows} {
			for _, r := range rows {
				for i := range r.Cells {
					f(&r.Cells[i])
				}
			}
		}
	}
}

func (t *Terminal) sweepClusters() {
	old := t.clusters.list
	moved := make([]int, len(old)) // new index + 1
	next := clusterTable{ids: map[string]int{}}
	t.eachCell(func(c *Cell) {
		if c.ch&clusterFlag == 0 {
			return
		}
		i := int(c.ch & runeMask)
		if moved[i] == 0 {
			next.ids[old[i]] = len(next.list)
			next.list = append(next.list, old[i])
			moved[i] = len(next.list)
		}
		c.ch = c.ch&^runeMask | content(moved[i]-1)
	})
	next.max = 2 * len(next.list)
	t.clusters = next
	// These have the old numbers.
	t.appends, t.joined = [len(t.appends)]appended{}, [len(t.joined)]joining{}
}

// extraTable holds the extras of cells. Index 0 stands for none.
type extraTable struct {
	list []extra
	ids  map[extra]uint16
	max  int
	full uint64 // the version that a full table waits for before trying again
}

func (t *Terminal) extra(e extra) uint16 {
	if e == (extra{}) {
		return 0
	}
	x := &t.extras
	if id, ok := x.ids[e]; ok {
		return id
	}
	if len(x.list) >= max(x.max, minTable) {
		if t.versions < x.full {
			return 0
		}
		t.sweepExtras()
		if len(x.list) > 0xf000 { // more on the screen than fit
			x.full = t.versions + 1<<16
			return 0
		}
	}
	if x.ids == nil {
		x.ids = map[extra]uint16{}
	}
	if len(x.list) == 0 {
		x.list = append(x.list, extra{})
	}
	id := uint16(len(x.list))
	x.list = append(x.list, e)
	x.ids[e] = id
	return id
}

func (t *Terminal) sweepExtras() {
	old := t.extras.list
	moved := make([]uint16, len(old))
	next := extraTable{list: []extra{{}}, ids: map[extra]uint16{}}
	keep := func(id *uint16) {
		if *id == 0 {
			return
		}
		if moved[*id] == 0 {
			moved[*id] = uint16(len(next.list))
			next.ids[old[*id]] = moved[*id]
			next.list = append(next.list, old[*id])
		}
		*id = moved[*id]
	}
	t.eachCell(func(c *Cell) { keep(&c.ext) })
	for _, s := range [...]*screen{t.main, t.alt} {
		if s == nil {
			continue
		}
		keep(&s.cur.pen.ext)
		if s.saved != nil {
			keep(&s.saved.pen.ext)
		}
	}
	next.max = min(2*len(next.list), 0x10000)
	t.extras = next
}

// updateExtra follows a change of the pen's underline color or link.
func (t *Terminal) updateExtra() {
	p := &t.scr.cur.pen
	p.ext = t.extra(extra{p.underline, p.link})
}
