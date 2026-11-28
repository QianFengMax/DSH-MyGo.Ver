//go:build windows

package process

import "syscall"

// hiddenCommandAttr keeps spawned helper processes (npm during runtime updates,
// the relaunched shell) off the desktop as console windows.
func HiddenCommandAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
