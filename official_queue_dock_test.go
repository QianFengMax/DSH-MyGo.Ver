package main

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSessionInboxProjectionDecodesQueue(t *testing.T) {
	meta := &sessionMeta{}
	raw := json.RawMessage(`{
		"next-turn": [
			{"id": "q1", "source": {"kind": "user", "rpcId": "r1"}, "content": [
				{"type": "text", "text": "第一条排队消息"},
				{"type": "image", "attachment": {"name": "shot.png", "bytes": 12}},
				{"type": "file", "attachment": {"name": "notes.md", "bytes": 34}}
			]},
			{"id": "q2", "source": {"kind": "user"}, "content": [{"type": "text", "text": "第二条"}]}
		],
		"next-step": [{"id": "s1", "source": {"kind": "user"}, "content": [{"type": "text", "text": "插话"}]}]
	}`)
	if !meta.setProjection("inbox", raw) {
		t.Fatal("inbox projection was rejected")
	}
	if meta.Inbox == nil || len(meta.Inbox.NextTurn) != 2 || len(meta.Inbox.NextStep) != 1 {
		t.Fatalf("inbox = %+v; want two next-turn rows and one next-step row", meta.Inbox)
	}
	first := meta.Inbox.NextTurn[0]
	if first.ID != "q1" || first.RPCID != "r1" || first.Text != "第一条排队消息" || first.Images != 1 || first.Files != 1 {
		t.Fatalf("first queued item = %+v", first)
	}
	if len(first.Names) != 2 || first.Names[0] != "shot.png" || first.Names[1] != "notes.md" {
		t.Fatalf("queued attachment names = %v", first.Names)
	}
	if !meta.setProjection("inbox", json.RawMessage("null")) || meta.Inbox != nil {
		t.Fatal("a null inbox did not clear the queue")
	}
}

func TestQueueDockShowsPendingMessages(t *testing.T) {
	render := func(a *desktop) *ui.Tester {
		view := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(workbenchTheme)
			a.queueDock(c)
		}, 600, 320)
		view.SetLocale("zh-CN")
		return view
	}
	single := &desktop{sessionMeta: sessionMeta{Inbox: &sessionInbox{NextTurn: []sessionQueuedItem{{ID: "q1", Text: "第一条排队消息"}}}}}
	one := render(single)
	if !one.HasText("第一条排队消息") {
		t.Fatalf("single queued row is missing: %v", one.Texts())
	}

	two := &desktop{sessionMeta: sessionMeta{Inbox: &sessionInbox{NextTurn: []sessionQueuedItem{
		{ID: "q1", Text: "第一条排队消息"},
		{ID: "q2", Text: "第二条排队消息"},
	}}}}
	view := render(two)
	if _, ok := view.AccessByRole(ui.RoleButton, "2 条排队消息"); !ok {
		t.Fatalf("collapsed queue header is missing: %v", view.AccessAll())
	}
	if view.HasText("第一条排队消息") {
		t.Fatal("collapsed queue rendered its rows")
	}
	if err := view.Click("2 条排队消息"); err != nil {
		t.Fatalf("expand queue: %v", err)
	}
	if !view.HasText("第一条排队消息") || !view.HasText("第二条排队消息") {
		t.Fatalf("expanded queue did not render both rows: %v", view.Texts())
	}
}

func TestQueueDockRendersNothingWhenEmpty(t *testing.T) {
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) { a.queueDock(c) }, 400, 200)
	if texts := view.Texts(); len(texts) != 0 {
		t.Fatalf("empty inbox rendered %v", texts)
	}
}
