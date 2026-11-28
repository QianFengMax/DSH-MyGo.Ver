//go:build windows

package workspace

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32     = syscall.NewLazyDLL("kernel32.dll")
	replaceFileW = kernel32.NewProc("ReplaceFileW")
	moveFileExW  = kernel32.NewProc("MoveFileExW")
)

// MoveFileEx flags. MOVEFILE_REPLACE_EXISTING is what lets the move stand in for
// ReplaceFileW; MOVEFILE_WRITE_THROUGH commits it before returning.
const (
	moveFileReplaceExisting = 0x1
	moveFileWriteThrough    = 0x8
)

// replaceFile commits source over destination without a delete/rename gap.
//
// ReplaceFileW is preferred: it keeps the destination's attributes and ACL. It
// also copies that ACL onto the replacement, which a confined process may be
// denied (a sandbox that withholds WRITE_DAC answers ACCESS_DENIED), so a
// replacing move — a plain rename, needing no more than DELETE on the old name
// — commits the same bytes. The first save has no destination, where the move
// alone succeeds.
func replaceFile(source, destination string) error {
	from, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	if result, _, _ := replaceFileW.Call(
		uintptr(unsafe.Pointer(to)), uintptr(unsafe.Pointer(from)), 0, 0, 0, 0,
	); result != 0 {
		return nil
	}
	result, _, callErr := moveFileExW.Call(
		uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), moveFileReplaceExisting|moveFileWriteThrough,
	)
	if result != 0 {
		return nil
	}
	if callErr == syscall.Errno(0) {
		callErr = syscall.EINVAL
	}
	return &os.LinkError{Op: "replace", Old: source, New: destination, Err: callErr}
}
