//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = user32.NewProc("MessageBoxW")
)

const (
	messageBoxOK        = 0x00000000
	messageBoxIconError = 0x00000010
)

func waitForAppUpdateParent(pid int, timeout time.Duration) error {
	handle, err := syscall.OpenProcess(0x00100000, false, uint32(pid))
	if errors.Is(err, syscall.Errno(87)) {
		return nil
	}
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(handle)
	result, err := syscall.WaitForSingleObject(handle, uint32(timeout/time.Millisecond))
	if err != nil {
		return err
	}
	if result != 0 {
		return fmt.Errorf("application did not exit before update deadline")
	}
	return nil
}

func startupDesktopLocale() string {
	if locale := os.Getenv("MYGO_LOCALE"); locale != "" {
		return locale
	}
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")
	var buffer [85]uint16
	if n, _, _ := proc.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer))); n != 0 {
		return syscall.UTF16ToString(buffer[:])
	}
	return "en"
}

// showMessageBox reports a fatal startup error on a GUI build, which has no
// console attached.
func showMessageBox(title, text string) {
	titlePtr, titleErr := syscall.UTF16PtrFromString(title)
	textPtr, textErr := syscall.UTF16PtrFromString(text)
	if titleErr != nil || textErr != nil {
		return
	}
	_, _, _ = procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(textPtr)), uintptr(unsafe.Pointer(titlePtr)),
		messageBoxOK|messageBoxIconError)
}
