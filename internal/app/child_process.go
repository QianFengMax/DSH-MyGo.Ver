package app

import (
	"dsh-mygo/internal/platform/process"
	"syscall"
)

func hiddenCommandAttr() *syscall.SysProcAttr { return process.HiddenCommandAttr() }
