//go:build darwin && !cgo

package pty

import "golang.org/x/sys/unix"

// processName returns the name of a process, which has 16 characters at most.
func processName(pid int) string {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return ""
	}
	return unix.ByteSliceToString(info.Proc.P_comm[:])
}

// processDir is not known without the C library.
func processDir(int) string { return "" }
