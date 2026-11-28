package app

import (
	"context"
	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/host/dsh"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNativeWorkspacesInstalledSDKColdHostAndFork(t *testing.T) {
	runtimeRoot := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtimeRoot == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to run the installed SDK/Host consumer")
	}
	node := os.Getenv("DSH_MYGO_NODE_PATH")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Fatal(err)
		}
	}
	var modelRequests atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		var request struct {
			Model  string
			Stream bool
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		modelRequests.Add(1)
		if !request.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, "{\"id\":\"msg_workspace\",\"type\":\"message\",\"role\":\"assistant\",\"model\":%q,\"content\":[{\"type\":\"text\",\"text\":\"Workspace fixture answer.\"}],\"stop_reason\":\"end_turn\",\"usage\":{\"input_tokens\":4,\"output_tokens\":1}}", request.Model)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			data, _ := json.Marshal(fields)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, data)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{"id": "msg_workspace", "type": "message", "role": "assistant", "model": request.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]any{"input_tokens": 4, "output_tokens": 0}}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "Workspace fixture answer."}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]any{"output_tokens": 1}})
		emit("message_stop", map[string]any{})
	}))
	defer model.Close()
	t.Setenv("DEEPSEEK_API_KEY", "workspace-local-model-fixture")
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	root := t.TempDir()
	state := filepath.Join(root, "state")
	store, err := workspace.Open(filepath.Join(state, "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{filepath.Join(root, "waiters"), filepath.Join(root, "consumer")}
	for _, path := range paths {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Add(path); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	a := &desktop{ctx: ctx, store: store, stateDir: state, runtimeDir: runtimeRoot, node: node, projects: store.Snapshot().Projects, permissionMode: "workspace-write", providerEnv: true}
	// Host workers hand their UI mutations back to this test's UI owner, just
	// as the native window uses RunOnMain. An unbuffered request is never left
	// queued after cancellation, and the worker waits for the mutation to finish.
	uiCalls := make(chan func())
	a.runtimeUI = func(fn func()) {
		done := make(chan struct{})
		select {
		case uiCalls <- func() { defer close(done); fn() }:
			<-done
		case <-ctx.Done():
		}
	}
	pumpRuntimeUI := func() {
		for {
			select {
			case fn := <-uiCalls:
				fn()
			default:
				return
			}
		}
	}
	waitRuntime := func(wait func(context.Context) (*dsh.Client, error)) (*dsh.Client, error) {
		type result struct {
			client *dsh.Client
			err    error
		}
		ready := make(chan result, 1)
		go func() { client, err := wait(ctx); ready <- result{client, err} }()
		for {
			select {
			case fn := <-uiCalls:
				fn()
			case r := <-ready:
				return r.client, r.err
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	t.Cleanup(func() {
		cancel()
		a.hostStarts.Wait()
		clients := []*dsh.Client{}
		for _, runtime := range a.runtimes {
			if runtime.client != nil {
				clients = append(clients, runtime.client)
			}
		}
		for _, client := range clients {
			if err := client.Close(); err != nil {
				t.Errorf("close owned Host: %v", err)
			}
		}
	})
	// Both futures are captured before the Host is ready. Cancelling one wait
	// must leave the same native runtime and client available to the other.
	firstWait := a.prepareNativeWorkspaceHost(paths[0])
	secondWait := a.prepareNativeWorkspaceHost(paths[0])
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if _, err := firstWait(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Host waiter=%v", err)
	}
	first, err := waitRuntime(secondWait)
	if err != nil {
		t.Fatalf("uncancelled shared Host waiter: %v", err)
	}
	second, err := waitRuntime(firstWait)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || len(a.runtimes) != 1 {
		t.Fatal("same-path Host waiters did not reuse one client")
	}
	if a.client != nil || a.project.Path != "" || a.sessionID != "" {
		t.Fatal("background Host preparation changed foreground selection")
	}
	encoded, _ := json.Marshal(paths[1])
	script := `(function(){var w,u,ids,status='ready',path=` + string(encoded) + `;function check(ok,message){if(!ok)throw Error(message)}function members(){return w.list.getSnapshot().items.find(function(row){return row.workspaceId===path}).sessionIds}globalThis.__np={apply:function(ctx){w=ctx.workspaces;u=ctx.uiWorkspace},run:async function(){try{if(!ids){ids=await Promise.all([u.connectWorkspace(path),u.connectWorkspace(path)]);check(ids[0]&&ids[0]===ids[1],'cold same-path connection coalescing');check(members().includes(ids[0]),'cold created member');var refused=false;try{await u.forkSession(ids[0],undefined,{allowMigration:false})}catch(e){refused=e.name==='SessionForkError'&&e.sourceSessionId===ids[0]&&e.rpcError&&e.rpcError.code==='session/fork-unavailable'}check(refused,'real empty fork refusal fields');status='SDK source created';return}var callbackId,projected=false;var child=await u.forkSession(ids[0],function(id){callbackId=id;projected=members().includes(id)},{allowMigration:false});check(projected&&callbackId===child,'fork member must precede callback');var other=await u.forkSession(ids[0]);check(other&&other!==child&&members().includes(other),'fork without callback must project member');status='PASS installed SDK cold Host and fork'}catch(e){status='FAIL '+e.stack}},status:function(){return status}}})();`
	_, view := workspaceConsumer(t, a, script)
	if err := view.Click("Run workspace consumer"); err != nil {
		t.Fatal(err)
	}
	awaitView := func(want string) {
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			pumpRuntimeUI()
			view.Frame()
			texts := strings.Join(view.Texts(), "\n")
			if strings.Contains(texts, "FAIL ") {
				t.Fatal(texts)
			}
			if strings.Contains(texts, want) {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("installed consumer did not finish %q: %v; text=%v", want, ctx.Err(), view.Texts())
			case <-ticker.C:
			}
		}
	}
	awaitView("SDK source created")
	owner := a.runtimes[paths[1]].client
	created := a.workspaceSessions[paths[1]]
	if len(created) != 1 {
		t.Fatalf("cold created member count=%d", len(created))
	}
	sourceID := created[0].ID
	connection, err := owner.RetainSession(ctx, sourceID)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if err := owner.Send(ctx, sourceID, "Complete one source turn for the workspace fork test."); err != nil {
		t.Fatal(err)
	}
	completed := false
	for !completed {
		select {
		case fn := <-uiCalls:
			fn()
		case <-ctx.Done():
			t.Fatalf("wait for completed source turn: %v", ctx.Err())
		case event, open := <-connection.Events():
			if !open || event.Type == "error" {
				t.Fatalf("independent source stream failed: open=%v event=%+v", open, event)
			}
			completed = event.Type == "turn/end"
		}
	}
	if err := view.Click("Run workspace consumer"); err != nil {
		t.Fatal(err)
	}
	awaitView("PASS installed SDK cold Host and fork")
	if modelRequests.Load() == 0 {
		t.Fatal("source turn did not reach the local external model fixture")
	}
	if len(a.runtimes) != 2 || a.runtimes[paths[1]] == nil || a.runtimes[paths[1]].client == nil {
		t.Fatal("cold consumer did not install exactly one owned target Host")
	}
	if a.client != nil || a.project.Path != "" || a.sessionID != "" || store.Snapshot().SelectedPath != "" {
		t.Fatal("connect/fork without explicit navigation changed selection")
	}
	if got := len(a.workspaceSessions[paths[1]]); got != 3 {
		t.Fatalf("real created/forked member count=%d", got)
	}
	t.Logf("real SDK: 2 native Hosts, shared waiter identity, cancelled waiter isolation, cold Goja create and 2 durable forks; current selection preserved")
}
