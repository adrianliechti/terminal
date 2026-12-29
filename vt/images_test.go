package vt

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// describe tells what images a terminal has: the first pixels of the frames
// with their gaps, and the placements.
func describeImages(t *Terminal) string {
	s := &t.scr.images
	var out []string
	var ids []uint32
	for id := range s.images {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		m := s.images[id]
		line := fmt.Sprintf("image %d", id)
		if m.number != 0 {
			line += fmt.Sprintf(" number %d", m.number)
		}
		for i, f := range m.frames {
			if i > 0 {
				line += fmt.Sprintf(" +%d", f.gap)
			}
			line += fmt.Sprintf(" %x", f.pix[:min(len(f.pix), 8)])
		}
		if m.current != 0 {
			line += fmt.Sprintf(" at %d", m.current+1)
		}
		out = append(out, line)
	}
	for _, p := range s.list {
		line := fmt.Sprintf("place %d.%d", p.image.id, p.id)
		switch {
		case p.virtual:
			line += " virtual"
		case p.parent != nil:
			line += fmt.Sprintf(" at %d.%d%+d%+d", p.parent.image.id, p.parent.id, p.hoff, p.voff)
		default:
			line += fmt.Sprintf(" at %d,%d", p.col, p.line)
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// The sessions are the ones of the tests in Ghostty's graphics_exec.zig.
// They have a command per line, with what the terminal answers after =>, and
// what it has in the end.
func TestKittyGraphics(t *testing.T) {
	tests := []struct{ name, session, want string }{
		{"query validates image data", `
			a=q,f=24,s=1,v=1,i=31;AAA= => i=31;EINVAL: invalid data`, ``},
		{"valid query does not replace or store image", `
			a=t,f=24,s=1,v=1,i=31;/wAA => i=31;OK
			a=q,f=24,s=1,v=1,i=31;AAAA => i=31;OK`, `
			image 31 ff0000ff`},
		{"image id and number are mutually exclusive", `
			a=q,f=24,s=1,v=1,i=1,I=2,p=3;AAAA => i=1,I=2,p=3;EINVAL: image ID and number are mutually exclusive
			a=T,f=24,s=1,v=1,i=1,I=2,p=3;AAAA => i=1,I=2,p=3;EINVAL: image ID and number are mutually exclusive
			a=p,i=1,I=2,p=3 => i=1,I=2,p=3;EINVAL: image ID and number are mutually exclusive
			a=d,d=a,i=1,I=2,p=3 => i=1,I=2,p=3;EINVAL: image ID and number are mutually exclusive
			a=f,i=1,I=2,p=3;AAAA => i=1,I=2,p=3;EINVAL: image ID and number are mutually exclusive`, ``},
		{"chunked success response uses initial identifiers", `
			a=t,f=24,s=1,v=2,I=93,p=7,m=1;AAAA
			m=0;AAAA => i=1,I=93,p=7;OK`, `
			image 1 number 93 000000ff000000ff`},
		{"chunked error response uses initial identifiers", `
			a=t,f=24,s=1,v=1,i=41,p=7,m=1;AA==
			m=0;AA== => i=41,p=7;EINVAL: invalid data`, ``},
		{"delete aborts chunked image load", `
			a=t,f=24,s=1,v=2,i=1,m=1;AAAA
			a=d
			a=t,f=24,s=1,v=2,i=1,m=1;AAAA
			m=0;AAAA => i=1;OK`, `
			image 1 000000ff000000ff`},
		{"uppercase id delete preserves image when placement does not match", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=d,d=I,i=1,p=7`, `
			image 1 000000ff`},
		{"default format is rgba", `
			a=t,t=d,i=1,s=1,v=2,c=10,r=1;AAAAgAAAAIA= => i=1;OK`, `
			image 1 0000008000000080`},
		{"retransmit same id removes existing placements", `
			a=T,t=d,f=24,i=1,s=1,v=2,C=1;AAAAAAAA => i=1;OK
			a=p,i=1,C=1 => i=1;OK
			a=p,i=1,p=7,C=1 => i=1,p=7;OK
			a=t,t=d,f=24,i=1,s=1,v=2;AAAAAAAA => i=1;OK`, `
			image 1 000000ff000000ff`},
		{"chunked retransmit keeps the image until it ends", `
			a=T,t=d,f=24,i=1,s=1,v=2,C=1;AAAAAAAA => i=1;OK
			a=t,t=d,f=24,i=1,s=1,v=4,m=1;AAAA`, `
			image 1 000000ff000000ff
			place 1.0 at 0,0`},
		{"chunked retransmit that fails removes the image", `
			a=T,t=d,f=24,i=1,s=1,v=2,C=1;AAAAAAAA => i=1;OK
			a=t,t=d,f=24,i=1,s=1,v=4,m=1;AAAA
			m=0;AA== => i=1;EINVAL: invalid data`, ``},
		{"unknown format responds with EINVAL", `
			a=t,f=42,t=d,i=31,s=1,v=1;AAAA => i=31;EINVAL: unsupported format
			a=q,f=42,t=d,i=31,s=1,v=1;AAAA => i=31;EINVAL: unsupported format`, ``},
		{"zero format is rgba", `
			a=t,f=0,t=d,i=1,s=1,v=1;AAAAgA== => i=1;OK`, `
			image 1 00000080`},
		{"out of range display keys are tolerated", `
			a=T,f=24,t=d,i=31,s=1,v=1,C=2,U=2;AAAA => i=31;OK`, `
			image 31 000000ff
			place 31.0 virtual`},
		{"number-based transmission assigns smallest free id", `
			a=t,f=24,s=1,v=1,I=42;/wAA => i=1,I=42;OK
			a=t,f=24,s=1,v=1,i=2;/wAA => i=2;OK
			a=t,f=24,s=1,v=1,I=43;/wAA => i=3,I=43;OK
			a=d,d=I,i=1
			a=t,f=24,s=1,v=1,I=44;/wAA => i=1,I=44;OK`, `
			image 1 number 44 ff0000ff
			image 2 ff0000ff
			image 3 number 43 ff0000ff`},
		{"implicit id assignment does not replace client image", `
			a=t,f=24,s=1,v=1,i=2147483647;/wAA => i=2147483647;OK
			a=p,i=2147483647,C=1 => i=2147483647;OK
			a=T,f=24,s=1,v=1,C=1;AAD/`, `
			image 2147483647 ff0000ff
			image 2147483648 0000ffff
			place 2147483647.0 at 0,0
			place 2147483648.0 at 0,0`},
		{"anonymous image that is never placed is not stored", `
			a=t,f=24,s=1,v=1;/wAA
			a=T,f=24,s=1,v=1,P=9,Q=1;/wAA`, ``},
		{"relative placement with missing parent image", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=p,i=1,p=1,P=42,Q=1,H=2,V=2 => i=1,p=1;ENOPARENT: parent image not found`, `
			image 1 000000ff`},
		{"relative placement with missing parent placement", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=t,f=24,s=1,v=1,i=2;AAAA => i=2;OK
			a=p,i=1,P=2 => i=1;ENOPARENT: parent placement not found
			a=p,i=2,p=1,C=1 => i=2,p=1;OK
			a=p,i=1,P=2,Q=9 => i=1;ENOPARENT: parent placement not found`, `
			image 1 000000ff
			image 2 000000ff
			place 2.1 at 0,0`},
		{"relative placement cannot parent itself", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=p,i=1,p=1,C=1 => i=1,p=1;OK
			a=p,i=1,p=1,P=1,Q=1 => i=1,p=1;EINVAL: placement cannot be its own parent
			a=p,i=1,p=1,P=1 => i=1,p=1;EINVAL: placement cannot be its own parent`, `
			image 1 000000ff
			place 1.1 at 0,0`},
		{"relative placement cycle", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=p,i=1,p=1,C=1 => i=1,p=1;OK
			a=p,i=1,p=2,P=1,Q=1 => i=1,p=2;OK
			a=p,i=1,p=1,P=1,Q=2 => i=1,p=1;ECYCLE: parent chain creates a cycle`, `
			image 1 000000ff
			place 1.1 at 0,0
			place 1.2 at 1.1+0+0`},
		{"relative placement does not move cursor", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=p,i=1,p=1,C=1 => i=1,p=1;OK
			a=p,i=1,p=2,P=1,Q=1,H=3,V=2,c=2,r=2 => i=1,p=2;OK
			a=p,i=1,p=3,C=1 => i=1,p=3;OK`, `
			image 1 000000ff
			place 1.1 at 0,0
			place 1.2 at 1.1+3+2
			place 1.3 at 0,0`},
		{"virtual placement with parent", `
			a=p,i=42,U=1,P=1 => i=42;EINVAL: virtual placement cannot refer to a parent`, ``},
		{"deleting a parent deletes relative placements transitively", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=p,i=1,p=1,C=1 => i=1,p=1;OK
			a=p,i=1,p=2,P=1,Q=1 => i=1,p=2;OK
			a=p,i=1,p=3,P=1,Q=2 => i=1,p=3;OK
			a=d,d=i,i=1,p=2`, `
			image 1 000000ff
			place 1.1 at 0,0`},
		{"retransmitting parent image deletes relative placements", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=t,f=24,s=1,v=1,i=2;AAAA => i=2;OK
			a=p,i=1,p=1,C=1 => i=1,p=1;OK
			a=p,i=2,p=1,P=1,Q=1 => i=2,p=1;OK
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK`, `
			image 1 000000ff`},
		{"relative placement parent fallback picks lowest id", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=t,f=24,s=1,v=1,i=2;AAAA => i=2;OK
			a=p,i=1,p=7,C=1 => i=1,p=7;OK
			a=p,i=1,p=3,C=1 => i=1,p=3;OK
			a=p,i=2,P=1 => i=2;OK`, `
			image 1 000000ff
			image 2 000000ff
			place 1.7 at 0,0
			place 1.3 at 0,0
			place 2.0 at 1.3+0+0`},
		{"uppercase delete frees image of cascaded placements", `
			a=t,f=24,s=1,v=1,i=1;AAAA => i=1;OK
			a=p,i=1,p=1,C=1 => i=1,p=1;OK
			a=p,i=1,p=2,P=1,Q=1 => i=1,p=2;OK
			a=d,d=I,i=1,p=1`, ``},
		{"frame gaps", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=24,s=1,v=1;AAD/ => i=1,r=2;OK
			a=f,i=1,f=24,s=1,v=1,z=100;AAD/ => i=1,r=3;OK
			a=f,i=1,f=24,s=1,v=1,z=-5;AAD/ => i=1,r=4;OK`, `
			image 1 ff0000ff +40 0000ffff +100 0000ffff +0 0000ffff`},
		{"frame background fill and offset", `
			a=t,f=24,s=2,v=1,i=1;/wAA/wAA => i=1;OK
			a=f,i=1,f=24,s=1,v=1,x=1,Y=4278190335;//// => i=1,r=2;OK`, `
			image 1 ff0000ffff0000ff +40 ff0000ffffffffff`},
		{"frame from base frame with overwrite", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=32,s=1,v=1,c=1,X=1;AAD/gA== => i=1,r=2;OK`, `
			image 1 ff0000ff +40 0000ff80`},
		{"frame blends over base frame", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=32,s=1,v=1,c=1;AAD//w== => i=1,r=2;OK
			a=f,i=1,f=32,s=1,v=1,c=1;AAD/AA== => i=1,r=3;OK`, `
			image 1 ff0000ff +40 0000ffff +40 ff0000ff`},
		{"frame edits keep the gap", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=24,s=1,v=1,z=77;AAD/ => i=1,r=2;OK
			a=f,i=1,f=24,s=1,v=1,r=2;/wAA => i=1,r=2;OK`, `
			image 1 ff0000ff +77 ff0000ff`},
		{"frame errors", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=9,f=24,s=1,v=1;AAD/ => i=9;ENOENT: image not found
			a=f,i=1,f=24,s=2,v=1;AAD/AAD/ => i=1;EINVAL: frame dimensions exceed image
			a=f,i=1,f=24,s=1,v=1,c=5;AAD/ => i=1;EINVAL: base frame not found
			a=f,i=1,f=24,s=1,v=1;AA== => i=1;ENODATA: insufficient data`, `
			image 1 ff0000ff`},
		{"excess frame data is truncated", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=24,s=1,v=1;AAD//wAA => i=1,r=2;OK`, `
			image 1 ff0000ff +40 0000ffff`},
		{"chunked frame", `
			a=t,f=24,s=2,v=1,i=1;/wAA/wAA => i=1;OK
			a=f,i=1,f=24,s=2,v=1,z=60,m=1;/wAA
			a=f,m=0;AAD/ => i=1,r=2;OK
			a=f,i=1,f=24,s=2,v=1,m=1;/wAA
			m=0;AAD/ => i=1,r=3;OK`, `
			image 1 ff0000ffff0000ff +60 ff0000ff0000ffff +40 ff0000ff0000ffff`},
		{"control sets the current frame", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=24,s=1,v=1;AAD/ => i=1,r=2;OK
			a=a,i=1,r=2,z=50,c=2,s=3,v=3`, `
			image 1 ff0000ff +50 0000ffff at 2`},
		{"control ignores invalid values", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=a,i=1,r=9,z=50,c=9,s=7
			a=a,i=9,s=3 => i=9;ENOENT: image not found`, `
			image 1 ff0000ff`},
		{"compose frames", `
			a=t,f=24,s=2,v=1,i=1;/wAAAAD/ => i=1;OK
			a=f,i=1,f=24,s=1,v=1;/wAA => i=1,r=2;OK
			a=c,i=1,r=1,c=2,w=1,h=1,X=1,x=0 => i=1;OK`, `
			image 1 ff0000ff0000ffff +40 0000ffff00000000`},
		{"compose errors", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=c,i=9,r=1,c=1 => i=9;ENOENT: image not found
			a=c,i=1,r=2,c=1 => i=1;ENOENT: source frame not found
			a=c,i=1,r=1,c=2 => i=1;ENOENT: destination frame not found
			a=c,i=1,r=1,c=1,x=1 => i=1;EINVAL: destination rectangle out of bounds
			a=c,i=1,r=1,c=1,X=1 => i=1;EINVAL: source rectangle out of bounds
			a=c,i=1,r=1,c=1 => i=1;EINVAL: source and destination rectangles overlap`, `
			image 1 ff0000ff`},
		{"deleting a frame promotes the next", `
			a=t,f=24,s=1,v=1,i=1;/wAA => i=1;OK
			a=f,i=1,f=24,s=1,v=1,z=10;AAD/ => i=1,r=2;OK
			a=f,i=1,f=24,s=1,v=1,z=20;AP8A => i=1,r=3;OK
			a=a,i=1,c=3
			a=d,d=f,i=1`, `
			image 1 0000ffff +20 00ff00ff at 2`},
		{"uppercase frame delete removes image without animation", `
			a=T,f=24,s=1,v=1,i=1,C=1;/wAA => i=1;OK
			a=d,d=F,i=1`, ``},
		{"q", `
			a=t,f=24,s=1,v=1,i=1,q=1;/wAA
			a=t,f=42,s=1,v=1,i=2,q=1;/wAA => i=2;EINVAL: unsupported format
			a=t,f=42,s=1,v=1,i=2,q=2;/wAA`, `
			image 1 ff0000ff`},
		{"the last q of the chunks counts", `
			a=t,f=24,s=1,v=1,i=1,m=1;/w==
			m=1;AA==
			q=2,m=0;AA==`, `
			image 1 ff0000ff`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var replies strings.Builder
			term := New(Options{Cols: 5, Rows: 5, CellWidth: 10, CellHeight: 20})
			term.Handler.Reply = func(b []byte) { replies.Write(b) }
			for line := range strings.Lines(strings.TrimSpace(test.session)) {
				cmd, want, _ := strings.Cut(strings.TrimSpace(line), " => ")
				replies.Reset()
				term.Write([]byte("\x1b_G" + cmd + "\x1b\\"))
				if want != "" {
					want = "\x1b_G" + want + "\x1b\\"
				}
				if got := replies.String(); got != want {
					t.Errorf("%s\n got %q\nwant %q", cmd, got, want)
				}
			}
			want := strings.ReplaceAll(strings.TrimSpace(test.want), "\t", "")
			if got := describeImages(term); got != want {
				t.Errorf("it has\n%s\nwant\n%s", got, want)
			}
			var bytes int64
			for _, m := range term.scr.images.images {
				bytes += m.bytes()
			}
			if term.scr.images.bytes != bytes {
				t.Errorf("it counts %d bytes, not %d", term.scr.images.bytes, bytes)
			}
		})
	}
}

func TestAnonymousImages(t *testing.T) {
	for _, del := range []string{"a=d,d=a", "a=d,d=c", "a=d,d=p,x=1,y=1", "a=d,d=q,x=1,y=1,z=0", "a=d,d=x,x=1", "a=d,d=y,y=1", "a=d,d=z,z=0"} {
		term := New(Options{Cols: 5, Rows: 5, CellWidth: 10, CellHeight: 10})
		for _, cmd := range []string{"a=T,f=24,s=1,v=1,i=1,C=1;/wAA", "a=T,f=24,s=1,v=1,C=1;AAD/", del} {
			term.Write([]byte("\x1b_G" + cmd + "\x1b\\"))
		}
		if got := describeImages(term); got != "image 1 ff0000ff" {
			t.Errorf("%s leaves\n%s", del, got)
		}
	}
}

func TestAnimation(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, CellWidth: 10, CellHeight: 10})
	send := func(cmds ...string) {
		for _, cmd := range cmds {
			term.Write([]byte("\x1b_G" + cmd + "\x1b\\"))
		}
	}
	send("a=T,f=24,s=1,v=1,i=1;/wAA", "a=f,i=1,f=24,s=1,v=1,z=30;AAD/", "a=f,i=1,f=24,s=1,v=1,z=-1;AP8A", "a=f,i=1,f=24,s=1,v=1,z=50;////")
	now := time.Now()
	if next := term.Animate(now); next != 0 {
		t.Errorf("it moves in %v though nothing started it", next)
	}
	send("a=a,i=1,r=1,z=10,s=3,v=3") // two rounds
	m := term.scr.images.images[1]
	shows := func(ms int, want int) time.Duration {
		t.Helper()
		next := term.Animate(now.Add(time.Duration(ms) * time.Millisecond))
		if m.current+1 != want {
			t.Errorf("after %d ms it shows frame %d, want %d", ms, m.current+1, want)
		}
		return next
	}
	if next := shows(0, 1); next != 10*time.Millisecond {
		t.Errorf("the next frame is in %v", next)
	}
	shows(9, 1)
	shows(10, 2)
	shows(39, 2)
	shows(40, 4) // 3 has no time
	shows(90, 1)
	shows(100, 2)
	shows(130, 4)
	if next := shows(1000, 4); next != 0 {
		t.Errorf("it did not stop: %v", next)
	}
	// A computer that slept does not play all it missed.
	send("a=a,i=1,s=3,v=1,c=1")
	shows(2000, 1)
	shows(3_600_000, 2)
}

// What scrolls out, or is erased, goes with its text.
func TestImagesScroll(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5, Scrollback: 10, CellWidth: 10, CellHeight: 10})
	term.Write([]byte("\x1b_Ga=T,f=24,s=1,v=1,i=1,c=2,r=3;/wAA\x1b\\"))
	if x, y := term.scr.cur.x, term.scr.cur.y; x != 2 || y != 2 {
		t.Errorf("the cursor is at %d,%d", x, y)
	}
	places := func(first, last int64) string {
		var out []string
		for _, p := range term.Placements(first, last) {
			out = append(out, fmt.Sprintf("%d,%d", p.Col, p.Line))
		}
		return strings.Join(out, " ")
	}
	if got := places(0, 4); got != "0,0" {
		t.Errorf("it is at %q", got)
	}
	term.Write([]byte(strings.Repeat("\r\n", 12)))
	if got := places(0, 4); got != "0,0" {
		t.Errorf("in the scrollback it is at %q", got)
	}
	if len(term.scr.images.list) != 1 {
		t.Fatal("it is gone")
	}
	// Two of its three lines leave the scrollback, then the last one.
	term.Write([]byte(strings.Repeat("\r\n", 2)))
	if len(term.scr.images.list) != 1 {
		t.Error("it left before its last line")
	}
	term.Write([]byte(strings.Repeat("\r\n", 64)))
	if len(term.scr.images.list) != 0 {
		t.Errorf("it stays though its lines are gone:\n%s", describeImages(term))
	}
}
