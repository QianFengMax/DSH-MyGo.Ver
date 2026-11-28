//go:build !windows

package main

import "github.com/egoist/mygo"

func fileActionSystemDownloadsDir() (string, error) {
	return mygo.App.Path(mygo.PathDownloads)
}
