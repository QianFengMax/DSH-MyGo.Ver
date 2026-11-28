// Package testdata owns SDK fixtures shared by application integration tests.
package testdata

import "embed"

//go:embed sdk
var files embed.FS

// Files returns the fixture filesystem rooted at testdata.
func Files() embed.FS { return files }
