package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

func TestNativeAssistantDuplicatePendingSettlementRecoversFromHostSnapshot(t *testing.T) {
	first := rootConnection(assistantSnapshot(0, 0, 0, nil))
	var snapshot map[string]any
	_ = json.Unmarshal(assistantSnapshot(0, 0, 3, nil), &snapshot)
	snapshot["records"] = []json.RawMessage{assistantEvent(0, "user/message", 1, 1, nil), assistantEvent(1, "assistant/message", 1, 1, map[string]any{"message": map[string]any{"content": []any{map[string]any{"type": "text", "text": "host settlement"}}}})}
	second := rootConnection(assistantWire(snapshot))
	var connections atomic.Int32
	catalog := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) {
		if connections.Add(1) == 1 {
			return first, nil
		}
		return second, nil
	}})
	lease := rootRetain(t, catalog, "s1", "duplicate-settlement", true, "conversation")
	rootReady(t, lease)
	scope := lease.(*nativeSessionLease).boundScope()
	scope.applyFrameFrom(first, assistantStreamWireFrame("start", "a", 1, map[string]any{"turn": 1, "step": 1, "startedAfterSeq": 0}))
	scope.applyFrameFrom(first, assistantStreamWireFrame("chunk", "a", 2, map[string]any{"index": 0, "time": 1, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": "partial"}}))
	settlement := assistantEvent(1, "assistant/message", 1, 1, nil)
	scope.applyFrameFrom(first, settlement)
	if len(assistantRows(lease.Events().Snapshot(), "assistant/message")) != 0 {
		t.Fatal("pending settlement published before stream end")
	}
	scope.applyFrameFrom(first, settlement)
	rootEventually(t, "duplicate pending settlement replaces uncertain stream with host snapshot", func() bool {
		return connections.Load() == 2 && lease.Snapshot()["openState"] == "open" && len(assistantRows(lease.Events().Snapshot(), "assistant/message")) == 1 && len(assistantRows(lease.Events().Snapshot(), "assistant/live-chunk")) == 0
	})
	before := lease.Events().Snapshot()["revision"]
	scope.applyFrameFrom(first, assistantStreamWireFrame("end", "a", 3, map[string]any{"index": 1, "outcome": map[string]any{"kind": "committed", "eventType": "assistant/message", "seq": 1}}))
	if lease.Events().Snapshot()["revision"] != before {
		t.Fatal("retired connection settled into replacement snapshot")
	}
}

// Only the model transport is local. Child creation, ownership, continuation,
// cancellation, compact recovery and Goja publication use the installed SDK.
func TestInstalledSDKAssistantChildFollowupRecoveryAndInterruptInGoja(t *testing.T) {
	runtimeRoot := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtimeRoot == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT for real child assistant integration")
	}
	const spawn = "assistant-followup-spawn-child"
	const initial = "assistant-followup-child-initial"
	const continuation = "assistant-followup-child-continue"
	const halt = "assistant-followup-child-interrupt"
	const resume = "assistant-followup-child-after-interrupt"
	const prefix = "child continuation 前缀"
	const suffix = " + 后缀"
	const interruptedText = "child interrupted prefix"
	release := make(chan struct{})
	var releaseOnce sync.Once
	var continuationRequests, interruptRequests, resumeRequests atomic.Int32
	var historyReachedModel, interruptedAtModel atomic.Bool
	var requestMu sync.Mutex
	requestKinds := []string{}
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		var request struct {
			Model    string
			Stream   bool
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
			Tools []struct{ Name string }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Messages) == 0 {
			http.Error(w, "missing model messages", 400)
			return
		}
		if !request.Stream {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "child-title", "type": "message", "role": "assistant", "model": request.Model, "content": []any{map[string]any{"type": "text", "text": "Child assistant fixture"}}, "stop_reason": "end_turn", "usage": map[string]int{"input_tokens": 1, "output_tokens": 1}})
			return
		}
		last := string(request.Messages[len(request.Messages)-1].Content)
		kind := "other"
		switch {
		case strings.Contains(last, "Generate the session title"):
			kind = "title"
		case strings.Contains(last, spawn) && !strings.Contains(last, "tool_result"):
			kind = "spawn"
		case strings.Contains(last, continuation):
			kind = "continuation"
		case strings.Contains(last, halt):
			kind = "interrupt"
		case strings.Contains(last, resume):
			kind = "resume"
		case strings.Contains(last, initial):
			kind = "initial"
		}
		requestMu.Lock()
		requestKinds = append(requestKinds, kind)
		requestMu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, data map[string]any) {
			data["type"] = kind
			raw, _ := json.Marshal(data)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{"id": "child-followup-" + kind, "type": "message", "role": "assistant", "model": request.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 4, "output_tokens": 0}}})
		stop := "end_turn"
		if kind == "spawn" {
			found := false
			for _, tool := range request.Tools {
				found = found || tool.Name == "spawn_teammate"
			}
			if !found {
				t.Error("installed composition omitted spawn_teammate")
			}
			stop = "tool_use"
			emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "tool_use", "id": "toolu_assistant_child", "name": "spawn_teammate", "input": map[string]any{}}})
			args, _ := json.Marshal(map[string]string{"name": "assistant-child", "description": "Local assistant stream fixture", "prompt": initial, "context": "fresh"})
			emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "input_json_delta", "partial_json": string(args)}})
		} else {
			text := "parent fixture settled"
			switch kind {
			case "initial":
				text = "child initial history"
			case "continuation":
				continuationRequests.Add(1)
				text = prefix
				raw, _ := json.Marshal(request.Messages)
				historyReachedModel.Store(strings.Contains(string(raw), "child initial history"))
			case "interrupt":
				interruptRequests.Add(1)
				text = interruptedText
			case "resume":
				resumeRequests.Add(1)
				text = "child resumed after interrupt"
			}
			emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
			emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": text}})
			if kind == "continuation" {
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
				emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": suffix}})
			}
			if kind == "interrupt" {
				select {
				case <-r.Context().Done():
					interruptedAtModel.Store(true)
				case <-time.After(30 * time.Second):
					t.Error("official child cancel did not close the model request")
				}
				return
			}
		}
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": stop, "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 8}})
		emit("message_stop", map[string]any{})
	}))
	defer model.Close()
	defer releaseOnce.Do(func() { close(release) })
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "assistant-followup-local-not-a-real-key")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	state, cwd := t.TempDir(), t.TempDir()
	config := dsh.Config{RuntimeRoot: runtimeRoot, StateDir: state, ManagementStateDir: state, WorkingDirectory: cwd, Administration: false, InheritProviderCredentials: true}
	client, err := dsh.New(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	catalog := newNativeSessionCatalog(ctx, nativeSessionsSDK{client: client}, cwd)
	parentID, err := catalog.Create(cwd, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Call(ctx, "session", "selectModel", map[string]any{"sessionId": parentID, "provider": "deepseek-official", "model": "deepseek-flash"}); err != nil {
		t.Fatal(err)
	}
	parent := rootRetain(t, catalog, parentID, "child-parent-observer", true, "conversation")
	rootReady(t, parent)
	if err := client.Send(ctx, parentID, spawn); err != nil {
		t.Fatal(err)
	}
	childID := ""
	assistantFollowupEventually(t, "official child team projection", func() bool {
		team, _ := parent.(*nativeSessionLease).boundScope().projections.Values()["agentTeam"].(map[string]any)
		members, _ := team["members"].([]any)
		for _, value := range members {
			member, _ := value.(map[string]any)
			if member["name"] == "assistant-child" && member["role"] == "teammate" && member["phase"] == "active" {
				childID, _ = member["id"].(string)
			}
		}
		return childID != ""
	})
	child, err := client.OpenSubagent(ctx, parentID, childID, cwd)
	if err != nil || child.ID != childID {
		t.Fatalf("open real child: id=%q err=%v", child.ID, err)
	}
	initialLease := rootRetain(t, catalog, childID, "child-initial-observer", true, "conversation")
	rootReady(t, initialLease)
	assistantFollowupEventually(t, "child initial message committed before SDK restart", func() bool {
		window := initialLease.Events().Snapshot()
		for _, event := range assistantRows(window, "assistant/message") {
			data, _ := event["data"].(map[string]any)
			message, _ := data["message"].(map[string]any)
			blocks, _ := message["content"].([]any)
			for _, value := range blocks {
				block, _ := value.(map[string]any)
				if block["type"] == "text" && block["text"] == "child initial history" && len(assistantRows(window, "turn/end")) > 0 {
					return true
				}
			}
		}
		return false
	})
	initialLease.Release()
	parent.Release()
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	client, err = dsh.New(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	child, err = client.OpenSubagent(ctx, parentID, childID, cwd)
	if err != nil || child.ID != childID {
		t.Fatalf("restore persisted child after SDK restart: id=%q err=%v", child.ID, err)
	}
	catalog = newNativeSessionCatalog(ctx, nativeSessionsSDK{client: client}, cwd)
	journal, err := client.RetainSession(ctx, childID)
	if err != nil {
		t.Fatal(err)
	}
	defer journal.Close()
	var auditMu sync.Mutex
	rawFrames := []json.RawMessage{journal.CurrentSnapshot()}
	auditDone := make(chan struct{})
	go func() {
		defer close(auditDone)
		for frame := range journal.Events() {
			if len(frame.Raw) > 0 {
				auditMu.Lock()
				rawFrames = append(rawFrames, append(json.RawMessage(nil), frame.Raw...))
				auditMu.Unlock()
			}
		}
	}()
	guard := rootRetain(t, catalog, childID, "child-scope-guard", false)
	rootReady(t, guard)
	var firstAttempt string
	var nonAtomicInterrupt atomic.Bool
	var interruptedVisible, finalVisible map[string]any
	stopAudit := guard.Events().Subscribe(func(snapshot map[string]any) {
		auditMu.Lock()
		defer auditMu.Unlock()
		if firstAttempt == "" && assistantTexts(snapshot) == prefix {
			chunks := assistantRows(snapshot, "assistant/live-chunk")
			firstAttempt, _ = chunks[0]["data"].(map[string]any)["attemptId"].(string)
		}
		for _, event := range assistantRows(snapshot, "assistant/message") {
			data, _ := event["data"].(map[string]any)
			if data["interrupted"] == true {
				for _, chunk := range assistantRows(snapshot, "assistant/live-chunk") {
					live := chunk["data"].(map[string]any)
					if live["turn"] == data["turn"] && live["step"] == data["step"] {
						nonAtomicInterrupt.Store(true)
					}
				}
				if interruptedVisible == nil && len(assistantRows(snapshot, "assistant/live-chunk")) == 0 {
					interruptedVisible = snapshot
				}
			}
		}
		if len(assistantRows(snapshot, "turn/end")) >= 4 && len(assistantRows(snapshot, "assistant/live-chunk")) == 0 {
			finalVisible = snapshot
		}
	})
	defer stopAudit()
	defer func() {
		if !t.Failed() {
			return
		}
		auditMu.Lock()
		captured := append([]json.RawMessage(nil), rawFrames...)
		auditMu.Unlock()
		requestMu.Lock()
		kinds := append([]string(nil), requestKinds...)
		requestMu.Unlock()
		encoded, _ := json.MarshalIndent(map[string]any{"parentSessionId": parentID, "childSessionId": childID, "requestKinds": kinds, "rawSDKFrames": captured, "visibleSnapshot": guard.Events().Snapshot(), "scopeSnapshot": guard.Snapshot()}, "", "  ")
		path := filepath.Join(".cache", "session-assistant-followup-failure.json")
		if err := os.WriteFile(path, encoded, 0600); err != nil {
			t.Logf("write child failure evidence: %v", err)
		}
	}()
	childJSON, _ := json.Marshal(childID)
	firstLogic := fmt.Sprintf(`globalThis.__np={e1:ctx=>ctx.state(0),h1:async function(ctx){let ref,off;try{
  ref=ctx.sessions.retain(%s,{source:'child-first',facets:{conversation:true}});const binding=await ref.ready;
  const text=w=>w.entries.filter(r=>r.event.type==='assistant/live-chunk'&&r.event.data.chunk.type==='text-delta').map(r=>r.event.data.chunk.text).join('');
  const visible=new Promise(resolve=>{off=binding.eventSource.subscribe(w=>{if(text(w)==='child continuation 前缀')resolve();});});
  const result=await binding.session.prompt([{type:'text',text:'assistant-followup-child-continue'}],'queue');if(!result.ok)throw Error(JSON.stringify(result));await visible;
  off();off=null;ref.release();ref=null;ctx.setState(0,'child-prefix-visible');
 }catch(e){ctx.setState(0,'error:'+String(e&&e.stack||e));}finally{if(off)off();if(ref)ref.release();}}};`, childJSON)
	runtime1, view1 := rootSessionRuntime(t, catalog, firstLogic)
	rootPumpSessionState(t, runtime1, view1, "child-prefix-visible")
	rootEventually(t, "child detached while model request remains open", func() bool { return guard.Snapshot()["openState"] == "cold" })
	secondLogic := fmt.Sprintf(`globalThis.__np={e1:ctx=>ctx.state(0),h1:async function(ctx){let ref,off;try{
  ref=ctx.sessions.retain(%s,{source:'child-recovered',facets:{conversation:true}});const binding=await ref.ready,source=binding.eventSource,session=binding.session;
  const text=w=>w.entries.filter(r=>r.event.type==='assistant/live-chunk'&&r.event.data.chunk.type==='text-delta').map(r=>r.event.data.chunk.text).join('');
  const messages=w=>w.entries.filter(r=>r.event.type==='assistant/message');
  const body=r=>(r.event.data.message.content||[]).filter(b=>b.type==='text').map(b=>b.text).join('');
  const count=(w,type)=>w.entries.filter(r=>r.event.type===type).length;
  const wait=predicate=>new Promise(resolve=>{const check=w=>{if(predicate(w)){if(off)off();off=null;resolve(w);}};off=source.subscribe(check);check(source.getSnapshot());});
  const baseline=source.getSnapshot();if(text(baseline)!=='child continuation 前缀'||!messages(baseline).some(r=>body(r)==='child initial history'))throw Error('child baseline/history '+JSON.stringify(baseline));
  ctx.setState(0,'child-baseline-restored');
  let window=await wait(w=>messages(w).some(r=>body(r)==='child continuation 前缀 + 后缀')&&count(w,'turn/end')>=2&&!count(w,'assistant/live-chunk'));
  if(messages(window).filter(r=>body(r)==='child continuation 前缀 + 后缀').length!==1)throw Error('duplicate child continuation');
  let result=await session.prompt([{type:'text',text:'assistant-followup-child-interrupt'}],'queue');if(!result.ok)throw Error(JSON.stringify(result));
  await wait(w=>text(w)==='child interrupted prefix');result=await session.cancel();if(!result.ok)throw Error(JSON.stringify(result));
  window=await wait(w=>messages(w).some(r=>r.event.data.interrupted===true&&body(r)==='child interrupted prefix')&&count(w,'turn/end')>=3&&!count(w,'assistant/live-chunk'));
  result=await session.prompt([{type:'text',text:'assistant-followup-child-after-interrupt'}],'queue');if(!result.ok)throw Error(JSON.stringify(result));
  window=await wait(w=>messages(w).some(r=>body(r)==='child resumed after interrupt')&&count(w,'turn/end')>=4&&!count(w,'assistant/live-chunk'));
  const seen=new Set();let seq=-1;for(const row of window.entries){if(row.type==='transient'||!Number.isInteger(row.event.seq)||row.event.seq<=seq||seen.has(row.event.seq))throw Error('child durable sequence/dedup');seq=row.event.seq;seen.add(seq);}
  off&&off();off=null;ref.release();ref=null;ctx.setState(0,'child-followup-done');
 }catch(e){ctx.setState(0,'error:'+String(e&&e.stack||e));}finally{if(off)off();if(ref)ref.release();}}};`, childJSON)
	runtime2, view2 := rootSessionRuntime(t, catalog, secondLogic)
	rootPumpSessionState(t, runtime2, view2, "child-baseline-restored")
	scope := guard.(*nativeSessionLease).boundScope()
	scope.mu.Lock()
	owner := scope.conn
	scope.mu.Unlock()
	rawBaseline := owner.CurrentSnapshot()
	visibleBaseline := guard.Events().Snapshot()
	chunks := assistantRows(visibleBaseline, "assistant/live-chunk")
	if len(chunks) == 0 {
		t.Fatal("missing recovered child chunks")
	}
	recoveredAttempt, _ := chunks[0]["data"].(map[string]any)["attemptId"].(string)
	auditMu.Lock()
	originalAttempt := firstAttempt
	auditMu.Unlock()
	if originalAttempt == "" || originalAttempt != recoveredAttempt {
		t.Fatalf("child reconnect replaced attempt %q with %q", originalAttempt, recoveredAttempt)
	}
	if continuationRequests.Load() != 1 || !historyReachedModel.Load() {
		t.Fatalf("child continuation requests=%d history=%v", continuationRequests.Load(), historyReachedModel.Load())
	}
	releaseOnce.Do(func() { close(release) })
	rootPumpSessionState(t, runtime2, view2, "child-followup-done")
	assistantFollowupEventually(t, "child interrupt closes local model transport", interruptedAtModel.Load)
	if continuationRequests.Load() != 1 || interruptRequests.Load() != 1 || resumeRequests.Load() != 1 {
		t.Fatalf("child model deliveries duplicated: continuation=%d interrupt=%d resume=%d", continuationRequests.Load(), interruptRequests.Load(), resumeRequests.Load())
	}
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
	rootAwait(t, auditDone, "child raw observer stopped")
	auditMu.Lock()
	captured := append([]json.RawMessage(nil), rawFrames...)
	interruptedWindow, finalWindow := interruptedVisible, finalVisible
	auditMu.Unlock()
	if interruptedWindow == nil || finalWindow == nil || nonAtomicInterrupt.Load() {
		t.Fatalf("missing interrupted/final visible windows or non-atomic interrupted settlement: interrupted=%v final=%v nonAtomic=%v", interruptedWindow != nil, finalWindow != nil, nonAtomicInterrupt.Load())
	}
	requestMu.Lock()
	kinds := append([]string(nil), requestKinds...)
	requestMu.Unlock()
	evidence := map[string]any{"parentSessionId": parentID, "childSessionId": childID, "modelTransport": model.URL, "requestKinds": kinds, "continuationRequests": continuationRequests.Load(), "interruptRequests": interruptRequests.Load(), "resumeRequests": resumeRequests.Load(), "historyReachedModel": historyReachedModel.Load(), "restartedSDKBeforeContinuation": true, "interruptedAtModel": interruptedAtModel.Load(), "originalAttemptId": originalAttempt, "recoveredAttemptId": recoveredAttempt, "rawReconnectSnapshot": rawBaseline, "visibleReconnectSnapshot": visibleBaseline, "visibleInterruptedSnapshot": interruptedWindow, "visibleFinalSnapshot": finalWindow, "rawSDKFrames": captured}
	encoded, _ := json.MarshalIndent(evidence, "", "  ")
	path := filepath.Join(".cache", "session-assistant-followup-evidence.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("real SDK + Goja child: SDK restarted with persisted child; prior history reached continuation; same attempt restored while SSE blocked; cancel committed interrupted prefix and closed transport; next turn completed; requests=1/1/1; evidence=%s", path)
}

func assistantFollowupEventually(t *testing.T, subject string, check func() bool) {
	t.Helper()
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(2 * time.Millisecond)
	defer tick.Stop()
	for !check() {
		select {
		case <-deadline.C:
			t.Fatal("timeout: " + subject)
		case <-tick.C:
		}
	}
}
