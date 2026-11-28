package nativeplugin

import "syscall"

var vmThreadID = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")

func currentVMThread() uint64 { id, _, _ := vmThreadID.Call(); return uint64(id) }
