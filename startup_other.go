//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

func waitForAppUpdateParent(pid int, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		if err != nil && !errors.Is(err, syscall.EPERM) {
			return err
		}
		select {
		case <-deadline.C:
			return fmt.Errorf("application did not exit before update deadline")
		case <-tick.C:
		}
	}
}

func startupDesktopLocale() string {
	for _, name := range []string{"MYGO_LOCALE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if locale := os.Getenv(name); locale != "" {
			return locale
		}
	}
	return "en"
}

// showMessageBox has no portable dialog; the log file and stderr carry the
// startup failure on other platforms.
func showMessageBox(title, text string) {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/usr/bin/osascript", "-e", "on run argv\ndisplay alert (item 1 of argv) message (item 2 of argv) as critical\nend run", "--", title, text).Run()
	}
}
