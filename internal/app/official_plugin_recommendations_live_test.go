package app

import (
	"context"
	"dsh-mygo/internal/host/dsh"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// This opt-in test starts an isolated official Host and performs read-only
// catalog calls. It opens neither a window nor a shared GUI resource.
func TestPluginRecommendationLiveDirectoryNavigation(t *testing.T) {
	out, root := os.Getenv("DSH_CHANNELS_EVIDENCE"), os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if out == "" || root == "" {
		t.Skip("set DSH_CHANNELS_EVIDENCE and DSH_MYGO_RUNTIME_ROOT for isolated live Host evidence")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	node, err := exec.LookPath("node.exe")
	if err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	client, err := dsh.New(ctx, dsh.Config{NodePath: node, RuntimeRoot: root, StateDir: state, ManagementStateDir: state, WorkingDirectory: t.TempDir(), Administration: true})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	readCatalog := func() (json.RawMessage, error) { return client.Call(ctx, "pluginManager", "listBundles") }
	raw, err := readCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var bundles []pluginBundle
	if err = json.Unmarshal(raw, &bundles); err != nil {
		t.Fatal(err)
	}
	var chosen *pluginBundle
	for index := range bundles {
		bundle := &bundles[index]
		if bundle.Official && bundle.Optional && bundle.Availability != "missing" && bundle.ReadOnlyReason == "" && bundle.Error == nil {
			chosen = bundle
			break
		}
	}
	if chosen == nil {
		t.Fatal("live Host returned no eligible official optional plugin")
	}
	details, _ := json.Marshal(map[string]string{"name": chosen.Name})
	fence := fmt.Sprintf("~~~action-card\n{\"action\":\"enable_official_plugin\",\"title\":\"Host catalog recommendation\",\"brief\":\"Read-only live navigation\",\"details\":%s}\n~~~", details)
	actionCardDrafts = map[string]*actionCardDraft{}
	t.Cleanup(func() { actionCardDrafts = map[string]*actionCardDraft{} })
	a := actionCardTurn(t, fence)
	a.sessionID = "live-catalog-fixture-session"
	a.transcript.rows[1].MessageID = "2d7a61e4-6f53-49ac-9ee9-73c385e7d410"
	a.plugins.Status, a.settings.loaded = "ready", true
	// Only the catalog and native route are live here. This synthetic card has
	// fixture decision/description reads, using the same identity and catalog data.
	catalogReads, decisionReads, descriptionReads := 0, 0, 0
	a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		switch service + "/" + method {
		case "actionCards/view":
			if len(args) != 1 || args[0] != a.sessionID {
				t.Fatalf("decision fixture identity = %#v", args)
			}
			decisionReads++
			done(actionCardHostResponse(t, a, nil), nil)
		case "pluginRecommendations/describe":
			if len(args) != 2 || args[0] != a.sessionID || args[1] != a.transcript.rows[1].MessageID {
				t.Fatalf("description fixture identity = %#v", args)
			}
			descriptionReads++
			reply, err := json.Marshal(map[string]any{"status": "available", "title": chosen.title(), "description": chosen.description(), "enabled": chosen.Enabled})
			done(reply, err)
		case "pluginManager/listBundles":
			if len(args) != 0 {
				t.Fatalf("live catalog args = %#v", args)
			}
			catalogReads++
			reply, err := readCatalog()
			done(reply, err)
		default:
			// act, enable, install and all other unlisted routes fail before dispatch.
			t.Fatalf("read-only live navigation attempted unexpected Host call: %s/%s", service, method)
		}
	}
	view := pluginRecommendationView(a)
	view.Frame()
	if !view.HasText(chosen.title()) {
		t.Fatalf("live Host title missing from card: %v", view.Texts())
	}
	if err = os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	capture := func(name string, rendered *ui.Tester) {
		t.Helper()
		rendered.Frame()
		file, err := os.Create(filepath.Join(out, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(file, rendered.Image()); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err = file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	capture("plugin-recommendation-live", view)
	if err = view.Click(strings.ReplaceAll("查看详情：{title}", "{title}", chosen.title())); err != nil {
		t.Fatal(err)
	}
	if a.panel != "plugins" || a.plugins.Detail != chosen.Name {
		t.Fatalf("live details navigation = %q/%q", a.panel, a.plugins.Detail)
	}
	detail := pluginTestView(a, 1090, 790)
	detail.Frame()
	if !detail.HasText(chosen.title()) {
		t.Fatalf("Host-backed detail page missing: %v", detail.Texts())
	}
	capture("plugin-recommendation-details-live", detail)
	if catalogReads == 0 || decisionReads == 0 || descriptionReads == 0 {
		t.Fatalf("navigation did not use all read routes: catalog=%d decision=%d description=%d", catalogReads, decisionReads, descriptionReads)
	}
	if bundle := a.plugins.bundle(chosen.Name); bundle == nil || bundle.Enabled != chosen.Enabled {
		t.Fatal("opening details changed the catalog plugin enabled state")
	}
	t.Logf("live Host catalog %d bundles; opened %s; no mutation routes invoked; synthetic card decision/description fixture only", len(bundles), chosen.Name)
}
