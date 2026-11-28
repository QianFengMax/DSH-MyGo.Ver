package nativeplugin

// ir_schema_test.go pins the np-compiler schema additions that both sides of
// the IR boundary must agree on (`tools/native-plugin-compiler/src/ir.ts` and
// this file). The documents it reads live in
// tests/native-plugin/fixtures/np-schema-parity so the TypeScript `validate()`
// test and the Go loader read the very same bytes.
//
// Official sources for the shapes: packages/client/ui-slots/src/index.ts
// (SlotKind :101, SlotScope :104, SlotSpec/ChildrenDecl :165-182, KindOptions
// :802-846, BaseOptions :864-887) and each slot's `interface SlotMap` row.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func readSchemaFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "tests", "native-plugin", "fixtures", "np-schema-parity", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

// TestIRSchemaParityValidDocument loads the shared parity document and checks
// every added field survives the typed decode: plugin.inject, the slot key,
// priority, select, children declaration (with its own inject face), store,
// locale, inject and labelExpr, plus the hoc slot-node children/entryKey and
// the children node.
func TestIRSchemaParityValidDocument(t *testing.T) {
	ir, err := ParseIR(readSchemaFixture(t, "valid.json"))
	if err != nil {
		t.Fatalf("valid.json must load, got %v", err)
	}
	services, err := ir.Plugin.ServiceInject()
	if err != nil {
		t.Fatalf("plugin.inject: %v", err)
	}
	wantServices := []string{"slots", "locale", "remote", "remote.actionCards"}
	if len(services) != len(wantServices) {
		t.Fatalf("plugin.inject = %v, want %v", services, wantServices)
	}
	for i, want := range wantServices {
		if services[i] != want {
			t.Fatalf("plugin.inject[%d] = %q, want %q", i, services[i], want)
		}
	}
	if len(ir.Slots) != 4 {
		t.Fatalf("slots = %d, want 4", len(ir.Slots))
	}

	session := ir.Slots[0]
	if session.Name != "rightbar.session" {
		t.Fatalf("slots[0].name = %q", session.Name)
	}
	if session.Locale == nil || string(session.Locale) != `"sidebarRight"` {
		t.Fatalf("slots[0].locale = %s, want the sidebarRight namespace", session.Locale)
	}
	if session.Store == nil || string(session.Store) != `"createSidebarRightStore"` {
		t.Fatalf("slots[0].store = %s, want the declared store name", session.Store)
	}
	face, err := session.InjectedFaceNames()
	if err != nil {
		t.Fatalf("slots[0].inject: %v", err)
	}
	if len(face) != 2 || face[0] != "sessionId" || face[1] != "closeTab" {
		t.Fatalf("slots[0].inject = %v, want [sessionId closeTab]", face)
	}
	if session.Children == nil {
		t.Fatal("slots[0].children is missing")
	}
	var children map[string]slotChildSpec
	if err := json.Unmarshal(session.Children, &children); err != nil {
		t.Fatalf("slots[0].children: %v", err)
	}
	tab, ok := children["sidebar.right.pane.tab"]
	if !ok {
		t.Fatalf("slots[0].children = %v, want sidebar.right.pane.tab", children)
	}
	if tab.Kind != "keyed" || tab.Scope != "session" {
		t.Fatalf("child spec = %+v, want keyed/session", tab)
	}

	if ir.Slots[1].Key != "sidebar.close" {
		t.Fatalf("slots[1].key = %q, want sidebar.close", ir.Slots[1].Key)
	}
	if ir.Slots[2].Select == nil || string(ir.Slots[2].Select) != `"s0"` {
		t.Fatalf("slots[2].select = %s, want the s0 selector", ir.Slots[2].Select)
	}
	if ir.Slots[2].Priority != 10 {
		t.Fatalf("slots[2].priority = %d, want 10", ir.Slots[2].Priority)
	}
	if ir.Slots[3].LabelExpr != "e1" {
		t.Fatalf("slots[3].labelExpr = %q, want e1", ir.Slots[3].LabelExpr)
	}

	hoc := ir.Nodes["r1"]
	if hoc == nil || hoc.Kind != KindSlot {
		t.Fatalf("nodes.r1 = %+v, want a slot node", hoc)
	}
	if hoc.EntryKey != "home" {
		t.Fatalf("nodes.r1.entryKey = %q, want home", hoc.EntryKey)
	}
	if len(hoc.Children) != 1 || hoc.Children[0] != "r3" {
		t.Fatalf("nodes.r1.children = %v, want [r3] (the wrapped owner content)", hoc.Children)
	}
	childrenNode := ir.Nodes["r4"]
	if childrenNode == nil || childrenNode.Kind != KindChildren {
		t.Fatalf("nodes.r4 = %+v, want the injected-children node", childrenNode)
	}

	// Document-level locale dictionaries: multi-language table + the flat
	// single-language shorthand (ctx.locale.register(ns, dicts)).
	if ir.Locale == nil {
		t.Fatal("ir.locale is missing")
	}
	var locales map[string]map[string]json.RawMessage
	if err := json.Unmarshal(ir.Locale, &locales); err != nil {
		t.Fatalf("ir.locale: %v", err)
	}
	zh, ok := locales["sidebarRight"]
	if !ok {
		t.Fatalf("ir.locale = %v, want the sidebarRight namespace", locales)
	}
	var tabs map[string]string
	if err := json.Unmarshal(zh["zh"], &tabs); err != nil || tabs["tabs"] != "标签页" {
		t.Fatalf("ir.locale.sidebarRight.zh = %s (%v), want the Chinese text", zh["zh"], err)
	}
	if _, ok := locales["flat"]; !ok {
		t.Fatalf("ir.locale = %v, want the flat namespace", locales)
	}
}

// TestIRSchemaParityRejectsUnknownChildKind checks the failure side of the same
// document pair: a child declaration with a kind outside the official SlotKind
// union (ui-slots/src/index.ts:101) is a load error naming the slot field.
func TestIRSchemaParityRejectsUnknownChildKind(t *testing.T) {
	_, err := ParseIR(readSchemaFixture(t, "invalid-child-kind.json"))
	if err == nil {
		t.Fatal("invalid-child-kind.json must not load")
	}
	var pluginErr *Error
	if !errors.As(err, &pluginErr) {
		t.Fatalf("error is not a nativeplugin *Error: %v", err)
	}
	if pluginErr.Code != CodeSlotKind {
		t.Fatalf("code = %q, want %q (%v)", pluginErr.Code, CodeSlotKind, err)
	}
	if pluginErr.Path != "slots[0].children.rightbar.session.kind" {
		t.Fatalf("path = %q, want slots[0].children.rightbar.session.kind", pluginErr.Path)
	}
}

// TestIRSchemaNewDomainsLoad seats one contribution in each of the five slot
// domains the native host used to refuse (main, rightbar, workspace,
// contextMenu, deliverables). A document naming any of them must load; before
// the domain table was completed it failed as a whole.
func TestIRSchemaNewDomainsLoad(t *testing.T) {
	for _, name := range []string{
		"main", "main.conversation", "rightbar", "rightbar.session",
		"workspace.toast", "workspace.picker.directoryFlow",
		"contextMenu.icon", "contextMenu.content",
		"deliverables.file.actions", "deliverables.review.file.actions",
	} {
		document := `{"version":0,"plugin":{"name":"@mygo-fixture/domain","entry":"logic.js"},
			"styles":{},"components":{"comp1":{"render":"r0","hooks":[]}},
			"nodes":{"r0":{"kind":"element","tag":"div"}},
			"slots":[{"name":"` + name + `","component":"comp1"}]}`
		ir, err := ParseIR([]byte(document))
		if err != nil {
			t.Fatalf("slot %q must load, got %v", name, err)
		}
		if len(ir.Slots) != 1 || ir.Slots[0].Name != name {
			t.Fatalf("slot %q did not round-trip: %+v", name, ir.Slots)
		}
	}
}
