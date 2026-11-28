package main

import (
	"bytes"
	"embed"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"context"
	"dsh-mygo/internal/dsh"
	"dsh-mygo/internal/nativeplugin"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	"net/url"
)

//go:embed testdata/sdk
var moduleSDKTestdata embed.FS

const moduleDocument = `{"version":0,"plugin":{"name":"public7-consumer","entry":"logic.js","root":"root"},"components":{"root":{"render":"root","hooks":[]}},"styles":{"page":{"display":"flex","flexDirection":"column","width":700,"height":400}},"nodes":{"root":{"kind":"element","tag":"div","style":"page","children":["run","status"]},"run":{"kind":"element","tag":"button","events":{"onClick":"run"},"children":["label"]},"label":{"kind":"text","value":"Run modules consumer"},"status":{"kind":"text","expr":"status"}}}`

func installNativePluginFixture(t *testing.T, state, name, program string) string {
	t.Helper()
	dir := filepath.Join(nativePluginStateDir(state), name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	document := strings.ReplaceAll(moduleDocument, "public7-consumer", name)
	if err := os.WriteFile(filepath.Join(dir, nativeplugin.IRFileName), []byte(document), 0600); err != nil {
		t.Fatal(err)
	}
	if program != "" {
		if err := os.WriteFile(filepath.Join(dir, nativeplugin.LogicFileName), []byte(program), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
func bootNativePluginFixture(t *testing.T, a *desktop) (*nativeplugin.Runtime, *ui.Tester) {
	t.Helper()
	runtimes, failures, dirs, err := loadNativePluginsIn(a.stateDir, a.nativePluginHostServices())
	if err != nil {
		t.Fatal(err)
	}
	a.adoptNativePlugins(runtimes, failures, dirs, nil, 0)
	t.Cleanup(a.closeNativePlugins)
	for _, runtime := range runtimes {
		if runtime.PluginName() == "public7-consumer" {
			return runtime, ui.NewTester(runtime.View, 700, 400)
		}
	}
	t.Fatal("registered consumer did not load")
	return nil, nil
}
func awaitNativePluginFixture(t *testing.T, view *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		view.Frame()
		text := strings.Join(view.Texts(), "\n")
		if strings.Contains(text, "FAIL ") {
			t.Fatal(text)
		}
		if strings.Contains(text, want) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("waiting for %s: %v", want, view.Texts())
}
func TestModulesRetryPublicCall(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	program := `(function(){var ctx,status='ready',notifications=0;function check(value,message){if(!value)throw Error(message)}globalThis.__np={apply:function(value){ctx=value},run:async function(){try{var e=ctx.modules.entries;var source=e.state;var initial=source.getSnapshot();check(initial===source.getSnapshot(),'unstable snapshot');check(initial.failures.some(function(f){return f.id==='broken'}),'actual failed entry absent');var stop=source.subscribe(function(){notifications++});var p=e.retry();check(p&&typeof p.then==='function'&&typeof p.catch==='function','retry is not Promise');check(await p===undefined,'retry result is not void');var current=source.getSnapshot();check(current.syncing===false&&current.failures.length===0,'retry did not settle real graph '+JSON.stringify(current));check(current!==initial,'snapshot was not published');stop();status='PASS public retry notifications '+notifications}catch(error){status='FAIL '+error.stack}},status:function(){return status}}})();`
	installNativePluginFixture(t, a.stateDir, "public7-consumer", program)
	broken := installNativePluginFixture(t, a.stateDir, "broken", "")
	old := installNativePluginFixture(t, a.stateDir, "removed", "globalThis.__np={};")
	_, view := bootNativePluginFixture(t, a)
	if len(a.nativePlugins.Failures) != 1 {
		t.Fatalf("native initial failures=%v", a.nativePlugins.Failures)
	}
	if err := os.WriteFile(filepath.Join(broken, nativeplugin.LogicFileName), []byte("globalThis.__np={};"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(old); err != nil {
		t.Fatal(err)
	}
	installNativePluginFixture(t, a.stateDir, "new-entry", "globalThis.__np={};")
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, view, "PASS public retry")
	names := map[string]bool{}
	for _, runtime := range a.nativePlugins.Runtimes {
		names[runtime.PluginName()] = true
	}
	if len(names) != 3 || !names["broken"] || !names["new-entry"] || names["removed"] || len(a.nativePlugins.Failures) != 0 {
		t.Fatalf("authoritative native graph=%v failures=%v", names, a.nativePlugins.Failures)
	}
	t.Log("actual registered native failure repaired; added and removed directories reconciled; public Promise settled with consumer-visible state")
}
func TestModulesDismissPublicCall(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	installNativePluginFixture(t, a.stateDir, "public7-consumer", `(function(){var ctx,status='ready';globalThis.__np={apply:function(value){ctx=value},run:function(){try{var e=ctx.modules.entries;if(e.dismissRelease()!==undefined)throw Error('dismiss result is not void');if(typeof e.releaseChange.getSnapshot!=='function'||typeof e.releaseChange.subscribe!=='function')throw Error('release source absent');if(e.releaseChange.getSnapshot()!==undefined)throw Error('boot release announced');status='PASS public dismiss'}catch(error){status='FAIL '+error.stack}},status:function(){return status}}})();`)
	_, view := bootNativePluginFixture(t, a)
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, view, "PASS public dismiss")
}

func installedSDKRoot(t *testing.T) string {
	t.Helper()
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to exercise the installed SDK")
	}
	verifyModuleSDKSourceFixtures(t, root)
	return root
}

func verifyModuleSDKSourceFixtures(t *testing.T, root string) {
	t.Helper()
	fixtures := []struct {
		name string
		path string
	}{
		{"testdata/sdk/dsh-client-modules/lib/index.js", filepath.Join(root, "node_modules", "@deepseek-ai", "dsh-client-modules", "lib", "index.js")},
		{"testdata/sdk/cordis/lib/index.js", filepath.Join(root, "node_modules", "@deepseek-ai", "cordis", "lib", "index.js")},
		{"testdata/sdk/cosmokit/lib/index.js", filepath.Join(root, "node_modules", "@deepseek-ai", "cosmokit", "lib", "index.js")},
	}
	for _, fixture := range fixtures {
		frozen, err := moduleSDKTestdata.ReadFile(fixture.name)
		if err != nil {
			t.Fatal(err)
		}
		installed, err := os.ReadFile(fixture.path)
		if err != nil {
			t.Fatalf("installed SDK source %s: %v", fixture.path, err)
		}
		if !bytes.Equal(installed, frozen) {
			t.Fatalf("installed SDK source differs from frozen fixture %s", fixture.name)
		}
	}
}
func newOwnedModuleHost(t *testing.T, state string) *dsh.Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: installedSDKRoot(t), StateDir: state, ManagementStateDir: state, WorkingDirectory: state, Administration: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}
func TestModulesActualHostHandshake(t *testing.T) {
	client := newOwnedModuleHost(t, t.TempDir())
	release, ok := client.ModuleRelease()
	if !ok || release.Version == "" || release.Commit == nil || *release.Commit == "" {
		t.Fatalf("real official Host registry release missing: %+v %v", release, ok)
	}
	t.Logf("owned installed SDK Host official graph release: version=%s commit=%s", release.Version, *release.Commit)
}

func newRegistryControlledHost(t *testing.T, seedState, version string) *dsh.Client {
	t.Helper()
	state := t.TempDir()
	marker, err := os.ReadFile(filepath.Join(seedState, ".dsh-mygo-owned"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, ".dsh-mygo-owned"), marker, 0600); err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(state, "published-client-modules")
	if err := os.MkdirAll(filepath.Join(fixture, "lib"), 0700); err != nil {
		t.Fatal(err)
	}
	root := installedSDKRoot(t)
	source, err := moduleSDKTestdata.ReadFile("testdata/sdk/dsh-client-modules/lib/index.js")
	if err != nil {
		t.Fatal(err)
	}
	cordis := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(filepath.Join(root, "node_modules", "@deepseek-ai", "cordis", "lib", "index.js"))}).String()
	source = []byte(strings.ReplaceAll(string(source), `"@deepseek-ai/cordis"`, fmt.Sprintf("%q", cordis)))
	if err := os.WriteFile(filepath.Join(fixture, "lib", "index.js"), source, 0600); err != nil {
		t.Fatal(err)
	}
	manifest, _ := json.Marshal(map[string]any{"name": "@deepseek-ai/dsh-client-modules", "version": version, "type": "module"})
	if err := os.WriteFile(filepath.Join(fixture, "package.json"), manifest, 0600); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(seedState, "profiles", "native-desktop", "cordis.patch.yml"))
	if err != nil {
		t.Fatal(err)
	}
	module := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(filepath.Join(fixture, "lib", "index.js"))}).String()
	patch := strings.Replace(string(original), "'@deepseek-ai/dsh-client-modules'", "'"+module+"'", 1)
	if patch == string(original) {
		t.Fatal("production native profile did not register the official Registry through Loader")
	}
	profile := filepath.Join(state, "profiles", "native-desktop")
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "cordis.patch.yml"), []byte(patch), 0600); err != nil {
		t.Fatal(err)
	}
	client := newOwnedModuleHost(t, state)
	release, ok := client.ModuleRelease()
	if !ok || release.Version != version || release.Commit == nil {
		t.Fatalf("actual Registry constructor did not publish controlled release: %+v", release)
	}
	t.Logf("normal Loader activated installed Registry artifact; published release version=%s commit=%s", release.Version, *release.Commit)
	return client
}

func TestModulesRealHostReleaseGate(t *testing.T) {
	seed := t.TempDir()
	hostA := newOwnedModuleHost(t, seed)
	releaseA, ok := hostA.ModuleRelease()
	if !ok || releaseA.Commit == nil {
		t.Fatal("official Host release missing")
	}
	hostB := newRegistryControlledHost(t, seed, "0.2.1-public7-b")
	hostC := newRegistryControlledHost(t, seed, "0.2.1-public7-c")
	hostB2 := newRegistryControlledHost(t, seed, "0.2.1-public7-b")
	a := &desktop{stateDir: t.TempDir()}
	a.admin.client = hostA
	program := `(function(){
 var ctx,status='ready',step=0,notified=0,stateSource,releaseSource;
 function check(value,message){if(!value)throw Error(message)}
 function change(host,previous){
  var e=ctx.modules.entries,c=e.releaseChange.getSnapshot();
  check(c&&c.page.version==='0.2.1-rc.5'&&c.page.commit==='d4db512'&&c.host.version===host&&c.previous.version===previous,'actual Host release payload '+JSON.stringify(c));
  check(c===e.releaseChange.getSnapshot(),'unstable release snapshot');
 }
 globalThis.__np={apply:function(value){ctx=value},run:async function(){try{
  var e=ctx.modules.entries;
  check(typeof e.retry==='function'&&typeof e.dismissRelease==='function','public methods missing');
  if(step===0){
   stateSource=e.state;releaseSource=e.releaseChange;
   check(releaseSource.getSnapshot()===undefined,'boot announced as change');
   releaseSource.subscribe(function(){notified++});
   await e.retry();
   check(e.state.getSnapshot().failures.some(function(f){return f.id==='broken'}),'actual unresolved failure was erased');
   status='PASS stage boot failure retained';
  }else if(step===1){
   change('0.2.1-public7-b','0.2.1-rc.5');
   check(e.dismissRelease()===undefined,'dismiss is not void');
   check(e.releaseChange.getSnapshot()===undefined,'dismiss did not clear announcement');
   await e.retry();check(e.state.getSnapshot().failures.length===1,'foreign release applied repaired plugin');
   status='PASS stage dismissed B paused';
  }else if(step===2){
   check(e.releaseChange.getSnapshot()===undefined,'same release announced after reconnect');
   await Promise.all([e.retry(),e.retry()]);
   check(e.state.getSnapshot().failures.length===1,'dismissal resumed updates');
   status='PASS stage reconnected B still paused';
  }else if(step===3){
   change('0.2.1-public7-c','0.2.1-public7-b');e.dismissRelease();
   await e.retry();check(e.state.getSnapshot().failures.length===1,'C dismissal resumed updates');
   status='PASS stage dismissed C paused';
  }else if(step===4){
   change('0.2.1-public7-b','0.2.1-public7-c');status='PASS stage only current release dismissed';
  }else if(step===5){
   check(e.releaseChange.getSnapshot()===undefined,'return to boot release still announced');
   await e.retry();
   check(e.state.getSnapshot().syncing===false&&e.state.getSnapshot().failures.length===0,'return to boot did not reconcile');
   check(notified>=5,'release changes did not notify consumer');status='PASS stage boot release restored';
  }
  check(stateSource===e.state&&releaseSource===e.releaseChange,'source identity changed');step++;
 }catch(error){status='FAIL '+error.stack}},status:function(){return status}};
})();`
	installNativePluginFixture(t, a.stateDir, "public7-consumer", program)
	broken := installNativePluginFixture(t, a.stateDir, "broken", "")
	consumer, view := bootNativePluginFixture(t, a)
	click := func(want string) {
		t.Helper()
		if err := view.Click("Run modules consumer"); err != nil {
			t.Fatal(err)
		}
		awaitNativePluginFixture(t, view, want)
	}
	click("PASS stage boot failure retained")
	if err := os.WriteFile(filepath.Join(broken, nativeplugin.LogicFileName), []byte("globalThis.__np={};"), 0600); err != nil {
		t.Fatal(err)
	}
	transition := func(client *dsh.Client) { a.admin.client = client; a.syncNativePluginSession(); view.Frame() }
	transition(hostB)
	click("PASS stage dismissed B paused")
	transition(hostB2)
	click("PASS stage reconnected B still paused")
	transition(hostC)
	click("PASS stage dismissed C paused")
	transition(hostB)
	click("PASS stage only current release dismissed")
	if len(a.nativePlugins.Runtimes) != 1 {
		t.Fatal("foreign release changed authoritative native graph")
	}
	transition(hostA)
	click("PASS stage boot release restored")
	if len(a.nativePlugins.Runtimes) != 2 {
		t.Fatal("boot return failed to load actual repaired entry")
	}
	_ = consumer.Close()
	a.nativePlugins.Modules.mu.Lock()
	listeners := len(a.nativePlugins.Modules.listeners[true])
	a.nativePlugins.Modules.mu.Unlock()
	if listeners != 0 {
		t.Fatalf("disposed consumer kept %d observers", listeners)
	}
	reset := &desktop{stateDir: t.TempDir()}
	reset.admin.client = hostB2
	installNativePluginFixture(t, reset.stateDir, "public7-consumer", `(function(){var ctx,status='ready';globalThis.__np={apply:function(value){ctx=value},run:async function(){try{var e=ctx.modules.entries;if(e.releaseChange.getSnapshot()!==undefined)throw Error('new lifetime inherited old gate');await e.retry();if(e.state.getSnapshot().failures.length)throw Error('new lifetime did not reconcile');status='PASS new lifetime release B'}catch(error){status='FAIL '+error.stack}},status:function(){return status}}})();`)
	_, fresh := bootNativePluginFixture(t, reset)
	if err := fresh.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, fresh, "PASS new lifetime release B")
	t.Log("actual owned Host A -> B -> reconnected B -> C -> B -> A; current-only dismissal retained pause; real repaired native plugin loaded only on boot return; new native lifetime bound B; observer disposed")
}

func TestModulesRetrySerializesAndReadsLatestGraph(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	installNativePluginFixture(t, a.stateDir, "public7-consumer", `(function(){var ctx,status='ready';globalThis.__np={apply:function(value){ctx=value},run:async function(){try{var order=[],e=ctx.modules.entries;var first=e.retry().then(function(){order.push('first')});var second=e.retry().then(function(){order.push('second')});await Promise.all([first,second]);if(order.join(',')!=='first,second')throw Error('queue resolved '+order);if(e.state.getSnapshot().syncing||e.state.getSnapshot().failures.length)throw Error('queue did not settle state');status='PASS actual serialized graph'}catch(error){status='FAIL '+error.stack}},status:function(){return status+(ctx&&ctx.modules.entries.state.getSnapshot().syncing?' syncing':' idle')}}})();`)
	broken := installNativePluginFixture(t, a.stateDir, "broken", "")
	_, view := bootNativePluginFixture(t, a)
	service := a.nativePlugins.Modules
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{}, 2)
	var once, unblock sync.Once
	stop := service.subscribe(false, func() {
		service.mu.Lock()
		syncing := service.snapshot.Syncing
		service.mu.Unlock()
		if syncing {
			once.Do(func() { close(started); <-release })
		} else {
			select {
			case finished <- struct{}{}:
			default:
			}
		}
	})
	defer stop()
	defer unblock.Do(func() { close(release) })
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("real retry did not publish syncing")
	}
	view.Frame()
	if !strings.Contains(strings.Join(view.Texts(), " "), "syncing") {
		t.Fatalf("consumer derived loading flag missing: %v", view.Texts())
	}
	select {
	case <-finished:
		t.Fatal("second reconciliation settled while first was still publishing")
	case <-time.After(100 * time.Millisecond):
	}
	if err := os.WriteFile(filepath.Join(broken, nativeplugin.LogicFileName), []byte("globalThis.__np={};"), 0600); err != nil {
		t.Fatal(err)
	}
	installNativePluginFixture(t, a.stateDir, "latest", "globalThis.__np={};")
	unblock.Do(func() { close(release) })
	awaitNativePluginFixture(t, view, "PASS actual serialized graph")
	names := map[string]bool{}
	for _, runtime := range a.nativePlugins.Runtimes {
		names[runtime.PluginName()] = true
	}
	if !names["broken"] || !names["latest"] || len(a.nativePlugins.Failures) > 0 {
		t.Fatalf("retry did not read latest installed graph: %v", names)
	}
	t.Log("two actual public retry Promises serialized, real source exposed syncing, latest registered directory graph loaded, both promises fulfilled void with errors only in state")
}

func TestModulesRetriesRegisteredApplyFailure(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	installNativePluginFixture(t, a.stateDir, "public7-consumer", `(function(){var ctx,status='ready',step=0;globalThis.__np={apply:function(value){ctx=value},run:async function(){try{var e=ctx.modules.entries;await e.retry();var failures=e.state.getSnapshot().failures;if(step===0){if(!failures.some(function(f){return f.id==='apply-failure'&&f.message.indexOf('activation failed')>=0}))throw Error('registered activation error not retained '+JSON.stringify(failures));status='PASS registered apply still failed'}else{if(failures.length||e.state.getSnapshot().syncing)throw Error('registered retry did not settle');status='PASS registered apply recovered'}step++}catch(error){status='FAIL '+error.stack}},status:function(){return status}}})();`)
	failedDir := installNativePluginFixture(t, a.stateDir, "apply-failure", "globalThis.__np={apply:function(){throw Error('activation failed')}};")
	_, view := bootNativePluginFixture(t, a)
	var failed *nativeplugin.Runtime
	for _, runtime := range a.nativePlugins.Runtimes {
		if runtime.PluginName() == "apply-failure" {
			failed = runtime
		}
	}
	if failed == nil || len(failed.Problems()) == 0 {
		t.Fatal("registered real native apply did not fail")
	}
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, view, "PASS registered apply still failed")
	if err := os.WriteFile(filepath.Join(failedDir, nativeplugin.LogicFileName), []byte("globalThis.__np={apply:function(){}};"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, view, "PASS registered apply recovered")
	found := false
	for _, runtime := range a.nativePlugins.Runtimes {
		if runtime == failed {
			found = true
		}
	}
	if !found || len(failed.Problems()) > 0 {
		t.Fatal("retry replaced roster identity or retained recovered activation error")
	}
	t.Log("registered native runtime failed real apply; retry fulfilled with error retained; repaired apply reactivated same runtime and cleared consumer state")
}

func TestModulesGraphFailureRetainsErrorsAndQueueRecovers(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	program := `(function(){var ctx,status='ready',step=0;globalThis.__np={apply:function(value){ctx=value},run:async function(){try{var e=ctx.modules.entries;if(step===0){var rejected=false;await e.retry().catch(function(){rejected=true});var state=e.state.getSnapshot();if(!rejected||state.syncing||!state.failures.some(function(f){return f.id==='graph'})||!state.failures.some(function(f){return f.id==='broken'}))throw Error('graph failure discarded entry errors '+JSON.stringify(state));status='PASS graph error retained'}else{await e.retry();if(e.state.getSnapshot().failures.length||e.state.getSnapshot().syncing)throw Error('failed queue remained poisoned');status='PASS failed queue recovered'}step++}catch(error){status='FAIL '+error.stack}},status:function(){return status}}})();`
	installNativePluginFixture(t, a.stateDir, "public7-consumer", program)
	installNativePluginFixture(t, a.stateDir, "broken", "")
	_, view := bootNativePluginFixture(t, a)
	root := nativePluginStateDir(a.stateDir)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root, []byte("controlled invalid native graph root"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, view, "PASS graph error retained")
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	installNativePluginFixture(t, a.stateDir, "public7-consumer", program)
	installNativePluginFixture(t, a.stateDir, "broken", "globalThis.__np={};")
	if err := view.Click("Run modules consumer"); err != nil {
		t.Fatal(err)
	}
	awaitNativePluginFixture(t, view, "PASS failed queue recovered")
	t.Log("actual graph read failure rejected public operation and retained registered entry errors; next real reconciliation succeeded after root repair")
}
