//go:build windows

package openinapp

import "syscall"

// detachedProcess is DETACHED_PROCESS: create the child without inheriting this
// process's console.
const detachedProcess = 0x00000008

// detachedProcAttr mirrors the official launcher's spawn options on Windows: a
// detached child with its own process group, and a hidden window only for an
// adapter that declares one (resolver.ts: `detached: true`, `stdio: 'ignore'`,
// and the GitHub Desktop adapter's `windowsHide`).
func detachedProcAttr(hideWindow bool) *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow:    hideWindow,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | detachedProcess,
	}
}

// hiddenProcAttr hides one synchronous host command's console window without
// detaching it, which is the official runner's 'hidden' window mode.
func hiddenProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}
