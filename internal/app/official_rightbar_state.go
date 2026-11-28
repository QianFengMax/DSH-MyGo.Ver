package app

import (
	"path/filepath"
	"strings"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

type rightbarDesktopState struct {
	sessions  map[string]*rightbarPanelState
	windows   map[rightbarNativeWindowKey]*rightbarNativeWindow
	returning *rightbarNativeWindow // current native move preview, owned by the main UI thread
}

type rightbarTabRecord struct {
	id                 string
	kind               string
	resource           string
	title              string
	navigationAddress  string
	navigationParams   any
	navigationRevision uint64
	lifetime           *nativeplugin.LifetimeSignal
	pluginActions      *nativeSidebarTabActionsFace
	browser            browserPanelState
	terminal           terminalPanelState
	document           documentPreviewState
	guidePanel         *rightbarPanelState
}

func (s *rightbarPanelState) record(id string) *rightbarTabRecord {
	for _, tab := range s.tabs {
		if tab.id == id {
			return tab
		}
	}
	return nil
}

// activeID and tab are compatibility projections; the surface owns selection.
func (s *rightbarPanelState) projectDockSelection() {
	if s.dock == nil {
		return
	}
	layout := s.dock.Layout()
	pane, err := dockkit.GetPane(layout, layout.ActivePaneID.NodeID())
	s.activeID, s.tab = "", ""
	if err == nil {
		s.activeID = string(pane.ActiveTabID)
		if tab := s.record(s.activeID); tab != nil {
			s.tab = tab.kind
		}
	}
}

func (s *rightbarPanelState) active() *rightbarTabRecord {
	s.projectDockSelection()
	return s.record(s.activeID)
}

func (s *rightbarPanelState) selectTab(id string) bool {
	tab := s.record(id)
	if tab == nil {
		return false
	}
	if s.dock != nil {
		if err := s.dock.FocusTab(dockkit.TabID(id)); err != nil {
			return false
		}
	}
	s.activeID, s.tab = id, tab.kind
	return true
}

func (a *desktop) rightbarCurrentTab() *rightbarTabRecord {
	state := a.rightbarPanel()
	if state.rendering != nil {
		return state.rendering
	}
	return state.active()
}

func (a *desktop) openRightbarRecord(kind, resource string, replaceGuide bool) *rightbarTabRecord {
	state := a.rightbarPanelOwner()
	surface := a.rightbarDockSurface(state)
	def, ok := rightbarTab(kind)
	if !ok {
		return nil
	}
	paneID, err := surface.ActiveDockPaneID()
	if err != nil {
		return nil
	}
	pane, _ := dockkit.GetPane(surface.Layout(), paneID.NodeID())
	guide := state.active()
	for _, tab := range state.tabs {
		same := tab.kind == kind && (resource != "" && tab.resource == resource || resource == "" && tab.resource == "" && !def.Multiple)
		// Default pages are unique inside each docked pane. Resources reveal across panes.
		if resource == "" && !def.Multiple {
			host, e := dockkit.FindTabPane(surface.Layout(), dockkit.TabID(tab.id))
			same = same && e == nil && host.ID == paneID
		}
		if same {
			state.selectTab(tab.id)
			if replaceGuide && guide != nil && guide.kind == "guide" && guide != tab {
				a.removeRightbarRecord(state, guide.id)
			}
			a.rightbarDockCommit(state)
			return tab
		}
	}
	id := state.minter.Next("tab")
	tab := &rightbarTabRecord{id: id, kind: kind, resource: resource, document: documentPreviewState{wrap: true}}
	index := len(pane.Tabs)
	if replaceGuide && guide != nil && guide.kind == "guide" {
		for i, tid := range pane.Tabs {
			if string(tid) == guide.id {
				index = i
				break
			}
		}
	}
	if err := surface.OpenTab(paneID, dockkit.TabRecord{ID: dockkit.TabID(id), Kind: kind, ContentID: rightbarDockRecordContentID(tab)}, index); err != nil {
		return nil
	}
	state.tabs = append(state.tabs, tab)
	if replaceGuide && guide != nil && guide.kind == "guide" {
		a.removeRightbarRecord(state, guide.id)
	}
	state.selectTab(id)
	a.rightbarDockCommit(state)
	return tab
}

func (a *desktop) removeRightbarRecord(state *rightbarPanelState, id string) bool {
	for i, tab := range state.tabs {
		if tab.id != id {
			continue
		}
		if service := a.nativePlugins.Rightbar; service != nil {
			kind := strings.TrimPrefix(tab.kind, nativePluginRightbarKind+":")
			if handler := service.closeHandlers[kind]; handler != nil {
				if err := handler(state.session, service.tabRecord(tab)); err != nil {
					a.notice = err.Error()
					return false
				}
			}
		}
		if tab.kind == "terminal" && !a.closeRightbarTerminalRecord(state, tab) {
			return false
		}
		if state.dock != nil {
			if err := state.dock.CloseTab(dockkit.TabID(id)); err != nil {
				return false
			}
			state.dock.Settle()
		}
		if service := a.nativePlugins.Rightbar; service != nil {
			delete(service.commands, nativeSidebarOccurrence{state, tab})
		}
		if tab.lifetime != nil {
			tab.lifetime.Abort("tab closed")
		}
		if service := a.nativePlugins.Rightbar; service != nil && service.tabDomain != nil {
			service.tabDomain.releaseRecord(state, tab)
		}
		tab.browser.dispose()
		tab.document.revision++
		state.tabs = append(state.tabs[:i], state.tabs[i+1:]...)
		state.projectDockSelection()
		return true
	}
	return false
}

// finishRightbarTerminalClose runs on the UI thread after the Host confirms
// explicit closure. The user may have changed Session or workspace meanwhile.
func (a *desktop) finishRightbarTerminalClose(owner *rightbarPanelState, tabID string) {
	if owner == nil || !a.removeRightbarRecord(owner, tabID) {
		return
	}
	docked := false
	if owner.dock != nil {
		for _, pid := range dockkit.DockPaneIDs(owner.dock.Layout()) {
			pane, _ := dockkit.GetPane(owner.dock.Layout(), pid.NodeID())
			docked = docked || len(pane.Tabs) > 0
		}
		if !docked {
			owner.dock.SetMode(dockkit.ModePush)
			owner.dock.SetExpanded(false)
			if a.nativeWorkspace.project == owner.project {
				if pane := a.nativeWorkspace.sessions[owner.session]; pane != nil {
					pane.open = false
				}
			}
		}
	}
	a.rightbarDockCommit(owner)
}

func (a *desktop) rightbarCloseTab(c *ui.Context, id string) {
	state := a.rightbarPanel()
	if !rightbarDockCanClose(state, id) {
		return
	}
	if a.removeRightbarRecord(state, id) {
		docked := false
		for _, pid := range dockkit.DockPaneIDs(state.dock.Layout()) {
			pane, _ := dockkit.GetPane(state.dock.Layout(), pid.NodeID())
			docked = docked || len(pane.Tabs) > 0
		}
		if !docked {
			state.dock.SetMode(dockkit.ModePush)
			a.rightbarClosePane(c)
		}
		a.rightbarDockCommit(state)
		c.Invalidate()
	}
}

func (a *desktop) rightbarRecordTitle(c *ui.Context, tab *rightbarTabRecord) string {
	if tab.kind == "browser" && tab.browser.title != "" {
		return tab.browser.title
	}
	if tab.kind == "terminal" && tab.terminal.title != "" {
		return tab.terminal.title
	}
	if tab.kind == "text" && tab.resource != "" {
		return filepath.Base(tab.resource)
	}
	def, ok := rightbarTab(tab.kind)
	if !ok {
		return tab.kind
	}
	if def.RetainText != nil {
		state := a.rightbarPanelOwner()
		previous := state.rendering
		state.rendering = tab
		defer func() { state.rendering = previous }()
		return def.RetainText(a, c)
	}
	if tab.title != "" {
		return tab.title
	}
	return officialText(c, def.Title)
}

// Closing the desktop releases resources without replacing saved layouts.
func (a *desktop) disposeRightbar() {
	for _, state := range a.rightbar.sessions {
		a.persistRightbarPanel(state)
		for _, tab := range state.tabs {
			if tab.lifetime != nil {
				tab.lifetime.Abort("desktop closed")
			}
			tab.browser.dispose()
			a.detachTerminalRecord(tab)
			tab.document.revision++
		}
	}
	if service := a.nativePlugins.Rightbar; service != nil && service.tabDomain != nil {
		service.tabDomain.dispose()
	}
	a.rightbar.sessions = nil
}
