package nativeplugin

import "syscall"

func currentVMThread() uint64 { return uint64(syscall.Gettid()) }
