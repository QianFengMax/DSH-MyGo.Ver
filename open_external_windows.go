//go:build windows

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// A fresh STA process gives Windows another chance to activate the default
// handler. Unlike rundll32's FileProtocolHandler, Start-Process reports a shell
// activation failure. Never interpolate a URL (including OAuth query strings)
// into script text or cmd.exe: it is data in a dedicated environment variable.
const externalOpenScript = `$ErrorActionPreference = 'Stop'
try {
    Start-Process -FilePath $env:DSH_EXTERNAL_OPEN_TARGET -ErrorAction Stop | Out-Null
    exit 0
} catch {
    [Console]::Error.WriteLine($_.Exception.Message)
    exit 1
}`

var externalCommand = exec.CommandContext

func openExternalFallback(target string) error {
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		return fmt.Errorf("Windows SystemRoot is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := externalCommand(ctx, filepath.Join(systemRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
		"-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", externalOpenScript)
	cmd.Env = append(os.Environ(), "DSH_EXTERNAL_OPEN_TARGET="+target)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("Windows default handler did not respond: %w", ctx.Err())
		}
		if detail := strings.TrimSpace(stderr.String()); detail != "" {
			return fmt.Errorf("Windows default handler failed: %w: %s", err, detail)
		}
		return fmt.Errorf("Windows default handler failed: %w", err)
	}
	return nil
}
