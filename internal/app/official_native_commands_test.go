package app

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func nativeCommandProductRuntime(t *testing.T, a *desktop, logic string) *nativeplugin.Runtime {
	t.Helper()
	ir, err := nativeplugin.ParseIR([]byte(nativeFileContextDocument))
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := nativeplugin.New(ir, []byte(logic), nativeplugin.Options{Session: nativeplugin.BoundCommandSession(a.sessionID), Host: nativeplugin.HostServices{Sessions: a.nativeSessionsCatalog(), ConsumeCommandToken: a.consumeNativeCommandToken, FocusCommandComposer: a.focusNativeCommandComposer}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	a.nativePlugins.Runtimes = []*nativeplugin.Runtime{runtime}
	if len(runtime.Problems()) != 0 {
		t.Fatalf("load problems=%v", runtime.Problems())
	}
	return runtime
}
func nativeCommandEvidence(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("DSH_COMMAND_UI_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, view.Image())
	closeErr := file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}
func TestNativeCommandActionAppearsInSlashAndPaletteAndRunsCapturedSession(t *testing.T) {
	a := &desktop{sessionID: "command-session", draft: "/native-action"}
	runtime := nativeCommandProductRuntime(t, a, `globalThis.__np={apply:function(ctx){ctx.commandUi.register({name:'native-action',label:()=> 'Official action',description:()=> 'Provided by live commandUi',ui:{kind:'action',run:session=>ctx.log('action:'+session.sessionId)}})}}`)
	items := a.slashMenuItems("native-action", true)
	if len(items) != 1 || items[0].activate == nil {
		t.Fatalf("native slash candidates=%+v", items)
	}
	a.query = "Official action"
	commands := a.paletteActions()
	if len(commands) != 1 || !strings.HasPrefix(commands[0].ID, nativeCommandPrefix) {
		t.Fatalf("native palette candidates=%+v", commands)
	}
	if !a.submitHostCommandLine(ui.Element{}, nil) {
		t.Fatal("Enter did not claim real commandUi action")
	}
	if a.draft != "" {
		t.Fatalf("action left draft=%q", a.draft)
	}
	found := false
	for _, problem := range runtime.Problems() {
		if problem.Code == "plugin_log" && problem.Message == "action:command-session" {
			found = true
		}
	}
	if !found {
		t.Fatalf("action callback did not run: %+v", runtime.Problems())
	}
}
func TestNativeCommandPopupProductClickSearchConfirmAndTokenConsumption(t *testing.T) {
	a := &desktop{sessionID: "command-session", draft: "/choose rest"}
	runtime := nativeCommandProductRuntime(t, a, `globalThis.__np={apply:function(ctx){ctx.commandUi.register({name:'choose',label:'Choose model',ui:{kind:'popupSelect',searchLabels:()=>({placeholder:'Search models',empty:'No models',noResults:'No matching models'}),options:async(session,signal)=>[{id:'alpha',label:'Alpha model',detail:'Direct selection'},{id:'beta',label:'Beta model',badge:'New',group:{name:'provider',label:'Local provider'},payload:{model:'beta'},confirmation:{title:'Use Beta model?',description:'Changes only this session.',acknowledgeLabel:'I understand',cancelLabel:'Back',confirmLabel:'Apply model'}}],onSelect:async(option,session)=>{ctx.log('selected:'+session.sessionId+':'+option.payload.model)}}})}}`)
	items := a.slashMenuItems("choose", true)
	if len(items) != 1 {
		t.Fatalf("slash items=%+v", items)
	}
	a.applyComposerTriggerPick(ui.Element{}, &composerTriggerMenu{trigger: '/', items: items, pick: 0, start: 0, end: 7})
	if a.draft != "/choose rest" {
		t.Fatal("popup opening consumed token before selection")
	}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.nativePluginOverlays(c) }, 700, 600)
	view.SetLocale("en-US")
	view.Frame()
	if !view.HasText("Beta model") {
		t.Fatalf("actual overlay missing command popup: %v", view.Texts())
	}
	nativeCommandEvidence(t, view, "01-popup")
	if err := view.Click("Search models"); err != nil {
		t.Fatal(err)
	}
	view.Type("Beta")
	view.Frame()
	if view.HasText("Alpha model") {
		t.Fatalf("search not applied: %v", view.Texts())
	}
	nativeCommandEvidence(t, view, "02-search")
	if err := view.Click("Beta model"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("Use Beta model?") {
		t.Fatalf("confirmation absent: %v", view.Texts())
	}
	nativeCommandEvidence(t, view, "03-confirmation")
	if err := view.Click("I understand"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Apply model"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	nativeCommandEvidence(t, view, "04-settled")
	state, err := runtime.CommandPopup(a.sessionID)
	if err != nil || state.Open || a.draft != " rest" {
		t.Fatalf("selection popup=%+v err=%v draft=%q", state, err, a.draft)
	}
	found := false
	for _, problem := range runtime.Problems() {
		if problem.Code == "plugin_log" && problem.Message == "selected:command-session:beta" {
			found = true
		}
	}
	if !found {
		t.Fatalf("selected option original payload/session lost: %v", runtime.Problems())
	}
}
func TestNativeCommandPopupKeepsNewerDraftAndClosesOnSessionSwitch(t *testing.T) {
	a := &desktop{sessionID: "first", draft: "/choose"}
	runtime := nativeCommandProductRuntime(t, a, `globalThis.__np={apply:function(ctx){ctx.commandUi.register({name:'choose',ui:{kind:'popupSelect',options:async()=>[{id:'one',label:'One'}],onSelect:async()=>{}}})}}`)
	if !a.submitHostCommandLine(ui.Element{}, nil) {
		t.Fatal("command was not intercepted")
	}
	a.draft = "newer draft"
	a.composerDraftDocument()
	if err := runtime.CommandPopupInput("first", "select", 0); err != nil {
		t.Fatal(err)
	}
	if a.draft != "newer draft" {
		t.Fatal("successful selection cleared newer typing")
	}
	a.draft = "/choose"
	if !a.submitHostCommandLine(ui.Element{}, nil) {
		t.Fatal("reopen failed")
	}
	a.sessionID = "second"
	view := ui.NewTester(func(c *ui.Context) { a.nativePluginOverlays(c) }, 700, 500)
	view.Frame()
	state, _ := runtime.CommandPopup("first")
	if state.Open {
		t.Fatal("old session popup remained after navigation")
	}
}
