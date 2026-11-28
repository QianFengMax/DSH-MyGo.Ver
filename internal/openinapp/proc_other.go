//go:build !windows

package openinapp

import "syscall"

// detachedProcAttr has no non-Windows equivalent here: the local catalog
// declares Windows launcher sources only, so no launch reaches this platform.
func detachedProcAttr(bool) *syscall.SysProcAttr {
	return nil
}

// hiddenProcAttr has no non-Windows equivalent here: the local catalog declares
// Windows launcher sources only, so no host command runs on this platform.
func hiddenProcAttr() *syscall.SysProcAttr {
	return nil
}
