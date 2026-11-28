//go:build !windows

package hostbridge

import "syscall"

// hiddenProcAttr returns no special attributes outside Windows.
func hiddenProcAttr() *syscall.SysProcAttr {
	return nil
}
