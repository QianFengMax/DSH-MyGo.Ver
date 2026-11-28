package nativeplugin

import (
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func compileSessionAreaFixture(t *testing.T) string {
	t.Helper()
	root, compiler, _ := uiSessionContractPaths(t)
	fixture := filepath.Join(root, "tests", "native-plugin", "fixtures", "ui-session-area")
	if candidate := os.Getenv("MYGO_SESSION_PROVIDER_AUDIT_DIR"); candidate != "" {
		fixture = filepath.Join(candidate, "fixture")
		compiler = filepath.Join(candidate, "compiler-dist", "cli.cjs")
	}
	if value := os.Getenv("MYGO_SESSION_PROVIDER_FIXTURE"); value != "" {
		fixture = value
	}
	output := t.TempDir()
	command := exec.Command("node", compiler, "compile", fixture, "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("formal Provider compiler: %v: %s", err, log)
	}
	return output
}
func TestSessionProviderCompiledAreaKeepsBindingAndNestedSources(t *testing.T) {
	output := compileSessionAreaFixture(t)
	service := NewUiSessionService(UiSessionOptions{})
	producer, host := newUiSessionHarness(t, service, uiSessionHarnessLogic, nil)
	uiSessionJS(t, host, `
 var values=new Map(),subscribers=new Map();
 uiSession.provide({hooks:['conversation'],resolve:binding=>{
  var id=binding.sessionId;
  if(!values.has(id))values.set(id,{text:'data-'+id});
  if(!subscribers.has(id))subscribers.set(id,new Set());
  return {hooks:{conversation:{getSnapshot:()=>values.get(id),subscribe:listener=>{subscribers.get(id).add(listener);return()=>subscribers.get(id).delete(listener)}}}};
 }});
 function push(id,text){values.set(id,{text});for(const listener of [...subscribers.get(id)])listener()}
 `)
	document, err := os.ReadFile(filepath.Join(output, "plugin.ir.json"))
	if err != nil {
		t.Fatal(err)
	}
	logic, err := os.ReadFile(filepath.Join(output, "logic.js"))
	if err != nil {
		t.Fatal(err)
	}
	logic = append(logic, []byte(";var originalApply=__np.apply;__np.apply=function(ctx){globalThis.ctx=ctx;return originalApply(ctx)};")...)
	var sourceIR IR
	if err := json.Unmarshal(document, &sourceIR); err != nil {
		t.Fatal(err)
	}
	var rootComponent string
	for _, entry := range sourceIR.Slots {
		if entry.Name == "shell.overlay" {
			rootComponent = entry.Component
			break
		}
	}
	var childHost *gojaHost
	runtime, err := LoadDocument(document, logic, Options{Session: testSession("current-root"), Host: HostServices{Sessions: &fakeSessionsCatalog{}, OwnerProps: func(name string) map[string]any {
		if name != rootComponent || childHost == nil {
			return nil
		}
		return map[string]any{"reference": childHost.vm.Get("areaReference"), "innerReference": childHost.vm.Get("innerReference")}
	}}, Services: map[string]any{"uiSession": service}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	t.Cleanup(runtime.RegisterSlots())
	childHost = runtime.logic.(*gojaHost)
	uiSessionJS(t, childHost, "var areaReference,innerReference;")
	view := ui.NewTester(func(c *ui.Context) { runtime.RenderSlot(c, "shell.overlay", nil) }, 900, 600)
	assertView := func(step string, yes, no []string) {
		t.Helper()
		for _, text := range yes {
			if !view.HasText(text) {
				t.Fatalf("%s missing %q: texts=%q problems=%+v", step, text, view.Texts(), runtime.Problems())
			}
		}
		for _, text := range no {
			if view.HasText(text) {
				t.Fatalf("%s unexpectedly rendered %q: texts=%q", step, text, view.Texts())
			}
		}
	}
	frame := func() { host.PumpHostCalls(); childHost.PumpHostCalls(); view.Frame() }
	assertView("empty", []string{"empty-area"}, []string{"ready-area", "data-current-root"})
	uiSessionJS(t, childHost, "areaReference=ctx.sessions.retain('outer',{source:'provider-test'});")
	frame()
	assertView("ready", []string{"ready-area", "outer", "data-outer", "inner-empty"}, []string{"empty-area", "data-current-root"})
	if id, bound := runtime.SessionBinding(); !bound || id != "current-root" {
		t.Fatalf("Provider mutated native UI owner: %q %v", id, bound)
	}
	if err := view.Click("increment"); err != nil {
		t.Fatal(err)
	}
	frame()
	assertView("scoped store", []string{"1"}, nil)
	uiSessionJS(t, childHost, "innerReference=ctx.sessions.retain('inner',{source:'nested-provider-test'});")
	frame()
	assertView("nested", []string{"data-inner", "data-outer"}, []string{"inner-empty", "data-current-root"})
	uiSessionJS(t, host, "push('inner','changed-inner');push('outer','changed-outer');")
	frame()
	assertView("source update", []string{"changed-inner", "changed-outer"}, []string{"data-inner", "data-outer"})
	runtime.SetSession("unrelated-current")
	frame()
	assertView("current UI switch", []string{"changed-inner", "changed-outer", "1"}, []string{"data-unrelated-current"})
	uiSessionJS(t, childHost, "var previousReference=areaReference;areaReference=ctx.sessions.retain('other',{source:'switched-provider-test'});previousReference.release();")
	frame()
	assertView("target switch", []string{"data-other", "changed-inner", "0"}, []string{"changed-outer"})
	uiSessionJS(t, childHost, "var peerReference=ctx.sessions.retain('other',{source:'same-generation-peer'});areaReference.release();var denied=false;try{ctx.uiSession.adapter.bindingSource(areaReference)}catch(error){denied=true};if(!denied)throw Error('released public reference was accepted');")
	frame()
	assertView("memoized generation survives first release", []string{"data-other", "changed-inner"}, []string{"empty-area"})
	uiSessionJS(t, childHost, "peerReference.release();")
	frame()
	assertView("last generation owner ends", []string{"empty-area"}, []string{"ready-area", "data-other"})
	uiSessionJS(t, childHost, "innerReference.release();areaReference=undefined;innerReference=undefined;")
	frame()
	assertView("withdraw", []string{"empty-area"}, []string{"ready-area", "data-other", "changed-inner"})
	if problems := runtime.Problems(); len(problems) > 0 {
		t.Fatalf("Provider diagnostics: %+v", problems)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		host.PumpHostCalls()
		v, err := host.vm.RunString("Array.from(subscribers.values()).reduce((sum,set)=>sum+set.size,0)")
		if err != nil {
			t.Fatal(err)
		}
		if v.ToInteger() == 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	uiSessionJS(t, host, "if(Array.from(subscribers.values()).some(set=>set.size))throw Error('Provider left live source subscriptions');")
	if problems := producer.Problems(); len(problems) > 0 {
		t.Fatalf("source provider diagnostics: %+v", problems)
	}
}
