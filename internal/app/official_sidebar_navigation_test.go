package app

import (
	"testing"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

// Returning to the selected conversation is still navigation when a full-page
// sidebar destination is open. It must not reload the transcript or its draft.
func TestSidebarSessionLeavesPanel(t *testing.T) {
	for _, entry := range []string{"插件", "自动化任务", "更多"} {
		t.Run(entry, func(t *testing.T) {
			a := nativeViewFixture()
			a.projects = append(a.projects, a.project)
			a.sessions = []dsh.Session{{ID: a.sessionID, Title: a.sessionTitle}}
			a.draft = "保留这份草稿"
			view := ui.NewTester(a.view, 1448, 838)
			view.SetLocale("zh-CN")
			if err := view.Click(entry); err != nil {
				t.Fatal(err)
			}
			if entry == "更多" {
				if err := view.Click("浏览更多插件"); err != nil {
					t.Fatal(err)
				}
			}
			view.Frame()
			if _, ok := view.Find("消息"); ok {
				t.Fatal("panel did not replace conversation")
			}
			if err := view.Click(a.sessionTitle); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if _, ok := view.Find("消息"); !ok {
				t.Fatalf("session click kept the old page: %q", view.Texts())
			}
			if !view.HasText("布局和输出组件已接入。") {
				t.Fatalf("conversation history was lost: %q", view.Texts())
			}
			if a.draft != "保留这份草稿" {
				t.Fatalf("draft changed: %q", a.draft)
			}
		})
	}
}
