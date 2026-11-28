package nativeplugin

import (
	"path/filepath"
	"testing"
)

func TestSessionStoreSeatRetainsIndependentStateAcrossSwitches(t *testing.T) {
	dir := filepath.Join(fixtureRoot, "ui-jobs-store-locale", "expected")
	runtime, err := LoadDir(dir, Options{Services: map[string]any{"jobs": map[string]any{"state": map[string]any{}}}})
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	seats := ownSlotContributions(runtime.Slots(), "conversation.session.panel.section")
	if len(seats) != 1 {
		t.Fatalf("store seats = %d, want one", len(seats))
	}
	seat := seats[0]
	runtime.SetSession("session-one")
	first := runtime.slotSeatProps(seat, map[string]any{})
	firstActions := first["actions"].(map[string]any)
	firstActions["settledOpened"].(func(...any))(true)
	if got := first["useStore"].(func(any) any)("e1"); got != true {
		t.Fatalf("session one snapshot = %v, want true", got)
	}
	runtime.SetSession("session-two")
	second := runtime.slotSeatProps(seat, map[string]any{})
	if got := second["useStore"].(func(any) any)("e1"); got != false {
		t.Fatalf("session two snapshot = %v, want independent false", got)
	}
	second["actions"].(map[string]any)["settledOpened"].(func(...any))(true)
	runtime.SetSession("session-one")
	revisited := runtime.slotSeatProps(seat, map[string]any{})
	if got := revisited["useStore"].(func(any) any)("e1"); got != true {
		t.Fatalf("revisited session one snapshot = %v, want retained true", got)
	}
}
