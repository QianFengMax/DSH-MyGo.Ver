//go:build !e2e

package main

// startUploadProbe is compiled out of release builds; the e2e build answers
// DSH_MYGO_UPLOAD_PROBE instead.
func startUploadProbe(*desktop) {}
