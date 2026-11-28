//go:build !windows

package shell

import "errors"

func OpenFallback(string) error { return errors.New("no fallback URL handler") }
