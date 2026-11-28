package main

import "context"

// appContext returns the shell context for capability calls made from render
// code. Views rendered without a live window (unit tests, previews) have no
// context; capabilities must not dereference the nil interface.
func (a *desktop) appContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}
