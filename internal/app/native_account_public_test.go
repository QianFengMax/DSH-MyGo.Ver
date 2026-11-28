package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func accountProjectionLoad(t *testing.T, a *desktop, logic string) (*nativeplugin.Runtime, *themeContractProbe, *ui.Tester) {
	t.Helper()
	probe := &themeContractProbe{face: a.nativeAccountUI()}
	services := a.nativePluginHostServices()
	services.Services["accountUi"] = probe
	runtime, err := nativeplugin.LoadDocument([]byte(themeContractDocument), []byte(logic), nativeplugin.Options{Host: services})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	if problems := runtime.Problems(); len(problems) > 0 {
		t.Fatalf("account consumer apply: %+v", problems)
	}
	return runtime, probe, ui.NewTester(runtime.View, 300, 100)
}

func accountProjectionWait(t *testing.T, view *ui.Tester, probe *themeContractProbe, condition string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		view.Frame()
		if themeContractEval(t, probe, condition) == true {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("account consumer never satisfied %s; state=%v", condition, themeContractEval(t, probe, "JSON.stringify({changes:accountChanges,state:accountCtx.accountUi.getSnapshot()})"))
}

const accountProjectionConsumer = `globalThis.__np={apply:function(ctx){globalThis.accountCtx=ctx;globalThis.accountChanges=[];ctx.on('account-ui/change',function(state,reset){accountChanges.push({same:state===ctx.accountUi.getSnapshot(),state:state,reset:reset})});}};`

func TestAccountProjectionCommitFailureRecoveryAndUnload(t *testing.T) {
	a := accountTestDesktop()
	a.account.call = func(_, _ string, _ []any, done func(json.RawMessage, error)) { done(json.RawMessage("null"), nil) }
	runtime, probe, view := accountProjectionLoad(t, a, accountProjectionConsumer)
	_ = runtime
	check := func(script string) {
		t.Helper()
		if themeContractEval(t, probe, script) != true {
			t.Fatalf("account public assertion: %s", script)
		}
	}
	check("accountCtx.accountUi.getSnapshot()===accountCtx.accountUi.getSnapshot() && accountCtx.accountUi.getSnapshot().view===undefined && !accountCtx.accountUi.getSnapshot().failed")
	themeContractEval(t, probe, "globalThis.initial=accountCtx.accountUi.getSnapshot()")
	a.acceptAccount(json.RawMessage(`{"status":"signed-out","links":{"usageUrl":"https://example.test/use","topUpUrl":"https://example.test/top"},"attempt":{"id":"attempt-1","phase":"waiting-browser","authorizeUrl":"https://example.test/auth","expiresAt":123,"errorCode":""}}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===1")
	check("accountChanges[0].same && accountChanges[0].reset && accountChanges[0].state.view.attempt.id==='attempt-1' && accountChanges[0].state.view.attempt.authorizeUrl==='https://example.test/auth' && !('ID' in accountChanges[0].state.view.attempt)")
	check("Object.isFrozen(accountCtx.accountUi.getSnapshot()) && Object.isFrozen(accountCtx.accountUi.getSnapshot().view.links) && Object.isFrozen(accountCtx.accountUi.getSnapshot().view.attempt)")
	themeContractEval(t, probe, "globalThis.prior=accountCtx.accountUi.getSnapshot(); prior.view.links.usageUrl='corrupt'")
	check("accountCtx.accountUi.getSnapshot()===prior && prior.view.links.usageUrl==='https://example.test/use' && initial.view===undefined")
	a.account.error = "details failed"
	check("accountCtx.accountUi.getSnapshot()===prior && !prior.failed")
	a.accountStreamsFailed(json.RawMessage(`{"stream":"connection","code":"offline"}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===2")
	check("accountChanges[1].same && accountChanges[1].reset && accountChanges[1].state.failed && accountChanges[1].state.view.status==='signed-out' && accountChanges[1].state.view===prior.view && !prior.failed")
	a.acceptAccount(json.RawMessage(`{"type":"snapshot","state":{"status":"signed-out","attempt":null}}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===3")
	check("accountChanges[2].same && accountChanges[2].reset && !accountChanges[2].state.failed && accountChanges[2].state.view.attempt===null")
	a.acceptAccount(json.RawMessage(`{"type":"snapshot","state":{"status":"signed-out","attempt":null}}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===4")
	check("!accountChanges[3].reset && accountChanges[3].state===accountChanges[2].state")
	a.admin.epoch++
	a.acceptAccount(json.RawMessage(`{"status":"signed-out","attempt":null}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===5")
	check("accountChanges[4].reset")
	a.acceptAccount(json.RawMessage(`{"status":"credential-stored","attempt":null}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===6")
	check("accountChanges[5].same && accountChanges[5].reset && accountChanges[5].state.view.status==='credential-stored'")
	a.acceptAccount(json.RawMessage(`{"type":"credentials-changed","state":{"status":"credential-stored","attempt":null}}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===7")
	check("accountChanges[6].reset")
	a.acceptAccount(json.RawMessage(`{"type":"snapshot","state":{"status":"credential-stored","attempt":{"id":"progress","phase":"waiting-browser"}}}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===8")
	check("!accountChanges[7].reset && accountChanges[7].state.view.attempt.id==='progress'")
	a.acceptAccount(json.RawMessage(`{"status":"signed-out","attempt":null}`))
	accountProjectionWait(t, view, probe, "accountChanges.length===9")
	check("accountChanges[8].reset && accountChanges[8].state.view.status==='signed-out'")
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- a.nativePublicEvents().Publish(context.Background(), "account-ui/change", a.nativeAccountUI().commit(), true)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("event retained unloaded VM")
	}

	next, nextProbe, nextView := accountProjectionLoad(t, a, accountProjectionConsumer)
	_ = next
	accountProjectionWait(t, nextView, nextProbe, "accountCtx.accountUi.getSnapshot().view.status==='signed-out' && !accountCtx.accountUi.getSnapshot().failed")
	done = make(chan error, 1)
	go func() {
		done <- a.nativePublicEvents().Publish(context.Background(), "account-ui/change", a.nativeAccountUI().commit(), false)
	}()
	accountProjectionWait(t, nextView, nextProbe, "accountChanges.length===1 && accountChanges[0].state.view.status==='signed-out'")
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("event retained unloaded VM after replacement")
	}
	accountProjectionWait(t, nextView, nextProbe, "accountChanges.length===1 && accountChanges[0].state.view.status==='signed-out'")
}

func TestAccountMetadataSharesNativeIdentity(t *testing.T) {
	instant := time.Date(2026, 11, 27, 12, 0, 0, 0, time.FixedZone("west", -19800))
	got := accountClientMetadata(" fr-CA ", "test-build", instant)
	if got["locale"] != " fr-CA " || got["version"] != "test-build" || got["timezoneOffsetSeconds"] != -19800 {
		t.Fatalf("request metadata: %v", got)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("empty client version accepted")
			}
		}()
		accountClientMetadata("en", "", instant)
	}()
	a := accountTestDesktop()
	_, probe, _ := accountProjectionLoad(t, a, accountProjectionConsumer)
	value := themeContractEval(t, probe, "JSON.stringify(accountCtx.accountUi.clientMetadata('fr-CA'))").(string)
	if !strings.Contains(value, `"locale":"fr-CA"`) || !strings.Contains(value, fmt.Sprintf(`"version":%q`, appVersion)) {
		t.Fatalf("public metadata %s", value)
	}
	a.account.metadata = nil
	a.settings.locale = "fr-CA"
	if native := a.accountMetadata(); native["locale"] != "fr-CA" || native["version"] != appVersion {
		t.Fatalf("native request metadata: %v", native)
	}
}

func TestAccountRefreshKeepsExistingCoalescing(t *testing.T) {
	a := accountTestDesktop()
	calls := 0
	var pending func(json.RawMessage, error)
	a.account.call = func(_, method string, _ []any, done func(json.RawMessage, error)) {
		if method == "getState" {
			calls++
			pending = done
		} else {
			done(json.RawMessage("null"), nil)
		}
	}
	a.refreshAccount()
	a.refreshAccount()
	if calls != 1 {
		t.Fatalf("coalesced refresh issued %d reads", calls)
	}
	pending(json.RawMessage(`{"status":"signed-out","attempt":null}`), nil)
	a.refreshAccount()
	if calls != 2 {
		t.Fatal("settled refresh blocked subsequent refresh")
	}
}
