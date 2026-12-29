package pty

import (
	"os"
	"strings"
	"testing"
	"time"
)

// images is a program that writes a kitty image and an unknown sequence.
const images = `powershell.exe -NoProfile -Command "$e=[char]27; [Console]::Write($e+'_Ga=T,f=24,s=1,v=1;AAAA'+$e+'\'+$e+'[4:3mcurly'+$e+'[0m'+$e+']1337;Test'+[char]7+'end')"`

func TestConsoles(t *testing.T) {
	apis := map[string]console{"windows": system}
	if path := os.Getenv("TERMINAL_TEST_CONPTY"); path != "" {
		c, err := loadConsole(path)
		if err != nil {
			t.Fatal(err)
		}
		apis["bundled"] = c
	}
	for name, api := range apis {
		t.Run(name, func(t *testing.T) {
			p, err := start(api, Command{Line: images}, size)
			if err != nil {
				t.Fatal(err)
			}
			r := read(p)
			r.wait(t, "end")
			if c := code(t, p); c != 0 {
				t.Errorf("code %d", c)
			}
			p.Close()
			ended(t, r)
			passed := strings.Contains(r.String(), "\x1b_Ga=T")
			t.Logf("images: %v, output %q", passed, r.String())
			if name == "bundled" && !passed {
				t.Error("images do not get through")
			}

			// It ends when closed, also while it writes.
			p, err = start(api, Command{Line: `cmd.exe /c "for /l %i in (0,0,1) do @echo 0123456789"`}, size)
			if err != nil {
				t.Fatal(err)
			}
			r = read(p)
			for i := range 20 {
				p.Resize(Size{Cols: 60 + 5*i, Rows: 20 + i})
				time.Sleep(10 * time.Millisecond)
			}
			p.Close()
			ended(t, r)
		})
	}
}

func TestCommandLine(t *testing.T) {
	for line, want := range map[string]string{
		`"C:\Program Files\x.exe" -a "b c"`: `C:\Program Files\x.exe| -a "b c"`,
		`cmd.exe /k foo`:                    `cmd.exe|/k foo`,
		`cmd`:                               `cmd|`,
	} {
		program, rest := cutProgram(line)
		if got := program + "|" + rest; got != want {
			t.Errorf("%s: got %s, want %s", line, got, want)
		}
	}
	env := strings.Join(consoleEnvironment(Command{Name: "T", Env: map[string]string{"FOO": "1", "WSLENV": "FOO/p:BAR"}}), "\n")
	if !strings.Contains(env, "WSLENV=FOO/p:BAR:COLORTERM:TERM_PROGRAM:TERM_PROGRAM_VERSION\n") && !strings.HasSuffix(env, "WSLENV=FOO/p:BAR:COLORTERM:TERM_PROGRAM:TERM_PROGRAM_VERSION") {
		t.Error(env)
	}
}
