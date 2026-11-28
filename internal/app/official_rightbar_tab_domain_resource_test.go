package app

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func TestNativeSidebarTabDomainRealResourcePinLifecycle(t *testing.T) {
	a := &desktop{sessionID: "domain-session"}
	a.project.Path = t.TempDir()
	resources := a.nativeResourcesService()
	defer resources.Dispose()
	const address = "dsh-resource://file/domain-session/shared.txt"
	type run struct {
		ctx    context.Context
		emit   func(nativeplugin.ResourceFrame)
		number int32
	}
	opened := make(chan run, 8)
	var opens atomic.Int32
	unregister, err := resources.RegisterResource(nativeplugin.ResourceProvider{Protocol: "file", Open: func(got string, ctx context.Context, emit func(nativeplugin.ResourceFrame)) error {
		if got != address {
			return fmt.Errorf("unexpected resource address %q", got)
		}
		number := opens.Add(1)
		opened <- run{ctx: ctx, emit: emit, number: number}
		emit(nativeplugin.ResourceFrame{OK: true, Value: fmt.Sprintf("stream-%d", number)})
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer unregister()
	source := resources.Source(address)
	runtime := sidebarTabDomainRuntime(t, a, `
 var session="domain-session",address="dsh-resource://file/domain-session/shared.txt",d=side.tabDomain;
 if(!ctx.joint)ctx.joint={phase:0};var j=ctx.joint;
 if(j.phase===0){
  side.openResource(address,{kind:"domain-page",revealIfOpened:false,params:{terminalId:"first"}});j.first=side.commandTarget();j.firstHeld=d.occurrence(session,{id:j.first.tabId});
  side.openResource(address,{kind:"domain-page",revealIfOpened:false,params:{terminalId:"second"}});j.second=side.commandTarget();j.secondHeld=d.occurrence(session,{id:j.second.tabId});
  require(j.first.tabId!==j.second.tabId&&j.firstHeld.id!==j.secondHeld.id,"same address merged occurrences");
  require(fileSource(session,j.first.tabId).getSnapshot().address===address&&terminalParams(session,j.first.tabId).terminalId==="first","actual file/terminal consumer lost first owner record");
  require(terminalAddress(session,j.second.tabId)===address&&terminalParams(session,j.second.tabId).terminalId==="second","actual terminal consumer lost second owner record");
  var layout=JSON.parse(ctx.domainProbe.layout(session));d.sync(session,layout);d.sync(session,layout);d.sync(session,layout);
 }else if(j.phase===1){
  side.closeIn(session,j.first.tabId);require(j.firstHeld.signal.aborted&&!j.secondHeld.signal.aborted,"first close cancelled wrong occurrence");
  require(fileSource(session,j.second.tabId)===j.secondHeld.navigation,"surviving consumer source changed");
  var layout=JSON.parse(ctx.domainProbe.layout(session));d.sync(session,layout);d.sync(session,layout);
 }else if(j.phase===2){
  side.closeIn(session,j.second.tabId);require(j.secondHeld.signal.aborted,"last close left the record lifetime alive");
 }else if(j.phase===3){
  side._undo();j.restored=d.occurrence(session,{id:j.second.tabId});require(j.restored.id!==j.secondHeld.id&&!j.restored.signal.aborted,"undo revived retired occurrence");
  require(terminalAddress(session,j.second.tabId)===address&&terminalParams(session,j.second.tabId)===undefined,"restored compatibility navigation was not fresh");
  var layout=JSON.parse(ctx.domainProbe.layout(session));d.sync(session,layout);d.sync(session,layout);d.sync(session,layout);
 }else if(j.phase===4){
  d.dispose();require(j.restored.signal.aborted,"domain dispose did not cancel restored lifetime");
 }else throw Error("unexpected joint phase");
 j.phase++;
 `)
	defer runtime.Close()
	view := ui.NewTester(runtime.View, 700, 180)
	click := func() {
		t.Helper()
		if err := view.Click("Exercise tab domain"); err != nil {
			t.Fatal(err)
		}
		view.Frame()
		for _, problem := range runtime.Problems() {
			if problem.Code != "plugin_log" {
				t.Fatalf("real domain resource consumer: %+v", problem)
			}
		}
		if !view.HasText("domain passed") {
			t.Fatalf("consumer did not finish phase: %v", view.Texts())
		}
	}
	waitRun := func() run {
		t.Helper()
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		select {
		case current := <-opened:
			return current
		case <-deadline.Done():
			t.Fatalf("real resource provider did not open; source=%+v", source.Snapshot())
			return run{}
		}
	}
	waitCancelled := func(current run) {
		t.Helper()
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		select {
		case <-current.ctx.Done():
		case <-deadline.Done():
			t.Fatalf("provider stream %d was not actually cancelled; snapshot=%+v", current.number, source.Snapshot())
		}
	}
	assertLive := func(want string) {
		t.Helper()
		snapshot := source.Snapshot()
		if snapshot.Status != "live" || snapshot.Value != want {
			t.Fatalf("real owner snapshot=%+v, want live %q", snapshot, want)
		}
	}
	assertDiscarded := func() {
		t.Helper()
		snapshot := source.Snapshot()
		if snapshot.Status != "loading" || snapshot.Value != nil {
			t.Fatalf("last pin release retained content: %+v", snapshot)
		}
	}

	click()
	first := waitRun()
	if opens.Load() != 1 {
		t.Fatalf("two occurrences/repeated sync opened %d streams", opens.Load())
	}
	assertLive("stream-1")
	if held := len(a.nativePlugins.Rightbar.tabDomain.held); held != 2 {
		t.Fatalf("two occurrence pins missing: held=%d", held)
	}
	click()
	if first.ctx.Err() != nil {
		t.Fatal("closing the first occurrence cancelled the shared provider")
	}
	if held := len(a.nativePlugins.Rightbar.tabDomain.held); held != 1 {
		t.Fatalf("first close retained %d occurrences", held)
	}
	first.emit(nativeplugin.ResourceFrame{OK: true, Value: "survivor-update"})
	assertLive("survivor-update")
	if opens.Load() != 1 {
		t.Fatal("survivor sync restarted the shared stream")
	}
	click()
	waitCancelled(first)
	assertDiscarded()
	click()
	restored := waitRun()
	if restored.number != 2 || opens.Load() != 2 {
		t.Fatalf("undo did not refetch exactly once: run=%d opens=%d", restored.number, opens.Load())
	}
	assertLive("stream-2")
	if resources.Source(address) != source {
		t.Fatal("resource Source identity changed across record restoration")
	}
	first.emit(nativeplugin.ResourceFrame{OK: true, Value: "late-retired-stream"})
	assertLive("stream-2")
	click()
	waitCancelled(restored)
	assertDiscarded()
	if len(a.nativePlugins.Rightbar.tabDomain.held) != 0 {
		t.Fatal("domain dispose retained occurrence pins")
	}
	t.Log("real Goja files/terminal consumers -> shared tabDomain -> real resource owner: two occurrences/one stream, first close survives, last close aborts/discards, undo refetches once, repeated sync retains one pin per occurrence, dispose cancels restored stream")
}
