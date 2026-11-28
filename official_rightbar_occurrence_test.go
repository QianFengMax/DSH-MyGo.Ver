package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRightbarGuideAddsAndReplacesTabs(t *testing.T) {
	a := rightbarFixture(t)
	a.rightbar = rightbarDesktopState{}
	a.openRightbarRecord("guide", "", false)
	view := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { a.rightbarPane(c) }) }, 1400, 700)
	if !view.HasText("浏览网页") || !view.HasText("在会话工作区运行命令") {
		t.Fatalf("fresh pane did not show guide entries: %v", view.Texts())
	}
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("输入 HTTP(S) 地址开始浏览") || len(a.rightbarPanel().tabs) != 1 {
		t.Fatalf("guide was not replaced by browser: %v", view.Texts())
	}
	if err := view.Click("新标签页"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if len(a.rightbarPanel().tabs) != 2 || a.rightbarPanel().tab != "guide" {
		t.Fatal("add did not open an independent guide")
	}
	if err := view.Click("新建终端"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if len(a.rightbarPanel().tabs) != 2 || a.rightbarPanel().tab != "terminal" || !view.HasText("选择 Shell") {
		t.Fatalf("guide did not launch terminal tab: %v", view.Texts())
	}
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if a.rightbarPanel().tab != "browser" || !view.HasText("输入 HTTP(S) 地址开始浏览") {
		t.Fatal("select did not restore browser body")
	}
}

func TestRightbarChipClosePreservesOtherBrowser(t *testing.T) {
	a := rightbarFixture(t)
	a.rightbar = rightbarDesktopState{}
	first := a.openRightbarRecord("browser", "", false)
	first.browser.title, first.browser.address = "one.example", "https://one.example"
	second := a.openRightbarRecord("browser", "", false)
	second.browser.title, second.browser.address = "two.example", "https://two.example"
	view := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { a.rightbarPane(c) }) }, 1800, 700)
	if first == second || len(a.rightbarPanel().tabs) != 2 {
		t.Fatal("multiple browser opens reused one occurrence")
	}
	if err := view.Click("关闭标签页 · one.example"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if len(a.rightbarPanel().tabs) != 1 || a.rightbarPanel().active() != second || second.browser.address != "https://two.example" {
		t.Fatal("closing inactive tab changed its neighbour")
	}
	if !first.browser.closed || second.browser.closed {
		t.Fatal("close did not dispose only its own controller")
	}
	if err := view.Click("关闭标签页 · two.example"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if a.rightbarPaneOpen() || len(a.rightbarPanel().tabs) != 0 {
		t.Fatal("last tab close did not collapse the pane")
	}
}

func TestRightbarTabsStayWithDesktopProjectAndSession(t *testing.T) {
	a := rightbarFixture(t)
	first := a.openRightbarRecord("terminal", "", false)
	first.terminal.shellPath = "first-session-command"
	session := a.sessionID
	a.sessionID = "another-session"
	if len(a.rightbarPanel().tabs) != 0 {
		t.Fatal("another session inherited open tabs")
	}
	a.openRightbarRecord("browser", "", false)
	a.sessionID = session
	if a.rightbarPanel().active() != first || first.terminal.shellPath != "first-session-command" {
		t.Fatal("session switch lost the original occurrence")
	}
	other := rightbarFixture(t)
	other.sessionID, other.project = a.sessionID, a.project
	if other.rightbarPanel() == a.rightbarPanel() {
		t.Fatal("two desktops share tab state")
	}
	previous := a.project.Path
	a.project.Path = filepath.Join(previous, "other")
	if len(a.rightbarPanel().tabs) != 0 {
		t.Fatal("another project inherited open tabs")
	}
	a.project.Path = previous
	if a.rightbarPanel().active() != first {
		t.Fatal("project switch lost the original occurrence")
	}
}

func TestDocumentTabsRetainResourceAndWrap(t *testing.T) {
	a := rightbarFixture(t)
	a.rightbar = rightbarDesktopState{}
	firstPath := filepath.Join(a.project.Path, "first.txt")
	secondPath := filepath.Join(a.project.Path, "second.txt")
	for path, text := range map[string]string{firstPath: "first document body", secondPath: "second document body"} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	first := a.openRightbarRecord("text", firstPath, false)
	view := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { a.rightbarPane(c) }) }, 1800, 700)
	if !view.HasText("first document body") {
		t.Fatalf("first resource missing: %v", view.Texts())
	}
	first.document.wrap = false
	second := a.openRightbarRecord("text", secondPath, false)
	view.Frame()
	if first == second || !view.HasText("second document body") || !second.document.wrap {
		t.Fatal("second resource did not get its own reader and wrap state")
	}
	if a.openRightbarRecord("text", firstPath, false) != first {
		t.Fatal("opening existing resource duplicated it")
	}
	view.Frame()
	if !view.HasText("first document body") || first.document.wrap {
		t.Fatal("returning to first resource lost its content or wrap preference")
	}
}

func TestRightbarSingletonGuideRevealsExistingPage(t *testing.T) {
	a := rightbarFixture(t)
	a.rightbar = rightbarDesktopState{}
	files := a.openRightbarRecord("files", "", false)
	a.openRightbarRecord("guide", "", false)
	a.openRightbarRecord("files", "", true)
	if len(a.rightbarPanel().tabs) != 1 || a.rightbarPanel().active() != files {
		t.Fatal("guide did not reveal the existing singleton and close itself")
	}
}
