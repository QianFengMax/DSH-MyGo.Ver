package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// connectorFixtureEntry is one connected account with every section element the
// official surface draws (components.tsx:110-165).
func connectorFixtureEntry() connectorAccountEntry {
	return connectorAccountEntry{
		Key: "acme", PackageName: "@acme/cli",
		Copy: connectorCopy{
			Title: connectorText{Zh: "Acme 账号", En: "Acme account"},
			Hint:  connectorText{Zh: "连接后可在会话里使用 Acme", En: "Connect to use Acme in sessions"},
		},
		Display: connectorDisplay{
			Phase:  "connected",
			Status: connectorText{Zh: "已连接", En: "Connected"},
			Detail: &connectorText{Zh: "已连接到 Acme 工作区", En: "Connected to the Acme workspace"},
			Buttons: []connectorButton{{
				Label:   connectorText{Zh: "重新检查", En: "Check again"},
				Variant: "outline",
				Command: connectorCommand{Kind: "start", Operation: "check"},
			}},
			Failure: &connectorFailure{Text: connectorText{Zh: "上次连接失败", En: "The last connection failed"}, Details: []string{"code 42"}},
		},
	}
}

func renderConnectorSection(t *testing.T, a *desktop, packageName, locale string) *ui.Tester {
	t.Helper()
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).FillWidth().Children(func() { a.connectorAccountSection(c, packageName) })
	}, 720, 480)
	view.SetLocale(locale)
	return view
}

// TestConnectorAccountSectionRendersHostView covers the bundle page section:
// title, phase dot with status, right-aligned actions, detail, failure with the
// shared diagnostic template, and the hint (ConnectorAccount.module.css:1-56).
func TestConnectorAccountSectionRendersHostView(t *testing.T) {
	a := &desktop{}
	a.plugins.ConnectorAccounts = map[string]connectorAccountEntry{"acme": connectorFixtureEntry()}
	a.plugins.ConnectorLinked = true
	view := renderConnectorSection(t, a, "@acme/cli", "zh-CN")
	texts := strings.Join(view.Texts(), "\n")
	for _, want := range []string{"Acme 账号", "已连接", "重新检查", "已连接到 Acme 工作区", "上次连接失败", "code 42", "连接后可在会话里使用 Acme"} {
		if !strings.Contains(texts, want) {
			t.Fatalf("section is missing %q; texts:\n%s", want, texts)
		}
	}
	// A bundle without an account draws nothing.
	empty := renderConnectorSection(t, a, "@other/bundle", "zh-CN")
	if len(empty.Texts()) != 0 {
		t.Fatalf("unregistered bundle drew a section: %q", empty.Texts())
	}
}

// TestConnectorAccountSectionFollowsLocaleAndLinkState covers the English copy
// and the disabled state before the host stream delivers.
func TestConnectorAccountSectionFollowsLocaleAndLinkState(t *testing.T) {
	a := &desktop{}
	a.plugins.ConnectorAccounts = map[string]connectorAccountEntry{"acme": connectorFixtureEntry()}
	a.plugins.ConnectorLinked = true
	english := renderConnectorSection(t, a, "@acme/cli", "en")
	texts := strings.Join(english.Texts(), "\n")
	for _, want := range []string{"Acme account", "Connected", "Check again", "Connect to use Acme in sessions"} {
		if !strings.Contains(texts, want) {
			t.Fatalf("english section is missing %q; texts:\n%s", want, texts)
		}
	}
	// Before the stream reports linked, the buttons are disabled but the section
	// still renders the current view.
	a.plugins.ConnectorLinked = false
	unlinked := renderConnectorSection(t, a, "@acme/cli", "zh-CN")
	if !strings.Contains(strings.Join(unlinked.Texts(), "\n"), "Acme 账号") {
		t.Fatal("unlinked account section disappeared")
	}
}

// TestConnectorAccountDecodesWatchView pins the Host's watch frame
// (ui-connector-account/src/index.ts:105-136 types.ts ConnectorAccountsView).
func TestConnectorAccountDecodesWatchView(t *testing.T) {
	a := &desktop{}
	a.applyConnectorAccounts([]byte(`{"accounts":[{"key":"acme","packageName":"@acme/cli","copy":{"title":{"en":"Acme","zh":"Acme 账号"},"hint":{"en":"Connect","zh":"连接后可用"}},"display":{"phase":"disconnected","status":{"en":"Not connected","zh":"未连接"},"buttons":[]}}]}`))
	if !a.plugins.ConnectorLinked {
		t.Fatal("watch frame did not mark the stream linked")
	}
	entry, ok := a.connectorAccountFor("@acme/cli")
	if !ok || entry.Display.Phase != "disconnected" {
		t.Fatalf("decoded entry = %+v, ok=%v", entry, ok)
	}
}

func connectorWatchFrame(t *testing.T, entries ...connectorAccountEntry) json.RawMessage {
	t.Helper()
	if entries == nil {
		entries = []connectorAccountEntry{}
	}
	raw, err := json.Marshal(connectorAccountsView{Accounts: entries})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestConnectorAccountWatchChangesReplaceVisibleAccountAndWithdrawIt(t *testing.T) {
	a := &desktop{}
	entry := connectorFixtureEntry()
	entry.Display.Phase = "disconnected"
	entry.Display.Status = connectorText{En: "Not connected"}
	entry.Display.Detail, entry.Display.Failure = nil, nil
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	if texts := strings.Join(renderConnectorSection(t, a, entry.PackageName, "en").Texts(), "\n"); !strings.Contains(texts, "Not connected") {
		t.Fatalf("initial Host frame not visible: %s", texts)
	}
	entry.Display.Phase = "connected"
	entry.Display.Status = connectorText{En: "Connected as second account"}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	texts := strings.Join(renderConnectorSection(t, a, entry.PackageName, "en").Texts(), "\n")
	if !strings.Contains(texts, "Connected as second account") || strings.Contains(texts, "Not connected") {
		t.Fatalf("changed Host account did not replace visible state: %s", texts)
	}
	a.applyConnectorAccounts(connectorWatchFrame(t))
	if texts := renderConnectorSection(t, a, entry.PackageName, "en").Texts(); len(texts) != 0 || !a.plugins.ConnectorLinked {
		t.Fatalf("Host withdrawal left an account or disconnected the valid empty stream: %v", texts)
	}
}

func TestConnectorAccountInvalidWatchFrameDisablesActionsAndPreservesLastView(t *testing.T) {
	for _, raw := range []string{`null`, `{}`, `{"accounts":null}`, `{"accounts":{}}`, `{"accounts":[{"key":"","display":{"phase":"connected"}}]}`, `{"accounts":[{"key":"acme","display":{"phase":"invented"}}]}`} {
		t.Run(raw, func(t *testing.T) {
			a := &desktop{}
			entry := connectorFixtureEntry()
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			a.applyConnectorAccounts(json.RawMessage(raw))
			if a.plugins.ConnectorLinked {
				t.Fatal("invalid frame was accepted as a live account stream")
			}
			if got, ok := a.connectorAccountFor(entry.PackageName); !ok || !reflect.DeepEqual(got, entry) {
				t.Fatalf("invalid frame replaced the last valid account: %+v, %v", got, ok)
			}
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			if !a.plugins.ConnectorLinked {
				t.Fatal("a valid subsequent frame did not restore delivery")
			}
		})
	}
}

func TestConnectorAccountWatchAcceptsOfficialPlainText(t *testing.T) {
	a := &desktop{}
	a.applyConnectorAccounts(json.RawMessage(`{"accounts":[{"key":"acme","packageName":"@acme/cli","copy":{"title":"Acme account","hint":"Connect"},"display":{"phase":"connected","status":"Connected","buttons":[],"notes":[]}}]}`))
	texts := strings.Join(renderConnectorSection(t, a, "@acme/cli", "en").Texts(), "\n")
	if !a.plugins.ConnectorLinked || !strings.Contains(texts, "Acme account") || !strings.Contains(texts, "Connected") {
		t.Fatalf("official LocalizedText string was not displayed: %s", texts)
	}
}

func TestConnectorAccountCommandUsesHostIdentityAndWaitsForWatch(t *testing.T) {
	a := &desktop{}
	entry := connectorFixtureEntry()
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	var callbacks []func(json.RawMessage, error)
	var calls []string
	a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		calls = append(calls, service+"/"+method)
		want := []any{entry.Key, "check"}
		if method == "cancel" {
			want = []any{entry.Key, "host-operation"}
		}
		if !reflect.DeepEqual(args, want) {
			t.Fatalf("Host arguments = %#v; want %#v", args, want)
		}
		callbacks = append(callbacks, done)
	}
	a.runConnectorAccountCommand(entry, connectorCommand{Kind: "start", Operation: "check"})
	a.runConnectorAccountCommand(entry, connectorCommand{Kind: "start", Operation: "check"})
	if len(callbacks) != 1 || !a.plugins.ConnectorBusy[entry.Key] {
		t.Fatalf("pending start was duplicated or not marked busy: calls=%v", calls)
	}
	callbacks[0](json.RawMessage(`"host-operation"`), nil)
	if got, _ := a.connectorAccountFor(entry.PackageName); !reflect.DeepEqual(got, entry) || a.plugins.ConnectorBusy[entry.Key] {
		t.Fatalf("unary reply invented a watched account state or kept the action busy: %+v", got)
	}
	entry.Operation = &connectorOperation{ID: "host-operation"}
	entry.Display.Phase, entry.Display.Status = "connecting", connectorText{En: "Waiting for authorization"}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	a.runConnectorAccountCommand(entry, connectorCommand{Kind: "cancel"})
	callbacks[1](json.RawMessage(`null`), nil)
	if !reflect.DeepEqual(calls, []string{"connectorAccounts/start", "connectorAccounts/cancel"}) {
		t.Fatalf("account commands reached the wrong service methods: %v", calls)
	}
	if got, _ := a.connectorAccountFor(entry.PackageName); got.Display.Phase != "connecting" {
		t.Fatal("cancel response invented a disconnected state before the Host frame")
	}
	entry.Operation = nil
	entry.Display.Phase, entry.Display.Status = "disconnected", connectorText{En: "Not connected"}
	a.applyConnectorAccounts(connectorWatchFrame(t, entry))
	if texts := strings.Join(renderConnectorSection(t, a, entry.PackageName, "en").Texts(), "\n"); !strings.Contains(texts, "Not connected") {
		t.Fatalf("cancelled Host state not visible: %s", texts)
	}
}

func TestConnectorAccountCommandFailuresRemainRetryable(t *testing.T) {
	for _, test := range []struct {
		name, method, raw string
		err               error
	}{
		{name: "transport", method: "start", err: errors.New("native/method-not-allowed")},
		{name: "missing operation id", method: "start", raw: `null`},
		{name: "empty operation id", method: "start", raw: `""`},
		{name: "refused start", method: "start", raw: `{"ok":false}`},
		{name: "refused cancel", method: "cancel", raw: `{"ok":false}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			a := &desktop{}
			entry := connectorFixtureEntry()
			entry.Operation = &connectorOperation{ID: "operation"}
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			a.plugins.call = func(_, _ string, _ []any, done func(json.RawMessage, error)) {
				done(json.RawMessage(test.raw), test.err)
			}
			command := connectorCommand{Kind: test.method}
			if test.method == "start" {
				command.Operation = "check"
			}
			a.runConnectorAccountCommand(entry, command)
			if a.plugins.ConnectorBusy[entry.Key] || a.plugins.ConnectorNotice != "failed" {
				t.Fatalf("failed action not retryable: busy=%v notice=%q", a.plugins.ConnectorBusy, a.plugins.ConnectorNotice)
			}
			if got, _ := a.connectorAccountFor(entry.PackageName); !reflect.DeepEqual(got, entry) {
				t.Fatalf("failed action changed Host account state: %+v", got)
			}
		})
	}
}

func TestConnectorAccountOpenRejectsUnavailableAuthorization(t *testing.T) {
	for _, target := range []string{"", "https:", "javascript:alert(1)", "file:///C:/account.txt"} {
		t.Run(target, func(t *testing.T) {
			a := &desktop{}
			entry := connectorFixtureEntry()
			entry.Operation = &connectorOperation{ID: "operation", AuthorizationURL: target}
			a.applyConnectorAccounts(connectorWatchFrame(t, entry))
			a.runConnectorAccountCommand(entry, connectorCommand{Kind: "open"})
			if a.plugins.ConnectorNotice != "failed" || a.plugins.ConnectorBusy[entry.Key] {
				t.Fatalf("authorization page was silently accepted: %q, busy=%v", a.plugins.ConnectorNotice, a.plugins.ConnectorBusy)
			}
		})
	}
}

func TestConnectorAccountUnlinkedCommandDoesNotCallHost(t *testing.T) {
	a := &desktop{}
	a.plugins.call = func(_, _ string, _ []any, _ func(json.RawMessage, error)) {
		t.Fatal("a stale account command reached the Host while its stream was unavailable")
	}
	a.runConnectorAccountCommand(connectorFixtureEntry(), connectorCommand{Kind: "start", Operation: "check"})
}
