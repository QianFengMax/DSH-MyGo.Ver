//go:build !windows

package app

import "os"

func replaceOfficialShortcutFile(source, destination string) error {
	return os.Rename(source, destination)
}
