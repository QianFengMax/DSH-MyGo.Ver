//go:build !windows && !linux && !darwin

package nativeplugin

func currentVMThread() uint64 { return 0 }
