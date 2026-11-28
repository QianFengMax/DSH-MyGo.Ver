package nativeplugin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// Load the installed official module and its real Cordis and snapshot Store
// dependencies. No model directory, locale, command, effect or inject substitute
// is used: the only boundary is a local HTTP session service.
func TestCommandSDKActualModuleApplyAndModelHTTPSelection(t *testing.T) {
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		root = "E:/DSH-Tauri-data/dependencies/dsh-0.2.1-rc.5-41234040595"
	}
	if _, err := os.Stat(filepath.Join(root, "node_modules/@deepseek-ai/dsh-client-ui-model-selection/lib/client.js")); os.IsNotExist(err) {
		t.Skip("installed official SDK fixture unavailable")
	}
	read := func(path string) string {
		data, err := os.ReadFile(filepath.Join(root, "node_modules", filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	cosmos := read("@deepseek-ai/cosmokit/lib/index.js")
	cosmos = cosmos[:strings.LastIndex(cosmos, "export {")] + "return {defineProperty,hyphenate,isNullable};"
	cordis := read("@deepseek-ai/cordis/lib/index.js")
	cordis = strings.Replace(cordis, `import { defineProperty, hyphenate, isNullable } from "@deepseek-ai/cosmokit";`, `const {defineProperty,hyphenate,isNullable}=installedCosmos;`, 1)
	cordis = strings.Replace(cordis, "export {", "return {", 1)
	// Cordis probes async-generator constructors even for ordinary plugins.
	// Guard that unsupported syntax on Goja; plugin lifecycle remains official.
	cordis = strings.Replace(cordis, "const AsyncGeneratorFunction = async function* () {}.constructor;", `const AsyncGeneratorFunction = (()=>{try{return Function("return (async function* () {}).constructor")()}catch{return function UnsupportedAsyncGenerator(){}}})() ;`, 1)
	paths, err := filepath.Glob(filepath.Join(root, "node_modules/@deepseek-ai/dsh-web-frontend/dist/assets/index-*.js"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("installed frontend bundle missing: %v", err)
	}
	bundleBytes, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	bundle := string(bundleBytes)
	storeStart := regexp.MustCompile(`[,;]([A-Za-z_$][A-Za-z0-9_$]*)={},([A-Za-z_$][A-Za-z0-9_$]*)=[A-Za-z_$][A-Za-z0-9_$]*=>{let [A-Za-z_$][A-Za-z0-9_$]*;const [A-Za-z_$][A-Za-z0-9_$]*=new Set`).FindStringSubmatchIndex(bundle)
	if storeStart == nil {
		t.Fatal("official standalone Store dependency span not found")
	}
	start := storeStart[0] + 1
	endRelative := strings.Index(bundle[start:], "createSnapshotStore:")
	if endRelative < 0 {
		t.Fatal("Store export not found")
	}
	exportEnd := strings.Index(bundle[start+endRelative:], ";function ")
	if exportEnd < 0 {
		t.Fatal("Store export boundary missing")
	}
	end := start + endRelative + exportEnd + 1
	exportName := regexp.MustCompile(`const ([A-Za-z_$][A-Za-z0-9_$]*)=Object[.]freeze[(]Object[.]defineProperty[(][{]__proto__:null,createSnapshotStore:`).FindStringSubmatch(bundle[start:end])
	if len(exportName) != 2 {
		t.Fatal("Store module export name missing")
	}
	store := "const " + bundle[start:end] + "return " + exportName[1] + ";"
	model := read("@deepseek-ai/dsh-client-ui-model-selection/lib/client.js")
	loader := "const installedCosmos=(()=>{" + cosmos + "})();const installedCordis=(()=>{" + cordis + "})();const installedStore=(()=>{" + store + "})();" + `globalThis.window={__ModuleLoader__:{load:function(def){globalThis.sdk=def.factory(function(name){if(name==='@deepseek-ai/cordis')return installedCordis;if(name==='@deepseek-ai/dsh-client-store')return installedStore;return {}})}}};`
	apply := `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.sdkScope=new installedCordis.Context();sdkScope.logger.exporter({export:function(message){ctx.log(message.name+': '+message.args.map(value=>value&&value.stack?value.stack:String(value)).join(' '))}});sdkScope.provide('locale',ctx.locale);sdkScope.provide('commandUi',ctx.commandUi);sdkScope.provide('sessions',ctx.sessions);sdkScope.provide('remote',{$on:function(name,callback){return sdkScope.on('remote/'+name,callback)},session:{modelCatalog:async()=>ctx.get('remote').call('modelCatalog',{}),selectModel:async payload=>ctx.get('remote').call('selectModel',payload)}});sdkScope.provide('remote.session',sdkScope.remote.session);sdk.apply(sdkScope);ctx.effect(()=>()=>sdkScope.dispose(),'official model module');}}`
	var mu sync.Mutex
	var selected map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/modelCatalog":
			_, _ = w.Write([]byte(`{"ok":true,"value":{"default":{"provider":"local-provider","model":"local-model"},"groups":[{"id":"local-provider","name":"Local provider","models":[{"id":"local-model","name":"Local model","reasoning":{"defaultEffort":"medium","efforts":[{"id":"medium","name":"Medium"}]}}]}],"failures":[]}}`))
		case "/selectModel":
			mu.Lock()
			_ = json.NewDecoder(request.Body).Decode(&selected)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			http.NotFound(w, request)
		}
	}))
	defer server.Close()
	runtime := newHandRuntime(t, commandCopyDocument, loader+model+"\n"+apply, Options{Session: testSession("sdk-http"), Host: HostServices{Sessions: &fakeSessionsCatalog{}, HostCall: func(method string, payload any) (any, error) {
		data, _ := json.Marshal(payload)
		response, err := http.Post(server.URL+"/"+method, "application/json", strings.NewReader(string(data)))
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		var result any
		err = json.NewDecoder(response.Body).Decode(&result)
		return result, err
	}}})
	host := runtime.logic.(*gojaHost)
	deadline := time.Now().Add(5 * time.Second)
	var candidates int
	for time.Now().Before(deadline) {
		host.PumpHostCalls()
		commands, _ := runtime.Commands()
		candidates = len(commands)
		if candidates == 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if candidates != 1 {
		t.Fatalf("actual SDK apply did not register /model: services=%s problems=%v", commandMenuJS(t, host, `JSON.stringify({modelDirectories:!!sdkScope.modelDirectories,commandUi:!!sdkScope.get("commandUi"),remoteSession:!!sdkScope.get("remote.session"),registry:sdkScope.registry?Object.keys(sdkScope.registry):[]})`).String(), runtime.Problems())
	}
	if err := runtime.ActivateCommand("model", "sdk-http", map[string]any{"via": "enter", "token": "/model"}); err != nil {
		t.Fatal(err)
	}
	var state CommandPopupState
	for time.Now().Before(deadline) {
		state, err = runtime.CommandPopup("sdk-http")
		if err != nil {
			t.Fatal(err)
		}
		if state.Status != "pending" {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if len(state.Options) != 1 || state.Options[0].Label != "Local model" {
		t.Fatalf("real model catalogue not rendered: %+v problems=%v", state, runtime.Problems())
	}
	if err := runtime.CommandPopupInput("sdk-http", "select", 0); err != nil {
		t.Fatal(err)
	}
	for time.Now().Before(deadline) {
		state, err = runtime.CommandPopup("sdk-http")
		if err != nil {
			t.Fatal(err)
		}
		if !state.Open {
			break
		}
		time.Sleep(time.Millisecond)
	}
	mu.Lock()
	got := selected
	mu.Unlock()
	if state.Open || got["sessionId"] != "sdk-http" || got["provider"] != "local-provider" || got["model"] != "local-model" || got["reasoningEffort"] != "medium" {
		t.Fatalf("real model select failed popup=%+v HTTP=%v problems=%v", state, got, runtime.Problems())
	}
}
