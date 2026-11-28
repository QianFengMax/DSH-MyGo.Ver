//go:build windows

package hostbridge

import "syscall"

// createNoWindow keeps a launched Host from flashing a console window in a
// packaged GUI build, the same mask the shell's other child processes use.
const createNoWindow = 0x08000000

// hiddenProcAttr returns the Windows process attributes for a windowless child.
func hiddenProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
