package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Menu commands act on the actual editor, not a copy of its document.
func TestOfficialShellEditMenuKeepsTextFieldSelectionAndHistory(t *testing.T) {
	a := &desktop{}
	value := "original 文字"
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			a.titleStrip(c)
			ui.TextArea(c, &value).Height(140).FillWidth().Label("编辑字段")
		})
	}, 1024, 768)
	view.SetLocale("zh-CN")
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	choose := func(label string) {
		t.Helper()
		click("编辑")
		click(label)
		if a.titleMenuOpen != "" || !view.Focused("编辑字段") {
			t.Fatalf("menu %q lost editor focus or stayed open", label)
		}
	}
	click("编辑字段")
	choose("全选")
	choose("复制")
	if got := view.Clipboard(); got != value {
		t.Fatalf("copy = %q, want original text %q", got, value)
	}
	choose("剪切")
	if value != "" {
		t.Fatalf("cut left %q", value)
	}
	choose("撤销")
	if value != "original 文字" {
		t.Fatalf("undo did not restore editor history: %q", value)
	}
	choose("重做")
	if value != "" {
		t.Fatalf("redo left %q", value)
	}
	view.SetClipboard("pasted 中文")
	choose("粘贴")
	if value != "pasted 中文" {
		t.Fatalf("paste = %q", value)
	}
	choose("全选")
	choose("删除")
	if value != "" {
		t.Fatalf("delete left %q", value)
	}
}

func TestOfficialShellEditMenuKeepsComposerSelectionAndHistory(t *testing.T) {
	a := &desktop{}
	a.setComposerDraftText("composer 文字")
	// The editor takes the focus on its first build, before the menu clicks.
	a.focusInput = true
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			a.titleStrip(c)
			a.composerCardHero(c)
		})
	}, 1280, 820)
	view.SetLocale("zh-CN")
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	choose := func(label string) {
		t.Helper()
		click("编辑")
		click(label)
	}
	if !view.Focused("消息") {
		t.Fatalf("composer editor did not take the focus")
	}
	choose("全选")
	choose("复制")
	if got := view.Clipboard(); got != "composer 文字" {
		t.Fatalf("composer copy = %q", got)
	}
	choose("剪切")
	if a.draft != "" {
		t.Fatalf("composer cut left %q", a.draft)
	}
	choose("撤销")
	if a.draft != "composer 文字" {
		t.Fatalf("composer undo = %q", a.draft)
	}
	choose("重做")
	if a.draft != "" {
		t.Fatalf("composer redo = %q", a.draft)
	}
	view.SetClipboard("paste to composer")
	choose("粘贴")
	if a.draft != "paste to composer" {
		t.Fatalf("composer paste = %q", a.draft)
	}
	choose("全选")
	choose("删除")
	if a.draft != "" {
		t.Fatalf("composer delete left %q", a.draft)
	}
}

func TestOfficialShellApplicationMenuOpensSettingsAndAbout(t *testing.T) {
	a := &desktop{}
	view := ui.NewTester(a.titleStrip, 1024, 768)
	view.SetLocale("zh-CN")
	for _, tc := range []struct{ label, panel string }{
		{"设置", "settings"},
		{"关于 DeepSeek Harness", "about"},
	} {
		if err := view.Click("应用"); err != nil {
			t.Fatal(err)
		}
		if err := view.Click(tc.label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
		if a.panel != tc.panel || a.titleMenuOpen != "" {
			t.Fatalf("%s left panel=%q menu=%q", tc.label, a.panel, a.titleMenuOpen)
		}
	}
}
