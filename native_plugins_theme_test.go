package main

import "testing"

func TestNativeThemeServiceSnapshotAndOverrides(t *testing.T) {
	dark := true
	service := newNativeThemeService(func() bool { return dark })
	snapshot := service.snapshot()
	active, ok := snapshot["active"].(map[string]any)
	if !ok {
		t.Fatalf("snapshot active = %T", snapshot["active"])
	}
	tokens, ok := active["tokens"].(map[string]any)
	if !ok || len(tokens) != 450 {
		t.Fatalf("snapshot tokens = %d, want 450", len(tokens))
	}
	if got := tokens["--dsw-alias-bg-base"]; got != "rgb(21, 21, 23)" {
		t.Fatalf("dark bg-base = %v", got)
	}
	dispose := service.overrideTokens("test", map[string]any{"--dsw-alias-bg-base": "rgb(1, 2, 3)"})
	snapshot = service.snapshot()
	active = snapshot["active"].(map[string]any)
	tokens = active["tokens"].(map[string]any)
	if got := tokens["--dsw-alias-bg-base"]; got != "rgb(1, 2, 3)" {
		t.Fatalf("overridden bg-base = %v", got)
	}
	if inspect := service.inspectTokens(); len(inspect) != 450 {
		t.Fatalf("inspect tokens = %d, want 450", len(inspect))
	}
	dispose()
	snapshot = service.snapshot()
	tokens = snapshot["active"].(map[string]any)["tokens"].(map[string]any)
	if got := tokens["--dsw-alias-bg-base"]; got != "rgb(21, 21, 23)" {
		t.Fatalf("bg-base after dispose = %v", got)
	}
	dark = false
	snapshot = service.snapshot()
	tokens = snapshot["active"].(map[string]any)["tokens"].(map[string]any)
	if got := tokens["--dsw-alias-bg-base"]; got != "rgb(255, 255, 255)" {
		t.Fatalf("light bg-base = %v", got)
	}
}
