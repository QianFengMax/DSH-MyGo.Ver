package entrycustom

import (
	"reflect"
	"testing"
)

// The plugin registers the same rows into these three slots, in this order
// (src/client/index.ts:54-65), under the official registration id and locale
// namespace.
func TestRegionSlots(t *testing.T) {
	if RegistrationID != "entry-customization" {
		t.Fatalf("RegistrationID = %q", RegistrationID)
	}
	if LocaleNamespace != "entryCustomization" {
		t.Fatalf("LocaleNamespace = %q", LocaleNamespace)
	}
	want := []struct {
		region Region
		slot   string
	}{
		{RegionSidebar, "sidebar.panellist.actions"},
		{RegionConversation, "conversation.session.header.views.actions"},
		{RegionRightbar, "sidebar.right.tab.guide.actions"},
	}
	regions := Regions()
	if len(regions) != len(want) {
		t.Fatalf("Regions() = %v, want %d regions", regions, len(want))
	}
	for index, expected := range want {
		region := regions[index]
		if region != expected.region {
			t.Fatalf("Regions()[%d] = %q, want %q", index, region, expected.region)
		}
		if got := region.SlotName(); got != expected.slot {
			t.Fatalf("%s.SlotName() = %q, want %q", region, got, expected.slot)
		}
		resolved, ok := RegionFromSlot(expected.slot)
		if !ok || resolved != expected.region {
			t.Fatalf("RegionFromSlot(%q) = %q/%v, want %q/true", expected.slot, resolved, ok, expected.region)
		}
		if !region.Valid() {
			t.Fatalf("%q.Valid() = false", region)
		}
	}
	if _, ok := RegionFromSlot("conversation.view"); ok {
		t.Fatal("RegionFromSlot accepted an unrelated slot")
	}
	if got := Region("unknown").SlotName(); got != "" {
		t.Fatalf("unknown region slot = %q, want empty", got)
	}
	if Region("unknown").Valid() {
		t.Fatal("unknown region reported valid")
	}
}

// The sidebar publishes its roster sorted by ascending order, and equal orders
// keep registration order (ui-sidebar/src/client/index.ts:58-62).
func TestSortPanelsIsStable(t *testing.T) {
	panels := []Panel{
		{ID: "c", Label: "C", Order: 0},
		{ID: "a", Label: "A", Order: -1},
		{ID: "b", Label: "B", Order: 0},
		{ID: "d", Label: "D", Order: 2},
	}
	sorted := SortPanels(panels)
	wantIDs := []string{"a", "c", "b", "d"}
	for index, id := range wantIDs {
		if sorted[index].ID != id {
			t.Fatalf("sorted[%d] = %q, want %q (ties must keep registration order)", index, sorted[index].ID, id)
		}
	}
	if panels[0].ID != "c" {
		t.Fatalf("SortPanels modified its input: %v", panels)
	}
	if empty := SortPanels(nil); len(empty) != 0 {
		t.Fatalf("SortPanels(nil) = %v, want empty", empty)
	}
}

// The More menu never lists the fixed panel, reads pinned state from the pin
// store, and marks the selected panel active (SidebarRoot.tsx:403-418).
func TestPanelsToEntries(t *testing.T) {
	pins := NewPins()
	if !pins.SetPinned("schedules", false) {
		t.Fatal("SetPinned reported no change")
	}
	panels := []Panel{
		{ID: "workspace", Label: "Workspace", Order: 0},
		{ID: FixedPanelID, Label: "Plugins", Order: 1},
		{ID: "schedules", Label: "Schedules", Order: 2},
	}
	entries := PanelsToEntries(panels, pins, "workspace")
	want := []Entry{
		{ID: "workspace", Label: "Workspace", Pinned: true, Active: true},
		{ID: "schedules", Label: "Schedules", Pinned: false},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
	withoutPins := PanelsToEntries(panels, nil, "")
	for _, entry := range withoutPins {
		if !entry.Pinned {
			t.Fatalf("nil pins should leave every launcher pinned, got %#v", entry)
		}
	}
}

// The sidebar lists only unpinned launchers; the Conversation menu lists every
// folded View; the guide menu lists none (EntryMenuContent.tsx:38).
func TestVisibleEntries(t *testing.T) {
	entries := []Entry{
		{ID: "notes", Label: "Notes", Pinned: true, Active: true},
		{ID: "tasks", Label: "Tasks", Pinned: false},
		{ID: "files", Label: "Files", Pinned: true},
	}
	cases := []struct {
		region Region
		want   []string
	}{
		{RegionSidebar, []string{"tasks"}},
		{RegionConversation, []string{"notes", "tasks", "files"}},
		{RegionRightbar, []string{}},
		{Region("unknown"), []string{}},
	}
	for _, testCase := range cases {
		visible := VisibleEntries(testCase.region, entries)
		ids := make([]string, len(visible))
		for index, entry := range visible {
			ids[index] = entry.ID
		}
		if !reflect.DeepEqual(ids, testCase.want) {
			t.Fatalf("%s visible ids = %v, want %v", testCase.region, ids, testCase.want)
		}
	}
}
