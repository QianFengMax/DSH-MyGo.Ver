//go:build !windows

package main

import "os"

func replaceOfficialShortcutFile(source, destination string) error {
	return os.Rename(source, destination)
}
