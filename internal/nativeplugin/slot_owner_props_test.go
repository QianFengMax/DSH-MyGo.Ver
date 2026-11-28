package nativeplugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
)

func TestSlotOwnerInjectActualCallbacksKeepEntryAndApplyLifetime(t *testing.T) {
	directory := t.TempDir()
	document := []byte("{\"version\":0,\"plugin\":{\"name\":\"owner-props-test\",\"entry\":\"logic.js\",\"root\":\"caption\"},\"styles\":{},\"components\":{\"body\":{\"render\":\"caption\",\"hooks\":[]}},\"nodes\":{\"caption\":{\"kind\":\"text\",\"expr\":\"e0\"}}}")
	logic := []byte("var saved={},ownerCtx;globalThis.__np={e0:function(ctx){saved[ctx.props.label]=ctx.props.run;return ctx.props.label},apply:function(ctx){ownerCtx=ctx;ctx.slots.register({name:'shell.owner-props',id:'alpha',inject:function(){var count=0;return{label:'alpha',run:function(){return 'alpha:'+(++count)}}}},'body')}};")
	for name, data := range map[string][]byte{"plugin.ir.json": document, "logic.js": logic} {
		if err := os.WriteFile(filepath.Join(directory, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	instance, err := LoadDir(directory, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	host := instance.logic.(*gojaHost)
	view := ui.NewTester(func(c *ui.Context) { instance.RenderSlot(c, "shell.owner-props", nil) }, 480, 120)
	view.Frame()
	uiSessionJS(t, host, "if(saved.alpha()!=='alpha:1'||saved.alpha()!=='alpha:2')throw Error('public callback stopped or lost factory-local state');")
	uiSessionJS(t, host, "var dropBeta=ownerCtx.slots.register({name:'shell.owner-props',id:'beta',inject:function(){var count=0;return{label:'beta',run:function(){return 'beta:'+(++count)}}}},'body');")
	view.Frame()
	uiSessionJS(t, host, "if(saved.alpha()!=='alpha:3'||saved.beta()!=='beta:1')throw Error('same component entries share owner props or reset callback state');var oldBeta=saved.beta;dropBeta();var denied=false;try{oldBeta()}catch(error){denied=true}if(!denied)throw Error('disposed entry callback is still active');if(saved.alpha()!=='alpha:4')throw Error('disposing beta ended alpha');")
	var oldAlpha goja.Callable
	if err := host.bindingFor(instance).Call(func() { oldAlpha, _ = goja.AssertFunction(host.vm.Get("saved").ToObject(host.vm).Get("alpha")) }); err != nil {
		t.Fatal(err)
	}
	if err := instance.Reload(directory); err != nil {
		t.Fatal(err)
	}
	if _, err := oldAlpha(goja.Undefined()); err == nil {
		t.Fatal("old apply generation callback survived public Reload")
	}
	host = instance.logic.(*gojaHost)
	view.Frame()
	uiSessionJS(t, host, "if(saved.alpha()!=='alpha:1')throw Error('Reload did not create a fresh captured factory state');")
	if problems := instance.Problems(); len(problems) != 0 {
		t.Fatalf("actual owner props diagnostics: %+v", problems)
	}
}

func TestSlotOwnerInjectCompiledApplyCapturesStayCallable(t *testing.T) {
	root, compiler, _ := uiSessionContractPaths(t)
	if candidate := os.Getenv("MYGO_INJECT_REPLAY_COMPILER"); candidate != "" {
		compiler = candidate
	}
	fixture := t.TempDir()
	entry := filepath.Join(fixture, "src", "client")
	if err := os.MkdirAll(entry, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := "{\"name\":\"@native-proof/owner-closure\",\"version\":\"0.0.0\",\"type\":\"module\",\"dsh\":{\"client\":{\"entry\":\"src/client/index.tsx\"}}}"
	source := "function Button(props:any){return <button onClick={()=>props.run()}>Owner closure</button>}export function apply(ctx:any){let count=0;const prefix='captured';function next(){return prefix+':'+(++count)}ctx.slots.register({name:'shell.overlay',inject:()=>({run:()=>ctx.probe.report(next())})},Button)}"
	for name, text := range map[string]string{"package.json": manifest, "src/client/index.tsx": source} {
		if err := os.WriteFile(filepath.Join(fixture, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	output := t.TempDir()
	command := exec.Command("node", compiler, "compile", fixture, "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("actual owner compiler: %v: %s", err, log)
	}
	observed := []string{}
	instance, err := LoadDir(output, Options{Services: map[string]any{"probe": map[string]any{"report": func(value string) { observed = append(observed, value) }}}})
	if err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	view := ui.NewTester(func(c *ui.Context) { instance.RenderSlot(c, "shell.overlay", nil) }, 480, 120)
	for i := 0; i < 2; i++ {
		if err := view.Click("Owner closure"); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(observed, []string{"captured:1", "captured:2"}) {
		t.Fatalf("actual apply lexical captures not retained: %q; diagnostics=%+v", observed, instance.Problems())
	}
	if problems := instance.Problems(); len(problems) != 0 {
		t.Fatalf("actual compiled owner callback diagnostics: %+v", problems)
	}
}
