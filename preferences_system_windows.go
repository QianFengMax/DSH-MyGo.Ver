//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

func nativeSystemTheme() string {
	path, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, path, 0, syscall.KEY_READ, &key) != nil {
		return "dark"
	}
	defer syscall.RegCloseKey(key)
	name, _ := syscall.UTF16PtrFromString("AppsUseLightTheme")
	var kind, value uint32
	size := uint32(4)
	if syscall.RegQueryValueEx(key, name, nil, &kind, (*byte)(unsafe.Pointer(&value)), &size) == nil && kind == syscall.REG_DWORD && value != 0 {
		return "light"
	}
	return "dark"
}
