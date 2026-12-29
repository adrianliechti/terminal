package vt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// deviations are the files with something that xterm does otherwise today, or
// that is not in xterm.
var deviations = map[string]string{
	"t0032-VPB":          "CSI k moves up, as in ECMA-48 and Ghostty",
	"t0033-VPB_scroll":   "CSI k moves up, as in ECMA-48 and Ghostty",
	"t0060-DECSC":        "the wrap at the end of a line is saved, as in Ghostty",
	"t0061-CSI_s":        "the wrap at the end of a line is saved, as in Ghostty",
	"t0084-CBT":          "CBT ends the wrap at the end of a line",
	"t0103-reverse_wrap": "reverse wrap only goes back over wrapped lines, as in newer versions of xterm",
}

// The files in testdata/xterm.js are xterm.js's: what a program writes and
// what xterm makes of it.
func TestXtermFixtures(t *testing.T) {
	files, err := filepath.Glob("testdata/xterm.js/*.in")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".in")
		t.Run(name, func(t *testing.T) {
			if why := deviations[name]; why != "" {
				t.Skip(why)
			}
			in, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(strings.TrimSuffix(file, ".in") + ".text")
			if err != nil {
				t.Fatal(err)
			}
			term := newTest(80, 25)
			// What the terminal driver does to the output of a program.
			term.Write([]byte(strings.ReplaceAll(string(in), "\n", "\r\n")))
			lines := strings.Split(string(want), "\n")
			for i, l := range lines {
				lines[i] = strings.TrimRight(l, " \t\r")
			}
			expect(t, term, strings.TrimRight(strings.Join(lines, "\n"), "\n"))
		})
	}
}
