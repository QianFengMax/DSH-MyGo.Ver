package entrycustom

import (
	"reflect"
	"testing"
)

// A new pin set is empty and every launcher shows (panel-pins.ts:7,25-26).
func TestNewPins(t *testing.T) {
	pins := NewPins()
	if unpinned := pins.Unpinned(); len(unpinned) != 0 {
		t.Fatalf("Unpinned() = %v, want empty", unpinned)
	}
	if !pins.Pinned("workspace") {
		t.Fatal("a new pin set must leave launchers pinned")
	}
}

// setIdempotent checks that writing the current state is a no-op, mirroring
// panel-pins.ts:31.
func TestPinsSetPinned(t *testing.T) {
	pins := NewPins()
	if !pins.SetPinned("schedules", false) {
		t.Fatal("unpinning changed nothing")
	}
	if pins.Pinned("schedules") {
		t.Fatal("launcher still pinned after unpinning")
	}
	if got := pins.Unpinned(); !reflect.DeepEqual(got, []string{"schedules"}) {
		t.Fatalf("Unpinned() = %v, want [schedules]", got)
	}
	if pins.SetPinned("schedules", false) {
		t.Fatal("repeated unpin reported a change")
	}
	if !pins.SetPinned("schedules", true) {
		t.Fatal("pinning changed nothing")
	}
	if got := pins.Unpinned(); len(got) != 0 {
		t.Fatalf("Unpinned() = %v, want empty after pinning", got)
	}
	if pins.SetPinned("schedules", true) {
		t.Fatal("repeated pin reported a change")
	}
	// Unknown ids are accepted and stay listed so a returning plugin keeps its
	// choice (panel-pins.ts:11).
	if !pins.SetPinned("unregistered", false) {
		t.Fatal("unpinning an unregistered id changed nothing")
	}
	if got := pins.Unpinned(); !reflect.DeepEqual(got, []string{"unregistered"}) {
		t.Fatalf("Unpinned() = %v, want [unregistered]", got)
	}
}

// The fixed panel can never be unpinned (panel-pins.ts:5,31).
func TestPinsFixedPanelIgnored(t *testing.T) {
	pins := NewPins()
	if pins.SetPinned(FixedPanelID, false) {
		t.Fatal("unpinning the fixed panel reported a change")
	}
	if got := pins.Unpinned(); len(got) != 0 {
		t.Fatalf("Unpinned() = %v, want empty", got)
	}
	if !pins.Pinned(FixedPanelID) {
		t.Fatal("the fixed panel is not pinned")
	}
}

// The published slice keeps its reference until the set changes
// (panel-pins.ts:22, storeapi ObservableSnapshot).
func TestPinsSnapshotStability(t *testing.T) {
	pins := NewPins()
	first := pins.Unpinned()
	second := pins.Unpinned()
	if reference(first) != reference(second) {
		t.Fatal("equal snapshots moved their reference")
	}
	pins.SetPinned("schedules", false)
	third := pins.Unpinned()
	if reference(second) == reference(third) {
		t.Fatal("a committed pin change kept the old snapshot")
	}
}

// reference returns the backing array address of a string slice, which is the
// reference identity the store guarantees.
func reference(ids []string) uintptr {
	snapshot := ids
	return reflect.ValueOf(snapshot).Pointer()
}

// Subscribers hear every committed change exactly once, and the unsubscribe
// function is idempotent.
func TestPinsSubscribe(t *testing.T) {
	pins := NewPins()
	calls := 0
	unsubscribe := pins.Subscribe(func() { calls++ })
	pins.SetPinned("schedules", false)
	pins.SetPinned("schedules", false)
	pins.SetPinned("schedules", true)
	if calls != 2 {
		t.Fatalf("subscriber calls = %d, want 2", calls)
	}
	unsubscribe()
	unsubscribe()
	pins.SetPinned("schedules", false)
	if calls != 2 {
		t.Fatalf("subscriber calls after unsubscribe = %d, want 2", calls)
	}
}

// A nil pin set behaves like an empty one, so a host that never creates pins
// still derives a pinned roster.
func TestPinsNilReceiver(t *testing.T) {
	var pins *Pins
	if got := pins.Unpinned(); len(got) != 0 {
		t.Fatalf("nil Unpinned() = %v, want empty", got)
	}
	if !pins.Pinned("workspace") {
		t.Fatal("nil pins must leave launchers pinned")
	}
	if pins.SetPinned("workspace", false) {
		t.Fatal("nil pins reported a change")
	}
	pins.Subscribe(func() {})()
	if got := pins.Settings(); !reflect.DeepEqual(got, DefaultSettings()) {
		t.Fatalf("nil Settings() = %#v, want defaults", got)
	}
}

// Seeding from a persisted document normalizes ids that cannot pin.
func TestNewPinsFromSettings(t *testing.T) {
	pins := NewPinsFromSettings(Settings{
		Version:  SettingsVersion,
		Unpinned: []string{"schedules", "", FixedPanelID, "notes", "schedules"},
	})
	if got, want := pins.Unpinned(), []string{"schedules", "notes"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Unpinned() = %v, want %v", got, want)
	}
	if got := pins.Settings(); !reflect.DeepEqual(got, Settings{Version: SettingsVersion, Unpinned: []string{"schedules", "notes"}}) {
		t.Fatalf("Settings() = %#v", got)
	}
}
