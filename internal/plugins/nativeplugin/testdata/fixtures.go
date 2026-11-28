// Package fixtures owns shared original-plugin integration fixtures.
package fixtures

import "embed"

//go:embed original-notifications.js original-notifications.ir.json original-approval-warning/plugin.ir.json original-approval-warning/logic.js remote_stream_fixture.mjs
var files embed.FS

// Files returns the fixture filesystem rooted at this directory.
func Files() embed.FS { return files }

// MustRead returns a bundled fixture, failing immediately if its name is wrong.
func MustRead(name string) []byte {
	data, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}
