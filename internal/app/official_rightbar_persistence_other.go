//go:build !windows

package app

import "os"

func replaceRightbarSnapshot(source, destination string) error {
	return os.Rename(source, destination)
}
