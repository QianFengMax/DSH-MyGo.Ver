package entrycustom

import (
	"reflect"
	"testing"
)

// The plugin starts with no entries and no browsing, so every region shows only
// the create row (src/client/index.ts:33-39, README.md:37).
func TestDefaultMenu(t *testing.T) {
	for _, region := range Regions() {
		menu := DefaultMenu(region, LangEN)
		want := []Row{{Kind: RowCreate, Label: "Create your plugin", Icon: IconPlus}}
		if !reflect.DeepEqual(menu.Rows, want) {
			t.Fatalf("%s default rows = %#v, want %#v", region, menu.Rows, want)
		}
		if menu.Region != region {
			t.Fatalf("menu region = %q, want %q", menu.Region, region)
		}
	}
	if got := DefaultMenu(RegionSidebar, LangZH).Rows[0].Label; got != "创建你的插件" {
		t.Fatalf("Chinese create label = %q", got)
	}
	if menu := BuildMenu(Region("unknown"), nil, true, LangEN); len(menu.Rows) != 0 {
		t.Fatalf("unknown region rows = %#v, want none", menu.Rows)
	}
}

// The sidebar lists unpinned launchers in registration order, each with its
// panel icon and pin control, then browsing and creation (EntryMenuContent.tsx:
// 41-69).
func TestSidebarMenu(t *testing.T) {
	entries := []Entry{
		{ID: "notes", Label: "Notes", Pinned: false, Active: true},
		{ID: "tasks", Label: "Tasks", Pinned: true},
		{ID: "files", Label: "Files", Pinned: false},
	}
	menu := BuildMenu(RegionSidebar, entries, true, LangEN)
	want := []Row{
		{
			Kind: RowEntry, EntryID: "notes", Label: "Notes", Active: true, Icon: IconPanel,
			Pinnable: true, PinTooltip: "Pin to left sidebar", PinLabel: "Pin Notes to sidebar",
		},
		{
			Kind: RowEntry, EntryID: "files", Label: "Files", Icon: IconPanel,
			Pinnable: true, PinTooltip: "Pin to left sidebar", PinLabel: "Pin Files to sidebar",
		},
		{Kind: RowBrowse, Label: "Browse other plugins", SeparatorBefore: true, Icon: IconPluginPinwheel},
		{Kind: RowCreate, Label: "Create your plugin", Icon: IconPlus},
	}
	if !reflect.DeepEqual(menu.Rows, want) {
		t.Fatalf("rows = %#v\nwant %#v", menu.Rows, want)
	}
}

// The Conversation menu lists every folded View, pinned or not, without an icon
// or pin control, and carries the active mark (EntryMenuContent.tsx:41-51).
func TestConversationMenu(t *testing.T) {
	entries := []Entry{
		{ID: "notes", Label: "Notes", Pinned: true, Active: true},
		{ID: "tasks", Label: "Tasks", Pinned: true},
	}
	menu := BuildMenu(RegionConversation, entries, true, LangZH)
	want := []Row{
		{Kind: RowEntry, EntryID: "notes", Label: "Notes", Active: true},
		{Kind: RowEntry, EntryID: "tasks", Label: "Tasks"},
		{Kind: RowBrowse, Label: "浏览更多插件", SeparatorBefore: true, Icon: IconPluginPinwheel},
		{Kind: RowCreate, Label: "创建你的插件", Icon: IconPlus},
	}
	if !reflect.DeepEqual(menu.Rows, want) {
		t.Fatalf("rows = %#v\nwant %#v", menu.Rows, want)
	}
}

// The guide menu ignores the entries its owner supplies and keeps only the
// actions (EntryMenuContent.tsx:38).
func TestRightbarMenu(t *testing.T) {
	entries := []Entry{{ID: "files", Label: "Files"}, {ID: "notes", Label: "Notes", Active: true}}
	menu := BuildMenu(RegionRightbar, entries, true, LangEN)
	want := []Row{
		{Kind: RowBrowse, Label: "Browse other plugins", Icon: IconPluginPinwheel},
		{Kind: RowCreate, Label: "Create your plugin", Icon: IconPlus},
	}
	if !reflect.DeepEqual(menu.Rows, want) {
		t.Fatalf("rows = %#v\nwant %#v", menu.Rows, want)
	}
}

// A separator appears only between entry rows and the footer actions: before
// browsing when browsing exists, otherwise before creation, and only while at
// least one entry row is visible (EntryMenuContent.tsx:62,66).
func TestMenuSeparators(t *testing.T) {
	cases := []struct {
		name            string
		entries         []Entry
		browseAvailable bool
		wantSeparators  []bool
	}{
		{"entries and browsing", []Entry{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, true, []bool{false, false, true, false}},
		{"entries without browsing", []Entry{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, false, []bool{false, false, true}},
		{"no entries with browsing", nil, true, []bool{false, false}},
		{"no entries without browsing", nil, false, []bool{false}},
		{"all entries pinned on the sidebar", []Entry{{ID: "a", Label: "A", Pinned: true}}, true, []bool{false, false}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			menu := BuildMenu(RegionSidebar, testCase.entries, testCase.browseAvailable, LangEN)
			separators := make([]bool, len(menu.Rows))
			for index, row := range menu.Rows {
				separators[index] = row.SeparatorBefore
			}
			if !reflect.DeepEqual(separators, testCase.wantSeparators) {
				t.Fatalf("separators = %v, want %v (rows %#v)", separators, testCase.wantSeparators, menu.Rows)
			}
		})
	}
}

// Browse dismisses the menu, reports the product event, and then opens the
// Plugins list (EntryMenuContent.tsx:63, src/client/index.ts:43-46).
func TestHostBrowse(t *testing.T) {
	var order []string
	var event string
	var attributes EventAttributes
	host := Host{
		Dismiss: func() { order = append(order, "dismiss") },
		Track: func(name string, payload EventAttributes) {
			order = append(order, "track")
			event = name
			attributes = payload
		},
		OpenPlugins: func() { order = append(order, "open") },
	}
	host.Browse(RegionConversation)
	if want := []string{"dismiss", "track", "open"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("call order = %v, want %v", order, want)
	}
	if event != AnalyticsEvent {
		t.Fatalf("event = %q, want %q", event, AnalyticsEvent)
	}
	wantAttributes := EventAttributes{Region: RegionConversation, Action: ActionBrowsePlugins}
	if attributes != wantAttributes {
		t.Fatalf("attributes = %#v, want %#v", attributes, wantAttributes)
	}
	// A missing analytics service removes reporting only.
	var opened int
	Host{OpenPlugins: func() { opened++ }}.Browse(RegionSidebar)
	if opened != 1 {
		t.Fatalf("open calls without analytics = %d, want 1", opened)
	}
	Host{}.Browse(RegionSidebar)
}

// Create dismisses the menu, reports the product event, and then prepares the
// region's unsent draft (EntryMenuContent.tsx:67, src/client/index.ts:47-51).
func TestHostCreate(t *testing.T) {
	var order []string
	var spec DraftSpec
	host := Host{
		Dismiss:    func() { order = append(order, "dismiss") },
		Track:      func(string, EventAttributes) { order = append(order, "track") },
		StartDraft: func(next DraftSpec) { order = append(order, "draft"); spec = next },
	}
	host.Create(RegionRightbar, LangZH)
	if want := []string{"dismiss", "track", "draft"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("call order = %v, want %v", order, want)
	}
	wantSpec := DraftSpec{
		AgentPreset:     "cordis",
		Prompt:          "创建一个带右侧栏入口的 DSH 插件。",
		WhenDraftExists: "append",
	}
	if spec != wantSpec {
		t.Fatalf("draft spec = %#v, want %#v", spec, wantSpec)
	}
	// Without a draft target the event is still reported.
	var reported int
	Host{Track: func(string, EventAttributes) { reported++ }}.Create(RegionSidebar, LangEN)
	if reported != 1 {
		t.Fatalf("track calls = %d, want 1", reported)
	}
	Host{}.Create(RegionSidebar, LangEN)
}

// Selecting an entry dismisses the menu first and then opens it without touching
// the pin state (EntryMenuContent.tsx:47).
func TestHostSelectEntry(t *testing.T) {
	var order []string
	var opened Entry
	host := Host{
		Dismiss:   func() { order = append(order, "dismiss") },
		OpenEntry: func(entry Entry) { order = append(order, "open"); opened = entry },
	}
	entry := Entry{ID: "tasks", Label: "Tasks", Active: true}
	host.SelectEntry(entry)
	if want := []string{"dismiss", "open"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("call order = %v, want %v", order, want)
	}
	if opened != entry {
		t.Fatalf("opened = %#v, want %#v", opened, entry)
	}
	Host{}.SelectEntry(entry)
}
