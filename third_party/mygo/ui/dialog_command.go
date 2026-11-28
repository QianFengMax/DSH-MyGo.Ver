package ui

// HasOpenDialog reports whether the committed view has a modal focus scope.
func (c *Context) HasOpenDialog() bool {
	rt := c.runtime()
	return rt != nil && rt.modal != 0
}

// HasOpenPopover reports whether an Escape-owning popup is in front of the
// top dialog. It includes toolkit popovers, select menus and context menus.
func (c *Context) HasOpenPopover() bool {
	rt := c.runtime()
	if rt == nil {
		return false
	}
	var top shortcutReg
	found := false
	for _, reg := range rt.regs {
		state := rt.states[reg.id]
		if state == nil || state.invisible || !reg.overlay || reg.mods != 0 || reg.key != KeyEscape {
			continue
		}
		if reg.id != rt.modal && state.role != RolePopup && state.role != RoleMenu {
			continue
		}
		if !found || reg.serial > top.serial {
			top, found = reg, true
		}
	}
	return found && top.id != rt.modal
}

// IsTopDialog reports whether ref belongs to the top modal focus scope.
func (c *Context) IsTopDialog(ref Handle) bool {
	rt := c.runtime()
	if rt == nil || rt.modal == 0 {
		return false
	}
	b := (&ref).binding(rt, false)
	return b != nil && !b.closed && b.id != 0 && rt.scopeOf(b.id) == rt.modal
}

// DismissTopDialog requests the top dialog's existing Escape dismissal during
// this view pass. It leaves the focused editor's Escape behavior untouched.
func (c *Context) DismissTopDialog() bool {
	rt := c.runtime()
	if c.build() == nil || rt.modal == 0 {
		return false
	}
	rt.delivered = append(rt.delivered, shortcutReg{id: rt.modal, key: KeyEscape, overlay: true})
	return true
}
