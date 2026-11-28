package app

import (
	"sync"
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func nativeStoreScopeCounter(t *testing.T) (*nativeplugin.Runtime, *ui.Tester) {
	t.Helper()
	document := `{
 "version":0,"plugin":{"name":"fixture/scope-store","entry":"logic.js","root":"button"},
 "components":{"counter":{"render":"button","hooks":[]}},
 "styles":{"button":{"width":240,"height":32}},
 "nodes":{"button":{"kind":"element","tag":"button","style":"button","events":{"onClick":"increment"},"children":["text"]},"text":{"kind":"text","expr":"text"}}
 }`
	source := `globalThis.__np={
 apply:function(ctx){ctx.slots.register({name:'conversation.session.panel.section',store:function(){return ctx.defineStore({name:'counter',init:{count:0},actions:{increment:'write'}})}},'counter')},
 write:function(ctx){ctx.props.draft.count++;return ctx.props.draft},
 count:function(ctx){return ctx.props.state.count},
 text:function(ctx){return 'scope count: '+ctx.props.useStore('count')},
 increment:function(ctx){ctx.props.actions.increment()}
 };`
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{})
	runtime.SetSession("s1")
	view := ui.NewTester(func(c *ui.Context) { runtime.RenderSlot(c, "conversation.session.panel.section", nil) }, 400, 180)
	return runtime, view
}

func incrementNativeScopeStore(t *testing.T, view *ui.Tester, label string) {
	t.Helper()
	rect, ok := view.Find(label)
	if !ok {
		t.Fatalf("missing %q; texts=%v", label, view.Texts())
	}
	view.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	view.Frame()
}

func TestNativeStoreScopeReplacementIgnoresLateDispose(t *testing.T) {
	catalog := rootCatalog(t, nil)
	a := &desktop{sessionCatalog: catalog}
	runtime, view := nativeStoreScopeCounter(t)
	a.nativePlugins.Runtimes = []*nativeplugin.Runtime{runtime}
	a.installNativeSessionStoreScopes(catalog)
	closed := make(chan *nativeSessionScope, 4)
	catalog.mu.Lock()
	onClosed := catalog.scopeClosed
	catalog.scopeClosed = func(scope *nativeSessionScope) { onClosed(scope); closed <- scope }
	catalog.mu.Unlock()
	first := rootRetain(t, catalog, "s1", "old-scope", false)
	rootReady(t, first)
	catalog.mu.Lock()
	old := catalog.scopes["s1"]
	catalog.mu.Unlock()
	incrementNativeScopeStore(t, view, "scope count: 0")
	if !view.HasText("scope count: 1") {
		t.Fatalf("initial write failed: %v", view.Texts())
	}
	// A real feed keeps the retired generation's final lifecycle delivery pending.
	end := old.beginFeed()
	var once sync.Once
	unblock := func() { once.Do(end) }
	defer unblock()
	first.Release()
	second := rootRetain(t, catalog, "s1", "replacement", false)
	rootReady(t, second)
	catalog.mu.Lock()
	current := catalog.scopes["s1"]
	catalog.mu.Unlock()
	if current == old || current.storeGeneration == old.storeGeneration {
		t.Fatal("same Session reused the retired Context generation")
	}
	view.Frame()
	if !view.HasText("scope count: 0") {
		t.Fatalf("new Context inherited old memory: %v", view.Texts())
	}
	incrementNativeScopeStore(t, view, "scope count: 0")
	unblock()
	select {
	case scope := <-closed:
		if scope != old {
			t.Fatal("unexpected scope disposed first")
		}
	case <-catalog.ctx.Done():
		t.Fatal("catalog closed while waiting for old scope")
	}
	view.Frame()
	if !view.HasText("scope count: 1") {
		t.Fatalf("late old Dispose cleared replacement memory: %v", view.Texts())
	}
	second.Release()
	select {
	case scope := <-closed:
		if scope != current {
			t.Fatal("replacement scope did not dispose")
		}
	case <-catalog.ctx.Done():
		t.Fatal("catalog closed while waiting for replacement")
	}
	view.Frame()
	if !view.HasText("scope count: 0") {
		t.Fatalf("current scope Dispose left memory alive: %v", view.Texts())
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeStoreScopeBindsRuntimeLoadedAfterRetain(t *testing.T) {
	catalog := rootCatalog(t, nil)
	a := &desktop{sessionCatalog: catalog}
	a.installNativeSessionStoreScopes(catalog)
	lease := rootRetain(t, catalog, "s1", "retained-before-plugin", false)
	rootReady(t, lease)
	runtime, view := nativeStoreScopeCounter(t)
	a.nativePlugins.Runtimes = []*nativeplugin.Runtime{runtime}
	a.bindNativePluginStoreScopes(runtime)
	incrementNativeScopeStore(t, view, "scope count: 0")
	a.bindNativePluginStoreScopes(runtime)
	view.Frame()
	if !view.HasText("scope count: 1") {
		t.Fatalf("same-generation binding reset memory: %v", view.Texts())
	}
	closed := make(chan struct{})
	catalog.mu.Lock()
	onClosed := catalog.scopeClosed
	catalog.scopeClosed = func(scope *nativeSessionScope) { onClosed(scope); close(closed) }
	catalog.mu.Unlock()
	lease.Release()
	rootAwait(t, closed, "retained scope store cleanup")
	view.Frame()
	if !view.HasText("scope count: 0") {
		t.Fatalf("late-loaded runtime missed scope disposal: %v", view.Texts())
	}
}
