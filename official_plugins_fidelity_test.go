package main

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPluginWebConfigurationUsesServedWebNamespace(t *testing.T) {
	for _, test := range []struct {
		namespace string
		shown     bool
	}{{"web", true}, {"web-search-deepseek", false}, {"web-deepseek-api", false}} {
		a := pluginTestDesktop()
		a.settings.namespaces = []settingsNamespaceView{pluginHomeNamespace(test.namespace, "provider")}
		shown := false
		for _, item := range a.servedPluginConfigurations() {
			shown = shown || item.ID == "web-search"
		}
		if shown != test.shown {
			t.Fatalf("namespace %s shows web card=%t, want %t", test.namespace, shown, test.shown)
		}
	}
}

func TestPluginBundleDetailFollowsOfficialTopAndRowLayout(t *testing.T) {
	a := pluginTestDesktop()
	b := pluginBundle{Name: "community-bundle", Installed: true, Removable: true, Enabled: true, Version: "1.2.3", Source: "file:./plugin", Availability: "installation", Meta: pluginMeta{Title: pluginText(`"Bundle title"`), Description: pluginText(`"Bundle description"`)}, Rows: []pluginBundleRow{{RowID: "row-id", EntryID: "entry-id", ModuleName: "component-module", Meta: pluginMeta{Title: pluginText(`"Component title"`)}}}}
	a.plugins.Bundles = []pluginBundle{b}
	a.plugins.Entries = []pluginEntry{{EntryID: "entry-id", Enabled: true, FiberPhase: "failed", Diagnostic: "Host runtime diagnostic"}}
	a.plugins.Detail = b.Name
	v := pluginTestView(a, 1168, 900)
	v.SetLocale("zh-CN")
	crumb, ok := v.Find("返回插件")
	if !ok {
		t.Fatal("bundle crumb missing")
	}
	if crumb.W > 100 {
		t.Fatalf("bundle breadcrumb is stretched across the page: %+v", crumb)
	}
	title, ok := v.AccessByRole(ui.RoleHeading, "Bundle title")
	if !ok || title.Bounds.Y != crumb.Y+crumb.H+32+48+20 || title.Bounds.X != crumb.X || title.Bounds.H != 28 {
		t.Fatalf("bundle title geometry=%+v, crumb=%+v", title.Bounds, crumb)
	}
	for _, text := range []string{"v1.2.3", "已安装", "community-bundle", "row-id", "component-module", "Host runtime diagnostic", "代码来源", "file:./plugin"} {
		if !v.HasText(text) {
			t.Fatalf("bundle detail omitted %q: %v", text, v.Texts())
		}
	}
	component, ok := v.Access("Component title")
	if !ok {
		t.Fatal("component title missing")
	}
	status, ok := v.Access("异常")
	if !ok || status.Bounds.X <= component.Bounds.X {
		t.Fatalf("component status is not at right: component=%+v status=%+v", component.Bounds, status.Bounds)
	}
	pluginHomeEvidence(t, "plugins-bundle-detail-fidelity", v)
}

func TestPluginBundleCardArtworkOpensDetailAndSwitchStaysIndependent(t *testing.T) {
	a := pluginTestDesktop()
	b := pluginBundle{Name: "bundle", Installed: true, Removable: true, Meta: pluginMeta{Title: pluginText(`"Bundle title"`)}}
	a.plugins.Bundles = []pluginBundle{b}
	v := pluginTestView(a, 1168, 794)
	row, ok := v.Find("查看 Bundle title")
	if !ok {
		t.Fatal("bundle card missing")
	}
	v.ClickAt(row.X+24, row.Y+24)
	if a.plugins.Detail != b.Name {
		t.Fatal("clicking artwork did not open bundle detail")
	}
	a.plugins.Detail = ""
	calls := 0
	a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		if service != "pluginManager" || method != "setBundleEnabled" {
			t.Fatalf("unexpected switch call %s.%s", service, method)
		}
		calls++
	}
	v.Frame()
	if err := v.Click("启用 Bundle title"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || a.plugins.Detail != "" {
		t.Fatalf("switch calls=%d opened detail=%q", calls, a.plugins.Detail)
	}
}

func TestPluginCurrentCatalogHidesInternalAndUnlistedOffers(t *testing.T) {
	no := false
	p := pluginState{More: true, Bundles: []pluginBundle{
		{Name: "@deepseek-ai/dsh-experimental-terminal-bundle", Official: true, Installed: true},
		{Name: "@deepseek-ai/dsh-experimental-tool-worktree", Official: true, Enabled: true},
		{Name: "unlisted", Official: true, ListedByDefault: &no},
		{Name: "running-unlisted", Official: true, ListedByDefault: &no, Rows: []pluginBundleRow{{EntryID: "running"}}},
	}, Entries: []pluginEntry{{EntryID: "running", Enabled: true, FiberPhase: "active"}}}
	got := p.listedBundles(true)
	if len(got) != 1 || got[0].Name != "running-unlisted" {
		t.Fatalf("current hidden/listedByDefault rules lost: %+v", got)
	}
}
