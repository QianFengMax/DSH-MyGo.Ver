package nativeplugin

import (
	"dsh-mygo/internal/host/dsh"
	"errors"
	"github.com/dop251/goja"
	"os"
	"testing"
)

func TestNativeRemoteHelperOwnerGenerationRejectsStaleActualCarrier(t *testing.T) {
	fixture := newInstalledRemoteFixture(t)
	var publish func(<-chan struct{})
	disposed := false
	fixture.host.SubscribeRemoteGeneration = func(listener func(<-chan struct{})) func() {
		publish = listener
		listener(fixture.client.CarrierDone())
		return func() { disposed = true }
	}
	runtime := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", Options{Host: fixture.host})
	defer runtime.Close()
	host := runtime.logic.(*gojaHost)
	root := &nativeRemoteRoot{runtime: runtime, vm: host.vm, callerCtx: commandMenuJS(t, host, "ctx").ToObject(host.vm)}
	root.streamFactory()
	helpers := root.helpers
	if !goja.IsUndefined(helpers.snapshot) {
		t.Fatal("carrier entered VM before owner pump")
	}
	host.PumpHostCalls()
	old := fixture.client.CarrierDone()
	if helpers.done != old || goja.IsUndefined(helpers.snapshot) {
		t.Fatal("actual initial carrier was not published")
	}
	initial := helpers.snapshot
	session, err := fixture.client.Create(fixture.ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	stale, err := fixture.client.Stream(fixture.ctx, map[string]any{"namespace": "job", "method": "list", "args": []any{map[string]any{"sessionId": session.ID}}})
	if err != nil {
		t.Fatal(err)
	}
	defer stale.Close()
	replacement, err := dsh.New(fixture.ctx, dsh.Config{RuntimeRoot: os.Getenv("DSH_MYGO_RUNTIME_ROOT"), NodePath: os.Getenv("DSH_MYGO_TEST_NODE"), StateDir: t.TempDir(), WorkingDirectory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer replacement.Close()
	publish(replacement.CarrierDone())
	if helpers.snapshot != initial {
		t.Fatal("notification touched VM off owner")
	}
	host.PumpHostCalls()
	fresh := helpers.snapshot
	if helpers.done != replacement.CarrierDone() || fresh == initial || goja.IsUndefined(fresh) {
		t.Fatal("actual replacement did not change published source")
	}
	if err = helpers.observe(stale); err != nil {
		t.Fatal(err)
	}
	if helpers.done != replacement.CarrierDone() || helpers.snapshot != fresh {
		t.Fatal("late old stream-open completion poisoned replacement")
	}
	if err = fixture.client.Close(); err != nil {
		t.Fatal(err)
	}
	classified := helpers.errorValue(errors.New("old actual carrier closed"), old).ToObject(host.vm)
	if classified.Get("name").String() != "RemoteStreamCarrierError" || helpers.snapshot != fresh {
		t.Fatal("old actual carrier completion invalidated replacement")
	}
	host.PumpHostCalls()
	if helpers.snapshot != fresh {
		t.Fatal("old closed-channel observer invalidated replacement")
	}
	if err = runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if !disposed {
		t.Fatal("caller teardown retained application source subscription")
	}
	publish(replacement.CarrierDone())
	host.PumpHostCalls()
	host.completionMu.Lock()
	queued := len(host.hostCalls)
	host.completionMu.Unlock()
	if queued != 0 || host.PendingHostCalls() != 0 {
		t.Fatalf("closed owner retained callbacks=%d workers=%d", queued, host.PendingHostCalls())
	}
	t.Log("actual Client.done source; unsolicited replacement on VM pump; stale actual stream/error/observer cannot poison replacement; disposed subscription and zero queued callbacks/workers")
}
