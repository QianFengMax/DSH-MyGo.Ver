package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

func TestInstalledSDKAssistantStreamVisibleBeforeCompletionAndReconnectsInGoja(t *testing.T) {
	runtimeRoot := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtimeRoot == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT for real SDK streaming + Goja integration")
	}
	release := make(chan struct{})
	var releaseOnce sync.Once
	var requestFinished atomic.Bool
	var streamRequests atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		var request struct {
			Model  string
			Stream bool
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if !request.Stream {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "stream-title", "type": "message", "role": "assistant", "model": request.Model, "content": []any{map[string]any{"type": "text", "text": "Local stream fixture"}}, "stop_reason": "end_turn", "usage": map[string]int{"input_tokens": 1, "output_tokens": 1}})
			return
		}
		streamRequests.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			raw, _ := json.Marshal(fields)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{"id": "assistant-stream-real", "type": "message", "role": "assistant", "model": request.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 1, "output_tokens": 0}}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "stream 前缀"}})
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": " + 后缀"}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 2}})
		emit("message_stop", map[string]any{})
		requestFinished.Store(true)
	}))
	defer model.Close()
	defer releaseOnce.Do(func() { close(release) })
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "assistant-local-fixture-not-a-real-key")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	state, cwd := t.TempDir(), t.TempDir()
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: runtimeRoot, StateDir: state, ManagementStateDir: state, WorkingDirectory: cwd, Administration: false, InheritProviderCredentials: true})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	c := newNativeSessionCatalog(ctx, nativeSessionsSDK{client: client}, cwd)
	id, err := c.Create(cwd, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Call(ctx, "session", "selectModel", map[string]any{"sessionId": id, "provider": "deepseek-official", "model": "deepseek-flash"}); err != nil {
		t.Fatal(err)
	}
	// The independent journal is an observer only: it captures actual SDK frames.
	journal, err := client.RetainSession(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	defer journal.Close()
	var auditMu sync.Mutex
	frames := []json.RawMessage{journal.CurrentSnapshot()}
	auditDone := make(chan struct{})
	go func() {
		defer close(auditDone)
		for event := range journal.Events() {
			if len(event.Raw) > 0 {
				auditMu.Lock()
				frames = append(frames, append(json.RawMessage(nil), event.Raw...))
				auditMu.Unlock()
			}
		}
	}()
	guard := rootRetain(t, c, id, "stream-scope-guard", false)
	rootReady(t, guard)
	firstAttemptID := ""
	var settledSnapshot map[string]any
	stopVisible := guard.Events().Subscribe(func(snapshot map[string]any) {
		auditMu.Lock()
		defer auditMu.Unlock()
		chunks := assistantRows(snapshot, "assistant/live-chunk")
		if len(chunks) > 0 && firstAttemptID == "" {
			firstAttemptID, _ = chunks[0]["data"].(map[string]any)["attemptId"].(string)
		}
		if len(chunks) == 0 && len(assistantRows(snapshot, "assistant/message")) == 1 && len(assistantRows(snapshot, "turn/end")) > 0 {
			settledSnapshot = snapshot
		}
	})
	defer stopVisible()
	idJSON, _ := json.Marshal(id)
	firstLogic := fmt.Sprintf(`globalThis.__np={e1:ctx=>ctx.state(0),h1:async function(ctx){let ref,stop;try{
  ref=ctx.sessions.retain(%s,{source:'stream-first',facets:{conversation:true}});
  const binding=await ref.ready,session=binding.session;
  const text=window=>window.entries.filter(row=>row.event.type==='assistant/live-chunk'&&row.event.data.chunk.type==='text-delta').map(row=>row.event.data.chunk.text).join('');
  const prefix=new Promise(resolve=>{stop=binding.eventSource.subscribe(window=>{if(text(window)==='stream 前缀')resolve();});});
  const result=await session.prompt([{type:'text',text:'stream adapter integration'}],'queue');if(!result.ok)throw Error(JSON.stringify(result));
  await prefix;
  const window=binding.eventSource.getSnapshot();
  if(text(window)!=='stream 前缀'||window.entries.some(row=>row.event.type==='assistant/message'))throw Error('prefix was not exclusively live');
  stop();stop=null;ref.release();ref=null;ctx.setState(0,'prefix-before-completion');
 }catch(error){ctx.setState(0,'error:'+String(error&&error.stack||error));}finally{if(stop)stop();if(ref)ref.release();}}};`, idJSON)
	runtime1, view1 := rootSessionRuntime(t, c, firstLogic)
	rootPumpSessionState(t, runtime1, view1, "prefix-before-completion")
	if requestFinished.Load() {
		t.Fatal("Goja saw prefix only after model request completed")
	}
	rootEventually(t, "scope disconnected after Goja reference release", func() bool { return guard.Snapshot()["openState"] == "cold" })
	secondLogic := fmt.Sprintf(`globalThis.__np={e1:ctx=>ctx.state(0),h1:async function(ctx){let ref,stop;try{
  ref=ctx.sessions.retain(%s,{source:'stream-reconnect',facets:{conversation:true}});
  const binding=await ref.ready;
  const text=window=>window.entries.filter(row=>row.event.type==='assistant/live-chunk'&&row.event.data.chunk.type==='text-delta').map(row=>row.event.data.chunk.text).join('');
  const baseline=binding.eventSource.getSnapshot();if(text(baseline)!=='stream 前缀')throw Error('baseline lost prefix '+JSON.stringify(baseline));
  const chunks=baseline.entries.filter(row=>row.type==='transient');if(!chunks.length||chunks.some(row=>!row.event.data.attemptId||!Number.isFinite(row.event.data.turn)||!Number.isFinite(row.event.data.step)))throw Error('baseline attempt metadata');
  const done=new Promise(resolve=>{stop=binding.eventSource.subscribe(window=>{if(window.entries.some(row=>row.event.type==='turn/end'))resolve();});});
  ctx.setState(0,'baseline-restored');await done;
  const window=binding.eventSource.getSnapshot(),messages=window.entries.filter(row=>row.event.type==='assistant/message');
  if(messages.length!==1||messages[0].event.data.message.content.filter(block=>block.type==='text').map(block=>block.text).join('')!=='stream 前缀 + 后缀')throw Error('durable settlement '+JSON.stringify(window));
  if(window.entries.some(row=>row.type==='transient'))throw Error('settled chunks remain');
  const seen=new Set();let seq=-1;for(const row of window.entries){if(!Number.isInteger(row.event.seq)||row.event.seq<=seq||seen.has(row.event.seq))throw Error('durable sequence/dedup');seq=row.event.seq;seen.add(seq);}
  stop();stop=null;ref.release();ref=null;ctx.setState(0,'stream-durable-done');
 }catch(error){ctx.setState(0,'error:'+String(error&&error.stack||error));}finally{if(stop)stop();if(ref)ref.release();}}};`, idJSON)
	runtime2, view2 := rootSessionRuntime(t, c, secondLogic)
	rootPumpSessionState(t, runtime2, view2, "baseline-restored")
	if requestFinished.Load() {
		t.Fatal("baseline recovery waited for request completion")
	}
	scope := guard.(*nativeSessionLease).boundScope()
	scope.mu.Lock()
	owner := scope.conn
	scope.mu.Unlock()
	rawBaseline := owner.CurrentSnapshot()
	if assistantTexts(guard.Events().Snapshot()) != "stream 前缀" {
		t.Fatal("root lost baseline visible in Goja")
	}
	visibleBaseline := guard.Events().Snapshot()
	recoveredAttemptID, _ := assistantRows(visibleBaseline, "assistant/live-chunk")[0]["data"].(map[string]any)["attemptId"].(string)
	auditMu.Lock()
	originalAttemptID := firstAttemptID
	auditMu.Unlock()
	if originalAttemptID == "" || recoveredAttemptID != originalAttemptID {
		t.Fatalf("reconnect reran the model attempt: first=%q recovered=%q", originalAttemptID, recoveredAttemptID)
	}
	releaseOnce.Do(func() { close(release) })
	rootPumpSessionState(t, runtime2, view2, "stream-durable-done")
	if !requestFinished.Load() || streamRequests.Load() < 1 {
		t.Fatalf("model requests=%d, finished=%v", streamRequests.Load(), requestFinished.Load())
	}
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
	rootAwait(t, auditDone, "SDK observer stopped")
	auditMu.Lock()
	captured := append([]json.RawMessage(nil), frames...)
	visibleSettlement := settledSnapshot
	auditMu.Unlock()
	if visibleSettlement == nil {
		t.Fatal("no reconciled durable window was published before Goja released its ref")
	}
	types := map[string]int{}
	for _, raw := range captured {
		var frame struct{ Type string }
		if json.Unmarshal(raw, &frame) == nil {
			types[frame.Type]++
		}
	}
	if types["assistant-stream"] == 0 {
		t.Fatalf("real SDK omitted assistant frames: %v", types)
	}
	evidence := map[string]any{"sessionId": id, "requestCount": streamRequests.Load(), "prefixVisibleBeforeModelCompletion": true, "gojaBaselineRestoredBeforeCompletion": true, "rawReconnectSnapshot": rawBaseline, "visibleReconnectSnapshot": visibleBaseline, "rawSDKFrames": captured, "originalAttemptId": originalAttemptID, "recoveredAttemptId": recoveredAttemptID, "visibleSettledSnapshot": visibleSettlement}
	encoded, _ := json.MarshalIndent(evidence, "", "  ")
	path := filepath.Join(".cache", "session-assistant-stream-evidence.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("real SDK + Goja: prefix visible before blocked SSE completed; reconnect baseline restored; one durable message replaced transient chunks; frame types=%v; evidence=%s", types, path)
}
