package ui

// Defer keeps a menu drawn in the window hidden for the current build while
// retaining its focus and dismissal behavior. It returns false for system menus
// and choice callbacks, which cannot defer. Call it before adding items, and
// arrange another frame when data arrives or a bounded wait expires.
func (m *Menu) Defer() bool {
	if m == nil || m.run == nil || !m.run.collect || !m.run.deferable {
		return false
	}
	m.run.deferred = true
	return true
}
