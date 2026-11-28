//go:build windows

package dsh

import "syscall"

// createNoWindow keeps the console-subsystem SDK runtime from opening a visible
// console window when a packaged (window-subsystem) app starts it.
const createNoWindow = 0x08000000

func hiddenChildProcess() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
