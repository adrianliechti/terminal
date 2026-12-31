package pty

import (
	"bytes"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// reader collects what a program writes, and answers the questions of a
// pseudo console, which can wait for it.
type reader struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	done chan struct{}
}

func read(p PTY) *reader {
	r := &reader{done: make(chan struct{})}
	go func() {
		defer close(r.done)
		buf := make([]byte, 4096)
		for {
			n, err := p.Read(buf)
			r.mu.Lock()
			r.buf.Write(buf[:n])
			r.mu.Unlock()
			if bytes.Contains(buf[:n], []byte("\x1b[c")) {
				p.Write([]byte("\x1b[?62;22c"))
			}
			if bytes.Contains(buf[:n], []byte("\x1b[6n")) {
				p.Write([]byte("\x1b[1;1R"))
			}
			if err != nil {
				return
			}
		}
	}()
	return r
}

func (r *reader) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.buf.String()
}

func (r *reader) wait(t *testing.T, text string) {
	t.Helper()
	for range 1000 {
		if strings.Contains(r.String(), text) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no %q in %q", text, r.String())
}

func ended(t *testing.T, r *reader) {
	t.Helper()
	select {
	case <-r.done:
	case <-time.After(20 * time.Second):
		t.Fatalf("the output did not end: %q", r.String())
	}
}

func code(t *testing.T, p PTY) int {
	t.Helper()
	c := make(chan int, 1)
	go func() { c <- p.Wait() }()
	select {
	case code := <-c:
		return code
	case <-time.After(20 * time.Second):
		t.Fatal("the program did not end")
		return -1
	}
}

var size = Size{Cols: 80, Rows: 24, Width: 800, Height: 480}

func windowsOr(windows, unix string) string {
	if runtime.GOOS == "windows" {
		return windows
	}
	return unix
}

func start1(t *testing.T, c Command) (PTY, *reader) {
	t.Helper()
	p, err := Start(c, size)
	if err != nil {
		t.Fatal(err)
	}
	r := read(p)
	t.Cleanup(func() { p.Close(); ended(t, r) })
	return p, r
}

func TestExitCode(t *testing.T) {
	p, r := start1(t, Command{Line: windowsOr(`cmd.exe /c "echo done& exit 7"`, `sh -c 'echo done; exit 7'`)})
	if c := code(t, p); c != 7 {
		t.Errorf("code %d", c)
	}
	// Closing throws away what nobody read yet.
	r.wait(t, "done")
	p.Close()
	ended(t, r)
}

func TestShell(t *testing.T) {
	p, r := start1(t, Command{Line: windowsOr("cmd.exe", "sh"), Env: map[string]string{"GREETING": "Grüezi 世界"}, Name: "Terminal"})
	if runtime.GOOS == "windows" {
		io.WriteString(p, "chcp 65001\r")
		r.wait(t, "65001")
		io.WriteString(p, "echo [%GREETING%] %TERM_PROGRAM%\r")
	} else {
		io.WriteString(p, "echo \"[$GREETING] $TERM_PROGRAM\"\r")
	}
	r.wait(t, "[Grüezi 世界] Terminal")
	if name := p.Foreground(); name != "" {
		t.Errorf("at the prompt: %s", name)
	}
	io.WriteString(p, windowsOr("ping -n 30 127.0.0.1\r", "sleep 30\r"))
	want := windowsOr("PING", "sleep")
	for i := 0; !strings.EqualFold(p.Foreground(), want); i++ {
		if i > 500 {
			t.Fatalf("foreground %q", p.Foreground())
		}
		time.Sleep(20 * time.Millisecond)
	}
	io.WriteString(p, "\x03")
	for i := 0; p.Foreground() != ""; i++ {
		if i > 500 {
			t.Fatalf("Ctrl+C did not end %s", p.Foreground())
		}
		time.Sleep(20 * time.Millisecond)
	}
	io.WriteString(p, "exit 3\r")
	if c := code(t, p); c != 3 {
		t.Errorf("code %d", c)
	}
}

func TestResize(t *testing.T) {
	p, r := start1(t, Command{Line: windowsOr("cmd.exe", "sh")})
	if err := p.Resize(Size{Cols: 123, Rows: 45}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	io.WriteString(p, windowsOr("mode con\r", "stty size\r"))
	r.wait(t, windowsOr("123", "45 123"))
}

func TestDirectory(t *testing.T) {
	dir := t.TempDir()
	p, r := start1(t, Command{Line: windowsOr("cmd.exe", "sh"), Dir: dir})
	io.WriteString(p, windowsOr("cd\r", "pwd\r"))
	r.wait(t, dir[len(dir)-10:])
	if runtime.GOOS != "windows" {
		if d := p.Dir(); !strings.HasSuffix(d, dir) {
			t.Errorf("directory %q, not %q", d, dir)
		}
	}
	// One that is gone.
	p, r = start1(t, Command{Line: windowsOr("cmd.exe", "sh"), Dir: dir + "/missing"})
	home, _ := os.UserHomeDir()
	io.WriteString(p, windowsOr("cd\r", "pwd\r"))
	r.wait(t, home)
}

func TestMissing(t *testing.T) {
	p, err := Start(Command{Line: windowsOr("nothing-like-this.exe", "zsh-that-is-not-there")}, size)
	if runtime.GOOS == "windows" {
		if err == nil {
			t.Fatal("started")
		}
		return
	}
	if err != nil {
		return
	}
	r := read(p)
	if c := code(t, p); c != 127 {
		t.Errorf("code %d, %q", c, r.String())
	}
	p.Close()
	ended(t, r)
}

// TestClose closes terminals with programs that are busy, write without end
// or ignore it.
func TestClose(t *testing.T) {
	lines := []string{"sh", "sh -c 'yes'", "sh -c 'trap \"\" HUP; sleep 60'"}
	if runtime.GOOS == "windows" {
		lines = []string{"cmd.exe", `cmd.exe /c "for /l %i in (0,0,1) do @echo 0123456789"`, "ping -n 60 127.0.0.1", "powershell.exe -NoProfile"}
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			p, err := Start(Command{Line: line}, size)
			if err != nil {
				t.Fatal(err)
			}
			r := read(p)
			time.Sleep(300 * time.Millisecond)
			begin := time.Now()
			p.Close()
			p.Close()
			ended(t, r)
			code(t, p)
			if d := time.Since(begin); d > 6*time.Second {
				t.Errorf("it took %v", d)
			}
		})
	}
}

// TestLargeOutput checks that nothing is lost at the end.
func TestLargeOutput(t *testing.T) {
	p, r := start1(t, Command{Line: windowsOr(`cmd.exe /c "for /l %i in (1,1,3000) do @echo line %i"`, `sh -c 'i=1; while [ $i -le 3000 ]; do echo line $i; i=$((i+1)); done'`)})
	code(t, p)
	if p.Console() {
		ended(t, r)
	} else {
		time.Sleep(200 * time.Millisecond)
	}
	p.Close()
	ended(t, r)
	r.wait(t, "line 3000")
}

func TestEnvironment(t *testing.T) {
	env := environment([]string{"PATH=/bin", "TERM=dumb", "KITTY_WINDOW_ID=1", "TMUX=x", "A=1", "B=2"}, Command{
		Name: "T", Version: "1", Env: map[string]string{"A": "", "C": "3", "X=Y": "1"},
	})
	got := strings.Join(env, " ")
	if want := "PATH=/bin B=2 TERM=xterm-256color COLORTERM=truecolor TERM_PROGRAM=T TERM_PROGRAM_VERSION=1 C=3"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
