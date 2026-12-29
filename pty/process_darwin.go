package pty

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

// Call libSystem as x/sys/unix does. Using cgo here would make even a
// program that only displays remote panes use the external linker.
//
//go:cgo_import_dynamic pty_proc_name proc_name "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic pty_proc_pidinfo proc_pidinfo "/usr/lib/libSystem.B.dylib"

var procName, procPIDInfo uintptr // trampolines in process_darwin.s

//go:linkname syscall6 syscall.syscall6
//go:uintptrescapes
func syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (uintptr, uintptr, unix.Errno)

func processName(pid int) string {
	var buf [256]byte
	n, _, _ := syscall6(procName, uintptr(pid), uintptr(unsafe.Pointer(&buf)), uintptr(len(buf)), 0, 0, 0)
	if int32(n) <= 0 {
		return ""
	}
	return unix.ByteSliceToString(buf[:])
}

func processDir(pid int) string {
	// proc_vnodepathinfo in <sys/proc_info.h> has two vnode_info_path records.
	const procPIDVnodePathInfo = 9
	type vnodeInfoPath struct {
		_    [152]byte // struct vnode_info
		path [unix.PathMax]byte
	}
	var info struct{ current, root vnodeInfoPath }
	const size = unsafe.Sizeof(info)
	n, _, _ := syscall6(procPIDInfo, uintptr(pid), procPIDVnodePathInfo, 0, uintptr(unsafe.Pointer(&info)), size, 0)
	if n != size {
		return ""
	}
	return unix.ByteSliceToString(info.current.path[:])
}
