//go:build !windows

package main

import "os"

func replaceRightbarSnapshot(source, destination string) error {
	return os.Rename(source, destination)
}
