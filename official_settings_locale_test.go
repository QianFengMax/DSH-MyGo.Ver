package main

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsLocaleNavigation(t *testing.T) {
	a := &desktop{panel: "settings"}
	a.account.view = &accountView{Status: "credential-stored"}
	a.settings.loaded = true
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Row(c).Fill().Children(func() { a.settingsNav(c) })
	}, 720, 900)
	view.SetLocale("en-US")
	for _, item := range []struct{ label, id string }{
		{"General", "general"}, {"Models", "models"},
		{"Agent presets", "agent-presets"}, {"Account", "account"},
	} {
		if err := view.Click(item.label); err != nil {
			t.Fatalf("click %s: %v", item.label, err)
		}
		if a.settings.active != item.id {
			t.Fatalf("clicked %s, opened %q, want %q", item.label, a.settings.active, item.id)
		}
	}
	// 插件管理 is a section that leaves settings for the plugin manager page.
	if err := view.Click("Plugins"); err != nil {
		t.Fatalf("click Plugins: %v", err)
	}
	if a.panel != "plugins" {
		t.Fatalf("Plugins opened panel %q, want plugins", a.panel)
	}
	a.panel = "settings"
	// Leaving settings for the plugin manager clears the selection; restore it
	// to prove the locale change itself does not navigate.
	a.settings.active = "account"
	view.SetLocale("zh-CN")
	for _, label := range []string{"关闭", "通用设置", "模型", "插件管理", "Agent 预设", "账号与余额"} {
		if !view.HasText(label) {
			t.Errorf("missing Chinese navigation label %q: %v", label, view.Texts())
		}
	}
	if a.settings.active != "account" {
		t.Fatalf("locale change navigated to %q", a.settings.active)
	}
	view.SetLocale("en-US")
	if err := view.Click("Close"); err != nil || a.panel != "" {
		t.Fatalf("Close did not close settings: %v, panel %q", err, a.panel)
	}
}

func TestSettingsLocalePreferenceUsesOriginalValue(t *testing.T) {
	entry := settingsNamespaceView{NS: "ui-conversation", Value: json.RawMessage(`{"busyEnter":"queue"}`)}
	a := &desktop{}
	a.settings.writable = true
	a.settings.namespaces = []settingsNamespaceView{entry}
	// Keep outgoing mutations at the normal administration queue until a host
	// exists. No live settings document or credential is needed for this test.
	a.admin.connecting = true
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Children(func() { a.settingsGeneralOptions(c) })
	}, 720, 360)
	view.SetLocale("en-US")
	for _, text := range []string{"Send behavior while busy", "Queue"} {
		if !view.HasText(text) {
			t.Fatalf("missing English preference label %q: %v", text, view.Texts())
		}
	}
	if err := view.Click("Queue"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Steer"); err != nil {
		t.Fatal(err)
	}
	if len(a.admin.queue) != 1 {
		t.Fatalf("choosing Steer queued %d mutations, want one", len(a.admin.queue))
	}
	request := a.admin.queue[0]
	ops, ok := request.args[1].([]settingsPathOp)
	if request.service != "settings" || request.method != "mutate" || request.args[0] != "ui-conversation" || !ok || len(ops) != 1 || len(ops[0].Path) != 1 || ops[0].Path[0] != "busyEnter" || ops[0].Value != "steer" {
		t.Fatalf("choosing Steer sent %#v, want the stable value steer", request.args)
	}
	view.SetLocale("zh-CN")
	if !view.HasText("插话发送") || len(a.admin.queue) != 1 {
		t.Fatalf("locale change affected the selected preference: %v, %d mutations", view.Texts(), len(a.admin.queue))
	}
}
