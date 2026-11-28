package main

import (
	"context"
	"dsh-mygo/internal/nativeplugin"
	"embed"
	"encoding/json"
	"fmt"
	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

//go:embed internal/nativeplugin/testdata/original-notifications.js internal/nativeplugin/testdata/original-notifications.ir.json
var originalNotificationFixtures embed.FS

// The original apply/controller modules execute unchanged. Only the external HostCall backend replies are controlled.
func TestAccountOriginalNotificationConsumer(t *testing.T) {
	a := accountTestDesktop()
	a.settings.locale = "en"
	a.account.view = &accountView{Status: "credential-stored"}
	a.account.loaded = true
	a.account.profile = &accountProfile{Status: "ready"}
	source, err := originalNotificationFixtures.ReadFile("internal/nativeplugin/testdata/original-notifications.js")
	if err != nil {
		t.Fatal(err)
	}
	document, err := originalNotificationFixtures.ReadFile("internal/nativeplugin/testdata/original-notifications.ir.json")
	if err != nil {
		t.Fatal(err)
	}
	probe := &themeContractProbe{face: a.nativeAccountUI()}
	host := a.nativePluginHostServices()
	host.Services["accountUi"] = probe
	var reads atomic.Int64
	var mu sync.Mutex
	var calls []string
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	host.HostCall = func(method string, payload any) (any, error) {
		raw, _ := json.Marshal(payload)
		var request struct {
			Namespace string `json:"namespace"`
			Method    string `json:"method"`
			Args      []any  `json:"args"`
		}
		if err := json.Unmarshal(raw, &request); err != nil {
			return nil, err
		}
		if method == "remote.describe" {
			if request.Namespace != "account" {
				return nil, fmt.Errorf("unexpected original descriptor namespace: %s", request.Namespace)
			}
			count := map[string]int{"getNotifications": 1, "getNotificationContent": 2, "reportNotificationEvent": 3}[request.Method]
			if count == 0 {
				return nil, fmt.Errorf("unexpected original descriptor method: %s", request.Method)
			}
			return map[string]any{"context": nil, "mode": nil, "argumentCount": count, "cancellation": false}, nil
		}
		if method != "remote.invoke" {
			return nil, fmt.Errorf("expected generic remote.describe/invoke, got %s", method)
		}
		expectedArgs := map[string]int{"getNotifications": 1, "getNotificationContent": 2, "reportNotificationEvent": 3}[request.Method]
		if len(request.Args) != expectedArgs || expectedArgs == 0 {
			return nil, fmt.Errorf("original argument list changed: %s %s", request.Method, raw)
		}
		metadata, ok := request.Args[len(request.Args)-1].(map[string]any)
		if !ok || metadata["version"] != appVersion || metadata["locale"] == "" {
			return nil, fmt.Errorf("original metadata lost: %s", raw)
		}
		_, east := time.Now().Zone()
		if metadata["timezoneOffsetSeconds"] != float64(east) {
			return nil, fmt.Errorf("timezone seconds east changed: %s", raw)
		}
		mu.Lock()
		calls = append(calls, request.Method+":"+string(raw))
		mu.Unlock()
		if request.Namespace != "account" {
			return nil, fmt.Errorf("unexpected original consumer namespace: %s %s", method, raw)
		}
		switch request.Method {
		case "getNotifications":
			n := reads.Add(1)
			if n == 2 {
				started <- struct{}{}
				<-release
			}
			return map[string]any{"notifications": []any{map[string]any{"id": "notice-1", "title": fmt.Sprintf("Notice %d", n), "body": "Account notice", "displayUntil": nil, "actions": []any{}}}, "nextPollAfterSeconds": 600}, nil
		case "getNotificationContent":
			return map[string]any{"id": "notice-1", "title": "Avis français", "body": "Contenu", "actions": []any{}}, nil
		case "reportNotificationEvent":
			return nil, nil
		default:
			return nil, fmt.Errorf("unexpected original consumer call: %s %s", method, raw)
		}
	}
	// Both transport entry points use the same controlled external Host.
	host.HostCallContext = func(ctx context.Context, method string, payload any) (any, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return host.HostCall(method, payload)
	}
	runtime, err := nativeplugin.LoadDocument(document, source, nativeplugin.Options{Host: host})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	view := ui.NewTester(runtime.View, 500, 140)
	if problems := runtime.Problems(); len(problems) > 0 {
		t.Fatalf("original notification apply: %+v", problems)
	}
	accountProjectionWait(t, view, probe, "typeof noticeSnapshot!=='undefined' && noticeSnapshot.length===1 && noticeSnapshot[0].title==='Notice 1'")
	themeContractEval(t, probe, "globalThis.refreshDone=false; accountCtx.parallel('account-ui/refresh').then(function(){refreshDone=true})")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && reads.Load() < 2 {
		view.Frame()
		time.Sleep(time.Millisecond)
	}
	select {
	case <-started:
	default:
		t.Fatal("original refresh listener did not issue backend read")
	}
	if themeContractEval(t, probe, "refreshDone") != false {
		t.Fatal("parallel refresh settled before original backend read")
	}
	releaseOnce.Do(func() { close(release) })
	accountProjectionWait(t, view, probe, "refreshDone && noticeSnapshot[0].title==='Notice 2'")
	a.nativePublicEvents().Emit("locale/change", map[string]any{"active": "fr-CA"})
	accountProjectionWait(t, view, probe, "noticeSnapshot[0].title==='Avis français'")
	themeContractEval(t, probe, "noticeProps.shown('notice-1');noticeProps.ctaClicked('notice-1');noticeProps.dismiss('notice-1')")
	accountProjectionWait(t, view, probe, "noticeSnapshot.length===0")
	a.accountStreamsFailed(json.RawMessage(`{"stream":"state","code":"offline"}`))
	accountProjectionWait(t, view, probe, "accountCtx.accountUi.getSnapshot().failed && noticeSnapshot.length===0")
	a.acceptAccount(json.RawMessage(`{"status":"credential-stored","attempt":null}`))
	accountProjectionWait(t, view, probe, "!accountCtx.accountUi.getSnapshot().failed && noticeSnapshot.length===1")
	a.acceptAccount(json.RawMessage(`{"status":"signed-out","attempt":null}`))
	accountProjectionWait(t, view, probe, "noticeSnapshot.length===0 && accountCtx.accountUi.getSnapshot().view.status==='signed-out'")
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- a.nativePublicEvents().Publish(context.Background(), "account-ui/change", a.nativeAccountUI().commit(), false)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("closed original VM retained an account event listener")
	}
	newRuntime, newProbe, newView := accountProjectionLoad(t, a, accountProjectionConsumer)
	_ = newRuntime
	accountProjectionWait(t, newView, newProbe, "accountCtx.accountUi.getSnapshot().view.status==='signed-out' && !accountCtx.accountUi.getSnapshot().failed")
	mu.Lock()
	actual := strings.Join(calls, "\n")
	mu.Unlock()
	for _, want := range []string{"getNotifications:", "getNotificationContent:", "reportNotificationEvent:", "fr-CA", "displayed", "cta_clicked", "dismissed"} {
		if !strings.Contains(actual, want) {
			t.Fatalf("original business consumer did not call %q; calls=%s", want, actual)
		}
	}
	t.Logf("actual unchanged original consumer calls: %s", actual)
}

func originalNotificationVM(t *testing.T) *goja.Runtime {
	t.Helper()
	source, err := originalNotificationFixtures.ReadFile("internal/nativeplugin/testdata/original-notifications.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := goja.New()
	if _, err := vm.RunString(string(source)); err != nil {
		t.Fatal(err)
	}
	return vm
}

func TestAccountNotificationNativeCloseLocalesMatchOriginal(t *testing.T) {
	vm := originalNotificationVM(t)
	for _, language := range officialLanguageOptions {
		t.Run(language.ID, func(t *testing.T) {
			original, err := vm.RunString(fmt.Sprintf("__accountModules['./locales.ts'][%q].close", language.ID))
			if err != nil {
				t.Fatal(err)
			}
			label := accountNotificationCloseLabel(language.ID)
			if label != original.String() && !(language.ID == "zh" && strings.HasPrefix(label, original.String())) {
				t.Fatalf("native close label %q differs from original %q", label, original.String())
			}
			a := noticeFixture()
			a.settings.locale = language.ID
			a.account.notifications.locale, _ = a.accountMetadata()["locale"].(string)
			a.account.notifications.notices = []accountNotification{{ID: "localized-notice", Title: "Notice", Body: "Product update"}}
			var events []string
			a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				if method == "getNotificationContent" {
					done(json.RawMessage("null"), nil)
					return
				}
				if method != "reportNotificationEvent" {
					t.Fatalf("unexpected %s/%s", service, method)
				}
				events = append(events, args[1].(string))
				done(json.RawMessage("true"), nil)
			}
			view := ui.NewTester(a.view, 1024, 768)
			view.SetLocale(language.ID)
			view.Advance(20 * time.Millisecond)
			saveAccountNoticeFrame(t, view, "notification-"+language.ID)
			if err := view.Click(label); err != nil {
				t.Fatal(err)
			}
			if len(a.account.notifications.notices) != 0 || !strings.Contains(strings.Join(events, ","), "dismissed") {
				t.Fatalf("localized close did not dismiss: notices=%+v events=%v", a.account.notifications.notices, events)
			}
		})
	}
}

func TestAccountNotificationNativePollingMatchesOriginalController(t *testing.T) {
	vm := originalNotificationVM(t)
	run := func(source string) goja.Value {
		t.Helper()
		value, err := vm.RunString(source)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	run(`
		var notificationConfig=4321, notificationReadFails=true, notificationTimer, notificationDelay;
		var console={error:function(){}}, setTimeout=function(callback, delay){notificationTimer=callback;notificationDelay=delay;return 1}, clearTimeout=function(){notificationTimer=undefined};
		var controller=__accountModules['./notification-controller.ts'].createNotificationController({
			locale:'en', pollIntervalMs:function(){return notificationConfig},
			read:function(){return notificationReadFails?Promise.reject(new Error('offline')):Promise.resolve({notifications:[{id:'notice',title:'Title',body:'Body',displayUntil:null,actions:[]}],nextPollAfterSeconds:37.5})},
			readContent:function(){return Promise.resolve(null)}, reportEvent:function(){return Promise.resolve(true)}, publish:function(){}
		});
	`)
	a := noticeFixture()
	a.account.notifications.capabilities.NotificationPollIntervalMs = 4321
	failed := true
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		if failed {
			done(nil, fmt.Errorf("offline"))
			return
		}
		done(notificationJSON(t, accountNotificationBatch{NextPollAfterSeconds: 37.5, Notifications: []accountNotification{{ID: "notice", Title: "Title", Body: "Body"}}}), nil)
	}
	compare := func(stage string) {
		t.Helper()
		originalDelay := time.Duration(run("notificationDelay").ToInteger()) * time.Millisecond
		if got := a.accountNotificationPollInterval(); got != originalDelay {
			t.Fatalf("%s: native next poll %v, original %v", stage, got, originalDelay)
		}
		t.Logf("%s: native and unchanged original next poll %s", stage, originalDelay)
	}
	run("controller.begin()")
	a.refreshAccountNotifications()
	compare("first failed read uses configured interval")
	generation, request := a.account.notifications.generation, a.account.notifications.request
	capabilities := *a.account.notifications.capabilities
	capabilities.NotificationPollIntervalMs = 8765
	a.acceptAccountNoticeCapabilities(notificationJSON(t, capabilities))
	if a.account.notifications.generation != generation || a.account.notifications.request != request {
		t.Fatal("config update restarted the account or polling lifecycle")
	}
	run("notificationConfig=8765;notificationTimer()")
	a.pollAccountNotifications(false)
	compare("volatile config changes before a failed retry")
	run("notificationReadFails=false;notificationTimer()")
	failed = false
	a.pollAccountNotifications(false)
	compare("server delay supersedes configuration")
	run("notificationReadFails=true;notificationTimer()")
	failed = true
	a.pollAccountNotifications(false)
	compare("periodic failure retains server delay")
	run("controller.refresh()")
	a.refreshAccountNotifications()
	compare("explicit refresh discards the previous server delay")
	if len(a.account.notifications.notices) != 1 || a.account.notifications.notices[0].ID != "notice" {
		t.Fatal("failed refresh dropped the presented notice")
	}
}
