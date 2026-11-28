package dsh

// ModuleRelease is the release published by the official Host client module registry.
// A Client owns one Host process, so this identity is fixed at the ready handshake.
type ModuleRelease struct {
	Version string  `json:"version"`
	Commit  *string `json:"commit,omitempty"`
}

// ModuleRelease returns this connection's booted Host identity. The second result
// is false only for a bridge predating release publication, never a disk estimate.
func (c *Client) ModuleRelease() (ModuleRelease, bool) {
	if c == nil || c.moduleRelease == nil {
		return ModuleRelease{}, false
	}
	release := *c.moduleRelease
	if release.Commit != nil {
		commit := *release.Commit
		release.Commit = &commit
	}
	return release, true
}
