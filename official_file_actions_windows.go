//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var fileActionKnownFolderPath = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
var fileActionFreeKnownFolder = syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")

// fileActionSystemDownloadsDir honors the Windows Downloads known-folder redirection.
func fileActionSystemDownloadsDir() (string, error) {
	folder := syscall.GUID{Data1: 0x374de290, Data2: 0x123f, Data3: 0x4565, Data4: [8]byte{0x91, 0x64, 0x39, 0xc4, 0x92, 0x5e, 0x46, 0x7b}}
	var path *uint16
	result, _, _ := fileActionKnownFolderPath.Call(uintptr(unsafe.Pointer(&folder)), 0, 0, uintptr(unsafe.Pointer(&path)))
	if result != 0 {
		return "", fmt.Errorf("Downloads directory unavailable: HRESULT 0x%x", result)
	}
	if path == nil {
		return "", fmt.Errorf("Downloads directory unavailable")
	}
	defer fileActionFreeKnownFolder.Call(uintptr(unsafe.Pointer(path)))
	return syscall.UTF16ToString((*[32768]uint16)(unsafe.Pointer(path))[:]), nil
}
