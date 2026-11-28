package app

import (
	"dsh-mygo/internal/host/dsh"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

const nativeDeliverableActionsDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/deliverable-actions", "entry": "logic.js", "root": "r0"},
	"components": {"c0": {"render": "r0", "hooks": []}},
	"nodes": {"r0": {"kind": "text", "value": "file-action-body"}},
	"slots": [{"name": "deliverables.file.actions", "component": "c0", "title": "Actions"}]
}`

func TestNativePluginFileActionsRender(t *testing.T) {
	ir, err := nativeplugin.ParseIR([]byte(nativeDeliverableActionsDocument))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	runtime, err := nativeplugin.New(ir, []byte(`(function () { globalThis.__np = {}; })();`), nativeplugin.Options{})
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	runtime.SetSession("fixture-session")
	dispose := runtime.RegisterSlots()
	t.Cleanup(dispose)
	t.Cleanup(func() { _ = runtime.Close() })
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) {
		a.nativePluginFileActions(c, "notes.txt")
	}, 320, 120)
	if !view.HasText("file-action-body") {
		t.Fatalf("file actions = %v", view.Texts())
	}
}

func writeNativeContributionEvidence(t *testing.T, name string, payload any) {
	t.Helper()
	dir := filepath.Join(".cache", "parity-contributions")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".json"), append(data, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}
func TestNativeContributionsDeliverableActionsUseInstalledSDKAndSettle(t *testing.T) {
	root := os.Getenv("DSH_REAL_RUNTIME")
	if root == "" {
		root = `E:\DSH-Tauri-data\dependencies\dsh-0.2.1-rc.5-41234040595`
	}
	if _, err := os.Stat(filepath.Join(root, "package.json")); err != nil {
		t.Skipf("installed SDK is unavailable: %v", err)
	}
	node, err := exec.LookPath("node.exe")
	if err != nil {
		t.Skipf("Node is unavailable: %v", err)
	}
	path := filepath.Join(t.TempDir(), "native-contribution.txt")
	if err := os.WriteFile(path, []byte("real SDK contribution action\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &desktop{sessionID: "contribution-session", runtimeDir: root, node: node}
	document := `{"version":0,"plugin":{"name":"contribution/file-actions","entry":"logic.js","root":"file"},"components":{"file":{"render":"file","hooks":[{"kind":"state","slot":0,"init":"idle"}]},"review":{"render":"review","hooks":[{"kind":"state","slot":0,"init":"idle"}]}},"nodes":{"file":{"kind":"element","tag":"div","children":["query","reveal","fileState"]},"query":{"kind":"element","tag":"button","events":{"onClick":"query"},"children":["queryLabel"]},"queryLabel":{"kind":"text","value":"List native applications"},"reveal":{"kind":"element","tag":"button","events":{"onClick":"reveal"},"children":["revealLabel"]},"revealLabel":{"kind":"text","value":"Run contributed action"},"fileState":{"kind":"text","expr":"state"},"review":{"kind":"element","tag":"div","children":["open","reviewState"]},"open":{"kind":"element","tag":"button","events":{"onClick":"open"},"children":["openLabel"]},"openLabel":{"kind":"text","value":"Open using selected application"},"reviewState":{"kind":"text","expr":"state"}},"slots":[{"name":"deliverables.file.actions","component":"file"},{"name":"deliverables.review.file.actions","component":"review"}]}`
	source := `globalThis.__np={query:async function(ctx){var response=await fetch(ctx.props.actionUrl);if(!response.ok)throw new Error("native metadata HTTP "+response.status);var apps=await response.json();if(!Array.isArray(apps))throw new Error("apps must be an array");ctx.setState(0,"applications:"+apps.length)},state:function(ctx){return ctx.state(0)},reveal:function(ctx){var first=ctx.props.onAction('open','dsh.invalid.application.for.contribution.acceptance');if(!(first instanceof Promise))throw new Error('onAction must return Promise');var duplicate=ctx.props.onAction('open','invalid-app-id-for-duplicate');return Promise.all([first,duplicate]).then(function(values){ctx.setState(0,values[0].kind+':'+values[0].failure+':'+values[1].kind)})},open:async function(ctx){var result=await ctx.props.onAction('open','dsh.invalid.application.for.contribution.acceptance');ctx.setState(0,result.kind+':'+result.failure)}}`
	var unload func()
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"nativeDocumentFetch": &nativeDeliverableFetch{desktop: a}}}, &unload)
	fileView := ui.NewTester(func(c *ui.Context) { a.nativePluginFileActions(c, path) }, 640, 160)
	reviewView := ui.NewTester(func(c *ui.Context) { a.nativePluginReviewFileActions(c, path) }, 640, 160)
	if fileView.HasText("Open using selected application") || reviewView.HasText("Run contributed action") {
		t.Fatal("file/review actions leaked into the other seat")
	}
	if props := a.nativeDeliverableOwnerProps(path); props["available"] != true {
		t.Fatalf("real file availability=%v", props)
	}
	if err := fileView.Click("List native applications"); err != nil {
		t.Fatal(err)
	}
	queryDeadline := time.Now().Add(40 * time.Second)
	metadataLoaded := false
	for !metadataLoaded && time.Now().Before(queryDeadline) {
		time.Sleep(10 * time.Millisecond)
		fileView.Frame()
		for _, text := range fileView.Texts() {
			metadataLoaded = metadataLoaded || strings.HasPrefix(text, "applications:")
		}
	}
	if !metadataLoaded {
		t.Fatalf("real SDK applications query did not settle: texts %v problems %+v", fileView.Texts(), runtime.Problems())
	}
	queryTexts := append([]string(nil), fileView.Texts()...)
	if err := fileView.Click("Run contributed action"); err != nil {
		t.Fatal(err)
	}
	if !a.nativeDeliverableActionState(path).Pending {
		t.Fatal("selected native action did not publish pending")
	}
	deadline := time.Now().Add(40 * time.Second)
	for !fileView.HasText("failed:openError:skipped") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		fileView.Frame()
	}
	if !fileView.HasText("failed:openError:skipped") {
		t.Fatalf("real invalid-application/duplicate outcomes not settled: texts %v problems %+v", fileView.Texts(), runtime.Problems())
	}
	if a.nativeDeliverableActionState(path).Pending {
		t.Fatal("pending survived settled native outcome")
	}
	if err := reviewView.Click("Open using selected application"); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(40 * time.Second)
	for !reviewView.HasText("failed:openError") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		reviewView.Frame()
	}
	if !reviewView.HasText("failed:openError") {
		t.Fatalf("selected application was not passed to installed SDK: texts %v problems %+v", reviewView.Texts(), runtime.Problems())
	}
	if props := a.nativeDeliverableOwnerProps(filepath.Join(filepath.Dir(path), "missing.txt")); props["available"] != false {
		t.Fatalf("missing file availability=%v", props)
	}
	nativeContributionProblems(t, runtime)
	writeNativeContributionEvidence(t, "real-sdk-file-actions", map[string]any{"sdk": root, "node": node, "fileTexts": fileView.Texts(), "applicationsTexts": queryTexts, "reviewTexts": reviewView.Texts(), "outcome": a.nativeDeliverableActionState(path).Outcome, "pending": a.nativeDeliverableActionState(path).Pending, "problems": runtime.Problems()})
	if err := reviewView.Click("Open using selected application"); err != nil {
		t.Fatal(err)
	}
	if !a.nativeDeliverableActionState(path).Pending {
		t.Fatal("unload acceptance did not start a pending action")
	}
	unload()
	if state := a.nativeDeliverableActionState(path); state.Pending || state.Outcome["kind"] != "skipped" {
		t.Fatalf("unload retained a pending owner action: %+v", state)
	}
	fileView.Frame()
	if fileView.HasText("Run contributed action") {
		t.Fatal("unloaded file action still visible")
	}
	t.Logf("actual installed SDK application metadata loaded; invalid application failed with openError; duplicate action skipped; no GUI application was launched")
}
func TestNativeContributionsProjectHostCallsNeverUseAdminRuntime(t *testing.T) {
	project, admin := &dsh.Client{}, &dsh.Client{}
	a := &desktop{client: project}
	a.admin.client = admin
	for _, namespace := range []string{"job", "jobs", "terminal", "workspaceChanges", "fileUploads", "session", "schedule"} {
		if actual := a.nativePluginAdminClient(namespace); actual != project {
			t.Errorf("%s selected wrong runtime", namespace)
		}
	}
	a.client = nil
	for _, namespace := range []string{"job", "terminal", "workspaceChanges", "fileUploads", "session"} {
		if actual := a.nativePluginAdminClient(namespace); actual != nil {
			t.Errorf("%s silently fell back to management runtime", namespace)
		}
	}
}
