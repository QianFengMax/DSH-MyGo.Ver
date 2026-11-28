package nativeplugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

// One bridge, two independent Goja owners, and the installed SDK Context codec.
func TestTwoPluginInstalledHostContextRPC(t *testing.T) {
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to exercise the installed SDK")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	dir := t.TempDir()
	state := t.TempDir()
	files, err := filepath.Glob("../../host/dsh/*.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range files {
		raw, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(source)
		if name == "bridge.mjs" {
			injection := `const { Service: ContextFixtureService } = await import(officialModule(runtimeRoot, "cordis"));
const { bindTypertRemote } = await import(officialModule(runtimeRoot, "dsh-typert-protocol"));
const { scopeOf } = await import(officialModule(runtimeRoot, "dsh-scope"));
class NativeContextFixture extends ContextFixtureService {
 constructor(ctx) { super(ctx, "nativeContextFixture"); this.typertRemote = bindTypertRemote(this, "nativeContextFixture", {namespace:"fixture"}); }
 read(payload) { return { identity: scopeOf(this.ctx)?.id, payload }; }
}
await root.plugin(NativeContextFixture);
for (const id of ["scope-a", "scope-b"]) {
 try { await root.agents.create({sessionId:id}); } catch (error) { throw new Error("fixture agent creation: " + error.message); }
}
root.typert.register({package:"@fixture/native-context",face:"host",schemas:[],model:{services:[],events:[],objects:[]},invocations:[{
 id:"@fixture/native-context#nativeContextFixture/read",service:"nativeContextFixture",namespace:"fixture",method:"read",
 invocation:{kind:"context",context:"agent",wire:"agentId",codec:{mode:"src-json"}},
 parameters:[{name:"payload",wire:"payload",source:"json",codec:{mode:"src-json"}}],result:{mode:"src-json"}
}]});`
			marker := "emit({ kind: \"ready\","
			if !strings.Contains(string(raw), marker) {
				t.Fatal("ready marker missing")
			}
			raw = []byte(strings.Replace(string(raw), marker, injection+"\n"+marker, 1))
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, NodePath: os.Getenv("DSH_MYGO_TEST_NODE"), StateDir: state, ManagementStateDir: state, WorkingDirectory: t.TempDir(), Administration: true, BridgePath: filepath.Join(dir, "bridge.mjs")})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	hostCall := func(method string, payload any) (any, error) {
		parts := strings.SplitN(method, ".", 2)
		raw, err := client.Call(ctx, parts[0], parts[1], payload)
		if err != nil {
			return nil, err
		}
		var result any
		err = json.Unmarshal(raw, &result)
		return result, err
	}
	// Metadata is resolved by the real installed registry, not a test descriptor shim.
	meta, err := hostCall("remote.describe", map[string]any{"namespace": "fixture", "method": "read"})
	if err != nil {
		t.Fatal(err)
	}
	m := meta.(map[string]any)
	if m["context"] != "agent" || m["argumentCount"] != float64(1) || m["mode"] != nil || m["cancellation"] != false {
		t.Fatalf("metadata: %#v", meta)
	}
	raw, err := os.ReadFile(filepath.Join(root, "node_modules/@deepseek-ai/dsh-api-session-controller/lib/client.js"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	selectSource := func(start, end string) string {
		a := strings.Index(source, start)
		if a < 0 {
			t.Fatal(start)
		}
		b := strings.Index(source[a:], end)
		if b < 0 {
			t.Fatal(end)
		}
		return source[a : a+b]
	}
	owned := selectSource("const TYPERT_OWNED_VALUE =", "//#endregion")
	registration := selectSource(`ctx.typert.contexts.registerClient("agent",`, "ctx.effect(() => async () =>")
	catalog := &fakeSessionsCatalog{}
	registry := &TypertContextRegistry{}
	options := Options{Host: HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": registry}, HostCall: hostCall}}
	a := newHandRuntime(t, commandCopyDocument, owned+"globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;const sessions=ctx.sessions;"+registration+"}}", options)
	b := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;}}`, options)
	if len(a.Problems()) != 0 || len(b.Problems()) != 0 {
		t.Fatalf("apply: %v %v", a.Problems(), b.Problems())
	}
	ah := a.logic.(*gojaHost)
	bh := b.logic.(*gojaHost)
	if ah == bh || len(registry.clients) != 1 || registry.get("agent").binding.host != ah {
		t.Fatal("independent VMs must share exactly one A-owned adapter")
	}
	pump := func(predicate string, provider bool) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			if provider {
				ah.PumpHostCalls()
			}
			bh.PumpHostCalls()
			if commandMenuJS(t, bh, predicate).ToBoolean() {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("not settled: %s, %s", predicate, commandMenuJS(t, bh, "JSON.stringify(globalThis.values)").String())
	}
	commandMenuJS(t, bh, `globalThis.sa=ctx.sessions.retainAgentScope("scope-a");globalThis.sb=ctx.sessions.retainAgentScope("scope-b");globalThis.values=[];globalThis.done=false;Promise.all([sa.binding.ctx.remote.fixture.read("first"),sb.binding.ctx.remote.fixture.read("second"),sa.binding.ctx.remote.fixture.read("third")]).then(v=>{values=v;done=true})`)
	pump("done", true)
	if !commandMenuJS(t, bh, `values.length===3&&values.every(x=>x.ok)&&values[0].value.identity==="scope-a"&&values[1].value.identity==="scope-b"&&values[2].value.identity==="scope-a"&&values[0].value.payload==="first"&&values[1].value.payload==="second"&&values[2].value.payload==="third"`).ToBoolean() {
		t.Fatalf("results: %s", commandMenuJS(t, bh, "JSON.stringify(values)").String())
	}
	// Queue a projection, release its scope before the provider queue is pumped.
	commandMenuJS(t, bh, `globalThis.releasedDone=false;sa.binding.ctx.remote.fixture.read("released").then(v=>{globalThis.releasedResult=v;releasedDone=true})`)
	waitSessionsQueued(t, bh)
	bh.PumpHostCalls()
	waitSessionsQueued(t, ah)
	commandMenuJS(t, bh, `sa.release();sa.release()`)
	pump("releasedDone", true)
	if !commandMenuJS(t, bh, `!releasedResult.ok`).ToBoolean() {
		t.Fatal("released scope accepted")
	}
	// Provider unload must reject queued projection; caller settles on its own pump.
	commandMenuJS(t, bh, `globalThis.unloadDone=false;sb.binding.ctx.remote.fixture.read("unload").then(v=>{globalThis.unloadResult=v;unloadDone=true})`)
	waitSessionsQueued(t, bh)
	bh.PumpHostCalls()
	waitSessionsQueued(t, ah)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	pump("unloadDone", false)
	if !commandMenuJS(t, bh, `!unloadResult.ok&&ctx.typert.contexts.getClient("agent")===undefined`).ToBoolean() {
		t.Fatal("provider unload accepted or registration leaked")
	}
	commandMenuJS(t, bh, `sb.release();sb.release()`)
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if catalog.retained != catalog.released {
		t.Fatalf("lease leak retained=%d released=%d", catalog.retained, catalog.released)
	}
	if len(registry.clients) != 0 {
		t.Fatal("registry owner leak")
	}
	t.Logf("real installed Host codec: concurrent A/B/A correct; release and provider-unload reject; caller pump settles; leases %d/%d; registry owners 0", catalog.retained, catalog.released)
}
