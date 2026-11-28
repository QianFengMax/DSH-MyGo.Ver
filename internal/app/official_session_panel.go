package app

import (
	"os"
	"strings"

	"dsh-mygo/internal/plugins/slotsapi"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The Session panel (official @deepseek-ai/dsh-client-ui-session-panel) is the
// floating summary the conversation header's first utility button shows beside
// the Chat view. It draws only its sections' titles; each section registers its
// own body, and the built-in "environment" section carries the Session's working
// folder row.
//
// Official sources:
//   - packages/client/ui-session-panel/src/client/SessionPanel.tsx — the panel,
//     the section heads and the Esc handler of the overlay presentation.
//   - .../SessionPanel.module.css:7-18 — the docked metrics: 40px clear of the
//     transcript column, 8px from the end edge, 300px minimum width.
//   - .../SessionPanel.module.css:55-86 — panel box: `top: 12px`, `width:
//     clamp(300px, gutter - clear - edge, 360px)`, max-height
//     `viewport - composer - 24`, radius `--dsw-radius-lg` (16px, ui-theme
//     base.css:21), fill `--dsw-alias-bg-layer-1`, `--dsw-elevation-panel`.
//   - .../SessionPanel.module.css:112-115 — the overlay presentation: `width:
//     min(280px, 100% - 2 * edge)` and `--dsw-elevation-prominent`.
//   - .../SessionPanel.module.css:142-236 — one section: padding 4px 0 6px, a
//     24px head with an 8px gap and 0 6px inset, a 12px/500 secondary title.
//   - .../SessionPanel.module.css:326-338,390-439 — one row: a 28px line, 8px
//     gap, 0 6px inset, `--dsw-radius-sm` (8px), 13px body type; the icon column
//     is 16px and the trailing column sits at the row's end.
//   - .../SessionPanelToggle.module.css:4-16 — the header entry: 28px wide, no
//     padding, secondary ink; expanded uses primary ink on
//     `--dsw-alias-interactive-bg-active`.
//   - packages/client/ui-session-panel/README.zh.md:12,33,36,39,41,53 — what the
//     panel docks over, the 280px overlay, the section list and orders
//     (environment 0, background jobs 300), and that the toggle is unavailable
//     when no Chat view shows the Session.
//
// MyGo adaptation: the official panel is absolutely positioned in the Chat
// view's aside layer and asks the Conversation body for an end reserve. This
// build keeps the docked/overlay decision but has no reserve channel into the
// transcript, so it docks only when the panel fits beside the transcript without
// squeezing it (the same "gutter at least 348px" test the official stylesheet
// uses) and otherwise floats over the transcript at 280px. Section order and
// visibility follow the official list; a section with nothing to show hides
// itself with its title, as the official stylesheet does (SessionPanel.module.css:186-188).

// The Session panel's slot keys, exactly as ui-session-panel declares them.
const (
	// sessionPanelSectionSlotKey is the list of sections (README.zh.md:53:
	// `conversation.session.panel.section`).
	sessionPanelSectionSlotKey = "conversation.session.panel.section"
	// sessionPanelEnvironmentRowSlotKey is the row seat the built-in
	// "environment" section declares (README.zh.md:55).
	sessionPanelEnvironmentRowSlotKey = "conversation.session.panel.environment.row"
	// sessionPanelIndicatorSlotKey marks the toggle while the panel is hidden
	// (README.zh.md:57); this build ships no indicator yet, so the slot is
	// declared for the types that will contribute one.
	sessionPanelIndicatorSlotKey = "conversation.session.panel.indicator"
)

// Session panel geometry, from SessionPanel.module.css:12-18,55-86,112-115.
const (
	sessionPanelClear      = float32(40)  // --panel-clear
	sessionPanelEdge       = float32(8)   // --panel-edge
	sessionPanelMinWidth   = float32(300) // --panel-min-width
	sessionPanelMaxWidth   = float32(360) // .panel clamp upper bound
	sessionPanelOverlayW   = float32(280) // .panel[data-session-panel='overlay'] width
	sessionPanelTop        = float32(12)  // .panel top, from the Chat view's content top
	sessionPanelRadius     = float32(16)  // --dsw-radius-lg
	sessionPanelPadY       = float32(6)   // .panel padding block
	sessionPanelPadEnd     = float32(8)   // .panel padding-inline-end
	sessionPanelHeadHeight = float32(24)  // .head min-height
	sessionPanelHeadGap    = float32(8)   // .head gap
	sessionPanelHeadInset  = float32(6)   // .head padding-inline
	sessionPanelRowHeight  = float32(28)  // [data-session-panel-row] min-height
	sessionPanelRowInset   = float32(6)   // [data-session-panel-row] padding-inline
	sessionPanelRowGap     = float32(8)   // [data-session-panel-row] gap
	sessionPanelRowRadius  = float32(8)   // --dsw-radius-sm
	sessionPanelTitleSize  = float32(12)  // --dsw-font-xxs-12
	sessionPanelIconSize   = float32(16)  // [data-row-part='icon']
	// composerReserve is the official `--dsh-composer-height` default the overlay
	// keeps clear of, plus the panel's own 24px (SessionPanel.module.css:66).
	composerReserve = float32(152) + 24
)

// sessionPanelHeaderHeight is the conversation header above the Chat view's
// content area: 10px top inset + 30px title row + the view row's 10px margin and
// 25px box (ConversationRoot.module.css:17-31, the same header
// official_conversation.go:93-99 draws). A blank Session keeps only the 40px
// title row (ConversationRoot.module.css:38-45). The official panel is
// absolutely positioned in the Chat view's aside layer, whose top edge is this
// content top (ChatView.module.css:359-378) rather than the shell column's top,
// which also carries the header with its utilities row and the Session panel
// toggle (README.zh.md:28,39).
const (
	sessionPanelHeaderHeight      = float32(76)
	sessionPanelBlankHeaderHeight = float32(40)
	// sessionPanelTitleBar is the Windows caption strip above the shell's row
	// (apps/desktop/src/windows-layout.ts WINDOWS_TITLEBAR_HEIGHT = 40, drawn by
	// official_titlestrip.go's 40px row). The Chat view's scrollport starts below
	// it, so the panel's height budget subtracts it as well.
	sessionPanelTitleBar = float32(40)
)

// sessionPanelContentTop is the header height the overlay starts below,
// mirroring conversationHeader's blank condition.
func (a *desktop) sessionPanelContentTop() float32 {
	if a.sessionID == "" || len(a.transcript.rows) == 0 {
		return sessionPanelBlankHeaderHeight
	}
	return sessionPanelHeaderHeight
}

// sessionPanelViewportHeight is the Chat view's scrollport (the
// `--dsh-conversation-viewport-height` custom property): the frame less the
// caption strip and the conversation header (ConversationRoot.module.css:17-45,
// ChatView.module.css:359-378).
func (a *desktop) sessionPanelViewportHeight(c *ui.Context) float32 {
	height := c.Root().Bounds().H
	if height <= 0 {
		height = 838
	}
	return max(200, height-sessionPanelTitleBar-a.sessionPanelContentTop())
}

// sessionPanelMaxHeight is the panel's `max-height`: the scrollport less the
// composer stack and the panel's own 24px (SessionPanel.module.css:65-66).
func (a *desktop) sessionPanelMaxHeight(c *ui.Context) float32 {
	return max(200, a.sessionPanelViewportHeight(c)-composerReserve)
}

// sessionPanelInteractiveActive is `--dsw-alias-interactive-bg-active`
// (design-platform.css:238 light, :390 dark), the expanded toggle's fill
// (SessionPanelToggle.module.css:12-16).
func sessionPanelInteractiveActive(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.RGBA(255, 255, 255, 0.14)
	}
	return ui.RGBA(38, 49, 72, 0.1)
}

// sessionPanelSection is one registered section: the official
// `conversation.session.panel.section` entry.
type sessionPanelSection struct {
	// ID addresses the section and keys its actions seat.
	ID string
	// Label is the head text, resolved per frame through officialText.
	Label string
	// Order sorts the sections before the user reorders them (README.zh.md:53).
	Order int
	// Priority selects a winner among same-ID registrations.
	Priority int
	// Owner is the contributor's identity for diagnostics.
	Owner string
	// Visible reports whether the section has content this frame; a hidden
	// section takes its title with it (README.zh.md:53).
	Visible func(a *desktop) bool
	// Render draws the section body inside the panel's insets.
	Render func(a *desktop, c *ui.Context)
}

// sessionPanelRegistry holds the registered sections. The panel declares the
// list and each section registers into it, so "background jobs", "subagents" and
// "shared tasks" add themselves without this file knowing their ids.
var sessionPanelRegistry = newSessionPanelRegistry()

func newSessionPanelRegistry() *slotsapi.Registry {
	registry := slotsapi.NewRegistry()
	children := slotsapi.SlotMap{
		sessionPanelSectionSlotKey: {
			Kind:  slotsapi.KindList,
			Scope: slotsapi.ScopeSession,
			Owner: "SessionPanelSectionProps: { presentation: 'docked' | 'overlay', dismissOverlay(), t } (ui-session-panel/src/client/slots.ts)",
		},
		sessionPanelIndicatorSlotKey: {
			Kind:  slotsapi.KindList,
			Scope: slotsapi.ScopeSession,
			Owner: "SessionPanelIndicatorProps: { panelShown } (ui-session-panel/src/client/slots.ts)",
		},
	}.Children()
	if _, err := registry.Register(slotsapi.RegisterOptions{
		Name: "root", Children: children, Registrant: "dsh-mygo/session-panel",
	}, nil); err != nil {
		panic("session panel: declare sections: " + err.Error())
	}
	return registry
}

// registerSessionPanelSection adds one section. The returned disposer removes
// only this registration, as the official registration's effect does.
func registerSessionPanelSection(section sessionPanelSection) (func(), error) {
	if section.ID == "" || section.Render == nil {
		return func() {}, nil
	}
	order := section.Order
	priority := section.Priority
	return sessionPanelRegistry.Register(slotsapi.RegisterOptions{
		Name:       sessionPanelSectionSlotKey,
		ID:         slotsapi.Ptr(section.ID),
		Order:      &order,
		Priority:   &priority,
		Registrant: section.Owner,
	}, section)
}

// sessionPanelSectionList lists the registered sections in order.
func sessionPanelSectionList() []sessionPanelSection {
	entries := sessionPanelRegistry.EntriesOfSlot(sessionPanelSectionSlotKey)
	sections := make([]sessionPanelSection, 0, len(entries))
	for index, entry := range entries {
		section, ok := entry.Component.(sessionPanelSection)
		if !ok {
			continue
		}
		if id, ok := entry.IDValue(); ok && id != section.ID {
			section.ID = id
		}
		section.Order = entry.OrderValue()
		// EntriesOfSlot already orders list cells; the index keeps equal orders
		// in registration order.
		_ = index
		sections = append(sections, section)
	}
	return sections
}

// sessionPanelState is the panel's visibility. The official store keeps the dock
// preference in localStorage (`dsh.sessionPanel.pinned`, README.zh.md:33) and
// the open overlay per Session (README.zh.md:39); MyGo has no browser storage,
// so both live here for the process, and switching Sessions closes the overlay.
type sessionPanelState struct {
	session string
	open    bool
	scroll  ui.ScrollState
}

var sessionPanel = sessionPanelState{}

// sessionPanelShown reports whether the panel is open for the current Session,
// closing it when the Session changed (README.zh.md:39: the overlay closes when
// no Chat view shows the Session any more).
func (a *desktop) sessionPanelShown() bool {
	if sessionPanel.session != a.sessionID {
		sessionPanel = sessionPanelState{session: a.sessionID}
	}
	if !a.sessionPanelAvailable() {
		sessionPanel.open = false
	}
	return sessionPanel.open
}

// sessionPanelAvailable: the panel exists only where a Chat view shows the
// Session, so the trajectory view and the standalone pages leave the toggle
// unavailable (README.zh.md:41).
func (a *desktop) sessionPanelAvailable() bool {
	return a.sessionID != "" && a.panel == "" && a.activeTab != "trajectory"
}

// toggleSessionPanel shows or hides the panel, the official toggle action.
func (a *desktop) toggleSessionPanel(c *ui.Context) {
	if !a.sessionPanelAvailable() {
		return
	}
	sessionPanel.open = !sessionPanel.open
	c.Invalidate()
}

// closeSessionPanel hides the panel: the overlay's Esc handler
// (ui-session-panel/README.zh.md:39).
func (a *desktop) closeSessionPanel(c *ui.Context) {
	if !sessionPanel.open {
		return
	}
	sessionPanel.open = false
	c.Invalidate()
}

// sessionPanelToggle is the conversation header's entry
// (ui-session-panel/src/client/SessionPanelToggle.tsx). The header's utility
// row renders it through this method so the panel's state stays in this file;
// the element is the shared compact 28px button, its glyph the official
// IconFlatListOutlineRegular (SessionPanelToggle.tsx:41).
func (a *desktop) sessionPanelToggle(c *ui.Context) ui.Element {
	shown := a.sessionPanelShown()
	available := a.sessionPanelAvailable()
	label := officialText(c, "显示会话面板")
	if shown {
		label = officialText(c, "隐藏会话面板")
	}
	button := ui.ButtonBase(c).Size(28, 28).Center().Shrink(0).Radius(sessionPanelRowRadius).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer).TextColor(c.Theme().TextMuted)
	if shown {
		// Expanded outranks the button's hover fill: primary ink on the active
		// fill (SessionPanelToggle.module.css:12-16).
		button = button.Background(sessionPanelInteractiveActive(c)).TextColor(c.Theme().Text)
	}
	if !available {
		// No Chat view shows the Session: the toggle keeps the official
		// unavailable tooltip and 0.4 opacity (SessionPanelToggle.module.css:24-33).
		button = button.Disabled(true).Opacity(0.4).
			Tooltip(officialText(c, "切换到「对话」视图后可显示会话面板"))
	} else if button.Hovered() && !shown {
		button = button.Background(c.Theme().SurfaceHover).TextColor(c.Theme().Text)
	}
	button.Children(func() { glyph(c, "flat-list-outline-regular", sessionPanelIconSize) })
	if available && button.Clicked() {
		a.toggleSessionPanel(c)
	}
	return button
}

// sessionPanelLayout resolves the presentation: docked when the panel's minimum
// width fits beside the transcript without narrowing it, otherwise the 280px
// overlay (README.zh.md:33,35,39).
func (a *desktop) sessionPanelLayout(c *ui.Context) (width float32, overlay bool) {
	frame := c.Root().Bounds().W
	if frame <= 0 {
		frame = 1448
	}
	middle := frame - a.sidebarWidth(c)
	// The official aside gutter is the space between the transcript column and
	// the frame's end edge; a centred transcript leaves half of the difference on
	// each side (SessionPanel.module.css:1-18).
	gutter := (middle - a.conversationWidth(c)) / 2
	docked := min(max(sessionPanelMinWidth, gutter-sessionPanelClear-sessionPanelEdge), sessionPanelMaxWidth)
	// Docking must not squeeze the transcript: it keeps its own width, so the
	// panel only docks when the column still holds transcript + the 32px side
	// paddings of each side (ConversationRoot.module.css:556).
	if gutter-sessionPanelClear-sessionPanelEdge >= sessionPanelMinWidth && middle-docked >= a.conversationWidth(c)+64 {
		return docked, false
	}
	return sessionPanelOverlayW, true
}

// sessionPanelDocked renders the docked presentation as a column of view.go's
// row, between the Chat column and the right sidebar.
func (a *desktop) sessionPanelDocked(c *ui.Context) {
	if !a.sessionPanelShown() {
		return
	}
	width, overlay := a.sessionPanelLayout(c)
	if overlay {
		return
	}
	a.sessionPanelBody(c, width)
}

// sessionPanelOverlay renders the floating presentation over the transcript's
// end edge: 8px from the edge, 12px below the Chat view's content top, 280px wide
// and stopping above the composer (SessionPanel.module.css:55-86,112-115). The
// panel starts below the conversation header, so its box never covers the
// header's utilities row, where the toggle sits (README.zh.md:28).
func (a *desktop) sessionPanelOverlay(c *ui.Context) {
	if !a.sessionPanelShown() {
		return
	}
	width, overlay := a.sessionPanelLayout(c)
	if !overlay {
		return
	}
	maxHeight := a.sessionPanelMaxHeight(c)
	panel := ui.Column(c.Key("session-panel")).Absolute().Top(a.sessionPanelContentTop()+sessionPanelTop).
		Right(sessionPanelEdge).Width(width).MaxHeight(maxHeight).
		Clip().Radius(sessionPanelRadius).Background(ui.Hex(sessionPanelLayer1(c.Theme().Dark))).
		// The overlay takes the prominent elevation
		// (SessionPanel.module.css:112-115): the 0.5px stroke, then
		// 0 3px 8px rgba(0,0,0,.04) and 0 0 20px rgba(0,0,0,.05)
		// (gradient-shadow-text.css:35-36).
		Shadow(0, 0, 0, 0.5, c.Theme().Border).
		Shadow(0, 3, 8, 0, ui.RGBA(0, 0, 0, 0.04)).
		Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, 0.05)).
		Padding(sessionPanelPadY, sessionPanelPadEnd)
	panel.Label(officialText(c, "会话面板")).Children(func() {
		a.sessionPanelSections(c, maxHeight-sessionPanelPadY*2)
	})
}

// sessionPanelBody draws the panel itself: its sections, scrolling inside the
// box (README.zh.md:33: "内容在面板内滚动"). The docked card fills view.go's row
// column, so it keeps the column's own height; the scroll inside it stops above
// the composer, at the same budget the official `max-height` uses
// (SessionPanel.module.css:65-66).
func (a *desktop) sessionPanelBody(c *ui.Context, width float32) {
	panel := ui.Column(c.Key("session-panel-docked")).Width(width).Shrink(0).MinHeight(0).Clip().
		Background(ui.Hex(sessionPanelLayer1(c.Theme().Dark))).Padding(sessionPanelPadY, sessionPanelPadEnd)
	panel.Label(officialText(c, "会话面板")).Children(func() {
		a.sessionPanelSections(c, a.sessionPanelMaxHeight(c)-sessionPanelPadY*2)
	})
}

// sessionPanelSections draws every visible section: its head, then its body. A
// section whose body has nothing hides itself with its title, so a panel with no
// visible section draws an empty box, as the official stylesheet does
// (SessionPanel.module.css:183-195).
func (a *desktop) sessionPanelSections(c *ui.Context, maxHeight float32) {
	var draw []sessionPanelSection
	for _, section := range sessionPanelSectionList() {
		if section.Visible != nil && !section.Visible(a) {
			continue
		}
		draw = append(draw, section)
	}
	if len(draw) == 0 {
		return
	}
	ui.Scroll(c).MaxHeight(maxHeight).MinHeight(0).FillWidth().TrackScroll(&sessionPanel.scroll).Children(func() {
		ui.Column(c).FillWidth().Children(func() {
			for index, section := range draw {
				if index > 0 {
					// Sections after the first are separated by the hairline and
					// the 2px/8px rhythm of SessionPanel.module.css:190-195.
					ui.Box(c).Height(0.5).FillWidth().Shrink(0).Margin(2, 6, 8, 6).
						Background(c.Theme().Border)
				}
				a.sessionPanelSection(c, section)
			}
		})
	})
}

// sessionPanelSection draws one section: a 24px head with its 12px/500 secondary
// title, then the body (SessionPanel.module.css:142-236).
func (a *desktop) sessionPanelSection(c *ui.Context, section sessionPanelSection) {
	ui.Column(c).FillWidth().Padding(4, 0, 6).Children(func() {
		ui.Row(c).Height(sessionPanelHeadHeight).FillWidth().Shrink(0).
			Padding(0, sessionPanelHeadInset).Gap(sessionPanelHeadGap).AlignItems(ui.Center).Children(func() {
			appText(c, officialText(c, section.Label)).FontSize(sessionPanelTitleSize).
				FixedLineHeight(18).FontWeight(500).SingleLine().TextColor(c.Theme().TextMuted)
			ui.Spacer(c)
		})
		section.Render(a, c)
	})
}

// sessionPanelLayer1 is `--dsw-alias-bg-layer-1` (design-platform.css:181,333):
// the light neutral-bluish-00 white and the dark neutral-bluish-875.
func sessionPanelLayer1(dark bool) string {
	if dark {
		return "#232324" // neutral-bluish-875 (design-platform.css:74)
	}
	return "#ffffff" // neutral-bluish-00 (design-platform.css:56)
}

// sessionPanelRow draws one shared row shell: 28px, 8px gap, 6px inline inset,
// 8px radius and 13px text (SessionPanel.module.css:326-338).
func sessionPanelRow(c *ui.Context, label string) ui.Element {
	return ui.ButtonBase(c).Row().FillWidth().Height(sessionPanelRowHeight).
		Padding(0, sessionPanelRowInset).Gap(sessionPanelRowGap).Radius(sessionPanelRowRadius).
		AlignItems(ui.Center).Label(label).Cursor(ui.CursorPointer)
}

// sessionPanelEnvironmentRow is the built-in environment section's working
// directory row (ProjectRow.tsx): the folder name, a `·` separator, then its
// parent in the 12px tertiary type, with the label and the full path in the
// tooltip (ProjectRow.module.css:1-41). The official row opens the shared
// `directory` context menu; this build's shared menu registry is session-scoped
// (ui-context-menu gap), so the row's action reveals the folder in the system
// file manager instead.
func sessionPanelEnvironmentRow(a *desktop, c *ui.Context) {
	path := a.project.Path
	if path == "" {
		return
	}
	shown := abbreviateRightbarHome(path)
	parent, name := rightbarPathParts(shown)
	label := officialText(c, "工作目录")
	row := sessionPanelRow(c, label+"\n"+shown).Tooltip(label + "\n" + shown)
	if row.Hovered() {
		row = row.Background(c.Theme().SurfaceHover)
	}
	row.Children(func() {
		glyph(c, "folder-close-regular", sessionPanelIconSize).TextColor(c.Theme().TextMuted)
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Children(func() {
			appText(c, name).FontSize(13).FixedLineHeight(20).Shrink(0).MaxWidth(150).
				SingleLine().TextColor(c.Theme().Text)
			if parent != "" {
				// The separator is decorative (ProjectRow.module.css:38-41:
				// `content: '·' / ''` with 4px on both sides).
				appText(c, "·").FontSize(12).FixedLineHeight(17).Shrink(0).Padding(0, 4).
					TextColor(c.Theme().TextMuted)
				appText(c, parent).FontSize(12).FixedLineHeight(17).Grow(1).MinWidth(0).
					SingleLine().TextColor(c.Theme().TextMuted)
			}
		})
	})
	if row.Clicked() {
		if err := mygo.Shell.OpenPath(path); err != nil {
			a.notice = err.Error()
		}
	}
}

// rightbarPathParts splits a shown path into its parent and its own name, keeping
// a filesystem root as the parent (ProjectRow.tsx:9,32-33).
func rightbarPathParts(path string) (parent, name string) {
	clean := strings.TrimRight(path, `/\`)
	if clean == "" {
		return path, path
	}
	index := strings.LastIndexAny(clean, `/\`)
	if index < 0 {
		return "", clean
	}
	parent = clean[:index]
	if len(parent) == 2 && parent[1] == ':' {
		parent += `\`
	}
	if parent == "" {
		parent = `\`
	}
	return parent, clean[index+1:]
}

// abbreviateRightbarHome shortens the Host account's home prefix to `~`
// (ProjectRow.tsx:31, ui-util-workspace-path's abbreviateHomePath).
func abbreviateRightbarHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	home = strings.TrimRight(home, `/\`)
	if len(path) >= len(home) && strings.EqualFold(path[:len(home)], home) &&
		(len(path) == len(home) || path[len(home)] == '/' || path[len(home)] == '\\') {
		return "~" + path[len(home):]
	}
	return path
}

// init registers the sections this build ships. The built-in environment
// section is order 0 and declares the row seat its rows register into; background
// jobs is order 300 (README.zh.md:53,55) and lives in official_jobs_panel.go.
func init() {
	registerSessionPanelSection(sessionPanelSection{
		ID:      "environment",
		Label:   "环境",
		Order:   0,
		Owner:   "@deepseek-ai/dsh-client-ui-session-panel",
		Visible: func(a *desktop) bool { return a.project.Path != "" },
		Render: func(a *desktop, c *ui.Context) {
			for _, row := range sessionPanelEnvironmentRows {
				row(a, c)
			}
		},
	})
}

// sessionPanelEnvironmentRows is the environment section's row list. The
// official section declares `conversation.session.panel.environment.row` and
// its project row registers at order 0 (README.zh.md:55); this build ships that
// one row and keeps the list here so another file can add rows without editing
// the section.
var sessionPanelEnvironmentRows = []func(a *desktop, c *ui.Context){sessionPanelEnvironmentRow}
