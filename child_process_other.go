//go:build !windows

package main

import "syscall"

func hiddenCommandAttr() *syscall.SysProcAttr { return nil }
