package entrycustom

import "sort"

// RegistrationID is the slot registration id every region uses
// (src/client/index.ts:55,59,63).
const RegistrationID = "entry-customization"

// LocaleNamespace is the client locale namespace the package registers its
// dictionary under (src/client/index.ts:30, and the LocaleNamespaceMap entry at
// 15-20).
const LocaleNamespace = "entryCustomization"

// Region identifies one navigation region whose More menu hosts the same rows
// (EntryMenuContent.tsx:10).
type Region string

// The three regions, named exactly as the official injected `region` value.
const (
	RegionSidebar      Region = "sidebar"
	RegionConversation Region = "conversation"
	RegionRightbar     Region = "rightbar"
)

// Regions returns the regions in registration order
// (src/client/index.ts:54-65). The result is a fresh slice.
func Regions() []Region {
	return []Region{RegionSidebar, RegionConversation, RegionRightbar}
}

// Valid reports whether the region is one the plugin registers.
func (r Region) Valid() bool {
	switch r {
	case RegionSidebar, RegionConversation, RegionRightbar:
		return true
	default:
		return false
	}
}

// SlotName returns the slot whose More menu the region hosts; an unknown region
// returns the empty string.
func (r Region) SlotName() string {
	switch r {
	case RegionSidebar:
		return "sidebar.panellist.actions"
	case RegionConversation:
		return "conversation.session.header.views.actions"
	case RegionRightbar:
		return "sidebar.right.tab.guide.actions"
	default:
		return ""
	}
}

// RegionFromSlot resolves the slot name back to its region.
func RegionFromSlot(slot string) (Region, bool) {
	for _, region := range Regions() {
		if region.SlotName() == slot {
			return region, true
		}
	}
	return "", false
}

// Entry is one customizable launcher listed in a region's More menu. It carries
// exactly the owner fields the official rows read: the id for opening, the
// resolved label, whether the launcher is pinned, and whether it is the current
// selection (EntryMenuContent.tsx:41-51).
type Entry struct {
	// ID is the owner-assigned launcher id.
	ID string
	// Label is the resolved, already-localized label.
	Label string
	// Pinned is false while the launcher is unpinned from its region.
	Pinned bool
	// Active marks the current selection, independently of the pin state.
	Active bool
}

// Panel is one active panel-list registration: the sidebar roster item the More
// menu is derived from. It mirrors SidebarPanelMetadata
// (ui-sidebar/src/client/contract/slots.ts:132-140).
type Panel struct {
	// ID is the panel id, which is also the main-panel key.
	ID string
	// Label is the resolved label, or the id when the owner registered none.
	Label string
	// Order is the ascending row order; equal orders keep registration order.
	Order int
}

// FixedPanelID is the panel whose launcher always shows and never enters the
// customization list (ui-sidebar/src/client/panel-pins.ts:5).
const FixedPanelID = "plugins"

// SortPanels orders panels by ascending Order and keeps the input order for
// equal orders, mirroring the sidebar's stable sort
// (ui-sidebar/src/client/index.ts:58-62). The input slice is not modified.
func SortPanels(panels []Panel) []Panel {
	sorted := append([]Panel(nil), panels...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Order < sorted[j].Order })
	return sorted
}

// PanelsToEntries converts the sidebar's sorted roster into More-menu entries:
// the fixed panel is never listed (ui-sidebar/src/client/SidebarRoot.tsx:407),
// the pinned state comes from pins, and activeID marks the selected panel. A nil
// pins value means no launcher is unpinned, the state every plugin load starts
// from.
func PanelsToEntries(panels []Panel, pins *Pins, activeID string) []Entry {
	entries := make([]Entry, 0, len(panels))
	for _, panel := range panels {
		if panel.ID == FixedPanelID {
			continue
		}
		entries = append(entries, Entry{
			ID:     panel.ID,
			Label:  panel.Label,
			Pinned: pins.Pinned(panel.ID),
			Active: panel.ID == activeID,
		})
	}
	return entries
}

// VisibleEntries applies the region's listing rule to owner-supplied entries and
// preserves their order:
//
//   - RegionSidebar lists only entries that are not pinned
//     (EntryMenuContent.tsx:38);
//   - RegionConversation lists every folded View, pinned or not (line 38);
//   - RegionRightbar lists none, even though the guide owner supplies entries
//     (line 38).
//
// An unknown region lists no entries.
func VisibleEntries(region Region, entries []Entry) []Entry {
	visible := make([]Entry, 0, len(entries))
	switch region {
	case RegionSidebar:
		for _, entry := range entries {
			if !entry.Pinned {
				visible = append(visible, entry)
			}
		}
	case RegionConversation:
		visible = append(visible, entries...)
	}
	return visible
}
