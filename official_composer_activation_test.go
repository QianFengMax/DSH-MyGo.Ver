package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func saveComposerReferenceFrame(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	root := os.Getenv("DSH_MYGO_REFERENCE_EVIDENCE")
	if root == "" {
		return
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(root, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, view.Image()); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestComposerFileReferenceClickOpensNativeDocumentPane(t *testing.T) {
	a := rightbarFixture(t)
	path := filepath.Join(a.project.Path, "带 空格.md")
	if err := os.WriteFile(path, []byte("# 引用文件预览\n\n点击草稿中的文件引用后显示原文件。\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.nativeWorkspace.sessions[a.sessionID].open = false
	a.insertComposerReference(composerLocalFileReference(path, false))
	before := a.composerPromptText()
	view := ui.NewTester(a.view, 1280, 820)
	view.SetLocale("zh-CN")
	draft, ok := view.Find("消息")
	if !ok {
		t.Fatalf("composer missing: %v", view.Texts())
	}
	saveComposerReferenceFrame(t, view, "reference-before-click")
	view.ClickAt(draft.X+12, draft.Y+12)
	view.Frame()
	if !a.rightbarPaneOpen() || a.rightbarPanel().tab != "text" {
		t.Fatalf("file click did not open document pane: open=%v tab=%q", a.rightbarPaneOpen(), a.rightbarPanel().tab)
	}
	if !view.HasText("引用文件预览") || !view.HasText("点击草稿中的文件引用后显示原文件。") {
		t.Fatalf("file preview did not render actual contents: %v", view.Texts())
	}
	if a.composerPromptText() != before {
		t.Fatal("preview click changed the draft")
	}
	saveComposerReferenceFrame(t, view, "reference-after-click")
	// Reloaded semantic drafts retain the same click behavior.
	snapshot := a.composerDraftSnapshot()
	a.restoreComposerDraft(snapshot)
	a.nativeWorkspace.sessions[a.sessionID].open = false
	view.Frame()
	draft, _ = view.Find("消息")
	// A separate gesture must not be interpreted as the prior click's double.
	view.Advance(time.Second)
	view.ClickAt(draft.X+12, draft.Y+12)
	view.Frame()
	if !a.rightbarPaneOpen() || a.composerPromptText() != before {
		t.Fatal("restored reference could not reopen its file")
	}
}

func TestComposerFolderAndSessionReferencesKeepOrdinaryEditing(t *testing.T) {
	for _, ref := range []composerReference{
		{Kind: composerReferenceSession, ID: "another-session", Title: "会话引用"},
		{Kind: composerReferenceFolder, ID: filepath.Join(t.TempDir(), "资料"), Title: "资料/"},
	} {
		t.Run(ref.Kind, func(t *testing.T) {
			a := rightbarFixture(t)
			a.nativeWorkspace.sessions[a.sessionID].open = false
			a.insertComposerReference(ref)
			before, owner := a.composerPromptText(), a.sessionID
			view := newComposerTester(a, 900, 500)
			draft, _ := view.Find("消息")
			view.ClickAt(draft.X+12, draft.Y+12)
			view.Frame()
			if a.rightbarPaneOpen() || a.sessionID != owner || a.composerPromptText() != before {
				t.Fatal("non-file click navigated or mutated the draft")
			}
		})
	}
}
