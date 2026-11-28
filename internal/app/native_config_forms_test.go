package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func configFormsView(value string, revision int64) settingsDescribeView {
	return settingsDescribeView{Writable: true, HasDocument: true, Namespaces: []settingsNamespaceView{{NS: "general", Value: json.RawMessage(value), Revision: revision}}}
}

func TestNativeConfigFormsSerializesAcceptedWritesAndReviewedRevision(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	calls := []int64{}
	revision := int64(3)
	service := newNativeConfigFormsService(func(ctx context.Context, method string, args ...any) (json.RawMessage, error) {
		if method == "describe" {
			return json.Marshal(configFormsView(`{"theme":"recovered"}`, revision))
		}
		mu.Lock()
		fence, _ := args[2].(int64)
		calls = append(calls, fence)
		count := len(calls)
		mu.Unlock()
		if count == 1 {
			close(started)
			<-release
		}
		if fence != revision {
			return nil, &dsh.RequestError{Code: "settings/conflict", Message: "stale"}
		}
		ops := args[1].([]settingsPathOp)
		revision++
		value, _ := json.Marshal(map[string]any{"theme": ops[0].Value})
		return json.Marshal(settingsNamespaceView{NS: "general", Value: value, Revision: revision})
	})
	service.publish(configFormsView(`{"theme":"system"}`, 3))
	form := service.form("general")
	published := []string{}
	off := service.subscribe(func() {
		service.mu.Lock()
		defer service.mu.Unlock()
		published = append(published, form.snapshot["value"].(map[string]any)["theme"].(string))
	})
	defer off()
	first := form.enqueue([]settingsPathOp{{Op: "set", Path: []string{"theme"}, Value: "dark"}}, nil)
	ops := []settingsPathOp{{Op: "set", Path: []string{"theme"}, Value: "light"}}
	second := form.enqueue(ops, nil)
	ops[0].Value = "borrowed"
	firstResult, secondResult := make(chan any, 1), make(chan any, 1)
	go func() {
		value, err := first(context.Background())
		if err != nil {
			firstResult <- err
		} else {
			firstResult <- value
		}
	}()
	<-started
	if form.snapshot["value"].(map[string]any)["theme"] != "system" {
		t.Fatal("published before Host accepted")
	}
	go func() {
		value, err := second(context.Background())
		if err != nil {
			secondResult <- err
		} else {
			secondResult <- value
		}
	}()
	close(release)
	if result := <-firstResult; result != true {
		t.Fatalf("first = %v", result)
	}
	if result := <-secondResult; result != true {
		t.Fatalf("second = %v", result)
	}
	if !reflect.DeepEqual(published, []string{"light"}) {
		t.Fatalf("published = %v", published)
	}
	old := int64(3)
	accepted, err := form.enqueue([]settingsPathOp{{Op: "unset", Path: []string{"theme"}}}, &old)(context.Background())
	if err != nil || accepted != false {
		t.Fatalf("stale = %v %v", accepted, err)
	}
	if !reflect.DeepEqual(calls, []int64{3, 4, 3}) {
		t.Fatalf("Host fences = %v", calls)
	}
	if form.snapshot["value"].(map[string]any)["theme"] != "recovered" {
		t.Fatalf("no recovery: %v", form.snapshot)
	}
}

func TestNativeConfigFormsTransportFailureDoesNotStrandQueue(t *testing.T) {
	calls := 0
	service := newNativeConfigFormsService(func(context.Context, string, ...any) (json.RawMessage, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("offline")
		}
		return json.RawMessage(`{"ns":"general","value":{"theme":"light"},"revision":4}`), nil
	})
	service.publish(configFormsView(`{"theme":"system"}`, 3))
	form := service.form("general")
	first := form.enqueue([]settingsPathOp{{Op: "set", Path: []string{"theme"}, Value: "dark"}}, nil)
	second := form.enqueue([]settingsPathOp{{Op: "set", Path: []string{"theme"}, Value: "light"}}, nil)
	if _, err := first(context.Background()); err == nil {
		t.Fatal("transport failure reported success")
	}
	if value, err := second(context.Background()); err != nil || value != true {
		t.Fatalf("successor = %v %v", value, err)
	}
}

type configFormsBindingProbe struct {
	service *nativeConfigFormsService
	binding *nativeplugin.ServiceBinding
}

func (p *configFormsBindingProbe) BindNativeService(b *nativeplugin.ServiceBinding) any {
	p.binding = b
	return p.service.BindNativeService(b)
}

func TestNativeConfigFormsGojaSubscriptionsWhileServedDescribeAndDisposal(t *testing.T) {
	service := newNativeConfigFormsService(func(context.Context, string, ...any) (json.RawMessage, error) {
		return nil, errors.New("not connected")
	})
	service.publish(configFormsView(`{"theme":"system"}`, 3))
	probe := &configFormsBindingProbe{service: service}
	document := `{"version":0,"plugin":{"name":"@test/config-forms","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"text","value":"forms"}}}`
	logic := `globalThis.__np={apply:function(ctx){
  var forms=ctx.inject('configForms'),form=forms.get('general'),changes=0,entered=0,left=0;
  form.subscribe(function(){changes++});
  globalThis.off=forms.whileServed(['general','other'],function(served){if(!(served instanceof Set)||!served.has('general'))throw Error('served set');entered++;return function(){left++}});
  globalThis.inspect=function(){return {changes:changes,entered:entered,left:left,status:form.getSnapshot().status,stable:form===forms.get('general')&&form.getSnapshot()===form.getSnapshot(),mirror:forms.describe().getSnapshot().status}};
 }}`
	runtime, err := nativeplugin.LoadDocument([]byte(document), []byte(logic), nativeplugin.Options{Services: map[string]any{"configForms": probe}})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	inspect := func() map[string]any {
		t.Helper()
		var out map[string]any
		err := probe.binding.Call(func() {
			value, err := probe.binding.VM().RunString("inspect()")
			if err != nil {
				t.Error(err)
				return
			}
			out, _ = value.Export().(map[string]any)
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := inspect()
	if before["entered"] != int64(1) || before["stable"] != true || before["mirror"] != "ready" {
		t.Fatalf("initial=%v", before)
	}
	service.publish(settingsDescribeView{Writable: true, Namespaces: []settingsNamespaceView{}})
	ui.NewTester(runtime.View, 200, 100).Frame()
	after := inspect()
	if after["left"] != int64(1) || after["status"] != "unavailable" {
		t.Fatalf("removed=%v", after)
	}
	service.publish(configFormsView(`{"theme":"dark"}`, 4))
	ui.NewTester(runtime.View, 200, 100).Frame()
	after = inspect()
	if after["entered"] != int64(2) {
		t.Fatalf("restored=%v", after)
	}
	if err := probe.binding.Call(func() { _, _ = probe.binding.VM().RunString("off();off()") }); err != nil {
		t.Fatal(err)
	}
	if got := inspect()["left"]; got != int64(2) {
		t.Fatalf("dispose=%v", got)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if len(service.listeners) != 0 {
		t.Fatalf("retained subscriptions=%d", len(service.listeners))
	}
}

func TestNativeConfigFormsConcurrentNamespacesKeepEveryAcceptedValue(t *testing.T) {
	service := newNativeConfigFormsService(nil)
	service.publish(settingsDescribeView{Writable: true, Namespaces: []settingsNamespaceView{}})
	const namespaces, revisions = 48, 5
	start := make(chan struct{})
	var work sync.WaitGroup
	for i := 0; i < namespaces; i++ {
		work.Add(1)
		go func(index int) {
			defer work.Done()
			<-start
			for revision := int64(1); revision <= revisions; revision++ {
				service.acceptView(settingsNamespaceView{NS: fmt.Sprintf("concurrent-%d", index), Revision: revision, Value: json.RawMessage(fmt.Sprintf(`{"revision":%d}`, revision))})
			}
		}(i)
	}
	close(start)
	work.Wait()
	service.mu.Lock()
	defer service.mu.Unlock()
	if len(service.view.Namespaces) != namespaces {
		t.Fatalf("kept %d/%d namespaces", len(service.view.Namespaces), namespaces)
	}
	for _, namespace := range service.view.Namespaces {
		if namespace.Revision != revisions {
			t.Fatalf("%s retained revision %d, want %d", namespace.NS, namespace.Revision, revisions)
		}
	}
}

func TestNativeConfigFormsLateLoadCannotDeliverAnOlderAcceptance(t *testing.T) {
	service := newNativeConfigFormsService(func(context.Context, string, ...any) (json.RawMessage, error) {
		view := configFormsView(`{"theme":"old"}`, 1)
		raw, err := json.Marshal(view)
		return raw, err
	})
	form := service.form("general")
	ready, release := make(chan struct{}), make(chan struct{})
	var blocked sync.Once
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	service.subscribe(func() {
		service.mu.Lock()
		revision := form.snapshot["revision"]
		service.mu.Unlock()
		if revision == int64(1) {
			blocked.Do(func() { close(ready); <-release })
		}
	})
	var accepted []int64
	var acceptance sync.Mutex
	service.accept = func(view settingsDescribeView) {
		acceptance.Lock()
		defer acceptance.Unlock()
		accepted = append(accepted, view.Namespaces[0].Revision)
	}
	done := make(chan error, 1)
	go func() { done <- service.load(context.Background(), false) }()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("load ended before accepted publication: %v", err)
	}
	service.acceptView(settingsNamespaceView{NS: "general", Revision: 2, Value: json.RawMessage(`{"theme":"new"}`)})
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	acceptance.Lock()
	defer acceptance.Unlock()
	if !reflect.DeepEqual(accepted, []int64{2}) {
		t.Fatalf("native acceptances=%v; old load was delivered after newer commit", accepted)
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if form.snapshot["revision"] != int64(2) {
		t.Fatalf("mirror=%v", form.snapshot)
	}
}

func TestNativeConfigFormsInstalledSDKCommitsAndRecovers(t *testing.T) {
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Skip("DSH_MYGO_RUNTIME_ROOT not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	state := t.TempDir()
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, StateDir: state, ManagementStateDir: state, WorkingDirectory: t.TempDir(), Administration: true})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	service := newNativeConfigFormsService(func(ctx context.Context, method string, args ...any) (json.RawMessage, error) {
		return client.Call(ctx, "settings", method, args...)
	})
	if err := service.load(ctx, false); err != nil {
		t.Fatal(err)
	}
	form := service.form("ui-theme")
	revision := form.snapshot["revision"].(int64)
	if accepted, err := form.enqueue([]settingsPathOp{{Op: "set", Path: []string{"preference"}, Value: "light"}}, nil)(ctx); err != nil || accepted != true {
		t.Fatalf("Host commit=%v %v", accepted, err)
	}
	raw, err := client.Call(ctx, "settings", "describe")
	if err != nil {
		t.Fatal(err)
	}
	var described settingsDescribeView
	if err := json.Unmarshal(raw, &described); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range described.Namespaces {
		if row.NS == "ui-theme" {
			var value map[string]any
			_ = json.Unmarshal(row.Value, &value)
			found = value["preference"] == "light" && row.Revision > revision
		}
	}
	if !found {
		t.Fatalf("Host did not persist value: %s", raw)
	}
	if accepted, err := form.enqueue([]settingsPathOp{{Op: "set", Path: []string{"preference"}, Value: "dark"}}, &revision)(ctx); err != nil || accepted != false {
		t.Fatalf("stale commit=%v %v", accepted, err)
	}
	if form.snapshot["value"].(map[string]any)["preference"] != "light" {
		t.Fatal("stale write replaced accepted value")
	}
}
