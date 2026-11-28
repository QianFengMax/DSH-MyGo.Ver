package main

import (
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// ui-reference openReference accepts only files. Sessions and folders keep the
// editor's selection behavior (src/client/index.ts:186-190).
func (a *desktop) openComposerFileReference(c *ui.Context, link string) {
	if !a.nativeWorkspaceAvailable() {
		return
	}
	for _, ref := range a.composerDraftReferences() {
		if ref.Kind != composerReferenceFile || !filepath.IsAbs(ref.ID) || composerReferenceMention(ref) != link {
			continue
		}
		a.rightbarOpenTab(c, "text")
		pane := a.nativeWorkspace.sessions[a.sessionID]
		if pane == nil {
			return
		}
		pane.file, pane.text, pane.fileErr, pane.loading = ref.ID, "", nil, false
		a.documentPreviewSync(ref.ID)
		c.Invalidate()
		return
	}
}
