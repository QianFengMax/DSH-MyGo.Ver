//go:build !windows

package process

import "syscall"

func HiddenCommandAttr() *syscall.SysProcAttr { return nil }
