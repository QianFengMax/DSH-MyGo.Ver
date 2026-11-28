package nativeplugin

import (
	"github.com/egoist/mygo/ui"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCompiledApplyLocalClassCallback(t *testing.T) {
	testCompiledApplyClassCallback(t, false)
}

func TestCompiledApplyImportedClassCallback(t *testing.T) {
	testCompiledApplyClassCallback(t, true)
}

func testCompiledApplyClassCallback(t *testing.T, imported bool) {
	t.Helper()
	root, compiler, _ := uiSessionContractPaths(t)
	fixture := t.TempDir()
	entry := filepath.Join(fixture, "src", "client")
	if err := os.MkdirAll(entry, 0700); err != nil {
		t.Fatal(err)
	}
	name := "local-class-closure"
	declaration := ""
	if imported {
		name = "imported-class-closure"
		declaration = "import {TabController} from './controller';"
		controller := "export class TabController { private tab:string; constructor(){this.tab='home'} select(tab:string):string {this.tab=tab;return this.tab} }"
		if err := os.WriteFile(filepath.Join(entry, "controller.ts"), []byte(controller), 0600); err != nil {
			t.Fatal(err)
		}
	} else {
		declaration = "class TabController { private tab:string; constructor(){this.tab='home'} select(tab:string):string {this.tab=tab;return this.tab} }"
	}
	manifest := "{\"name\":\"@native-proof/" + name + "\",\"version\":\"0.0.0\",\"type\":\"module\",\"dsh\":{\"client\":{\"entry\":\"src/client/index.tsx\"}}}"
	source := declaration + " function Button(props:any){return <><button onClick={()=>props.select()}>Select default</button><button onClick={()=>props.select('override')}>Select override</button></>} export function apply(ctx:any){const controller=new TabController();ctx.slots.register({name:'shell.overlay',inject:()=>({select:(tab:string='library')=>ctx.probe.report(controller.select(tab))})},Button)}"
	for file, text := range map[string]string{"package.json": manifest, "src/client/index.tsx": source} {
		if err := os.WriteFile(filepath.Join(fixture, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	output := t.TempDir()
	command := exec.Command("node", compiler, "compile", fixture, "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("actual %s closure compiler: %v: %s", name, err, log)
	}
	observed := []string{}
	instance, err := LoadDir(output, Options{Services: map[string]any{"probe": map[string]any{"report": func(value string) { observed = append(observed, value) }}}})
	if err != nil {
		t.Fatal(err)
	}
	defer instance.Close()
	if problems := instance.Problems(); len(problems) != 0 {
		t.Fatalf("apply/%s class problems: %+v", name, problems)
	}
	view := ui.NewTester(func(c *ui.Context) { instance.RenderSlot(c, "shell.overlay", nil) }, 480, 120)
	for _, label := range []string{"Select default", "Select override"} {
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(observed, []string{"library", "override"}) {
		t.Fatalf("apply %s class method not callable from rendered owner callback: got %q, problems=%+v", name, observed, instance.Problems())
	}
}
