//go:build darwin && cgo

package pty

/*
#include <libproc.h>
#include <sys/proc_info.h>
#include <string.h>

static int process_dir(int pid, char *out, int size) {
	struct proc_vnodepathinfo info;
	int n = proc_pidinfo(pid, PROC_PIDVNODEPATHINFO, 0, &info, sizeof(info));
	if (n < (int)sizeof(info)) return 0;
	strlcpy(out, info.pvi_cdir.vip_path, size);
	return 1;
}

static int process_name(int pid, char *out, int size) {
	return proc_name(pid, out, size) > 0;
}
*/
import "C"

func processName(pid int) string {
	var buf [256]C.char
	if C.process_name(C.int(pid), &buf[0], C.int(len(buf))) == 0 {
		return ""
	}
	return C.GoString(&buf[0])
}

func processDir(pid int) string {
	var buf [1024]C.char
	if C.process_dir(C.int(pid), &buf[0], C.int(len(buf))) == 0 {
		return ""
	}
	return C.GoString(&buf[0])
}
