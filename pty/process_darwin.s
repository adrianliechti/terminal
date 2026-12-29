#include "textflag.h"

TEXT proc_name_trampoline<>(SB),NOSPLIT,$0-0
	JMP	pty_proc_name(SB)
GLOBL	·procName(SB), RODATA, $8
DATA	·procName(SB)/8, $proc_name_trampoline<>(SB)

TEXT proc_pidinfo_trampoline<>(SB),NOSPLIT,$0-0
	JMP	pty_proc_pidinfo(SB)
GLOBL	·procPIDInfo(SB), RODATA, $8
DATA	·procPIDInfo(SB)/8, $proc_pidinfo_trampoline<>(SB)
