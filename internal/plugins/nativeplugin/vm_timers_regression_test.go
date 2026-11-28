package nativeplugin

import (
	"embed"
	"github.com/dop251/goja"
	"strings"
	"testing"
	"time"
)

//go:embed testdata/original-notifications.js
var timerTestdata embed.FS

type timerAPI struct {
	*fakeAPI
	wake chan struct{}
}

func (a *timerAPI) WakeHostCall() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}
func newTimerHost(t *testing.T, source string) (*gojaHost, *timerAPI) {
	t.Helper()
	a := &timerAPI{newFakeAPI(), make(chan struct{}, 32)}
	h := NewGojaHost(GojaOptions{}).(*gojaHost)
	if err := h.Start([]byte(source), a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	return h, a
}
func timerCall(t *testing.T, h *gojaHost, name string) any {
	t.Helper()
	v, err := h.Call(name, Call{})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func waitTimerWake(t *testing.T, a *timerAPI) {
	t.Helper()
	select {
	case <-a.wake:
	case <-time.After(5 * time.Second):
		t.Fatal("timer did not enqueue owner wake")
	}
}

func TestTimersOwnerLaneAndIdentity(t *testing.T) {
	h, a := newTimerHost(t, `var out=[],token={value:7};var __np={arm:function(){setTimeout(function(arg,fn){out.push(arg===token&&fn===cb&&this===globalThis);arg.value++},0,token,cb);return out.length},read:function(){return {out:out,value:token.value}}};function cb(){}`)
	if got := timerCall(t, h, "arm"); got != float64(0) {
		t.Fatalf("callback entered inline: %v", got)
	}
	waitTimerWake(t, a)
	before := timerCall(t, h, "read").(map[string]any)
	if before["value"] != int64(7) {
		t.Fatalf("callback ran off owner pump: %v", before)
	}
	h.PumpHostCalls()
	got := timerCall(t, h, "read").(map[string]any)
	if got["value"] != int64(8) || len(got["out"].([]any)) != 1 || got["out"].([]any)[0] != true {
		t.Fatalf("identity/callback result: %#v", got)
	}
	h.PumpHostCalls()
	if len(timerCall(t, h, "read").(map[string]any)["out"].([]any)) != 1 {
		t.Fatal("timer repeated")
	}
}

func TestTimersCancelQueuedAndDispose(t *testing.T) {
	h, a := newTimerHost(t, `var ran=0,id;var __np={arm:function(){id=setTimeout(function(){ran++},0)},cancel:function(){clearTimeout(String(id));clearTimeout(id);clearTimeout(undefined);clearTimeout(-1)},read:function(){return ran},late:function(){setTimeout(function(){ran++},600000)}}`)
	timerCall(t, h, "arm")
	waitTimerWake(t, a)
	timerCall(t, h, "cancel")
	h.PumpHostCalls()
	if timerCall(t, h, "read") != float64(0) {
		t.Fatal("cleared queued callback ran")
	}
	timerCall(t, h, "arm")
	waitTimerWake(t, a)
	timerCall(t, h, "late")
	owner := h.timers
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	h.PumpHostCalls()
	if !owner.closed || len(owner.entries) != 0 || h.timers != nil {
		t.Fatal("old timer resources survived disposal")
	}
	if _, err := h.Call("arm", Call{}); err == nil {
		t.Fatal("disposed VM accepted public call")
	}
	fresh, b := newTimerHost(t, `var ran=0;var __np={arm:function(){setTimeout(function(){ran++},0)},read:function(){return ran}}`)
	timerCall(t, fresh, "arm")
	waitTimerWake(t, b)
	fresh.PumpHostCalls()
	if timerCall(t, fresh, "read") != float64(1) {
		t.Fatal("fresh VM inherited old timer lifecycle")
	}
}

func TestTimersRuntimeCloseReload(t *testing.T) {
	ir, _ := loadCounter(t)
	source := []byte(`var ran=0;var __np={arm:function(){setTimeout(function(){ran++},600000)},read:function(){return ran}}`)
	r, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	old := r.logic.(*gojaHost)
	timerCall(t, old, "arm")
	owner := old.timers
	if err := r.reload(ir, source, nil); err != nil {
		t.Fatal(err)
	}
	if !old.closed || !owner.closed || len(owner.entries) != 0 {
		t.Fatal("runtime reload retained old timer")
	}
	fresh := r.logic.(*gojaHost)
	if fresh == old || fresh.timers == owner {
		t.Fatal("reload reused timer owner")
	}
	timerCall(t, fresh, "arm")
	current := fresh.timers
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if !fresh.closed || !current.closed || len(current.entries) != 0 {
		t.Fatal("Runtime.Close retained VM timers")
	}
}

func TestTimersCallbackFailureIsContained(t *testing.T) {
	h, a := newTimerHost(t, `var ran=0;var __np={arm:function(){setTimeout(function(){throw Error('timer-failure')},0)},next:function(){setTimeout(function(){ran++},0)},read:function(){return ran}}`)
	timerCall(t, h, "arm")
	waitTimerWake(t, a)
	h.PumpHostCalls()
	timerCall(t, h, "next")
	waitTimerWake(t, a)
	h.PumpHostCalls()
	if timerCall(t, h, "read") != float64(1) {
		t.Fatal("throwing timer stopped next callback")
	}
	found := false
	for _, log := range a.logs {
		if strings.Contains(log, "timer-failure") {
			found = true
		}
	}
	if !found {
		t.Fatal("callback error was hidden")
	}
}

func TestTimerDelayConversion(t *testing.T) {
	vm := goja.New()
	for _, tc := range []struct {
		js   string
		want time.Duration
	}{{"undefined", 0}, {"null", 0}, {"NaN", 0}, {"Infinity", 0}, {"-1", 0}, {"'12.9'", 12 * time.Millisecond}, {"true", time.Millisecond}, {"2147483648", 0}, {"4294967297", time.Millisecond}} {
		v, err := vm.RunString(tc.js)
		if err != nil {
			t.Fatal(err)
		}
		if got := timerDelay(v); got != tc.want {
			t.Fatalf("delay %s=%v want %v", tc.js, got, tc.want)
		}
	}
}

func TestTimerFailedStartReleases(t *testing.T) {
	h := NewGojaHost(GojaOptions{}).(*gojaHost)
	a := &timerAPI{newFakeAPI(), make(chan struct{}, 32)}
	if err := h.Start([]byte(`setTimeout(function(){throw Error('late')},600000);throw Error('startup')`), a); err == nil {
		t.Fatal("expected startup failure")
	}
	if h.timers != nil {
		t.Fatal("failed startup retained timers")
	}
	h.Close()
}

func TestOriginalNotificationNativeTimers(t *testing.T) {
	source, err := timerTestdata.ReadFile("testdata/original-notifications.js")
	if err != nil {
		t.Fatal(err)
	}
	h, a := newTimerHost(t, string(source))
	h.mu.Lock()
	_, err = h.vm.RunString(`var reads=0,effects=[];var ctx={effect:function(f){var d=f();if(typeof d==='function')effects.push(d);return d},on:function(){},locale:{register:function(){return function(){}},getSnapshot:function(){return {active:'en'}}},accountUi:{getSnapshot:function(){return {view:{status:'credential-stored'},failed:false}},clientMetadata:function(locale){return {locale:locale}}},remote:{account:{getNotifications:function(){reads++;return Promise.resolve({ok:true,value:{notifications:[],nextPollAfterSeconds:reads===1?0:600}})}}},slots:{inject:function(){},register:function(){}}};__np.apply(ctx);__np.reads=function(){return reads};__np.end=function(){effects.forEach(function(f){f()})};`)
	h.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	waitTimerWake(t, a)
	h.PumpHostCalls()
	if timerCall(t, h, "reads") != float64(2) {
		t.Fatal("original notification scheduled poll did not execute")
	}
	timerCall(t, h, "end")
	if len(h.timers.entries) != 0 {
		t.Fatal("original notification end did not cancel poll")
	}
	for _, log := range a.logs {
		if strings.Contains(log, "rejection") {
			t.Fatalf("consumer rejection: %s", log)
		}
	}
}
