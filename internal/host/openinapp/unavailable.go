package openinapp

import "context"

// Unavailable is the Opener of a composition that does not provide the
// open-in-app capability. It answers ErrNotConnected from both methods so the
// shell hides the submenu instead of pretending a launch happened; this is the
// Go counterpart of the shell's other unavailable bridges.
//
// A caller installs it when the host route is not mounted, when the bridge is
// not wired yet, or when the local catalog has to be verified before it is
// offered. Unavailable carries no reason: the caller knows why it chose it.
type Unavailable struct{}

// List reports that no application catalog is available.
func (Unavailable) List(context.Context) ([]App, error) {
	return nil, ErrNotConnected
}

// Open reports that no application can be launched.
func (Unavailable) Open(context.Context, string, string) error {
	return ErrNotConnected
}
