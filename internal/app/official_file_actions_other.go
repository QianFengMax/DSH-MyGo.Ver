//go:build !windows

package app

import "github.com/egoist/mygo"

func fileActionSystemDownloadsDir() (string, error) {
	return mygo.App.Path(mygo.PathDownloads)
}
