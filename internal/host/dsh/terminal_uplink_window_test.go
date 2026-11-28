package dsh

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Test-only carrier selection uses the installed mux without replacing the
// Gateway, terminal controller, input codec, acknowledgement producer, or PTY.
// The PTY's real write is gated to make sustained receiver pressure deterministic.
const terminalWindowHostFixture = `
const { Service: WindowService } = await import(officialModule(runtimeRoot,"cordis"));
const { bindTypertRemote: bindWindowRemote } = await import(officialModule(runtimeRoot,"dsh-typert-protocol"));
const { createTypertRemoteInfo: windowRemoteInfo } = await import(officialModule(runtimeRoot,"dsh-typert-protocol","lib/types/remote-info.js"));
const { pathToFileURL: windowFileURL } = await import("node:url");
const { z: windowZ } = await import(windowFileURL(join(runtimeRoot,"node_modules/zod/index.js")).href);
const { RemoteStreamMuxServer: WindowMuxServer } = await import(officialModule(runtimeRoot,"dsh-api-gateway","lib/types/stream-server.js"));
const { RemoteStreamMuxClient: WindowMuxClient } = await import(officialModule(runtimeRoot,"dsh-api-gateway","lib/types/client/stream-client.js"));
const { createServer: windowHTTPServer } = await import("node:http");
let windowProof;
const windowOriginalStream=root.typertGateway.stream.bind(root.typertGateway);
root.typertGateway.stream=async function(request){
 if(request.namespace!=="terminal"||request.method!=="attach"||!windowProof)return windowOriginalStream(request);
 const record=windowProof;record.signal=request.signal;
 request.signal.addEventListener("abort",()=>{record.aborted++;record.gates.splice(0).forEach(resolve=>resolve());},{once:true});
 let source;
 if(record.mux){
  const server=new WindowMuxServer((endpoint,payload,uplink,peer,control,window)=>{
   record.negotiated=window;
   control.signal.addEventListener("abort",()=>{record.serverFailure=control.signal.reason?.code??"";record.gates.splice(0).forEach(resolve=>resolve());},{once:true});
   const originalPush=uplink.push.bind(uplink);
   uplink.push=(value,bytes)=>{originalPush(value,bytes);record.frameBytes.push(bytes);record.received.push(value.sequence);record.peakInboxBytes=Math.max(record.peakInboxBytes,uplink.bytes);};
   return root.typertGateway.openWireStream(endpoint,payload,uplink,peer,control.signal,control,window);
  },root.typertGateway.wireStream.failure,2000,512);
  const http=windowHTTPServer();
  http.on("upgrade",(req,socket,head)=>server.handleUpgrade(req,socket,head,request.peer));
  await new Promise(resolve=>http.listen(0,"127.0.0.1",resolve));http.unref();
  const mux=new WindowMuxClient(()=>new WebSocket("ws://127.0.0.1:"+http.address().port));mux.start();
  record.close=async()=>{await mux.close();await server.close();await new Promise(resolve=>http.close(resolve));};
  source=mux.open("terminal/attach",{args:request.args},request.signal,request.uplink);
 }else source=await windowOriginalStream(request);
 return (async function*(){try{for await(const frame of source){if(frame.type==="snapshot")record.snapshot=frame;if(frame.type==="ack")record.acks.push(frame.sequence);yield frame}}finally{record.ended++;}})();
};
class WindowProofService extends WindowService{
 constructor(ctx){super(ctx,"windowProof");this.typertRemote=bindWindowRemote(this,"windowProof",{namespace:"windowProof"});}
 prepare(request){
  const terminal=root.terminalController.owners.get(request.sessionId)?.terminals.get(request.id);
  if(!terminal)throw Error("actual allocated terminal missing");
  const record=windowProof={mux:request.mux,gates:[],writes:[],entered:0,completed:0,released:0,aborted:0,ended:0,acks:[],received:[],frameBytes:[],peakInboxBytes:0};
  const write=terminal.handle.write.bind(terminal.handle);
  terminal.handle.write=async(data)=>{record.entered++;record.writes.push(data);await new Promise(resolve=>record.gates.push(resolve));if(record.signal?.aborted)throw record.signal.reason;await write(data);record.completed++;};
  return true;
 }
 release(){const record=windowProof;const gate=record.gates.shift();if(gate){record.released++;gate();}return this.stats();}
 stats(){const r=windowProof;return {entered:r.entered,completed:r.completed,released:r.released,aborted:r.aborted,ended:r.ended,writes:[...r.writes],acks:[...r.acks],received:[...r.received],frameBytes:[...r.frameBytes],peakInboxBytes:r.peakInboxBytes,serverFailure:r.serverFailure??"",inputWindow:r.snapshot?.inputWindow??null,negotiated:r.negotiated??null};}
 async cleanup(){const r=windowProof;r.gates.splice(0).forEach(resolve=>resolve());await r.close?.();return true;}
}
await root.plugin(WindowProofService);
const windowStrict=schema=>({mode:"strict",typeSymbol:"@fixture/window-proof#Wire",create:()=>schema});
const windowMethods={};
for(const method of ["prepare","release","stats","cleanup"])windowMethods["windowProof/"+method]={service:"windowProof",invocation:{kind:"direct"},parameters:method==="prepare"?[{name:"request",source:"json",codec:windowStrict(windowZ.object({sessionId:windowZ.string(),id:windowZ.string(),mux:windowZ.boolean()}))}]:[],result:{mode:"src-json"}};
const windowInfo=windowRemoteInfo({package:"@fixture/window-proof",methods:windowMethods},windowZ);
root.typert.register({package:windowInfo.package,face:"host",schemas:[],model:{services:[],events:[],objects:[]},invocations:windowInfo.descriptors});
`

type terminalWindowStats struct {
	Entered        int      `json:"entered"`
	Completed      int      `json:"completed"`
	Released       int      `json:"released"`
	Aborted        int      `json:"aborted"`
	Ended          int      `json:"ended"`
	Writes         []string `json:"writes"`
	Acks           []int    `json:"acks"`
	Received       []int    `json:"received"`
	FrameBytes     []int    `json:"frameBytes"`
	PeakInboxBytes int      `json:"peakInboxBytes"`
	ServerFailure  string   `json:"serverFailure"`
	InputWindow    *struct {
		MaxBytes           int `json:"maxBytes"`
		FrameOverheadBytes int `json:"frameOverheadBytes"`
	} `json:"inputWindow"`
	Negotiated *struct {
		MaxBytes           int `json:"maxBytes"`
		FrameOverheadBytes int `json:"frameOverheadBytes"`
	} `json:"negotiated"`
}

func windowProofCall[T any](t *testing.T, ctx context.Context, c *Client, method string, args ...any) T {
	t.Helper()
	if args == nil {
		args = []any{}
	}
	raw, err := c.Call(ctx, "remote", "invoke", map[string]any{"namespace": "windowProof", "method": method, "args": args})
	if err != nil {
		t.Fatal(err)
	}
	var value T
	if err = json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	return value
}
func windowProofClient(t *testing.T) (context.Context, *Client, string, string) {
	t.Helper()
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration = false
	cfg.ManagementStateDir = ""
	cfg.NodePath = os.Getenv("DSH_MYGO_TEST_NODE")
	bridge := t.TempDir()
	paths, err := filepath.Glob("*.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Base(path) == "terminal_stream.mjs" && os.Getenv("DSH_MYGO_WINDOW_TERMINAL_SOURCE") != "" {
			raw, err = os.ReadFile(os.Getenv("DSH_MYGO_WINDOW_TERMINAL_SOURCE"))
			if err != nil {
				t.Fatal(err)
			}
		}
		if filepath.Base(path) == "bridge.mjs" {
			marker := `emit({ kind: "ready",`
			if !strings.Contains(string(raw), marker) {
				t.Fatal("ready marker missing")
			}
			raw = []byte(strings.Replace(string(raw), marker, terminalWindowHostFixture+"\n"+marker, 1))
		}
		if err = os.WriteFile(filepath.Join(bridge, filepath.Base(path)), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg.BridgePath = filepath.Join(bridge, "bridge.mjs")
	c := sdkTestClient(t, ctx, cfg)
	session, err := c.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	shells := sdkCall[[]TerminalShell](t, ctx, c, "terminal", "shells", session.ID)
	if len(shells) == 0 {
		t.Fatal("no actual installed terminal shell")
	}
	id := "native-window-proof"
	sdkCall[TerminalInfo](t, ctx, c, "terminal", "create", session.ID, map[string]any{"id": id, "cols": 80, "rows": 24, "shellPath": shells[0].Path})
	return ctx, c, session.ID, id
}
func waitWindowStat(t *testing.T, ctx context.Context, c *Client, check func(terminalWindowStats) bool) terminalWindowStats {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	var stats terminalWindowStats
	for time.Now().Before(deadline) {
		stats = windowProofCall[terminalWindowStats](t, ctx, c, "stats")
		if check(stats) {
			return stats
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf("actual Host consumer did not reach expected state: %+v", stats)
	return stats
}
func TestInstalledSDKTerminalNegotiatedByteCredits(t *testing.T) {
	ctx, c, session, id := windowProofClient(t)
	windowProofCall[bool](t, ctx, c, "prepare", map[string]any{"sessionId": session, "id": id, "mux": true})
	stream, err := c.AttachTerminal(ctx, session, id)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	waitTerminalFrame(t, ctx, stream, func(f TerminalFrame) bool { return f.Type == "snapshot" })
	before := windowProofCall[terminalWindowStats](t, ctx, c, "stats")
	if before.InputWindow == nil || before.InputWindow.MaxBytes != 512 || before.InputWindow.FrameOverheadBytes <= 0 {
		t.Fatalf("original installed mux did not negotiate complete UTF-8 frame capacity: %+v", before)
	}
	const count = 30
	expected := make([]string, count)
	for i := range expected {
		expected[i] = fmt.Sprintf(`rem %02d 中\" 😀`+"\r", i)
		if _, err = stream.Write([]byte(expected[i])); err != nil {
			stats := windowProofCall[terminalWindowStats](t, ctx, c, "stats")
			t.Fatalf("real terminal producer failed: %v; actual original SDK Host state: %+v", err, stats)
		}
	}
	paused := waitWindowStat(t, ctx, c, func(s terminalWindowStats) bool { return s.Entered == 1 && len(s.Received) > 1 })
	if paused.Completed != 0 || len(paused.Received) >= count || paused.PeakInboxBytes > 512 {
		t.Fatalf("producer ignored real negotiated window before first credit: %+v", paused)
	}
	// Every credit comes from the actual controller after a gated real PTY write.
	for i := 1; i <= count; i++ {
		waitWindowStat(t, ctx, c, func(s terminalWindowStats) bool { return s.Entered == i })
		windowProofCall[terminalWindowStats](t, ctx, c, "release")
		waitWindowStat(t, ctx, c, func(s terminalWindowStats) bool { return s.Completed == i && len(s.Acks) == i })
	}
	final := windowProofCall[terminalWindowStats](t, ctx, c, "stats")
	if len(final.Writes) != count || len(final.Received) != count || final.PeakInboxBytes > 512 {
		t.Fatalf("lost/unbounded input: %+v", final)
	}
	total := 0
	for i := range expected {
		if final.Writes[i] != expected[i] || final.Received[i] != i+1 || final.Acks[i] != i+1 {
			t.Fatalf("input/ack order %d: %+v", i, final)
		}
		total += final.FrameBytes[i]
	}
	if total <= 512*4 {
		t.Fatalf("pressure did not span multiple credit windows: %d", total)
	}
	if err = stream.Close(); err != nil {
		t.Fatal(err)
	}
	waitWindowStat(t, ctx, c, func(s terminalWindowStats) bool { return s.Aborted == 1 && s.Ended == 1 })
	windowProofCall[bool](t, ctx, c, "cleanup")
	t.Logf("actual installed mux/controller/PTY: %d commands, %d encoded UTF-8 bytes, window=512, peakHostInbox=%d, ordered ack credits=30, no loss/reorder; detach settled", count, total, final.PeakInboxBytes)
}
func TestInstalledSDKGenericTerminalLocalCarrierContract(t *testing.T) {
	ctx, c, session, id := windowProofClient(t)
	windowProofCall[bool](t, ctx, c, "prepare", map[string]any{"sessionId": session, "id": id, "mux": false})
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	stream, err := c.Stream(ctx, map[string]any{"namespace": "terminal", "method": "attach", "context": map[string]any{"name": "agent", "identity": session}, "args": []any{id}})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	value, done, err := stream.Next(ctx)
	if err != nil || done {
		t.Fatalf("actual generic terminal first frame: %v %v", done, err)
	}
	snapshot, ok := value.(map[string]any)
	if !ok || snapshot["type"] != "snapshot" || snapshot["inputWindow"] != nil {
		t.Fatalf("local SDK carrier must expose ordinary snapshot without invented window: %#v", value)
	}
	stats := windowProofCall[terminalWindowStats](t, ctx, c, "stats")
	if stats.InputWindow != nil || stats.Negotiated != nil {
		t.Fatalf("unexpected generic local negotiation: %+v", stats)
	}
	const count = 6
	for i := 1; i <= count; i++ {
		if err = stream.Send(ctx, map[string]any{"type": "write", "sequence": i, "data": fmt.Sprintf("rem local-%d\r", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err = stream.End(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= count; i++ {
		waitWindowStat(t, ctx, c, func(s terminalWindowStats) bool { return s.Entered == i })
		windowProofCall[terminalWindowStats](t, ctx, c, "release")
		for {
			value, done, err = stream.Next(ctx)
			if err != nil || done {
				t.Fatalf("generic terminal lost pending input after end: %#v %v %v", value, done, err)
			}
			frame := value.(map[string]any)
			if frame["type"] == "ack" {
				if frame["sequence"] != float64(i) {
					t.Fatalf("ack order: %#v", frame)
				}
				break
			}
		}
	}
	if err = stream.Close(); err != nil {
		t.Fatal(err)
	}
	waitWindowStat(t, context.Background(), c, func(s terminalWindowStats) bool { return s.Aborted == 1 && s.Ended == 1 })
	windowProofCall[bool](t, context.Background(), c, "cleanup")
	t.Log("actual generic native request channel -> installed terminal controller -> real PTY: absent inputWindow matches original in-process SDK carrier; ordered commands/acks survive end; close cancels without replacement")
}
