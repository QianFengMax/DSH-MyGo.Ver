package main

import (
	"encoding/json"
	"errors"
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func connectorUIFixture(t *testing.T) (*desktop, connectorAccountEntry) {
	t.Helper()
	a := &desktop{}
	entry := connectorFixtureEntry()
	entry.Display.Badge = &connectorText{Zh: "已连接", En: "Connected"}
	entry.Copy.Activation = connectorActivationCopy{
		Title:   connectorText{Zh: "连接 Acme", En: "Connect Acme"},
		Body:    connectorText{Zh: "连接你的 Acme 账号后继续。", En: "Connect your Acme account to continue."},
		Connect: connectorText{Zh: "连接账号", En: "Connect account"},
	}
	entry.Display.Connect = &connectorCommand{Kind: "start", Operation: "connect"}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	a.plugins.Bundles = []pluginBundle{{Name: entry.PackageName, Enabled: true}}
	a.plugins.Tab = "installed"
	return a, entry
}

func renderConnectorUI(a *desktop, width int, draw func(*ui.Context)) *ui.Tester {
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Background(c.Theme().Background).Children(func() { draw(c) })
	}, width, 480)
	view.SetLocale("en")
	return view
}
func connectorUIHas(view *ui.Tester, text string) bool {
	return strings.Contains(strings.Join(view.Texts(), "\n"), text)
}
func saveConnectorUIEvidence(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("CONNECTOR_UI_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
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

func TestConnectorAccountBadgeFollowsHostAndEnabledBundle(t *testing.T) {
	a, entry := connectorUIFixture(t)
	for _, phase := range []string{"checking", "connecting", "connected", "disconnected", "unavailable"} {
		t.Run(phase, func(t *testing.T) {
			entry.Display.Phase = phase
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			view := renderConnectorUI(a, 720, func(c *ui.Context) {
				ui.Row(c).Padding(24).Gap(8).AlignItems(ui.Center).Children(func() {
					appText(c, "Acme").FontSize(20).FontWeight(500)
					a.connectorAccountBadge(c, entry.PackageName, true)
				})
			})
			if !connectorUIHas(view, "Connected") {
				t.Fatal("Host badge missing")
			}
			if phase == "connected" {
				saveConnectorUIEvidence(t, view, "badge")
			}
		})
	}
	for _, test := range []struct {
		name    string
		enabled bool
		pkg     string
	}{{"disabled", false, entry.PackageName}, {"unregistered", true, "@other/bundle"}} {
		t.Run(test.name, func(t *testing.T) {
			view := renderConnectorUI(a, 720, func(c *ui.Context) { a.connectorAccountBadge(c, test.pkg, test.enabled) })
			if len(view.Texts()) != 0 {
				t.Fatalf("unexpected badge: %v", view.Texts())
			}
		})
	}
	entry.Display.Badge = nil
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	view := renderConnectorUI(a, 720, func(c *ui.Context) { a.connectorAccountBadge(c, entry.PackageName, true) })
	if len(view.Texts()) != 0 {
		t.Fatal("invented badge without Host display.badge")
	}
	a.applyConnectorAccounts(connectorWatchFrame(t))
	a.requestConnectorAccountActivation(entry.PackageName)
	view = renderConnectorUI(a, 720, func(c *ui.Context) {
		a.connectorAccountBadge(c, entry.PackageName, true)
		a.connectorAccountActivation(c)
	})
	if len(view.Texts()) != 0 || len(a.plugins.ConnectorAccounts) != 0 {
		t.Fatal("empty registry fabricated an account surface")
	}
}

func TestConnectorAccountActivationWaitsAndDismisses(t *testing.T) {
	for _, phase := range []string{"checking", "connecting", "connected", "unavailable", "disconnected"} {
		t.Run(phase, func(t *testing.T) {
			a, entry := connectorUIFixture(t)
			entry.Display.Phase = phase
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			a.requestConnectorAccountActivation(entry.PackageName)
			view := renderConnectorUI(a, 720, a.connectorAccountActivation)
			if got := connectorUIHas(view, "Connect your Acme"); got != (phase == "disconnected") {
				t.Fatalf("prompt shown = %v for %s", got, phase)
			}
			if phase == "connected" || phase == "unavailable" {
				entry.Display.Phase = "disconnected"
				a.applyConnectorAccounts(connectorWatchFrame(t, entry))
				view.Frame()
				if connectorUIHas(view, "Connect your Acme") {
					t.Fatal("settled activation reopened")
				}
			}
		})
	}
	a, entry := connectorUIFixture(t)
	entry.Display.Phase = "checking"
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	a.requestConnectorAccountActivation(entry.PackageName)
	view := renderConnectorUI(a, 375, a.connectorAccountActivation)
	entry.Display.Phase = "disconnected"
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	view.Frame()
	if !connectorUIHas(view, "Connect your Acme") {
		t.Fatal("checking to disconnected lost activation")
	}
	saveConnectorUIEvidence(t, view, "activation-narrow")
	if err := view.Click("Later"); err != nil {
		t.Fatal(err)
	}
	if connectorUIHas(view, "Connect your Acme") {
		t.Fatal("Later did not dismiss prompt")
	}
}

func TestConnectorAccountActivationOpensDetailsThenStartsHostCommand(t *testing.T) {
	for _, hasCommand := range []bool{false, true} {
		t.Run(map[bool]string{false: "details only", true: "start connect"}[hasCommand], func(t *testing.T) {
			a, entry := connectorUIFixture(t)
			entry.Display.Phase = "disconnected"
			if !hasCommand {
				entry.Display.Connect = nil
			}
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			a.requestConnectorAccountActivation(entry.PackageName)
			var calls []string
			a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				if a.plugins.Detail != entry.PackageName {
					t.Fatal("Host start preceded details")
				}
				if !reflect.DeepEqual(args, []any{entry.Key, "connect"}) {
					t.Fatalf("Host args: %v", args)
				}
				calls = append(calls, service+"/"+method)
				done(json.RawMessage("\"started-here\""), nil)
			}
			view := renderConnectorUI(a, 720, a.connectorAccountActivation)
			if err := view.Click("Connect account"); err != nil {
				t.Fatal(err)
			}
			if a.plugins.Detail != entry.PackageName || connectorUIHas(view, "Connect your Acme") {
				t.Fatal("Connect did not open details and dismiss")
			}
			if (len(calls) == 1) != hasCommand {
				t.Fatalf("unexpected Host calls: %v", calls)
			}
		})
	}
}

func TestConnectorAccountFollowsOnlyLocalOperationAndNewAuthorizationPages(t *testing.T) {
	a, entry := connectorUIFixture(t)
	var opened []string
	a.plugins.ConnectorUI.openURL = func(target string) error { opened = append(opened, target); return nil }
	var done func(json.RawMessage, error)
	a.plugins.call = func(_, _ string, _ []any, callback func(json.RawMessage, error)) { done = callback }
	a.runConnectorAccountCommand(entry, connectorCommand{Kind: "start", Operation: "connect"})
	entry.Operation = &connectorOperation{ID: "ours", AuthorizationURL: "https://example.com/authorize"}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	if len(opened) != 0 {
		t.Fatal("another client's operation opened locally")
	}
	done(json.RawMessage("\"ours\""), nil)
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	entry.Operation.AuthorizationURL = "http://127.0.0.1:12345/authorize"
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	if len(opened) != 2 {
		t.Fatalf("authorization pages not opened once each: %v", opened)
	}
	entry.Result = &connectorOperationResult{ID: "other", Notice: &connectorText{En: "Other account connected"}}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	view := renderConnectorUI(a, 720, a.connectorAccountOverlays)
	if connectorUIHas(view, "Other account connected") {
		t.Fatal("reported another client's result")
	}
	entry.Result = &connectorOperationResult{ID: "ours", Notice: &connectorText{En: "Acme connected"}}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	view.Frame()
	if !connectorUIHas(view, "Acme connected") {
		t.Fatal("local result missing from global overlay")
	}
	saveConnectorUIEvidence(t, view, "success-toast")
	// Scheduled frames land on the next display refresh after the deadline.
	view.Advance(4*time.Second + time.Second/60)
	if connectorUIHas(view, "Acme connected") {
		t.Fatalf("toast did not retire: now=%v notice=%+v", view.Now(), a.plugins.ConnectorUI.notice)
	}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	view.Frame()
	if connectorUIHas(view, "Acme connected") {
		t.Fatal("repeated watch resurrected result")
	}
}

func TestConnectorAccountFailureNoticeRestartsAndPassesThrough(t *testing.T) {
	a, _ := connectorUIFixture(t)
	a.failConnectorAccountAction()
	clicks := 0
	view := renderConnectorUI(a, 375, func(c *ui.Context) {
		if ui.Button(c, "Under toast").Absolute().Top(40).Left(24).Width(327).Height(70).Clicked() {
			clicks++
		}
		a.connectorAccountOverlays(c)
	})
	if !connectorUIHas(view, "The action did not finish") {
		t.Fatal("global failure missing")
	}
	saveConnectorUIEvidence(t, view, "failure-toast-narrow")
	if err := view.Click("Under toast"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatal("toast intercepted pointer")
	}
	view.Advance(3500 * time.Millisecond)
	a.failConnectorAccountAction()
	view.Frame()
	view.Advance(500 * time.Millisecond)
	if !connectorUIHas(view, "The action did not finish") {
		t.Fatal("identical repeated failure used stale timer")
	}
	view.Advance(3500*time.Millisecond + time.Second/60)
	if connectorUIHas(view, "The action did not finish") {
		t.Fatal("repeated failure did not retire")
	}
}

func TestConnectorAccountDisposalIgnoresOldCallbacksAndWithdrawal(t *testing.T) {
	a, entry := connectorUIFixture(t)
	var done func(json.RawMessage, error)
	a.plugins.call = func(_, _ string, _ []any, callback func(json.RawMessage, error)) { done = callback }
	a.runConnectorAccountCommand(entry, connectorCommand{Kind: "start", Operation: "connect"})
	a.disposeConnectorAccountUI()
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	done(nil, errors.New("late failure"))
	view := renderConnectorUI(a, 720, a.connectorAccountOverlays)
	if len(view.Texts()) != 0 {
		t.Fatal("disposed lifetime reported an old callback")
	}
	a.followConnectorAccountOperation(entry.Key, "withdrawn")
	a.applyConnectorAccounts(connectorWatchFrame(t))
	entry.Result = &connectorOperationResult{ID: "withdrawn", Notice: &connectorText{En: "Stale result"}}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	view.Frame()
	if connectorUIHas(view, "Stale result") {
		t.Fatal("withdrawn operation followed a new registration")
	}
}

func TestConnectorAccountLeavingPageRetiresPromptButKeepsNotice(t *testing.T) {
	a, entry := connectorUIFixture(t)
	entry.Display.Phase = "disconnected"
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	a.panel = "plugins"
	a.requestConnectorAccountActivation(entry.PackageName)
	view := renderConnectorUI(a, 720, func(c *ui.Context) {
		if a.panel == "plugins" {
			a.connectorAccountActivation(c)
		}
		a.connectorAccountOverlays(c)
	})
	if !connectorUIHas(view, "Connect your Acme") {
		t.Fatal("initial prompt missing")
	}
	a.panel = ""
	a.notifyConnectorAccount(false, connectorText{En: "Acme connected"})
	view.Frame()
	if !connectorUIHas(view, "Acme connected") {
		t.Fatal("leaving Plugins lost the global notice")
	}
	a.panel = "plugins"
	view.Frame()
	if connectorUIHas(view, "Connect your Acme") {
		t.Fatal("returning to Plugins revived the old activation")
	}
}

func TestConnectorAccountAuthorizationMatchesOfficialSafeSchemes(t *testing.T) {
	for _, target := range []string{"https://example.com/authorize", "http://127.0.0.1:1234/", "http://localhost/", "http://[::1]/"} {
		if err := validateConnectorAuthorizationURL(target); err != nil {
			t.Fatalf("valid authorization %s: %v", target, err)
		}
	}
	for _, target := range []string{"http://example.com/", "http://localhost.example.com/", "javascript:alert(1)", "file:///account", "https:", ""} {
		if validateConnectorAuthorizationURL(target) == nil {
			t.Fatalf("unsafe authorization accepted: %s", target)
		}
	}
}
