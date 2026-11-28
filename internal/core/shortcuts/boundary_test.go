package shortcuts_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"dsh-mygo/internal/core/shortcuts"
)

func TestNormalizePhysicalPairOwnsItsResult(t *testing.T) {
	binding := &shortcuts.Binding{Code: "KeyZ", SecondCode: "KeyA", Modifiers: []string{"primary", "shift", "primary"}}
	original := &shortcuts.Binding{Code: "KeyZ", SecondCode: "KeyA", Modifiers: []string{"primary", "shift", "primary"}}
	normal, err := shortcuts.Normalize(binding, "macos")
	if err != nil {
		t.Fatal(err)
	}
	want := &shortcuts.Binding{Code: "KeyA", SecondCode: "KeyZ", Modifiers: []string{"shift", "meta"}}
	if !reflect.DeepEqual(normal, want) || !reflect.DeepEqual(binding, original) {
		t.Fatalf("normal=%+v original=%+v", normal, binding)
	}
	if key := shortcuts.BindingKey(normal); key != "shift+meta+KeyA+KeyZ" {
		t.Fatalf("physical pair key=%q", key)
	}
	if label := shortcuts.Label(normal, "macos"); label != "⇧⌘A Z" {
		t.Fatalf("physical pair label=%q", label)
	}
	normal.Code, normal.Modifiers[0] = "F1", "control"
	if !reflect.DeepEqual(binding, original) {
		t.Fatal("normalized result aliases the caller's binding")
	}
	if normal, err := shortcuts.Normalize(nil, "windows"); normal != nil || err != nil {
		t.Fatalf("disabled binding=%+v error=%v", normal, err)
	}
}

func TestPhysicalBindingValidationAndPlatformPolicy(t *testing.T) {
	for _, code := range []string{"F25", "KeyAA", "Unknown"} {
		if _, err := shortcuts.Normalize(&shortcuts.Binding{Code: code}, "windows"); err == nil {
			t.Errorf("unsupported physical code %q accepted", code)
		}
	}
	for _, binding := range []*shortcuts.Binding{
		{Code: "KeyA", SecondCode: "KeyA"},
		{Code: "KeyA", Modifiers: []string{"command"}},
	} {
		if _, err := shortcuts.Normalize(binding, "windows"); err == nil {
			t.Errorf("invalid binding accepted: %+v", binding)
		}
	}
	cases := []struct {
		name, platform, code, second, modifier, issue, label string
	}{
		{"windows", "windows", "KeyQ", "", "primary", "", "Ctrl+Q"},
		{"macos", "macos", "KeyQ", "", "primary", "", "⌘Q"},
		{"linux reserved edit", "linux", "KeyQ", "", "primary", "reserved", "Ctrl Q"},
		{"linux plain key", "linux", "F24", "", "", "modifier-required", "F24"},
		{"linux pair", "linux", "KeyA", "KeyB", "control", "unsupported-key", "Ctrl A B"},
		{"linux alt enter", "linux", "Enter", "", "alt", "", "Alt Enter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			binding := &shortcuts.Binding{Code: tc.code, SecondCode: tc.second}
			if tc.modifier != "" {
				binding.Modifiers = []string{tc.modifier}
			}
			normal, err := shortcuts.Normalize(binding, tc.platform)
			if err != nil {
				t.Fatal(err)
			}
			if issue := shortcuts.BindingIssue(normal, tc.platform); issue != tc.issue {
				t.Fatalf("issue=%q want %q", issue, tc.issue)
			}
			if label := shortcuts.Label(normal, tc.platform); label != tc.label {
				t.Fatalf("label=%q want %q", label, tc.label)
			}
		})
	}
}

func TestDocumentPreservesDormantDisabledAndOtherPlatformBindings(t *testing.T) {
	raw := []byte(`{"schemaVersion":2,"profiles":{"desktop:windows":{"session.search":null,"plugin.dormant":{"code":"KeyZ","secondCode":"KeyA","modifiers":["primary"]}},"web:macos":{"plugin.hidden":{"code":"F24","modifiers":["alt"]}},"desktop:linux":{}}}`)
	document, issue := shortcuts.ParseDocument(raw)
	if issue != "" {
		t.Fatal(issue)
	}
	if binding, exists := document.Profiles["desktop:windows"]["session.search"]; !exists || binding != nil {
		t.Fatal("an explicit disabled binding was lost")
	}
	pair := document.Profiles["desktop:windows"]["plugin.dormant"]
	if pair == nil || pair.Code != "KeyZ" || pair.SecondCode != "KeyA" || pair.Modifiers[0] != "primary" {
		t.Fatalf("stored physical binding was rewritten: %+v", pair)
	}
	copy := shortcuts.CopyDocument(document)
	copy.Profiles["desktop:windows"]["plugin.dormant"].Code = "F1"
	copy.Profiles["desktop:windows"]["plugin.dormant"].Modifiers[0] = "alt"
	if pair.Code != "KeyZ" || pair.Modifiers[0] != "primary" {
		t.Fatal("editing a copied binding changed the accepted document")
	}
	if binding, exists := copy.Profiles["desktop:windows"]["session.search"]; !exists || binding != nil {
		t.Fatal("copying a document lost an explicit disabled binding")
	}
	delete(copy.Profiles["desktop:windows"], "plugin.dormant")
	copy.Profiles["desktop:linux"]["plugin.new"] = nil
	delete(copy.Profiles, "web:macos")
	if document.Profiles["desktop:windows"]["plugin.dormant"] == nil || len(document.Profiles["desktop:linux"]) != 0 || document.Profiles["web:macos"] == nil {
		t.Fatal("editing copied profile maps changed the accepted document")
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, issue := shortcuts.ParseDocument(encoded)
	if issue != "" || !reflect.DeepEqual(document, roundTrip) {
		t.Fatalf("document round trip changed profiles: issue=%q document=%+v", issue, roundTrip)
	}
	binding, err := shortcuts.ParseBinding(json.RawMessage("null"))
	if err != nil || binding != nil {
		t.Fatalf("explicit null binding=%+v error=%v", binding, err)
	}
}

func TestDocumentRejectsUnsupportedSchemasAndMalformedBindings(t *testing.T) {
	cases := []struct{ name, raw, issue string }{
		{"empty", "", "invalid"},
		{"future", `{"schemaVersion":3,"profiles":{}}`, "future"},
		{"unknown field", `{"schemaVersion":1,"profiles":{},"extra":true}`, "invalid"},
		{"unknown profile", `{"schemaVersion":1,"profiles":{"native:windows":{}}}`, "invalid"},
		{"null profile", `{"schemaVersion":1,"profiles":{"desktop:windows":null}}`, "invalid"},
		{"invalid command", `{"schemaVersion":1,"profiles":{"desktop:windows":{"single":null}}}`, "invalid"},
		{"version one pair", `{"schemaVersion":1,"profiles":{"desktop:windows":{"plugin.test":{"code":"KeyA","secondCode":"KeyB","modifiers":[]}}}}`, "invalid"},
		{"unknown binding field", `{"schemaVersion":2,"profiles":{"desktop:windows":{"plugin.test":{"code":"KeyA","modifiers":[],"extra":true}}}}`, "invalid"},
		{"null modifiers", `{"schemaVersion":2,"profiles":{"desktop:windows":{"plugin.test":{"code":"KeyA","modifiers":null}}}}`, "invalid"},
		{"empty second code", `{"schemaVersion":2,"profiles":{"desktop:windows":{"plugin.test":{"code":"KeyA","secondCode":"","modifiers":[]}}}}`, "invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, issue := shortcuts.ParseDocument([]byte(tc.raw)); issue != tc.issue {
				t.Fatalf("issue=%q want %q", issue, tc.issue)
			}
		})
	}
	defaults, issue := shortcuts.ParseDocument(nil)
	if issue != "" || defaults.SchemaVersion != 1 || defaults.Profiles == nil || len(defaults.Profiles) != 0 {
		t.Fatalf("missing file defaults=%+v issue=%q", defaults, issue)
	}
}

func TestEffectiveBindingsKeepOverridePrecedenceAndFixedReservations(t *testing.T) {
	definitions := []shortcuts.Definition{
		{ID: "session.alpha", Default: &shortcuts.Binding{Code: "KeyA", Modifiers: []string{"primary"}}},
		{ID: "session.beta", Default: &shortcuts.Binding{Code: "KeyB", Modifiers: []string{"primary"}}},
		{ID: "fixed.enter", Fixed: []shortcuts.Binding{{Code: "Enter", Modifiers: []string{}}}},
	}
	document := shortcuts.Document{SchemaVersion: 2, Profiles: map[string]map[string]*shortcuts.Binding{
		"desktop:windows": {"session.alpha": {Code: "KeyB", Modifiers: []string{"primary"}}, "plugin.dormant": nil},
	}}
	rows := shortcuts.Effective(definitions, document, "windows")
	if !rows[0].Modified || len(rows[0].Conflicts) != 0 || !reflect.DeepEqual(rows[1].Conflicts, []string{"session.alpha"}) {
		t.Fatalf("explicit override must displace the other default: %+v", rows)
	}
	if len(rows) != 3 || rows[2].Binding != nil || rows[2].Fixed == nil {
		t.Fatalf("dormant or fixed entries changed the editable catalog: %+v", rows)
	}
	rows[0].Binding.Modifiers[0] = "alt"
	if document.Profiles["desktop:windows"]["session.alpha"].Modifiers[0] != "primary" || definitions[0].Default.Modifiers[0] != "primary" {
		t.Fatal("effective normalized binding aliases an input")
	}
	document.Profiles["desktop:windows"]["session.beta"] = &shortcuts.Binding{Code: "KeyB", Modifiers: []string{"primary"}}
	rows = shortcuts.Effective(definitions, document, "windows")
	if !reflect.DeepEqual(rows[0].Conflicts, []string{"session.beta"}) || !reflect.DeepEqual(rows[1].Conflicts, []string{"session.alpha"}) {
		t.Fatalf("two explicit overrides must report each other: %+v", rows)
	}
	document.Profiles["desktop:windows"]["session.alpha"] = &shortcuts.Binding{Code: "Enter", Modifiers: []string{}}
	rows = shortcuts.Effective(definitions, document, "windows")
	if !reflect.DeepEqual(rows[0].Conflicts, []string{"fixed.enter"}) {
		t.Fatalf("fixed input reservation was lost: %+v", rows[0])
	}
	document.Profiles["desktop:windows"]["session.alpha"] = nil
	rows = shortcuts.Effective(definitions, document, "windows")
	if !rows[0].Modified || rows[0].Binding != nil || len(rows[0].Conflicts) != 0 {
		t.Fatalf("disabled override fell back to its default: %+v", rows[0])
	}
}

func TestSimultaneousPairsOverlapTheirComponentKeys(t *testing.T) {
	pair := &shortcuts.Binding{Code: "KeyA", SecondCode: "KeyB", Modifiers: []string{"control"}}
	reversed := &shortcuts.Binding{Code: "KeyB", SecondCode: "KeyA", Modifiers: []string{"control"}}
	if !shortcuts.Overlap(pair, reversed) || !shortcuts.Overlap(pair, &shortcuts.Binding{Code: "KeyB", Modifiers: []string{"control"}}) {
		t.Fatal("simultaneously held physical keys lost their overlap")
	}
	if shortcuts.Overlap(pair, nil) || shortcuts.Overlap(pair, &shortcuts.Binding{Code: "KeyB", Modifiers: []string{"alt"}}) {
		t.Fatal("disabled or differently modified binding overlaps the pair")
	}
}

func TestCatalogResultsCannotChangeLaterCatalogs(t *testing.T) {
	catalog := shortcuts.Definitions("windows")
	want := shortcuts.Definitions("windows")
	catalog[0].ID, catalog[0].Aliases[0], catalog[0].Default.Code = "changed.id", "changed alias", "F24"
	catalog[0].Default.Modifiers[0] = "alt"
	for i := range catalog {
		if catalog[i].ID == "fixed.newline" {
			catalog[i].Fixed[0].Code, catalog[i].Fixed[0].Modifiers[0] = "F24", "alt"
		}
	}
	if fresh := shortcuts.Definitions("windows"); !reflect.DeepEqual(fresh, want) {
		t.Fatal("a caller changed the shared catalog or its nested bindings")
	}
	if label := shortcuts.Label(&shortcuts.Binding{Code: "Slash"}, "windows"); label != "/" {
		t.Fatalf("physical key label table changed: %q", label)
	}
}

func TestCatalogRetainsProductOrderAndPlatformDefaults(t *testing.T) {
	for _, platform := range []string{"windows", "macos", "linux"} {
		catalog := shortcuts.Definitions(platform)
		if catalog[0].ID != "shortcuts.open" || catalog[8].ID != "settings.open" || catalog[9].ID != "fontSize.increase" {
			t.Fatalf("%s catalog lost the product order", platform)
		}
		lastInput := ""
		for _, definition := range catalog {
			if definition.Group == "input" {
				lastInput = definition.ID
			}
			if definition.ID == "session.toggleRead" && (definition.Default == nil) != (platform == "linux") {
				t.Fatalf("%s mark-read default=%+v", platform, definition.Default)
			}
		}
		if lastInput != "response.stop" {
			t.Fatalf("%s last input operation=%q", platform, lastInput)
		}
	}
}

func TestCommandValidationAndConflictMessagesUsePublicBehavior(t *testing.T) {
	for _, id := range []string{"session.new", "plugin.test-9", "plugin.TEST"} {
		if !shortcuts.ValidCommandID(id) {
			t.Errorf("valid command %q rejected", id)
		}
	}
	for _, id := range []string{"session", ".session.new", "Session.new", "plugin.1test", "session.new\n"} {
		if shortcuts.ValidCommandID(id) {
			t.Errorf("invalid command %q accepted", id)
		}
	}
	ids := []string{"session.search", "plugin.hidden"}
	definitions := shortcuts.Definitions("windows")
	if message := shortcuts.ConflictMessage(ids, definitions, true); message != "Already used by “Search sessions, plugin.hidden”" {
		t.Fatalf("English conflict=%q", message)
	}
	if message := shortcuts.ConflictMessage(ids, definitions, false); message != "已被「搜索会话、plugin.hidden」占用" {
		t.Fatalf("Chinese conflict=%q", message)
	}
}
