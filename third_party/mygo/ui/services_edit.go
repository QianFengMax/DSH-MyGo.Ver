package ui

// EditCommand names an operation in the native Edit menu.
type EditCommand string

const (
	EditUndo      EditCommand = "undo"
	EditRedo      EditCommand = "redo"
	EditCut       EditCommand = "cut"
	EditCopy      EditCommand = "copy"
	EditPaste     EditCommand = "paste"
	EditDelete    EditCommand = "delete"
	EditSelectAll EditCommand = "selectAll"
)

// EditingCommandEnabled reports whether the focused editor can perform an
// Edit menu command. Call it on the UI thread. Menu controls must keep focus
// so the editor retains its selection.
func (s Services) EditingCommandEnabled(command EditCommand) bool {
	rt := s.owner.Value()
	if rt == nil {
		return false
	}
	switch command {
	case EditUndo, EditRedo, EditCut, EditCopy, EditPaste, EditDelete, EditSelectAll:
	default:
		return false
	}
	target := rt.states[rt.focused]
	return target != nil && (target.editor != nil || target.textClient != nil) &&
		rt.editCommandOn(target, string(command))
}

// PerformEditingCommand sends a standard Edit menu command to the focused
// editor, using the same selection, clipboard and undo history as its context
// menu. It reports false when no text editor can accept it. Call it on the UI
// thread, from menu controls that keep the editor's focus.
func (s Services) PerformEditingCommand(command EditCommand) bool {
	if !s.EditingCommandEnabled(command) {
		return false
	}
	rt := s.owner.Value()
	rt.menuCommand(rt.focused, string(command))
	rt.input = true
	rt.requestFrame()
	return true
}
