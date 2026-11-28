package app

import (
	"dsh-mygo/internal/core/workspace"
	"testing"
)

func TestNativeCommandTokenConsumeKeepsEditedAndOtherSessionDrafts(t *testing.T) {
	a := &desktop{sessionID: "current", draft: "😀 /model rest"}
	revision := a.composerDraftDocument().Version()
	segment := map[string]any{"via": "menu", "span": map[string]any{"draftRev": float64(revision), "start": 3, "end": 9}}
	if a.consumeNativeCommandToken("other", segment) {
		t.Fatal("cross-session draft consumed")
	}
	if !a.consumeNativeCommandToken("current", segment) || a.draft != "😀  rest" {
		t.Fatalf("UTF16 token splice=%q", a.draft)
	}
	if a.consumeNativeCommandToken("current", segment) {
		t.Fatal("stale menu consumed an edited draft")
	}
	a.setComposerDraftText(" /model  \n")
	if a.consumeNativeCommandToken("current", map[string]any{"via": "enter", "token": "/other"}) {
		t.Fatal("nonmatching command consumed")
	}
	if !a.consumeNativeCommandToken("current", map[string]any{"via": "enter", "token": "/model"}) || a.draft != "" {
		t.Fatalf("bare token=%q", a.draft)
	}
}

func TestNativeCommandConsumptionKeepsAtomicReferencesBeforeTheToken(t *testing.T) {
	a := &desktop{sessionID: "current"}
	a.restoreComposerDraft(workspace.DraftSnapshot{Text: "@repo /model", References: []workspace.DraftReference{{Kind: composerReferenceSession, ID: "repo-id", Title: "repo", Offset: 0, Length: 5}}})
	if before := a.composerDraftSnapshot(); len(before.References) != 1 {
		t.Fatalf("test requires a real atomic reference: %+v", before)
	}
	segment := map[string]any{"via": "menu", "span": map[string]any{"draftRev": int64(a.composerDraftDocument().Version()), "start": 6, "end": 12}}
	if !a.consumeNativeCommandToken("current", segment) {
		t.Fatal("valid token after a reference was not consumed")
	}
	snapshot := a.composerDraftSnapshot()
	if snapshot.Text != "@repo " || len(snapshot.References) != 1 || snapshot.References[0].ID != "repo-id" {
		t.Fatalf("reference lost on command consume: %+v", snapshot)
	}
}
