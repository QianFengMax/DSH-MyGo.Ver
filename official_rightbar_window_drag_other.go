//go:build !windows

package main

// Other platforms retain the explicit Dock panel action. The Windows native
// caption move loop is handled separately without changing the UI toolkit.
func (w *rightbarNativeWindow) installReturnDrag() (func(), error) { return func() {}, nil }
