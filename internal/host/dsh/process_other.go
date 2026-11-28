//go:build !windows

package dsh

import "syscall"

func hiddenChildProcess() *syscall.SysProcAttr { return nil }
