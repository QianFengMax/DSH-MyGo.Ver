package ui

// Opened reports whether this callback is collecting a newly opened context
// or popover menu. It is false when a drawn menu rebuilds or an item reports
// Chosen, so work such as refreshing external data runs once per opening.
func (m *Menu) Opened() bool {
	return m != nil && m.run != nil && m.run.collect && m.run.opened
}
