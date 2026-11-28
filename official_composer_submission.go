package main

// Clear only the semantic revision the Host accepted. Display text alone loses
// reference identity; serialized prompt text alone loses the display revision.
// A committed clear cuts undo history (editor/runtime.ts:430-439,507-509).
func (a *desktop) clearAcceptedComposerDraft(displaySnapshot, promptSnapshot string) bool {
	if a.draft != displaySnapshot || a.composerPromptText() != promptSnapshot {
		return false
	}
	a.setComposerDraftText("")
	return true
}
