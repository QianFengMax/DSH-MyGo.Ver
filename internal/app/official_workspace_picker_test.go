package app

import (
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

const nativeWorkspacePickerDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/workspace-picker", "entry": "logic.js", "root": "r0"},
	"components": {"c0": {"render": "r0", "hooks": []}},
	"nodes": {"r0": {"kind": "text", "value": "workspace-picker-flow"}},
	"slots": [{"name": "workspace.picker.directoryFlow", "component": "c0", "title": "Picker"}]
}`

func TestWorkspacePickerRendersPluginFlow(t *testing.T) {
	ir, err := nativeplugin.ParseIR([]byte(nativeWorkspacePickerDocument))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	runtime, err := nativeplugin.New(ir, []byte(`(function () { globalThis.__np = {}; })();`), nativeplugin.Options{})
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	dispose := runtime.RegisterSlots()
	t.Cleanup(dispose)
	t.Cleanup(func() { _ = runtime.Close() })
	a := &desktop{workspacePickerOpen: true}
	a.workspacePickerPath = "."
	view := ui.NewTester(func(c *ui.Context) { a.workspacePickerDialog(c) }, 720, 520)
	view.SetLocale("zh-CN")
	if !view.HasText("workspace-picker-flow") {
		t.Fatalf("workspace picker flow = %v", view.Texts())
	}
}
