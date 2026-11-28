package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func TestNativeSidebarTabDomainFormalCompilerConsumers(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	fixture := t.TempDir()
	entry := filepath.Join(fixture, "src", "client")
	if err = os.MkdirAll(entry, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"name":"@mygo-fixture/sidebar-tab-domain","version":"0.0.0","type":"module","dsh":{"client":{"platform":"web","inject":[]}}}`
	if err = os.WriteFile(filepath.Join(fixture, "package.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	source := `export const inject=['slots','sidebarRight','sidebarRightTabs','domainProbe'];
function Probe(props:any){return <button onClick={() => props.run()}>Read official file and terminal navigation</button>}
export function apply(ctx:any){
 ctx.sidebarRightTabs.register({id:'compiled-domain/page',kind:'compiled-domain',multiple:true,title:()=> 'Compiled domain'});
 ` + sidebarTabDomainConsumers(t) + `
 ctx.slots.register({name:'conversation.session.panel.section',inject:(sessionId:string)=>({run:()=>{
  ctx.sidebarRight.openTab('compiled-domain',{params:{terminalId:'compiled-terminal',shellPath:'/bin/compiled'}});
  const selected=ctx.sidebarRight.commandTarget();
  const source=fileSource(sessionId,selected.tabId),params=terminalParams(sessionId,selected.tabId),address=terminalAddress(sessionId,selected.tabId);
  if(source.getSnapshot().address!==address||params.terminalId!=='compiled-terminal'||params.shellPath!=='/bin/compiled')throw Error('compiled official consumers lost owner navigation');
  ctx.domainProbe.report(address+' '+params.terminalId+' '+params.shellPath);
 }})},Probe);
}`
	if err = os.WriteFile(filepath.Join(entry, "index.tsx"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	compiler := filepath.Join(root, "tools", "native-plugin-compiler", "dist", "cli.js")
	command := exec.Command("node", compiler, "compile", fixture, "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules")+string(os.PathListSeparator)+filepath.Join(root, ".research", "upstream", "dsh-full", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("formal compiler: %v: %s", err, log)
	}
	a := &desktop{sessionID: "compiled-domain-session"}
	a.project.Path = t.TempDir()
	observed := ""
	runtime, err := nativeplugin.LoadDir(output, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace(), "domainProbe": map[string]any{"report": func(value string) { observed = value }}}})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	runtime.SetSession(a.sessionID)
	dispose := runtime.RegisterSlots()
	defer dispose()
	view := ui.NewTester(func(c *ui.Context) { runtime.RenderSlot(c, "conversation.session.panel.section", nil) }, 720, 180)
	if err = view.Click("Read official file and terminal navigation"); err != nil {
		t.Fatal(err)
	}
	if observed == "" {
		for _, name := range []string{"ui.np.json", "logic.js"} {
			if text, readErr := os.ReadFile(filepath.Join(output, name)); readErr == nil {
				t.Logf("compiled %s: %s", name, text)
			}
		}
		t.Fatalf("formal compiler consumer never reached real owner: texts=%v problems=%+v", view.Texts(), runtime.Problems())
	}
	nativeContributionProblems(t, runtime)
	t.Logf("formal compiler -> real Goja -> sidebarRight.tabDomain -> native owner: %s", observed)
}
