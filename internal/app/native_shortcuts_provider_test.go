package app

import (
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
)

func TestNativeShortcutRegistrationAddsDefinition(t *testing.T) {
	a := &desktop{}
	called := false
	dispose := a.registerNativeShortcut(nativeplugin.ShortcutRegistration{
		ID: "plugin.test", Label: "Plugin test", Code: "KeyY", Modifiers: []string{"primary"},
		Run: func() bool { called = true; return true },
	})
	rows := a.shortcutRows()
	found := false
	for _, row := range rows {
		if row.ID == "plugin.test" {
			found = true
			if row.Binding == nil || row.Binding.Code != "KeyY" {
				t.Fatalf("plugin binding = %+v", row.Binding)
			}
			if len(row.Binding.Modifiers) != 1 || row.Binding.Modifiers[0] != "control" {
				t.Fatalf("primary did not normalize to control: %v", row.Binding.Modifiers)
			}
		}
	}
	if !found {
		t.Fatalf("plugin shortcut missing from %d rows", len(rows))
	}
	dispose()
	for _, row := range a.shortcutRows() {
		if row.ID == "plugin.test" {
			t.Fatal("plugin shortcut survived its disposer")
		}
	}
	if called {
		t.Fatal("registration ran without a key")
	}
}
