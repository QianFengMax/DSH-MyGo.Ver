package main

import "testing"

func TestComposerAcceptedDraftClearsReferenceAtomsAndHistory(t *testing.T) {
	for _, reference := range []composerReference{
		{Kind: "file", ID: `C:\work\a note.txt`, Title: "a note.txt"},
		{Kind: "folder", ID: `C:\work\my project`, Title: "my project/"},
		{Kind: "session", ID: "old-session-id", Title: "same visible title"},
	} {
		t.Run(reference.Kind, func(t *testing.T) {
			a := &desktop{}
			a.setComposerDraftText("  Read ")
			a.insertComposerReference(reference)
			doc := a.composerDraftDocument()
			doc.InsertText("not submitted")
			doc.Undo()
			a.syncComposerDraftFromDocument()
			if !doc.CanUndo() || !doc.CanRedo() || len(a.composerDraftReferences()) != 1 {
				t.Fatal("fixture must contain one reference and both undo/redo history")
			}
			display, prompt := a.draft, a.composerPromptText()
			if !a.clearAcceptedComposerDraft(display, prompt) {
				t.Fatal("accepted unchanged semantic draft was not cleared")
			}
			if a.draft != "" || a.composerPromptText() != "" || doc.Text().Len() != 0 || len(a.composerDraftReferences()) != 0 || doc.CanUndo() || doc.CanRedo() {
				t.Fatal("accepted clear retained text, hidden reference atoms, or undo/redo history")
			}
			doc.Undo()
			if doc.Text().Len() != 0 {
				t.Fatal("undo resurrected an already accepted reference draft")
			}
		})
	}
}

func TestComposerAcceptanceKeepsNewerVisibleOrReferenceRevision(t *testing.T) {
	for _, change := range []string{"visible-text", "reference-identity"} {
		t.Run(change, func(t *testing.T) {
			a := &desktop{}
			a.insertComposerReference(composerReference{Kind: "session", ID: "old", Title: "same visible title"})
			display, prompt := a.draft, a.composerPromptText()
			if change == "visible-text" {
				a.setComposerDraftText("a newer draft")
			} else {
				a.setComposerDraftText("")
				a.insertComposerReference(composerReference{Kind: "session", ID: "new", Title: "same visible title"})
				if a.draft != display {
					t.Fatal("reference identity fixture must preserve the visible projection")
				}
			}
			current := a.composerPromptText()
			if a.clearAcceptedComposerDraft(display, prompt) || a.composerPromptText() != current {
				t.Fatal("old acceptance erased a newer visible/reference revision")
			}
		})
	}
}
