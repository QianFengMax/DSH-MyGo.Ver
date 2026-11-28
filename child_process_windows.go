//go:build windows

package main

import "syscall"

// hiddenCommandAttr keeps spawned helper processes (npm during runtime updates,
// the relaunched shell) off the desktop as console windows.
func hiddenCommandAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
