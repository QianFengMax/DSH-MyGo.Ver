package entrycustom

// RowKind classifies one More-menu row.
type RowKind string

// The three row kinds the official menu renders: owner entries, the optional
// browse row, and the create row (EntryMenuContent.tsx:41-69).
const (
	RowEntry  RowKind = "entry"
	RowBrowse RowKind = "browse"
	RowCreate RowKind = "create"
)

// Icon identifies the leading glyph of one row.
type Icon string

// The glyphs the official rows use. Sidebar entries render their registered
// panel icon through the `sidebar.panel.icon` factory slot with the entry id, a
// 16px edge, and the active flag (EntryMenuContent.tsx:42-46); the footer rows
// use the primitives' pinwheel and plus glyphs (lines 62,66).
const (
	IconPanel          Icon = "sidebar.panel.icon"
	IconPluginPinwheel Icon = "plugin-pinwheel"
	IconPlus           Icon = "plus"
)

// Row is one resolved More-menu row. It carries data only; Host owns the
// callbacks a rendered row invokes.
type Row struct {
	// Kind selects how the row renders.
	Kind RowKind
	// EntryID is the launcher id an entry row opens; empty for footer rows.
	EntryID string
	// Label is the resolved, already-localized row text.
	Label string
	// Active marks the current selection; the renderer marks it as the current
	// item and draws the trailing check (EntryMenuContent.tsx:42,50).
	Active bool
	// SeparatorBefore draws a separator above the row (EntryMenuContent.tsx:62,66).
	SeparatorBefore bool
	// Icon is the leading glyph; empty means no leading glyph, which is how the
	// Conversation menu renders entry rows (EntryMenuContent.tsx:42-46).
	Icon Icon
	// Pinnable is true only for sidebar entry rows, the only rows with a pin
	// control (EntryMenuContent.tsx:53-60).
	Pinnable bool
	// PinTooltip is the pin control's tooltip, empty when not pinnable.
	PinTooltip string
	// PinLabel is the pin control's accessible name, empty when not pinnable.
	PinLabel string
}

// Menu is the ordered row plan for one region's More menu.
type Menu struct {
	// Region is the region the rows belong to.
	Region Region
	// Rows is the final top-to-bottom row order.
	Rows []Row
}

// BuildMenu composes one region's More menu exactly as EntryMenuContent does: the
// region's visible entries in registration order, then the optional browse row,
// then the always-present create row (EntryMenuContent.tsx:38-69).
//
// A separator appears only between entry rows and the footer actions: the browse
// row carries one when any entry is visible, and the create row carries one only
// when browsing is unavailable and any entry is visible (lines 62,66). An unknown
// region produces no rows.
func BuildMenu(region Region, entries []Entry, browseAvailable bool, lang Lang) Menu {
	if !region.Valid() {
		return Menu{Region: region, Rows: []Row{}}
	}
	visible := VisibleEntries(region, entries)
	rows := make([]Row, 0, len(visible)+2)
	for _, entry := range visible {
		row := Row{Kind: RowEntry, EntryID: entry.ID, Label: entry.Label, Active: entry.Active}
		if region == RegionSidebar {
			row.Icon = IconPanel
			row.Pinnable = true
			row.PinTooltip = Translate(lang, KeyPinTooltip, nil)
			row.PinLabel = Translate(lang, KeyPin, Args{"name": entry.Label})
		}
		rows = append(rows, row)
	}
	if browseAvailable {
		rows = append(rows, Row{
			Kind:            RowBrowse,
			Label:           Translate(lang, KeyInstall, nil),
			SeparatorBefore: len(visible) > 0,
			Icon:            IconPluginPinwheel,
		})
	}
	rows = append(rows, Row{
		Kind:            RowCreate,
		Label:           Translate(lang, KeyCreate, nil),
		SeparatorBefore: !browseAvailable && len(visible) > 0,
		Icon:            IconPlus,
	})
	return Menu{Region: region, Rows: rows}
}

// DefaultMenu returns a region's initial menu: no entries and no browsing, the
// state the plugin starts in because the plugin-navigation service is absent
// until the Plugins page provides it (src/client/index.ts:33-39, README.md:37).
func DefaultMenu(region Region, lang Lang) Menu {
	return BuildMenu(region, nil, false, lang)
}

// AnalyticsEvent is the product event both footer rows report before they act
// (src/client/index.ts:44,48).
const AnalyticsEvent = "more_menu_item_click"

// Analytics actions carried by AnalyticsEvent.
const (
	ActionBrowsePlugins = "browse_plugins"
	ActionCreatePlugin  = "create_plugin"
)

// Creator draft constants: the create row starts a draft with the Creator preset
// and appends its prompt when a draft already exists (src/client/index.ts:49-51).
const (
	CreatorAgentPreset    = "cordis"
	DraftWhenExistsAppend = "append"
)

// DraftSpec is the unsent Creator draft the create row prepares, mirroring
// uiWorkspace.startSession(undefined, { agentPreset, prompt, whenDraftExists })
// (src/client/index.ts:49-51).
type DraftSpec struct {
	// AgentPreset is the preset the new Session uses.
	AgentPreset string
	// Prompt is the region's localized Creator request.
	Prompt string
	// WhenDraftExists appends the request to an existing draft as a new
	// paragraph instead of replacing it.
	WhenDraftExists string
}

// EventAttributes is the payload of one product-analytics event: the menu's
// region and the action the user chose.
type EventAttributes struct {
	// Region is the More menu's region.
	Region Region
	// Action is ActionBrowsePlugins or ActionCreatePlugin.
	Action string
}

// Track reports one product-analytics event. A nil Track means the optional
// analytics service is absent, and both actions then behave the same while
// reporting nothing (README.md:35).
type Track func(event string, attributes EventAttributes)

// Host is the minimum host surface the rows need. Every callback is optional: a
// missing service removes only its own effect, mirroring the optional ctx.get
// reads in src/client/index.ts:43-52. Each action dismisses the menu first, as
// the official rows do (EntryMenuContent.tsx:47,63,67).
type Host struct {
	// Dismiss closes the owning region's menu.
	Dismiss func()
	// OpenEntry opens one entry without changing its pin state.
	OpenEntry func(Entry)
	// Track reports product events; nil when the analytics service is absent.
	Track Track
	// OpenPlugins opens the Plugins main list; nil when the plugin-navigation
	// service is absent.
	OpenPlugins func()
	// StartDraft prepares an unsent Creator draft; nil when draft preparation is
	// unavailable.
	StartDraft func(DraftSpec)
}

// dismiss closes the menu when the host supplied a dismiss callback.
func (h Host) dismiss() {
	if h.Dismiss != nil {
		h.Dismiss()
	}
}

// SelectEntry dismisses the menu and then opens one entry without changing its
// pin state (EntryMenuContent.tsx:47). Pin controls call only Dismiss, because
// pinning never navigates (EntryMenuContent.tsx:56).
func (h Host) SelectEntry(entry Entry) {
	h.dismiss()
	if h.OpenEntry != nil {
		h.OpenEntry(entry)
	}
}

// Browse dismisses the menu, reports the browse event, and then opens the
// Plugins list.
func (h Host) Browse(region Region) {
	h.dismiss()
	if h.Track != nil {
		h.Track(AnalyticsEvent, EventAttributes{Region: region, Action: ActionBrowsePlugins})
	}
	if h.OpenPlugins != nil {
		h.OpenPlugins()
	}
}

// Create dismisses the menu, reports the create event, and then starts the
// region's unsent Creator draft.
func (h Host) Create(region Region, lang Lang) {
	h.dismiss()
	if h.Track != nil {
		h.Track(AnalyticsEvent, EventAttributes{Region: region, Action: ActionCreatePlugin})
	}
	if h.StartDraft != nil {
		h.StartDraft(DraftSpec{
			AgentPreset:     CreatorAgentPreset,
			Prompt:          CreatePrompt(region, lang),
			WhenDraftExists: DraftWhenExistsAppend,
		})
	}
}
