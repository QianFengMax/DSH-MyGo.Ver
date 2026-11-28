//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

// MoveFileEx replaces the same-directory temporary file without deleting the
// accepted file first. Failure leaves the previous configuration intact.
func replaceOfficialShortcutFile(source, destination string) error {
	from, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	move := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")
	result, _, callErr := move.Call(uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), 0x1|0x8)
	if result != 0 {
		return nil
	}
	if callErr == syscall.Errno(0) {
		callErr = syscall.EINVAL
	}
	return &os.LinkError{Op: "replace", Old: source, New: destination, Err: callErr}
}
