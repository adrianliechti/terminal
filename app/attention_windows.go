package app

import (
	"os"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32        = windows.NewLazySystemDLL("user32.dll")
	flashWindowEx = user32.NewProc("FlashWindowEx")
	getAncestor   = user32.NewProc("GetAncestor")
)

// attention lets the buttons in the taskbar flash until their windows are in
// use.
func attention() { windows.EnumWindows(flash(), nil) }

// flash is called for each window. There can only be so many callbacks.
var flash = sync.OnceValue(func() uintptr {
	pid := uint32(os.Getpid())
	return syscall.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
		var owner uint32
		windows.GetWindowThreadProcessId(hwnd, &owner)
		const root = 2
		top, _, _ := getAncestor.Call(uintptr(hwnd), root)
		if owner == pid && windows.IsWindowVisible(hwnd) && top == uintptr(hwnd) && windows.GetForegroundWindow() != hwnd {
			info := struct {
				size    uint32
				hwnd    windows.HWND
				flags   uint32
				count   uint32
				timeout uint32
			}{hwnd: hwnd, flags: 0x2 | 0xc, count: 3} // FLASHW_TRAY | FLASHW_TIMERNOFG
			info.size = uint32(unsafe.Sizeof(info))
			flashWindowEx.Call(uintptr(unsafe.Pointer(&info)))
		}
		return 1
	})
})
