package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func TestRemotionSidebarOpensRealWorkbenchDestination(t *testing.T) {
	a := nativeViewFixture()
	a.projects = append(a.projects, a.project)
	a.sessions = []dsh.Session{{ID: a.sessionID, Title: a.sessionTitle}}
	a.remotion.Initialized = true
	view := ui.NewTester(a.view, 1280, 800)
	view.SetLocale("zh-CN")
	if err := view.Click("Remotion"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if a.panel != "remotion" || !view.HasText("工程库") || !view.HasText("新建视频") {
		t.Fatalf("sidebar did not open workbench: panel=%q texts=%q", a.panel, view.Texts())
	}
	if _, ok := view.Find("消息"); ok {
		t.Fatal("conversation is still drawn over Remotion")
	}
	shellCopySave(t, view, "remotion-library-1280")
}

func TestRemotionNarrowEditorStaysInsideMainPane(t *testing.T) {
	for _, width := range []float32{764, 780, 1024, 1280, 1448} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := nativeViewFixture()
			a.panel = "remotion"
			a.remotion.Initialized = true
			a.remotion.Creating = true
			a.remotion.Form = remotionForm{Template: "title", Format: "landscape", Duration: "8"}
			view := ui.NewTester(a.view, int(width), 800)
			view.SetLocale("zh-CN")
			view.Frame()
			for _, label := range []string{"视频标题", "视频正文", "视频时长", "保存工程"} {
				box, ok := view.Find(label)
				if !ok || box.W < 1 || box.X < 0 || box.X+box.W > width+.5 {
					t.Fatalf("%s outside width %.0f: %+v visible=%v", label, width, box, ok)
				}
			}
			shellCopySave(t, view, fmt.Sprintf("remotion-editor-%.0f", width))
			if width <= 1024 {
				if _, ok := view.Find("返回工程库"); !ok {
					t.Fatal("main-pane width did not select narrow editor")
				}
			}
		})
	}
}

func TestRemotionCloseAndMutationRejectStaleReads(t *testing.T) {
	a := &desktop{}
	var reads []func(json.RawMessage, error)
	a.remotion.call = func(method string, payload map[string]any, done func(json.RawMessage, error)) {
		reads = append(reads, done)
	}
	a.remotionRefresh()
	a.remotionClose()
	reads[0](json.RawMessage(`{"projects":[{"id":"stale","revision":1}]}`), nil)
	if len(a.remotion.Catalog.Projects) != 0 {
		t.Fatal("closed workbench accepted a delayed response")
	}

	a = &desktop{}
	reads = nil
	a.remotion.call = func(method string, payload map[string]any, done func(json.RawMessage, error)) {
		reads = append(reads, done)
	}
	a.remotionRefresh()
	a.remotion.Creating = true
	a.remotion.Form = remotionForm{Template: "title", Title: "saved", Format: "landscape", Duration: "8"}
	a.remotionSave()
	reads[1](json.RawMessage(`{"id":"created","revision":1,"template":"title","title":"saved","body":"","format":"landscape","duration":8,"assets":[],"renders":[]}`), nil)
	reads[0](json.RawMessage(`{"projects":[]}`), nil)
	if a.remotion.Selected == nil || a.remotion.Selected.ID != "created" || a.remotion.Form.Title != "saved" {
		t.Fatal("pre-mutation read replaced the saved project")
	}
}

func TestRemotionFailedSavePreservesDraftAndRevision(t *testing.T) {
	a := &desktop{}
	a.remotion.Selected = &remotionProject{ID: "project", Revision: 7}
	a.remotion.Form = remotionForm{Template: "title", Title: "unsaved", Format: "landscape", Duration: "8"}
	a.remotion.Dirty = true
	a.remotion.call = func(method string, payload map[string]any, done func(json.RawMessage, error)) {
		done(nil, &dsh.RequestError{Code: "remotion/http-error", Message: "revision changed", Details: json.RawMessage(`{"status":409}`)})
	}
	a.remotionSave()
	if !a.remotion.Dirty || a.remotion.Form.Title != "unsaved" || a.remotion.Selected.Revision != 7 || a.remotion.Error == "" || a.remotion.Busy {
		t.Fatal("conflict lost the draft or claimed a save")
	}
}

func TestRemotionStudioOnlyAcceptsLoopbackHTTP(t *testing.T) {
	for _, value := range []string{"http://127.0.0.1:4321", "http://localhost:4321/", "http://[::1]:4321/"} {
		if !remotionStudioURL(value) {
			t.Fatalf("valid Studio rejected: %s", value)
		}
	}
	for _, value := range []string{"https://localhost:4321", "http://example.com:4321", "http://user:password@localhost:4321", "file:///project", "http://localhost"} {
		if remotionStudioURL(value) {
			t.Fatalf("non-Studio target accepted: %s", value)
		}
	}
}

// This opt-in test executes the installed plugin's real MediaWorkbench.fetch and
// disk-backed MediaStore. The GUI projects real create/update/list responses.
func TestRemotionRealWorkbenchReadbackPreservesDraft(t *testing.T) {
	packageRoot := os.Getenv("DSH_REMOTION_TEST_PACKAGE")
	if packageRoot == "" {
		t.Skip("set DSH_REMOTION_TEST_PACKAGE to the installed dsh-remotion package")
	}
	module := filepath.Join(packageRoot, "lib", "media-workbench.js")
	if _, err := os.Stat(module); err != nil {
		t.Fatal(err)
	}
	nodeName := "node"
	if runtime.GOOS == "windows" {
		nodeName = "node.exe"
	}
	node, err := exec.LookPath(nodeName)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "real-remotion-data")
	a := &desktop{}
	a.remotion.call = func(method string, payload map[string]any, done func(json.RawMessage, error)) {
		if method != "request" {
			t.Fatalf("unexpected method %s", method)
		}
		input, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		const script = `import {pathToFileURL} from 'node:url';
const {MediaWorkbench}=await import(pathToFileURL(process.argv[1]).href);
const workbench=new MediaWorkbench('remotion',process.argv[2]);
try { const response=await workbench.fetch(new Request('http://127.0.0.1/api/dsh-remotion/workbench',{method:'POST',headers:{'content-type':'application/json','x-dsh-media':'1'},body:process.argv[3]})); console.log(JSON.stringify({status:response.status,...await response.json()})); } finally {workbench.dispose();}`
		cmd := exec.CommandContext(ctx, node, "--input-type=module", "-e", script, module, root, string(input))
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("real MediaWorkbench: %v: %s", err, output)
		}
		var result struct {
			OK      bool            `json:"ok"`
			Status  int             `json:"status"`
			Value   json.RawMessage `json:"value"`
			Message string          `json:"message"`
		}
		if err := json.Unmarshal(output, &result); err != nil {
			t.Fatalf("decode real response: %v: %s", err, output)
		}
		if !result.OK {
			done(nil, errors.New(result.Message))
			return
		}
		done(result.Value, nil)
	}
	a.remotionRefresh()
	if a.remotion.Error != "" || len(a.remotion.Catalog.Templates) != 3 {
		t.Fatalf("real catalog: %+v error=%s", a.remotion.Catalog, a.remotion.Error)
	}
	a.remotionSelect("new")
	a.remotion.Form.Title, a.remotion.Form.Body, a.remotion.Dirty = "真实工程", "用真实插件保存，不用假工程存储。", true
	a.remotionSave()
	if a.remotion.Error != "" || a.remotion.Selected == nil || a.remotion.Selected.Revision != 1 || len(a.remotion.Catalog.Projects) != 1 {
		t.Fatalf("real create/readback: %+v error=%s", a.remotion.Selected, a.remotion.Error)
	}
	id := a.remotion.Selected.ID
	a.remotion.Form.Title, a.remotion.Dirty = "更新后的工程", true
	a.remotionSave()
	if a.remotion.Error != "" || a.remotion.Selected.Revision != 2 || a.remotion.Catalog.Projects[0].Title != "更新后的工程" {
		t.Fatalf("real update/readback failed: selected=%+v error=%s", a.remotion.Selected, a.remotion.Error)
	}
	a.remotion.Form.Title, a.remotion.Dirty = "尚未保存的标题", true
	a.remotionRefresh()
	if a.remotion.Form.Title != "尚未保存的标题" || !a.remotion.Dirty || a.remotion.Catalog.Projects[0].Title != "更新后的工程" {
		t.Fatal("real refresh overwrote the draft")
	}
	a.remotionSelect("new")
	if a.remotion.PendingSelection != "new" || a.remotion.Selected.ID != id {
		t.Fatal("navigation discarded an unsaved project")
	}
	a.remotion.Dirty = false
	a.remotion.PendingSelection = ""
	a.remotion.Selected.Revision = 1
	a.remotion.Form.Title, a.remotion.Dirty = "冲突草稿", true
	a.remotionSave()
	if a.remotion.Error == "" || !a.remotion.Dirty || a.remotion.Form.Title != "冲突草稿" {
		t.Fatal("real revision conflict did not retain the draft")
	}
	if !strings.Contains(a.remotion.Error, "修订") && !strings.Contains(a.remotion.Error, "更新") {
		t.Logf("actual conflict: %s", a.remotion.Error)
	}
	a.remotionSelect("reload")
	if a.remotion.PendingSelection != "reload" {
		t.Fatal("conflict recovery did not ask before discarding changes")
	}
	a.remotion.Dirty = false
	a.remotionSelect("reload")
	if a.remotion.Error != "" || a.remotion.Selected.Revision != 2 || a.remotion.Form.Title != "更新后的工程" || a.remotion.Dirty {
		t.Fatal("explicit reload did not recover the saved revision")
	}
	t.Logf("real plugin project=%s revision=2 create/update/list/conflict/reload verified", id)
}
