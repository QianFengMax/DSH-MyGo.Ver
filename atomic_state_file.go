package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// writeStateFile replaces a private state file from a flushed temporary file in
// the same directory. The caller gets the real filesystem error instead of a
// success toast when the state directory is read-only or locked.
func writeStateFile(path string, data []byte, mode os.FileMode) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	temporary, err := os.CreateTemp(directory, ".dsh-state-*.tmp")
	if err != nil {
		return fmt.Errorf("create state temporary file: %w", err)
	}
	temporaryName := temporary.Name()
	cleanup := func() {
		_ = temporary.Close()
		_ = os.Remove(temporaryName)
	}
	defer cleanup()
	if err := temporary.Chmod(mode); err != nil {
		return fmt.Errorf("set state file permissions: %w", err)
	}
	if _, err := temporary.Write(data); err != nil {
		return fmt.Errorf("write state temporary file: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("flush state temporary file: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close state temporary file: %w", err)
	}
	if err := os.Rename(temporaryName, path); err != nil {
		return fmt.Errorf("replace state file: %w", err)
	}
	return nil
}
