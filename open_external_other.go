//go:build !windows

package main

import "errors"

func openExternalFallback(string) error { return errors.New("no fallback URL handler") }
