package nativeplugin

import (
	"context"
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func compileResourceConsumer(t *testing.T) (document, logic []byte, directory string) {
	t.Helper()
	root, compiler, _ := uiSessionContractPaths(t)
	fixture := t.TempDir()
	output := t.TempDir()
	directory = output
	for name, text := range map[string]string{
		"package.json": `{"name":"@native-proof/resources","version":"0.0.0","type":"module","dsh":{"client":{"entry":"src/client/index.tsx"}}}`,
		"src/client/index.tsx": `
 function ResourceView({address,useResource,useDocumentState}:any){
  const snapshot=useResource(address);
  const compiled=useResource('dsh-resource://compiled/proof',value=>value.value?.content ?? value.status);
  const content=useDocumentState(address,value=>value.value?.content ?? value.status);
  return <div><span>{snapshot.value?.content ?? snapshot.status}</span><span>{content}</span><span>{compiled}</span></div>
 }
 export function apply(ctx:any){
  ctx.effect(()=>ctx.resources.register({protocol:'compiled',open(address:string,options:any){
   let first=true;
   return {[Symbol.asyncIterator](){return this},next(){if(first){first=false;return Promise.resolve({done:false,value:{ok:true,value:{content:'compiled-provider'}}})}return new Promise(()=>{})}};
  }}));
  ctx.effect(()=>ctx.slots.provideRoot({keyedHooks:{resource:(address:string)=>ctx.resources.source(address),documentState:(address:string)=>ctx.resources.source(address)}}));
  ctx.slots.register({name:'shell.overlay'},ResourceView);
 }`,
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(fixture, name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(fixture, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("node", compiler, "compile", fixture, "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("formal resource consumer compile: %v: %s", err, log)
	}
	var err error
	document, err = os.ReadFile(filepath.Join(output, "plugin.ir.json"))
	if err != nil {
		t.Fatal(err)
	}
	logic, err = os.ReadFile(filepath.Join(output, "logic.js"))
	if err != nil {
		t.Fatal(err)
	}
	var ir IR
	if err := json.Unmarshal(document, &ir); err != nil || len(ir.Slots) != 1 {
		t.Fatalf("compiled consumer slots: %v", err)
	}
	return
}

func TestResourcesCompiledRootHooksFollowActualRenderedAddress(t *testing.T) {
	document, logic, directory := compileResourceConsumer(t)
	owner := NewResourceRegistry()
	defer owner.Dispose()
	var mu sync.Mutex
	contexts := map[string][]context.Context{}
	unregister, err := owner.RegisterResource(ResourceProvider{Protocol: "file", Open: func(address string, ctx context.Context, emit func(ResourceFrame)) error {
		mu.Lock()
		contexts[address] = append(contexts[address], ctx)
		mu.Unlock()
		emit(ResourceFrame{OK: true, Value: map[string]any{"content": "content:" + address}})
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer unregister()
	instance, err := LoadDocument(document, logic, Options{Services: map[string]any{"resources": owner}})
	if err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	defer instance.RegisterSlots()()
	addressA := "dsh-resource://file/session/s/a"
	addressB := "dsh-resource://file/session/s/b"
	address := addressA
	mounted := true
	view := ui.NewTester(func(c *ui.Context) {
		if mounted {
			instance.RenderSlot(c, "shell.overlay", map[string]any{"address": address})
		}
	}, 600, 300)
	count := func(address string) int { mu.Lock(); defer mu.Unlock(); return len(contexts[address]) }
	stream := func(address string) context.Context {
		mu.Lock()
		defer mu.Unlock()
		return contexts[address][len(contexts[address])-1]
	}
	assertContent := func(address string) {
		t.Helper()
		if !view.HasText("content:" + address) {
			t.Fatalf("missing provider content %q texts=%q problems=%+v", address, view.Texts(), instance.Problems())
		}
	}
	assertContent(addressA)
	if count(addressA) != 1 {
		t.Fatalf("two generic hooks started %d streams", count(addressA))
	}
	view.Frame()
	if !view.HasText("compiled-provider") {
		t.Fatalf("compiled provider did not reach useResource UI: %q problems=%+v", view.Texts(), instance.Problems())
	}
	if count(addressA) != 1 {
		t.Fatal("rerender restarted provider")
	}
	address = addressB
	view.Frame()
	assertContent(addressB)
	if stream(addressA).Err() == nil {
		t.Fatal("address switch kept old hook subscription")
	}
	mounted = false
	view.Frame()
	if stream(addressB).Err() == nil {
		t.Fatal("whole slot unmount did not abort unpinned resource")
	}
	lifetime, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := owner.PinResource(addressA, lifetime); err != nil {
		t.Fatal(err)
	}
	address = addressA
	mounted = true
	view.Frame()
	assertContent(addressA)
	if count(addressA) != 2 {
		t.Fatalf("restore starts=%d want 2", count(addressA))
	}
	mounted = false
	view.Frame()
	if stream(addressA).Err() != nil || owner.Source(addressA).Snapshot().Status != "live" {
		t.Fatal("tab switch discarded pinned content")
	}
	if strings.Contains(strings.Join(view.Texts(), "|"), "content:") {
		t.Fatal("unmounted resource left UI content")
	}
	cancel()
	<-stream(addressA).Done()
	oldSources := instance.rootSources
	if err := instance.Reload(directory); err != nil {
		t.Fatalf("resource consumer public Reload: %v", err)
	}
	mounted = true
	view.Frame()
	view.Frame()
	assertContent(addressA)
	if !view.HasText("compiled-provider") || count(addressA) != 3 || instance.rootSources == oldSources || instance.rootSources.closed {
		t.Fatalf("Reload did not bind new VM resources: texts=%q opens=%d problems=%+v", view.Texts(), count(addressA), instance.Problems())
	}
	if problems := instance.Problems(); len(problems) != 0 {
		t.Fatalf("compiled useResource problems: %+v", problems)
	}
}
