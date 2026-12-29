package pty

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// console is the way to pseudo consoles: the one of Windows, or a newer one
// that comes with the application as conpty.dll and OpenConsole.exe. Only
// recent ones pass images and other new sequences on.
type console struct {
	create func(size windows.Coord, in, out windows.Handle, flags uint32) (windows.Handle, error)
	resize func(windows.Handle, windows.Coord) error
	close  func(windows.Handle)
	flags  uint32
}

var system = console{
	create: func(size windows.Coord, in, out windows.Handle, flags uint32) (h windows.Handle, err error) {
		err = windows.CreatePseudoConsole(size, in, out, flags, &h)
		return h, err
	},
	resize: windows.ResizePseudoConsole,
	close:  windows.ClosePseudoConsole,
}

// widthGraphemes makes the console measure text in grapheme clusters, as this
// terminal does.
const widthGraphemes = 0x08

var consoles = sync.OnceValue(func() console {
	exe, err := os.Executable()
	if err != nil {
		return system
	}
	path := filepath.Join(filepath.Dir(exe), "conpty.dll")
	if p := os.Getenv("TERMINAL_CONPTY"); p != "" {
		path = p
	}
	c, err := loadConsole(path)
	if err != nil {
		return system
	}
	return c
})

func loadConsole(path string) (console, error) {
	dll, err := windows.LoadDLL(path)
	if err != nil {
		return console{}, err
	}
	create, err1 := dll.FindProc("ConptyCreatePseudoConsole")
	resize, err2 := dll.FindProc("ConptyResizePseudoConsole")
	closing, err3 := dll.FindProc("ConptyClosePseudoConsole")
	if err := errors.Join(err1, err2, err3); err != nil {
		return console{}, err
	}
	coord := func(c windows.Coord) uintptr { return uintptr(uint32(uint16(c.X)) | uint32(uint16(c.Y))<<16) }
	result := func(r uintptr) error {
		if int32(r) < 0 {
			return windows.Errno(uint32(r))
		}
		return nil
	}
	return console{
		create: func(size windows.Coord, in, out windows.Handle, flags uint32) (h windows.Handle, err error) {
			r, _, _ := create.Call(coord(size), uintptr(in), uintptr(out), uintptr(flags), uintptr(unsafe.Pointer(&h)))
			return h, result(r)
		},
		resize: func(h windows.Handle, size windows.Coord) error {
			r, _, _ := resize.Call(uintptr(h), coord(size))
			return result(r)
		},
		close: func(h windows.Handle) { closing.Call(uintptr(h)) },
		flags: widthGraphemes,
	}, nil
}

type windowsPTY struct {
	api     console
	in, out *os.File
	process windows.Handle
	pid     uint32
	exited  chan struct{}
	code    int

	mu      sync.Mutex
	console windows.Handle // 0 when closed
	closed  chan struct{}
	once    sync.Once
}

// Start runs a command.
func Start(c Command, size Size) (PTY, error) {
	return start(consoles(), c, size)
}

func start(api console, c Command, size Size) (PTY, error) {
	theirIn, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	out, theirOut, err := os.Pipe()
	if err != nil {
		theirIn.Close()
		in.Close()
		return nil, err
	}
	h, err := api.create(coord(size), windows.Handle(theirIn.Fd()), windows.Handle(theirOut.Fd()), api.flags)
	// The console has its own copies.
	theirIn.Close()
	theirOut.Close()
	if err != nil {
		in.Close()
		out.Close()
		return nil, fmt.Errorf("could not create a pseudo console: %w", err)
	}
	p := &windowsPTY{api: api, in: in, out: out, console: h, exited: make(chan struct{}), closed: make(chan struct{})}
	if err := p.launch(c); err != nil {
		go func() { // it waits for its output to be read
			buf := make([]byte, 4096)
			for {
				if _, err := out.Read(buf); err != nil {
					out.Close()
					return
				}
			}
		}()
		p.closeConsole()
		in.Close()
		return nil, err
	}
	go func() {
		windows.WaitForSingleObject(p.process, windows.INFINITE)
		var code uint32
		windows.GetExitCodeProcess(p.process, &code)
		p.code = int(int32(code))
		close(p.exited)
		// The console goes on without its program. Closing it flushes what is
		// left of the output and ends it.
		p.closeConsole()
	}()
	return p, nil
}

func coord(s Size) windows.Coord {
	clamp := func(v int) int16 { return int16(min(max(v, 1), 0x7fff)) }
	return windows.Coord{X: clamp(s.Cols), Y: clamp(s.Rows)}
}

func (p *windowsPTY) launch(c Command) error {
	line := strings.TrimSpace(c.Line)
	if line == "" {
		line = windows.EscapeArg(DefaultShell())
	}
	if s, err := registry.ExpandString(line); err == nil {
		line = s
	}
	dir := directory(c.Dir)
	if program, rest := cutProgram(line); isWSL(program) && c.Dir != "" && !strings.Contains(rest, "--cd") {
		// WSL has directories that only it knows.
		if c.Dir == "~" || strings.HasPrefix(c.Dir, "/") || dir == c.Dir {
			line = windows.EscapeArg(program) + " --cd " + windows.EscapeArg(c.Dir) + " " + strings.TrimSpace(rest)
		}
	}
	for _, a := range c.Args {
		line += " " + windows.EscapeArg(a)
	}
	command, err := windows.UTF16PtrFromString(line)
	if err != nil {
		return err
	}
	where, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	env, err := block(consoleEnvironment(c))
	if err != nil {
		return err
	}
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return err
	}
	defer attrs.Delete()
	const pseudoConsole = 0x00020016 // PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE
	if err := attrs.Update(pseudoConsole, *(*unsafe.Pointer)(unsafe.Pointer(&p.console)), unsafe.Sizeof(p.console)); err != nil {
		return err
	}
	info := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	info.Cb = uint32(unsafe.Sizeof(info))
	// Without the flag the program could write to handles of this process
	// instead of to the console.
	info.Flags = windows.STARTF_USESTDHANDLES
	var process windows.ProcessInformation
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_UNICODE_ENVIRONMENT)
	if err := windows.CreateProcess(nil, command, nil, nil, false, flags, env, where, &info.StartupInfo, &process); err != nil {
		program, _ := cutProgram(line)
		return fmt.Errorf("could not start %s: %w", program, err)
	}
	windows.CloseHandle(process.Thread)
	p.process, p.pid = process.Process, process.ProcessId
	return nil
}

// cutProgram splits a command line after the program.
func cutProgram(line string) (program, rest string) {
	if s, ok := strings.CutPrefix(line, `"`); ok {
		program, rest, _ = strings.Cut(s, `"`)
		return program, rest
	}
	program, rest, _ = strings.Cut(line, " ")
	return program, rest
}

func isWSL(program string) bool {
	name := strings.ToLower(filepath.Base(program))
	return name == "wsl.exe" || name == "wsl"
}

// consoleEnvironment returns the variables as a new session would have them,
// for changes since the application started to show. Those that describe the
// terminal are passed on to WSL.
func consoleEnvironment(c Command) []string {
	base, err := windows.GetCurrentProcessToken().Environ(false)
	if err != nil || len(base) == 0 {
		base = os.Environ()
	}
	env := environment(base, c)
	share := []string{"COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION"}
	for name := range c.Env {
		if !strings.EqualFold(name, "PATH") && !strings.EqualFold(name, "WSLENV") {
			share = append(share, name)
		}
	}
	at := slices.IndexFunc(env, func(v string) bool { return strings.HasPrefix(strings.ToUpper(v), "WSLENV=") })
	given := ""
	if at >= 0 {
		given = env[at][len("WSLENV="):]
		env = slices.Delete(env, at, at+1)
	}
	has := strings.Split(given, ":")
	for _, name := range share {
		if !slices.ContainsFunc(has, func(v string) bool { n, _, _ := strings.Cut(v, "/"); return n == name }) {
			has = append(has, name)
		}
	}
	return append(env, "WSLENV="+strings.Trim(strings.Join(has, ":"), ":"))
}

// block builds the environment block for a process.
func block(env []string) (*uint16, error) {
	slices.SortFunc(env, func(a, b string) int { return strings.Compare(strings.ToUpper(a), strings.ToUpper(b)) })
	var buf []uint16
	for _, v := range env {
		s, err := windows.UTF16FromString(v)
		if err != nil {
			return nil, err
		}
		buf = append(buf, s...)
	}
	buf = append(buf, 0, 0)
	return &buf[0], nil
}

func (p *windowsPTY) Read(b []byte) (int, error)  { return p.out.Read(b) }
func (p *windowsPTY) Write(b []byte) (int, error) { return p.in.Write(b) }
func (p *windowsPTY) Console() bool               { return true }

func (p *windowsPTY) Resize(s Size) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.console == 0 {
		return os.ErrClosed
	}
	return p.api.resize(p.console, coord(s))
}

func (p *windowsPTY) Wait() int {
	<-p.exited
	return p.code
}

func (p *windowsPTY) Dir() string { return "" }

func (p *windowsPTY) Foreground() string {
	select {
	case <-p.exited:
		return ""
	default:
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if entry.ParentProcessID == p.pid && entry.ProcessID != p.pid {
			name := windows.UTF16ToString(entry.ExeFile[:])
			if strings.EqualFold(name, "conhost.exe") || strings.EqualFold(name, "OpenConsole.exe") {
				continue
			}
			return strings.TrimSuffix(strings.ToLower(name), ".exe")
		}
	}
	return ""
}

// closeConsole ends the console. That tells its programs to end, and waits
// for the output to be read on some versions of Windows, so this does not.
func (p *windowsPTY) closeConsole() {
	p.mu.Lock()
	h := p.console
	p.console = 0
	p.mu.Unlock()
	if h != 0 {
		go func() {
			p.api.close(h)
			close(p.closed)
		}()
	}
}

func (p *windowsPTY) Close() error {
	p.once.Do(func() {
		p.closeConsole()
		go func() {
			select {
			case <-p.exited:
			case <-time.After(grace):
				windows.TerminateProcess(p.process, 1)
				<-p.exited
			}
			select {
			case <-p.closed:
			case <-time.After(grace):
			}
			p.in.Close()
			p.out.Close()
			windows.CloseHandle(p.process)
		}()
	})
	return nil
}

// DefaultShell returns the best shell there is.
func DefaultShell() string {
	for _, name := range []string{"pwsh.exe", "powershell.exe", "cmd.exe"} {
		if path := Find(name); path != "" {
			return path
		}
	}
	return "cmd.exe"
}

// Find returns the path of a program, "" if there is none.
func Find(name string) string {
	path, _ := exec.LookPath(name)
	return path
}
