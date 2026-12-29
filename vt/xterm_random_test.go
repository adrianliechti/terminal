package vt

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The file in testdata/xterm has random sessions with what the original xterm
// shows after them: its text, and where its cursor is. record.py there makes
// more of them, for XTERM_SESSIONS.
func TestXtermSessions(t *testing.T) {
	files, _ := filepath.Glob("testdata/xterm/*.json")
	if dir := os.Getenv("XTERM_SESSIONS"); dir != "" {
		files, _ = filepath.Glob(dir)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var sessions []struct {
			In     string
			Cursor []int
			Screen string
		}
		if err := json.Unmarshal(data, &sessions); err != nil {
			t.Fatal(err)
		}
		bad := 0
		for i, s := range sessions {
			term := New(Options{Cols: 20, Rows: 8, CellWidth: 6, CellHeight: 13, Scrollback: 100})
			term.Write([]byte(s.In + "\x18"))
			var cursor string
			term.Handler.Reply = func(b []byte) { cursor = string(b) }
			term.Write([]byte("\x1b[6n"))
			var lines []string
			for y := range term.rows {
				lines = append(lines, term.rowText(term.Line(term.Top()+int64(y))))
			}
			got := strings.Join(lines, "\n")
			lines = strings.Split(strings.TrimSuffix(s.Screen, "\n"), "\n")
			for i, l := range lines {
				lines[i] = strings.TrimRight(l, " ")
			}
			want := strings.Join(lines, "\n")
			at := fmt.Sprintf("\x1b[%d;%dR", s.Cursor[0], s.Cursor[1])
			if got != want || cursor != at {
				bad++
				if bad <= 5 {
					t.Errorf("%s %d: %q\ngot %q\n%s\nwant %q\n%s", filepath.Base(file), i, s.In, cursor, quoteLines(got), at, quoteLines(want))
				}
			}
		}
		if bad > 0 {
			t.Errorf("%s: %d of %d differ", file, bad, len(sessions))
		}
	}
}
