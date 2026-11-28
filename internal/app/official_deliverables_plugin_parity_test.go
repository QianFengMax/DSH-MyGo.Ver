package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func TestNativeContributionsDeliverableActionsSettleWithoutPlatformLaunch(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	file := filepath.Join(a.project.Path, "report.txt")
	if err := os.WriteFile(file, []byte("report"), 0600); err != nil {
		t.Fatal(err)
	}
	document := `{"version":0,"plugin":{"name":"contribution/action-errors","entry":"logic.js","root":"actions"},"components":{"actions":{"render":"actions","hooks":[{"kind":"state","slot":0,"init":"idle"}]}},"nodes":{"actions":{"kind":"element","tag":"div","children":["open","reveal","status"]},"open":{"kind":"element","tag":"button","events":{"onClick":"open"},"children":["openLabel"]},"openLabel":{"kind":"text","value":"Run native open"},"reveal":{"kind":"element","tag":"button","events":{"onClick":"reveal"},"children":["revealLabel"]},"revealLabel":{"kind":"text","value":"Run native reveal"},"status":{"kind":"text","expr":"status"}},"slots":[{"name":"deliverables.file.actions","component":"actions"}]}`
	source := `function run(ctx,action){var first=ctx.props.onAction(action,'unavailable-test-application');if(!(first instanceof Promise))throw Error('owner action is not Promise');var duplicate=ctx.props.onAction(action);return Promise.all([first,duplicate]).then(function(results){ctx.setState(0,results[0].kind+':'+(results[0].failure||'none')+':'+results[1].kind)})}globalThis.__np={open:function(ctx){return run(ctx,'open')},reveal:function(ctx){return run(ctx,'reveal')},status:function(ctx){return ctx.state(0)}}`
	var unload func()
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{}, &unload)
	view := ui.NewTester(func(c *ui.Context) { a.nativePluginFileActions(c, file) }, 640, 180)
	await := func(view *ui.Tester, expected string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !view.HasText(expected) && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
			view.Frame()
		}
		if !view.HasText(expected) {
			t.Fatalf("native action did not settle: want=%s texts=%v problems=%+v", expected, view.Texts(), runtime.Problems())
		}
	}
	if err := view.Click("Run native open"); err != nil {
		t.Fatal(err)
	}
	await(view, "failed:openError:skipped")
	if state := a.nativeDeliverableOwnerProps(file); state["pending"] != false {
		t.Fatalf("settled owner remained pending: %v", state)
	}
	if err := view.Click("Run native reveal"); err != nil {
		t.Fatal(err)
	}
	await(view, "failed:revealError:skipped")
	missing := ui.NewTester(func(c *ui.Context) { a.nativePluginFileActions(c, filepath.Join(a.project.Path, "missing.txt")) }, 640, 180)
	if err := missing.Click("Run native open"); err != nil {
		t.Fatal(err)
	}
	await(missing, "skipped:none:skipped")
	nativeContributionProblems(t, runtime)
	unload()
	view.Frame()
	if view.HasText("Run native open") {
		t.Fatal("disposed native action remained visible")
	}
}

func TestNativeContributionsDeliverableMetadataOwnerAuthorization(t *testing.T) {
	a := &desktop{sessionID: "metadata-owner"}
	a.project.Path = t.TempDir()
	file := filepath.Join(a.project.Path, "report.txt")
	if err := os.WriteFile(file, []byte("report"), 0600); err != nil {
		t.Fatal(err)
	}
	props := a.nativeDeliverableOwnerProps(file)
	address := props["actionUrl"].(string)
	if address == "" || address != a.nativeDeliverableOwnerProps(file)["actionUrl"] {
		t.Fatal("metadata capability URL is missing or unstable")
	}
	fetch := &nativeDeliverableFetch{desktop: a}
	for _, tc := range []struct {
		name, address, method string
		status                int
	}{
		{"write", address, "POST", 405},
		{"absolute", "https://example.invalid" + address, "GET", 404},
		{"forged", address + "&owner=forged", "GET", 403},
		{"wrong route", "/api/native/other", "GET", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work, err := fetch.PrepareNativeFetch(tc.address, tc.method)
			if err != nil {
				t.Fatal(err)
			}
			response, err := work(context.Background())
			if err != nil || response.Status != tc.status {
				t.Fatalf("metadata authorization status=%d err=%v; want %d", response.Status, err, tc.status)
			}
		})
	}
	for _, switchOwner := range []func(){func() { a.sessionID = "other-session" }, func() { a.sessionID = "metadata-owner"; a.project.Path = t.TempDir() }} {
		switchOwner()
		work, err := fetch.PrepareNativeFetch(address, "GET")
		if err != nil {
			t.Fatal(err)
		}
		response, err := work(context.Background())
		if err != nil || response.Status != 403 {
			t.Fatalf("old owner URL survived Session/workspace switch: status=%d err=%v", response.Status, err)
		}
	}
}
