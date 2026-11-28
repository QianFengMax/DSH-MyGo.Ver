package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func workspaceConsumer(t *testing.T, a *desktop, script string) (*nativeplugin.Runtime, *ui.Tester) {
	t.Helper()
	document := `{"version":0,"plugin":{"name":"workspace-public-consumer","entry":"logic.js","root":"root"},"components":{"root":{"render":"root","hooks":[]}},"styles":{"page":{"display":"flex","flexDirection":"column","width":700,"height":400}},"nodes":{"root":{"kind":"element","tag":"div","style":"page","children":["run","status"]},"run":{"kind":"element","tag":"button","events":{"onClick":"run"},"children":["label"]},"label":{"kind":"text","value":"Run workspace consumer"},"status":{"kind":"text","expr":"status"}}}`
	runtime := nativeContributionRuntime(t, document, script, nativeplugin.Options{Services: map[string]any{"workspaces": a.nativeWorkspacesFace(), "uiWorkspace": a.nativeUiWorkspaceFace()}})
	return runtime, ui.NewTester(runtime.View, 700, 400)
}
func workspaceAwait(t *testing.T, view *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		view.Frame()
		for _, text := range view.Texts() {
			if strings.HasPrefix(text, "FAIL ") {
				t.Fatalf("real Goja consumer: %s", text)
			}
		}
		if view.HasText(want) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("waiting for %q: %v", want, view.Texts())
}
func TestNativeWorkspacesGojaConsumerPersistsAndPublishes(t *testing.T) {
	root := t.TempDir()
	one := filepath.Join(root, "one")
	two := filepath.Join(root, "two")
	for _, path := range []string{one, two} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	store, err := workspace.Open(filepath.Join(root, "state", "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := store.Select(one)
	if err != nil {
		t.Fatal(err)
	}
	a := &desktop{stateDir: filepath.Join(root, "state"), store: store, projects: store.Snapshot().Projects, project: project, sessionID: "s-one", sessions: []dsh.Session{{ID: "s-one", CWD: one, Blank: true}, {ID: "running", CWD: one, State: "running"}}}
	paths, _ := json.Marshal([]string{one, two, root})
	script := `(function(){var w,u,status='ready',calls=0,released=0,stopAccess=null,paths=` + string(paths) + `;function check(ok,why){if(!ok)throw Error(why)}globalThis.__np={apply:function(ctx){w=ctx.workspaces;u=ctx.uiWorkspace;w.list.subscribe(function(){calls++})},run:async function(){try{
 var original=w.list.getSnapshot();check(original===w.list.getSnapshot(),'snapshot identity');check(original.phase==='ready'&&original.items[0].sessionIds.includes('s-one'),'real membership');
 var invalid=false;try{await w.create({path:''})}catch(e){invalid=e.name==='WorkspaceCreateError'&&e.rpcError.code==='workspace/invalid-path'}check(invalid,'empty path refusal');var created=await w.create({path:paths[1]});var guarded=0;stopAccess=u.whenAccess(created.workspaceId,'workspace/follow',function(){guarded++;return function(){released++}});check(guarded===1,'access effect installed');check(created.path===paths[1]&&created.workspaceId===paths[1],'create WorkspaceView');await w.rename(created.workspaceId,'Renamed');check(w.list.getSnapshot()!==original,'published snapshot identity');
 await w.insertBefore(paths[1],paths[0]);check(w.list.getSnapshot().items[0].title==='Renamed','manual workspace order');
 await u.pinSession('s-one');check(w.list.getSnapshot().pinnedSessionIds[0]==='s-one','native pin set');await u.unpinSession('s-one');
 var refused=false;try{await u.archiveSession('running')}catch(e){refused=e.name==='WorkspaceArchiveError'&&e.rpcError&&e.rpcError.code==='workspace/session-active';if(!refused)throw Error('active failure shape '+e.name+' '+JSON.stringify(e)+' value '+JSON.stringify(e.value))}check(refused,'structured active refusal');
 await u.archiveSession('s-one');check(w.list.getSnapshot().archivedSessionIds.includes('s-one'),'native archive set');await u.unarchiveSession('s-one');
 var directory=await u.createDirectory(paths[2],'Created Folder');var listing=await u.listDirectory(paths[2]);check(listing.entries.some(function(e){return e.path===directory&&e.name==='Created Folder'}),'real filesystem directory');check(listing.crumbs[listing.crumbs.length-1].path===paths[2],'breadcrumb ancestry');
 var exists=false;try{await u.createDirectory(paths[2],'Created Folder')}catch(e){exists=e.name==='DirectoryBrowseError'&&e.rpcError.code==='directory-picker/exists'}check(exists,'structured directory failure');
 var traversal=false;try{await u.createDirectory(paths[2],'../escape')}catch(e){traversal=e.rpcError.code==='directory-picker/create-failed'}check(traversal,'single-segment creation');
 await w.delete(paths[1]);check(w.list.getSnapshot().items.length===1,'delete registry only');check(await w.initializeDefault()===undefined,'ineligible default initialization');status='PASS workspace roundtrip';
 }catch(e){status='FAIL '+e.stack}},status:function(){if(status==='PASS workspace roundtrip'){if(released!==1)return 'awaiting access cleanup';if(stopAccess){stopAccess();stopAccess=null;if(released!==1)return 'FAIL access cleanup idempotent'}}return status+' notifications '+calls}}})();`
	runtime, view := workspaceConsumer(t, a, script)
	if err := view.Click("Run workspace consumer"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		view.Frame()
		texts := strings.Join(view.Texts(), "\n")
		if strings.Contains(texts, "FAIL ") {
			t.Fatal(texts)
		}
		if strings.Contains(texts, "PASS workspace roundtrip") {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !strings.Contains(strings.Join(view.Texts(), "\n"), "PASS workspace roundtrip") {
		t.Fatal(view.Texts())
	}
	if a.sessionID != "" {
		t.Fatal("ui archive did not clear current selection")
	}
	if _, err := os.Stat(two); err != nil {
		t.Fatal("deleting a workspace registration deleted files", err)
	}
	restarted, err := workspace.Open(filepath.Join(root, "state", "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(restarted.Snapshot().Projects) != 1 || restarted.Snapshot().SelectedPath != one {
		t.Fatal("workspace mutations changed durable selection", restarted.Snapshot())
	}
	a.nativeWorkspaces.mu.Lock()
	listeners := len(a.nativeWorkspaces.listeners)
	a.nativeWorkspaces.mu.Unlock()
	if listeners != 1 {
		t.Fatalf("subscriptions=%d", listeners)
	}
	runtime.Close()
	a.nativeWorkspaces.mu.Lock()
	listeners = len(a.nativeWorkspaces.listeners)
	a.nativeWorkspaces.mu.Unlock()
	if listeners != 0 {
		t.Fatalf("unloaded consumer kept %d subscriptions", listeners)
	}
}

func TestNativeWorkspacesExternalNativeMutationAndDirectoryCancellation(t *testing.T) {
	root := t.TempDir()
	store, err := workspace.Open(filepath.Join(root, "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := &desktop{store: store}
	script := `(function(){var w,u,status='ready',count=0;globalThis.__np={apply:function(ctx){w=ctx.workspaces;u=ctx.uiWorkspace;w.list.subscribe(function(){count++})},run:async function(){try{await u.listDirectory(undefined,{aborted:true});status='FAIL cancelled scan resolved'}catch(e){status='cancelled'}},status:function(){return status+' rows '+w.list.getSnapshot().items.length+' notifications '+count}}})();`
	_, view := workspaceConsumer(t, a, script)
	if _, err := store.Add(root); err != nil {
		t.Fatal(err)
	}
	a.refreshNativeWorkspaces()
	workspaceAwait(t, view, "ready rows 1 notifications 1")
	if err := view.Click("Run workspace consumer"); err != nil {
		t.Fatal(err)
	}
	workspaceAwait(t, view, "cancelled rows 1 notifications 1")
}

func TestNativeWorkspacesConnectCoalescesAndKeepsCapturedOwner(t *testing.T) {
	root := t.TempDir()
	one := filepath.Join(root, "one")
	two := filepath.Join(root, "two")
	for _, dir := range []string{one, two} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	store, err := workspace.Open(filepath.Join(root, "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	p1, err := store.Select(one)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := store.Add(two)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan string, 1)
	finish := make(chan struct{})
	var release sync.Once
	defer release.Do(func() { close(finish) })
	var requests atomic.Int32
	backend := &rootSessionBackend{create: func(ctx context.Context, cwd, preset string) (string, error) {
		requests.Add(1)
		started <- cwd + "|" + preset
		select {
		case <-finish:
			return "created-in-one", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}}
	a := &desktop{ctx: context.Background(), store: store, stateDir: root, project: p1, projects: store.Snapshot().Projects}
	a.sessionCatalog = newNativeSessionCatalog(a.ctx, backend, one)
	encoded, _ := json.Marshal(one)
	script := `(function(){var u,status='ready';globalThis.__np={apply:function(ctx){u=ctx.uiWorkspace},run:async function(){try{var ids=await Promise.all([u.connectWorkspace(` + string(encoded) + `,{agentPreset:'cordis'}),u.connectWorkspace(` + string(encoded) + `,{agentPreset:'cordis'})]);if(ids[0]!=='created-in-one'||ids[1]!==ids[0])throw Error('connection receipt '+JSON.stringify(ids));status='PASS coalesced owner'}catch(e){status='FAIL '+e.stack}},status:function(){return status}}})();`
	_, view := workspaceConsumer(t, a, script)
	if err := view.Click("Run workspace consumer"); err != nil {
		t.Fatal(err)
	}
	select {
	case request := <-started:
		if request != one+"|cordis" {
			t.Fatalf("captured request=%q", request)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Host request never started")
	}
	// A different foreground selection and backend must not retarget this request
	// or replace the new selection's Session membership when it settles.
	a.project = p2
	a.sessions = []dsh.Session{{ID: "stay-in-two", CWD: two}}
	a.sessionID = "stay-in-two"
	a.sessionCatalog.mu.Lock()
	a.sessionCatalog.cwd = two
	a.sessionCatalog.backend = &rootSessionBackend{create: func(context.Context, string, string) (string, error) {
		t.Error("operation retargeted new Host")
		return "wrong", nil
	}}
	a.sessionCatalog.mu.Unlock()
	release.Do(func() { close(finish) })
	workspaceAwait(t, view, "PASS coalesced owner")
	if requests.Load() != 1 {
		t.Fatalf("concurrent same-workspace/preset requests=%d", requests.Load())
	}
	if a.sessionID != "stay-in-two" || len(a.sessions) != 1 || a.sessions[0].ID != "stay-in-two" {
		t.Fatal("late connection altered foreground selection")
	}
	rows := a.workspaceSessions[one]
	if len(rows) != 1 || rows[0].ID != "created-in-one" || rows[0].CWD != one {
		t.Fatalf("captured owner membership=%+v", rows)
	}
	a.nativeWorkspaces.mu.Lock()
	pending := len(a.nativeWorkspaces.connecting)
	a.nativeWorkspaces.mu.Unlock()
	if pending != 0 {
		t.Fatalf("settled connection attempts retained=%d", pending)
	}
}

func TestNativeWorkspacesForkPublishesBeforeCallbackAndKeepsFocus(t *testing.T) {
	root := t.TempDir()
	store, err := workspace.Open(filepath.Join(root, "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := store.Select(root)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	backend := &rootSessionBackend{fork: func(ctx context.Context, id string, seq int64) (string, error) {
		if id != "source" || seq != 0 {
			t.Errorf("captured fork request id=%q seq=%d", id, seq)
		}
		return fmt.Sprintf("child-%d", calls.Add(1)), nil
	}}
	a := &desktop{ctx: context.Background(), store: store, stateDir: root, project: project, projects: store.Snapshot().Projects, sessionID: "source", sessions: []dsh.Session{{ID: "source", CWD: root, State: "idle"}}}
	a.sessionCatalog = newNativeSessionCatalog(a.ctx, backend, root)
	script := `(function(){var w,u,status='ready';globalThis.__np={apply:function(ctx){w=ctx.workspaces;u=ctx.uiWorkspace},run:async function(){try{var seen=false,callbackId;var first=u.forkSession('source',function(id){callbackId=id;seen=w.list.getSnapshot().items[0].sessionIds.includes(id)},{allowMigration:false});var second=u.forkSession('source');var ids=await Promise.all([first,second]);if(!seen||callbackId!==ids[0]||ids[0]===ids[1])throw Error('callback before projected member '+JSON.stringify(ids)+' seen '+seen);if(!ids.every(function(id){return w.list.getSnapshot().items[0].sessionIds.includes(id)}))throw Error('missing fork membership');status='PASS fork publication'}catch(e){status='FAIL '+e.stack}},status:function(){return status}}})();`
	_, view := workspaceConsumer(t, a, script)
	if err := view.Click("Run workspace consumer"); err != nil {
		t.Fatal(err)
	}
	workspaceAwait(t, view, "PASS fork publication")
	if calls.Load() != 2 {
		t.Fatalf("Host forks=%d", calls.Load())
	}
	if a.sessionID != "source" {
		t.Fatalf("fork without callback changed current Session to %q", a.sessionID)
	}
	if len(a.sessions) != 3 {
		t.Fatalf("native member count=%d", len(a.sessions))
	}
}
