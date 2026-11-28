package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

const nativeSessionsIntegrationDocument = `{
 "version":0,
 "plugin":{"name":"@mygo-fixture/sessions-integration","entry":"logic.js","root":"r0"},
 "components":{"comp0":{"render":"r0","hooks":[{"kind":"state","slot":0,"init":"idle"}]}},
 "nodes":{
  "r0":{"kind":"element","tag":"div","children":["run","status"]},
  "run":{"kind":"element","tag":"button","children":["label"],"events":{"onClick":"h1"}},
  "label":{"kind":"text","value":"Run sessions integration"},
  "status":{"kind":"text","expr":"e1"}
 }
}`

func rootSessionRuntime(t *testing.T, catalog nativeplugin.SessionsCatalog, logic string) (*nativeplugin.Runtime, *ui.Tester) {
	t.Helper()
	runtime, err := nativeplugin.LoadDocument([]byte(nativeSessionsIntegrationDocument), []byte(logic), nativeplugin.Options{Host: nativeplugin.HostServices{Sessions: catalog}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	if p := runtime.Problems(); len(p) != 0 {
		t.Fatalf("load problems: %+v", p)
	}
	// ui.Tester runs frames on this test goroutine. It has no desktop/window host;
	// each Frame pumps Goja completions before observing the handler's state.
	view := ui.NewTester(runtime.View, 640, 240)
	if err := view.Click("Run sessions integration"); err != nil {
		t.Fatal(err)
	}
	return runtime, view
}
func rootPumpSessionState(t *testing.T, runtime *nativeplugin.Runtime, view *ui.Tester, want string) {
	t.Helper()
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		view.Frame()
		value, err := runtime.State("comp0", 0)
		if err != nil {
			t.Fatal(err)
		}
		state, _ := value.(string)
		if strings.HasPrefix(state, "error:") {
			t.Fatal(state)
		}
		if p := runtime.Problems(); len(p) != 0 {
			t.Fatalf("Goja problems: %+v", p)
		}
		if state == want {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("state=%q; want %q; pending=%d", state, want, runtime.PendingHostCalls())
		case <-ticker.C:
		}
	}
}

func TestSessionsFaceOverRealCatalog(t *testing.T) {
	conn := rootConnection(rootWireSnapshot(1, 2, false))
	var mu sync.Mutex
	type operation struct {
		method string
		args   []any
	}
	operations := []operation{}
	requestID := ""
	backend := &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }, call: func(ctx context.Context, id, method string, args []any) (any, error) {
		if id != "s1" {
			return nil, fmt.Errorf("action routed to %q", id)
		}
		mu.Lock()
		operations = append(operations, operation{method, args})
		if method == "prompt" && len(args) == 3 {
			requestID, _ = args[2].(string)
		}
		mu.Unlock()
		switch method {
		case "readAttachment":
			return map[string]any{"attachment": args[0], "data": "AID/"}, nil
		case "rename":
			return map[string]any{"title": args[0], "seq": int64(20)}, nil
		default:
			return map[string]any{"method": method}, nil
		}
	}}
	c := rootCatalog(t, backend)
	logic := `globalThis.__np={e1:ctx=>ctx.state(0),h1:async function(ctx){
  let ref,stopEvents,stopTitle;
  try {
   ctx.setState(0,'opening');
   ref=ctx.sessions.retain('s1',{source:'root-goja',facets:{conversation:true}});
   const binding=await ref.ready;
   const session=binding.session;
   if(ctx.sessions.retainInfo('s1').get().retainedFacets.conversation!==1)throw Error('conversation facet was not retained');
   if(session.sessionId!=='s1'||session.get().openState!=='open')throw Error('ready snapshot');
   const entries=binding.eventSource.getSnapshot().entries;
   if(entries.length!==2||entries[0].event.seq!==1||entries[1].event.seq!==2)throw Error('wire history window');
   const submission=session.beginSubmission({text:'hello',attachments:[]});
   if(typeof submission.requestId!=='string'||typeof submission.abandon!=='function')throw Error('submission handle');
   const prompt=await session.prompt([{type:'text',text:'hello'}],'queue',undefined,submission.requestId);
   if(!prompt.ok||prompt.value.method!=='prompt')throw Error('prompt result');
   if(session.get().pendingSubmissions[0].requestId!==submission.requestId)throw Error('accepted submission did not reach snapshot');
   const bytes=await session.readAttachment({id:'binary'});
   if(!bytes.ok||!(bytes.value.data instanceof Uint8Array)||bytes.value.data.join(',')!=='0,128,255')throw Error('attachment bytes');
   const results=await Promise.all([session.updateQueue('queue-id',{kind:'remove'}),session.cancel(),session.rename('Renamed'),session.command('/help')]);
   if(results.some(result=>!result.ok))throw Error('action RemoteResult');
   const title=session.projections.faceOf('title');
   if(title.get()!=='Renamed')throw Error('rename projection');
   await session.loadOlder({deferConsumption:true});
   if(session.consumeOlder()!==false)throw Error('empty history consumption');
   await session.loadThrough(1);
   const live=new Promise(resolve=>{stopEvents=binding.eventSource.subscribe(window=>{const tail=window.entries[window.entries.length-1];if(tail&&tail.event.seq===3)resolve();});});
   const projection=new Promise(resolve=>{stopTitle=title.subscribe(value=>{if(value==='After live')resolve();});});
   ctx.setState(0,'waiting-live');
   await Promise.all([live,projection]);
   if(session.get().pendingSubmissions.length!==0)throw Error('observed user message did not retire echo');
   stopEvents();stopTitle();ref.release();ref=null;
   ctx.setState(0,'done');
  }catch(error){ctx.setState(0,'error:'+String(error&&error.stack||error));}
  finally{if(stopEvents)stopEvents();if(stopTitle)stopTitle();if(ref)ref.release();}
 }};`
	runtime, view := rootSessionRuntime(t, c, logic)
	rootPumpSessionState(t, runtime, view, "waiting-live")
	mu.Lock()
	id := requestID
	gotOps := append([]operation(nil), operations...)
	mu.Unlock()
	if id == "" {
		t.Fatal("Goja prompt lost submission requestId")
	}
	wantMethods := map[string][]any{"prompt": {[]any{map[string]any{"type": "text", "text": "hello"}}, "queue", id}, "readAttachment": {map[string]any{"id": "binary"}}, "updateQueue": {"queue-id", map[string]any{"kind": "remove"}}, "cancel": {}, "rename": {"Renamed"}, "command": {"/help"}}
	if len(gotOps) != len(wantMethods) {
		t.Fatalf("action routes=%v", gotOps)
	}
	for _, op := range gotOps {
		want, ok := wantMethods[op.method]
		if !ok || !reflect.DeepEqual(op.args, want) {
			t.Fatalf("Goja %s args=%v, want %v", op.method, op.args, want)
		}
		delete(wantMethods, op.method)
	}
	admitted, _ := json.Marshal(map[string]any{"type": "user/message", "seq": 3, "time": 30, "data": map[string]any{"source": map[string]any{"kind": "user", "rpcId": id}, "content": []any{map[string]any{"type": "text", "text": "hello"}}}})
	conn.emit(string(admitted))
	conn.emit(`{"type":"projection","seq":21,"changes":[{"key":"title","val":"After live"}]}`)
	rootPumpSessionState(t, runtime, view, "done")
	rootAwait(t, conn.closed, "Goja final release closes SDK owner")
	if c.RetainInfo("s1")["referenceCount"] != 0 {
		t.Fatal("Goja reference leaked")
	}
}

func TestInstalledSDKSessionsFaceOverRootCatalog(t *testing.T) {
	runtimeRoot := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtimeRoot == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT for real root + SDK + Goja integration")
	}
	model := rootSessionLocalModel(t)
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "root-session-local-fixture-not-a-real-key")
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
	var picture bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})
	if err := png.Encode(&picture, img); err != nil {
		t.Fatal(err)
	}
	raw, err := client.Call(ctx, "fileUploads", "uploadImage", id, base64.StdEncoding.EncodeToString(picture.Bytes()), "image/png", "root-fixture.png")
	if err != nil {
		t.Fatal(err)
	}
	var uploaded map[string]any
	if err := json.Unmarshal(raw, &uploaded); err != nil {
		t.Fatal(err)
	}
	attachment := uploaded["attachment"]
	if attachment == nil {
		attachment = uploaded["image"]
	}
	if attachment == nil {
		t.Fatalf("upload omitted attachment: %s", raw)
	}
	// Authorize the real attachment through prompt admission and the durable journal.
	// Only the model transport is local; storage and SDK operations remain real.
	if _, err := client.Call(ctx, "session", "selectModel", map[string]any{"sessionId": id, "provider": "deepseek-official", "model": "deepseek-flash"}); err != nil {
		t.Fatal(err)
	}
	journal, err := client.RetainSession(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	defer journal.Close()
	if _, err := client.SessionCall(ctx, id, "prompt", []any{[]any{map[string]any{"type": "text", "text": "root SDK fixture image"}, map[string]any{"type": "image", "mediaType": "image/png", "data": base64.StdEncoding.EncodeToString(picture.Bytes()), "name": "root-fixture.png"}}, "queue", "root-sdk-image"}); err != nil {
		t.Fatal(err)
	}
	finished := false
	for !finished {
		select {
		case event, ok := <-journal.Events():
			if !ok {
				t.Fatal("real journal closed before image turn")
			}
			if event.Error != nil {
				t.Fatalf("real image turn: %+v", event.Error)
			}
			finished = event.Type == "turn/end"
		case <-ctx.Done():
			t.Fatal("real image turn did not finish: ", ctx.Err())
		}
	}
	idJSON, _ := json.Marshal(id)
	attachmentJSON, _ := json.Marshal(attachment)
	logic := fmt.Sprintf(`globalThis.__np={e1:ctx=>ctx.state(0),h1:async function(ctx){let ref;try{
  ref=ctx.sessions.retain(%s,{source:'real-sdk-root',facets:{conversation:true}});
  const binding=await ref.ready,session=binding.session;
  if(ctx.sessions.retainInfo(session.sessionId).get().retainedFacets.conversation!==1)throw Error('real conversation facet was not retained');
  if(session.get().openState!=='open')throw Error('real opening');
  const history=binding.eventSource.getSnapshot().entries;
  const admitted=history.find(row=>row.event.type==='user/message'&&row.event.data.source&&row.event.data.source.rpcId==='root-sdk-image');
  if(!admitted||!admitted.event.data.content.some(block=>block.type==='image'&&block.attachment&&block.attachment.attachmentId===%q))throw Error('real durable image history');
  const renamed=await session.rename('Root SDK Goja fixture');
  if(!renamed.ok||renamed.value.title!=='Root SDK Goja fixture')throw Error('real rename '+JSON.stringify(renamed));
  const command=await session.command('/missing-root-goja-fixture-command');
  if(!command.ok||command.value.matched!==false)throw Error('real command '+JSON.stringify(command));
  const attachment=await session.readAttachment(%s);
  if(!attachment.ok||!(attachment.value.data instanceof Uint8Array)||attachment.value.data.length!==%d)throw Error('real attachment bytes '+JSON.stringify(attachment));
  if(Array.from(attachment.value.data).join(',')!==%q)throw Error('real attachment roundtrip');
  await session.loadOlder({deferConsumption:true});session.consumeOlder();await session.loadThrough(0);
  if(session.projections.faceOf('title').get()!=='Root SDK Goja fixture')throw Error('real title projection');
  ref.release();ref=null;ctx.setState(0,'done');
 }catch(error){ctx.setState(0,'error:'+String(error&&error.stack||error));}finally{if(ref)ref.release();}}};`, idJSON, attachment.(map[string]any)["attachmentId"], attachmentJSON, picture.Len(), rootByteList(picture.Bytes()))
	runtime, view := rootSessionRuntime(t, c, logic)
	rootPumpSessionState(t, runtime, view, "done")
	if c.RetainInfo(id)["referenceCount"] != 0 {
		t.Fatal("real Goja reference leaked")
	}
	t.Logf("real SDK + root + Goja: session=%s; rename, unmatched command, history and %d attachment bytes round-tripped; external model transport replaced locally", id, picture.Len())
}
func rootByteList(data []byte) string {
	values := make([]string, len(data))
	for i, b := range data {
		values[i] = fmt.Sprint(b)
	}
	return strings.Join(values, ",")
}

func rootSessionLocalModel(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			_, _ = fmt.Fprintf(w, "{\"id\":\"root_image_fixture\",\"type\":\"message\",\"role\":\"assistant\",\"model\":%q,\"content\":[{\"type\":\"text\",\"text\":\"stored\"}],\"stop_reason\":\"end_turn\",\"usage\":{\"input_tokens\":1,\"output_tokens\":1}}", request.Model)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			raw, _ := json.Marshal(fields)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{"id": "root_image_fixture", "type": "message", "role": "assistant", "model": request.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 1, "output_tokens": 0}}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "stored"}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 1}})
		emit("message_stop", map[string]any{})
	}))
	t.Cleanup(server.Close)
	return server
}
