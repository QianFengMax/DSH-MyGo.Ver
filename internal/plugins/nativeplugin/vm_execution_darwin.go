package nativeplugin

import "syscall"

func currentVMThread() uint64 {
	id, _, err := syscall.RawSyscall(syscall.SYS_THREAD_SELFID, 0, 0, 0)
	if err != 0 {
		return 0
	}
	return uint64(id)
}
