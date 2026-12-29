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

import (
	"os"
	"os/exec"
	"strings"
	"sync"
)

// locale returns the user's language for programs. Applications do not get
// one from the system.
var locale = sync.OnceValue(func() string {
	out, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLocale").Output()
	name, _, _ := strings.Cut(strings.TrimSpace(string(out)), "@")
	if err == nil && name != "" && !strings.ContainsAny(name, "/.") {
		name += ".UTF-8"
		if _, err := os.Stat("/usr/share/locale/" + name); err == nil {
			return name
		}
	}
	return "en_US.UTF-8"
})

func environ() []string {
	env := os.Environ()
	if os.Getenv("LANG") == "" && os.Getenv("LC_ALL") == "" {
		env = append(env, "LANG="+locale())
	}
	return env
}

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
