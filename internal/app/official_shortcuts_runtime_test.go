package app

import (
	"context"
	"dsh-mygo/internal/plugins/nativeplugin"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func shortcutServiceFixture(t *testing.T) (*desktop, *nativeShortcutsService) {
	t.Helper()
	a := &desktop{stateDir: t.TempDir()}
	return a, a.nativeShortcutsService()
}
func shortcutServiceRevision(s *nativeShortcutsService) any {
	return s.GetShortcutSnapshot()["config"].(map[string]any)["revision"]
}
func shortcutServiceEdit(t *testing.T, s *nativeShortcutsService, edit map[string]any, revision any) map[string]any {
	t.Helper()
	result, err := s.EditShortcuts(context.Background(), edit, revision)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestNativeShortcutsEditPersistsAndRefusesStaleExternalChange(t *testing.T) {
	a, service := shortcutServiceFixture(t)
	changes := 0
	off := service.SubscribeShortcuts(func() { changes++ })
	revision := shortcutServiceRevision(service)
	result := shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": map[string]any{"code": "KeyY", "modifiers": []string{"primary"}}}, revision)
	if result["status"] != "saved" {
		t.Fatalf("edit=%v", result)
	}
	raw, err := os.ReadFile(a.shortcutState().path)
	if err != nil {
		t.Fatal(err)
	}
	document, parseErr := parseOfficialShortcutDocument(raw)
	if parseErr != "" {
		t.Fatal(parseErr)
	}
	var saved *officialShortcutBinding
	for _, row := range effectiveOfficialShortcuts(officialShortcutDefinitions(officialShortcutPlatform()), document, officialShortcutPlatform()) {
		if row.ID == "session.search" {
			saved = row.Binding
		}
	}
	if saved == nil || saved.Code != "KeyY" || changes == 0 {
		t.Fatalf("saved=%v publications=%d", saved, changes)
	}
	revision = shortcutServiceRevision(service)
	external := officialShortcutDocument{SchemaVersion: 1, Profiles: map[string]map[string]*officialShortcutBinding{}}
	data, _ := json.Marshal(external)
	if err := os.WriteFile(a.shortcuts.path, data, 0600); err != nil {
		t.Fatal(err)
	}
	result = shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": nil}, revision)
	if result["status"] != "stale" {
		t.Fatalf("external revision=%v", result)
	}
	off()
	before := changes
	revision = shortcutServiceRevision(service)
	result = shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": nil}, revision)
	if result["status"] != "saved" || changes != before {
		t.Fatalf("clear=%v subscriptions=%d/%d", result, changes, before)
	}
	document, _ = parseOfficialShortcutDocument(mustReadShortcutFile(t, a.shortcuts.path))
	profile := document.Profiles["desktop:"+officialShortcutPlatform()]
	if binding, ok := profile["session.search"]; !ok || binding != nil {
		t.Fatalf("disabled command not persisted: %v", profile)
	}
}
func mustReadShortcutFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestNativeShortcutsFailedWriteRecoversWithoutPublishingDraft(t *testing.T) {
	a, service := shortcutServiceFixture(t)
	blocker := filepath.Join(t.TempDir(), "file-parent")
	if err := os.WriteFile(blocker, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	a.shortcuts.path = filepath.Join(blocker, "shortcuts.json")
	a.publishNativeShortcuts()
	revision := shortcutServiceRevision(service)
	result := shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": nil}, revision)
	if result["status"] != "write-failed" {
		t.Fatalf("write failure=%v", result)
	}
	if len(a.shortcuts.document.Profiles) != 0 {
		t.Fatal("failed write published a draft")
	}
	a.shortcuts.path = filepath.Join(t.TempDir(), "shortcuts.json")
	a.publishNativeShortcuts()
	result = shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": nil}, shortcutServiceRevision(service))
	if result["status"] != "saved" {
		t.Fatalf("recovery=%v", result)
	}
}

func TestNativeShortcutsFixedCatalogReservationsAndDisposal(t *testing.T) {
	_, service := shortcutServiceFixture(t)
	changes := 0
	off := service.SubscribeShortcuts(func() { changes++ })
	defer off()
	entry := map[string]any{"id": "fixture.fixed", "label": "Fixed action", "group": "input", "keys": []string{"Ctrl+Y"}, "bindings": []map[string]any{{"code": "KeyY", "modifiers": []string{"primary"}}}}
	dispose, err := service.RegisterFixedShortcut(entry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.RegisterFixedShortcut(entry); err == nil {
		t.Fatal("duplicate fixed id accepted")
	}
	described, err := service.DescribeShortcutBinding(map[string]any{"code": "KeyY", "modifiers": []string{"primary"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(described["conflicts"].([]string)) != 1 || described["conflicts"].([]string)[0] != "fixture.fixed" {
		t.Fatalf("fixed reservation=%v", described)
	}
	result := shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": map[string]any{"code": "KeyY", "modifiers": []string{"primary"}}}, shortcutServiceRevision(service))
	if result["status"] != "conflict" {
		t.Fatalf("fixed binding was assignable=%v", result)
	}
	dispose()
	dispose()
	result = shortcutServiceEdit(t, service, map[string]any{"type": "set", "id": "session.search", "binding": map[string]any{"code": "KeyY", "modifiers": []string{"primary"}}}, shortcutServiceRevision(service))
	if result["status"] != "saved" || changes < 2 {
		t.Fatalf("released binding=%v publications=%d", result, changes)
	}
}

func TestNativeShortcutsFixedInputAfterLocalAndRecordingLifetime(t *testing.T) {
	a, service := shortcutServiceFixture(t)
	local, observed, unhandled := 0, 0, 0
	off := service.ObserveFixedShortcut(func(input map[string]any) bool {
		if input["type"] != "keydown" {
			return false
		}
		observed++
		gesture := input["gesture"].(map[string]any)
		if gesture["defaultPrevented"] != true {
			unhandled++
			return true
		}
		return false
	})
	view := ui.NewTester(func(c *ui.Context) {
		a.installOfficialShortcuts(c)
		ui.ButtonBase(c).Label("local").Size(80, 24).Focus().HandleInput(func(input ui.InputEvent) bool {
			if input.Kind == ui.InputKeyDown && input.Key == ui.KeyEscape {
				local++
				return true
			}
			return false
		})
	}, 200, 100)
	view.Frame()
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if local != 1 || observed != 1 || unhandled != 0 {
		t.Fatalf("local=%d observed=%d unhandled=%d", local, observed, unhandled)
	}
	owner := new(int)
	if err := service.SetShortcutRecording(owner, true); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyY)
	view.Frame()
	if observed != 1 {
		t.Fatal("recording delivered fixed input")
	}
	if err := service.SetShortcutRecording(owner, false); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyY)
	view.Frame()
	if unhandled != 1 {
		t.Fatalf("recording did not release: %d", unhandled)
	}
	off()
	view.Key(0, ui.KeyY)
	view.Frame()
	if unhandled != 1 {
		t.Fatal("disposed fixed observer fired")
	}
}

type nativeShortcutBindingProbe struct{ binding *nativeplugin.ServiceBinding }

func (p *nativeShortcutBindingProbe) BindNativeService(binding *nativeplugin.ServiceBinding) any {
	p.binding = binding
	return map[string]any{}
}

func TestNativeShortcutsFixedSequenceResetsOnPointerFocusAndModal(t *testing.T) {
	a, service := shortcutServiceFixture(t)
	armed, fired, focus := false, 0, 1
	off := service.ObserveFixedShortcut(func(input map[string]any) bool {
		if input["type"] == "reset" {
			armed = false
			return false
		}
		if input["type"] != "keydown" {
			return false
		}
		code := input["gesture"].(map[string]any)["code"]
		if code == "KeyZ" && armed {
			fired++
		}
		armed = code == "KeyY"
		return true
	})
	defer off()
	view := ui.NewTester(func(c *ui.Context) {
		a.installOfficialShortcuts(c)
		ui.Row(c).Children(func() {
			ui.ButtonBase(c).Label("first").Size(70, 24).FocusBind(&focus, 1)
			ui.ButtonBase(c).Label("second").Size(70, 24).FocusBind(&focus, 2)
		})
	}, 200, 100)
	view.Frame()
	press := func(code ui.KeyCode) { view.CodeDown(0, code); view.CodeUp(0, code) }
	press(ui.CodeKeyY)
	press(ui.CodeKeyZ)
	if fired != 1 {
		t.Fatalf("initial sequence=%d", fired)
	}
	for _, name := range []string{"pointer", "focus", "modal"} {
		t.Run(name, func(t *testing.T) {
			before := fired
			press(ui.CodeKeyY)
			switch name {
			case "pointer":
				if err := view.Click("first"); err != nil {
					t.Fatal(err)
				}
			case "focus":
				focus = 2
				view.Frame()
				focus = 1
				view.Frame()
			case "modal":
				a.paletteOpen = true
				view.Frame()
				a.paletteOpen = false
				view.Frame()
			}
			press(ui.CodeKeyZ)
			if fired != before {
				t.Fatalf("sequence survived %s reset", name)
			}
			press(ui.CodeKeyY)
			press(ui.CodeKeyZ)
			if fired != before+1 {
				t.Fatalf("sequence did not recover after %s", name)
			}
		})
	}
}

func TestNativeShortcutsGojaEditsFixedConsumeAndVMDisposal(t *testing.T) {
	a, service := shortcutServiceFixture(t)
	probe := &nativeShortcutBindingProbe{}
	document := `{"version":0,"plugin":{"name":"@test/shortcuts","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"text","value":"shortcuts"}}}`
	logic := `globalThis.__np={apply:function(ctx){
  ctx.inject('probe');var shortcuts=ctx.shortcuts;
  globalThis.changes=0;globalThis.first=0;globalThis.secondPrevented=false;
  shortcuts.catalog.subscribe(function(){changes++});
  shortcuts.registerFixed({id:'fixture.native',label:function(){return 'Fixture'},keys:['Ctrl+Y'],group:'input',bindings:[{code:'KeyY',modifiers:['control','alt']}]});
  shortcuts.observeFixedInput(function(event){if(event.type==='keydown'){first++;if(!event.gesture.defaultPrevented)event.consume()}});
  shortcuts.observeFixedInput(function(event){if(event.type==='keydown')secondPrevented=event.gesture.defaultPrevented});
  globalThis.edit=function(){globalThis.result=null;shortcuts.edit({type:'set',id:'session.search',binding:null},shortcuts.config.getSnapshot().revision).then(function(value){result=value},function(error){result={status:'rejected',message:String(error)}})};
  globalThis.record=function(){return shortcuts.recording(true)};
  globalThis.inspect=function(){return {first:first,secondPrevented:secondPrevented,changes:changes,result:globalThis.result,stable:shortcuts.catalog.getSnapshot()===shortcuts.catalog.getSnapshot()}};
 }}`
	runtime, err := nativeplugin.LoadDocument([]byte(document), []byte(logic), nativeplugin.Options{Services: map[string]any{"nativeShortcuts": service, "probe": probe}})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	view := ui.NewTester(runtime.View, 200, 100)
	view.Frame()
	evaluate := func(code string) any {
		t.Helper()
		var result any
		err := probe.binding.Call(func() {
			value, runErr := probe.binding.VM().RunString(code)
			if runErr != nil {
				t.Error(runErr)
				return
			}
			result = value.Export()
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if !service.dispatchInput(map[string]any{"type": "keydown", "gesture": map[string]any{"code": "Escape", "defaultPrevented": false}, "context": map[string]any{"region": "page", "source": "keyboard", "modal": nil, "target": nil}}) {
		t.Fatal("JS consume did not reach native dispatch")
	}
	state := evaluate("inspect()").(map[string]any)
	if state["first"] != int64(1) || state["secondPrevented"] != true || state["stable"] != true {
		t.Fatalf("Goja input=%v", state)
	}
	evaluate("edit()")
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for {
		view.Frame()
		state = evaluate("inspect()").(map[string]any)
		if state["result"] != nil {
			break
		}
		select {
		case <-deadline.C:
			t.Fatal("edit Promise did not settle")
		case <-tick.C:
		}
	}
	if state["result"].(map[string]any)["status"] != "saved" || state["changes"] == int64(0) {
		t.Fatalf("edit Promise=%v", state)
	}
	documentValue, _ := parseOfficialShortcutDocument(mustReadShortcutFile(t, a.shortcuts.path))
	if value, ok := documentValue.Profiles["desktop:"+officialShortcutPlatform()]["session.search"]; !ok || value != nil {
		t.Fatal("Goja edit was not persisted")
	}
	evaluate("record()")
	if !service.isRecording() {
		t.Fatal("recording gate waited for Promise settlement")
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if len(service.recording) != 0 || len(service.fixed) != 0 || len(service.inputs) != 0 || len(service.listeners) != 0 {
		t.Fatalf("VM retained recording=%d fixed=%d input=%d catalog=%d", len(service.recording), len(service.fixed), len(service.inputs), len(service.listeners))
	}
}
