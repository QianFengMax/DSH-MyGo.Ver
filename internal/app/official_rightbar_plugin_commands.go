package app

import (
	"encoding/json"
	"fmt"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
)

// enterNativeRightbarPluginCommandScope routes already-bound root plugin
// callbacks to this host for one UI dispatch only. Nested draws restore their
// caller; neither the root desktop nor a Runtime is rebound or copied.
func (a *desktop) enterNativeRightbarPluginCommandScope() func() {
	if a.detachedRightbar == nil {
		return func() {}
	}
	s := a.nativeSidebarRightService()
	shared := s.registryOwner()
	previous := shared.commandScope
	shared.commandScope = s
	return func() { shared.commandScope = previous }
}

// A captured target may outlive its dispatch. Resolve its original native
// window through the existing window registry, never the latest rendered frame.
func (s *nativeSidebarRightService) commandService(target map[string]any) *nativeSidebarRightService {
	if s.registry != nil {
		return s
	}
	if token, _ := target["_nativeWindow"].(string); token != "" {
		for _, window := range s.desktop.rightbar.windows {
			if fmt.Sprintf("%p", window) == token && window.host != nil {
				if facade := window.host.nativePlugins.Rightbar; facade != nil && facade.registryOwner() == s {
					return facade
				}
			}
		}
		return s
	}
	if s.commandScope != nil {
		return s.commandScope
	}
	return s
}

// A command keeps the occurrence and navigation it captured; layout selection alone is insufficient.
func (s *nativeSidebarRightService) target(state *rightbarPanelState, pane dockkit.PaneNode, tabID string) map[string]any {
	out := map[string]any{"sessionId": state.session, "paneId": string(pane.ID), "host": "dock", "_nativeProject": state.project}
	if window := s.desktop.detachedRightbar; window != nil {
		out["_nativeWindow"] = fmt.Sprintf("%p", window)
	}
	if pane.Host == dockkit.HostFloat {
		out["host"] = "float"
	}
	if tab := state.record(tabID); tab != nil {
		out["tabId"], out["navigationRevision"] = tab.id, tab.navigationRevision
		out["occurrence"] = map[string]any{"id": fmt.Sprintf("%p", tab)}
		out["_nativeOccurrence"] = fmt.Sprintf("%p", tab)
	}
	return out
}
func (s *nativeSidebarRightService) currentTarget(target map[string]any) (*rightbarPanelState, dockkit.PaneNode, bool) {
	if owner := s.commandService(target); owner != s {
		return owner.currentTarget(target)
	}
	a := s.desktop
	if token, _ := target["_nativeWindow"].(string); token != "" && (a.detachedRightbar == nil || fmt.Sprintf("%p", a.detachedRightbar) != token) {
		return nil, dockkit.PaneNode{}, false
	}
	session, _ := target["sessionId"].(string)
	paneID, _ := target["paneId"].(string)
	host, _ := target["host"].(string)
	if session == "" || session != a.sessionID || a.nativeMainPanelKey != "" {
		return nil, dockkit.PaneNode{}, false
	}
	state := s.sessionState(session)
	if project, ok := target["_nativeProject"].(string); ok && project != a.project.Path {
		return nil, dockkit.PaneNode{}, false
	}
	if state == nil || state.dock == nil {
		return nil, dockkit.PaneNode{}, false
	}
	if window := a.detachedRightbar; window != nil && (window.closing || state != window.owner || paneID != string(window.pane)) {
		return nil, dockkit.PaneNode{}, false
	}
	pane, err := dockkit.GetPane(state.dock.Layout(), dockkit.NodeID(paneID))
	if err != nil {
		return nil, pane, false
	}
	expected := "dock"
	if pane.Host == dockkit.HostFloat {
		expected = "float"
	}
	if host != expected || a.detachedRightbar != nil && pane.Host != dockkit.HostFloat {
		return nil, pane, false
	}
	id, _ := target["tabId"].(string)
	if id == "" {
		return state, pane, pane.ActiveTabID == ""
	}
	tab := state.record(id)
	if tab == nil {
		return nil, pane, false
	}
	found := false
	for _, candidate := range pane.Tabs {
		found = found || string(candidate) == id
	}
	if !found {
		return nil, pane, false
	}
	token, _ := target["_nativeOccurrence"].(string)
	if token != fmt.Sprintf("%p", tab) {
		return nil, pane, false
	}
	revision := uint64(0)
	switch value := target["navigationRevision"].(type) {
	case uint64:
		revision = value
	case int64:
		revision = uint64(value)
	case int:
		revision = uint64(value)
	case float64:
		revision = uint64(value)
	}
	return state, pane, revision == tab.navigationRevision
}
func (s *nativeSidebarRightService) focusedTarget(element map[string]any) map[string]any {
	if owner := s.commandService(element); owner != s {
		return owner.focusedTarget(element)
	}
	if s.desktop.sessionID == "" || s.desktop.nativeMainPanelKey != "" {
		return nil
	}
	if element != nil {
		// Native shortcut/menu targets carry the same captured owner identity as a page action.
		if state, pane, ok := s.currentTarget(element); ok && (pane.Host == dockkit.HostFloat || state.dock.Expanded()) {
			return s.target(state, pane, fmt.Sprint(element["tabId"]))
		}
		return nil
	}
	if s.frameContext == nil {
		return nil
	}
	state, pane, _, ok := s.desktop.focusedRightbarPane(s.frameContext)
	if !ok {
		return nil
	}
	if window := s.desktop.detachedRightbar; window != nil && (window.closing || state != window.owner || pane.ID != window.pane || pane.Host != dockkit.HostFloat) {
		return nil
	}
	id := string(pane.ActiveTabID)
	for _, candidate := range pane.Tabs {
		if handle := state.dockUI.chips[string(candidate)]; handle != nil && handle.Focused(s.frameContext) {
			id = string(candidate)
			break
		}
	}
	return s.target(state, pane, id)
}
func (s *nativeSidebarRightService) commandTarget(element map[string]any) map[string]any {
	if owner := s.commandService(element); owner != s {
		return owner.commandTarget(element)
	}
	if focused := s.focusedTarget(element); focused != nil {
		return focused
	}
	if element != nil {
		if _, sidebar := element["sessionId"]; sidebar {
			return nil
		}
	}
	a := s.desktop
	if a.sessionID == "" || a.nativeMainPanelKey != "" {
		return nil
	}
	state := s.sessionState(a.sessionID)
	if state == nil {
		return nil
	}
	if window := a.detachedRightbar; window != nil {
		if window.closing || state != window.owner || state.dock == nil {
			return nil
		}
		pane, err := dockkit.GetPane(state.dock.Layout(), window.pane.NodeID())
		if err != nil || pane.Host != dockkit.HostFloat {
			return nil
		}
		return s.target(state, pane, string(pane.ActiveTabID))
	}
	surface := a.rightbarDockSurface(state)
	pane, err := dockkit.GetPane(surface.Layout(), dockkit.NodeID(s.activePaneIDIn(state)))
	if err != nil {
		return nil
	}
	return s.target(state, pane, string(pane.ActiveTabID))
}
func (s *nativeSidebarRightService) bindTarget(binding *nativeplugin.ServiceBinding, target map[string]any, occurrences map[nativeSidebarOccurrence]*goja.Object) any {
	if owner := s.commandService(target); owner != s {
		return owner.bindTarget(binding, target, occurrences)
	}
	if target == nil {
		return goja.Undefined()
	}
	state, _, ok := s.currentTarget(target)
	if !ok {
		return goja.Undefined()
	}
	id, _ := target["tabId"].(string)
	tab := state.record(id)
	if tab != nil {
		domain := s.registryOwner().ensureTabDomain()
		domain.refresh()
		held := domain.held[nativeSidebarDomainKey{state.project, state.session, tab.id}]
		if held == nil || !held.active.Load() {
			return goja.Undefined()
		}
		target["occurrence"] = held.bind(binding)
	}
	return binding.VM().ToValue(target)
}
func (s *nativeSidebarRightService) menuTabs(session, paneID, tabID string) map[string]any {
	if owner := s.commandService(nil); owner != s {
		return owner.menuTabs(session, paneID, tabID)
	}
	all, right := []string{}, []string{}
	out := map[string]any{"all": all, "right": right, "close": false}
	state := s.sessionState(session)
	if state == nil || state.dock == nil {
		return out
	}
	pane, err := dockkit.GetPane(state.dock.Layout(), dockkit.NodeID(paneID))
	if err != nil {
		return out
	}
	index := -1
	for i, id := range pane.Tabs {
		if string(id) == tabID {
			index = i
		}
	}
	if index < 0 {
		return out
	}
	for i, id := range pane.Tabs {
		if string(id) != tabID && rightbarDockCanClose(state, string(id)) {
			all = append(all, string(id))
			if i > index {
				right = append(right, string(id))
			}
		}
	}
	return map[string]any{"all": all, "right": right, "close": rightbarDockCanClose(state, tabID)}
}
func (s *nativeSidebarRightService) splitBlock(target map[string]any) any {
	if owner := s.commandService(target); owner != s {
		return owner.splitBlock(target)
	}
	state, pane, ok := s.currentTarget(target)
	if !ok {
		return "stale"
	}
	if pane.Host == dockkit.HostFloat {
		return "float"
	}
	if !state.dock.Expanded() {
		return "collapsed"
	}
	if len(pane.Tabs) == 0 {
		return "empty"
	}
	if !dockkit.CanSplit(state.dock.Layout(), 2) || len(dockkit.DockPaneIDs(state.dock.Layout())) >= 2 {
		return "budget"
	}
	if entry := state.dockUI.commands[pane.ID]; entry != nil && entry.width > 0 && entry.width < rightbarDockSplitMinimum(true) {
		return "width"
	}
	return nil
}
func (s *nativeSidebarRightService) openTabFromTarget(kind string, target map[string]any) error {
	if owner := s.commandService(target); owner != s {
		return owner.openTabFromTarget(kind, target)
	}
	state, pane, ok := s.currentTarget(target)
	if !ok {
		return nil
	}
	id, _ := target["tabId"].(string)
	tab := state.record(id)
	registration := s.registered(kind)
	if pane.Host == dockkit.HostFloat && tab != nil && s.tabRecord(tab)["kind"] == kind && registration != nil && !registration.input.Multiple {
		s.desktop.nativeSidebarRightSetExpandedIn(state, true)
		_ = state.dock.FocusTab(dockkit.TabID(tab.id))
		s.flash(state, pane.ID)
		s.desktop.rightbarDockCommit(state)
		return nil
	}
	options := map[string]any{}
	if pane.Host == dockkit.HostDock {
		options["paneId"] = string(pane.ID)
	}
	if tab != nil && s.tabRecord(tab)["kind"] == "guide" {
		options["replaceTab"] = tab.id
	}
	if err := s.openPageIn(state, kind, options); err != nil {
		return err
	}
	if tab != nil && s.tabRecord(tab)["kind"] == "guide" {
		return s.closeIn(state, tab.id)
	}
	return nil
}
func (s *nativeSidebarRightService) closeTarget(target map[string]any) (string, error) {
	if owner := s.commandService(target); owner != s {
		return owner.closeTarget(target)
	}
	state, _, ok := s.currentTarget(target)
	if !ok {
		return "stale", nil
	}
	id, _ := target["tabId"].(string)
	if id == "" {
		return "unavailable", nil
	}
	if !rightbarDockCanClose(state, id) {
		s.desktop.nativeSidebarRightSetExpandedIn(state, false)
		s.desktop.rightbarDockCommit(state)
		return "closed", nil
	}
	if err := s.closeIn(state, id); err != nil {
		return "", err
	}
	return "closed", nil
}
func (s *nativeSidebarRightService) flash(state *rightbarPanelState, paneID dockkit.PaneID) {
	if s.registry != nil {
		s.registry.flash(state, paneID)
		return
	}
	if s.flashes == nil {
		s.flashes = map[string]map[string]any{}
	}
	key := state.project + "\x00" + state.session
	serial := uint64(1)
	if before := s.flashes[key]; before != nil {
		serial = before["serial"].(uint64) + 1
	}
	s.flashes[key] = map[string]any{"paneId": string(paneID), "serial": serial}
}
func (s *nativeSidebarRightService) flashSerial(state *rightbarPanelState, paneID dockkit.PaneID) uint64 {
	if s == nil || state == nil {
		return 0
	}
	if s.registry != nil {
		return s.registry.flashSerial(state, paneID)
	}
	snapshot := s.flashes[state.project+"\x00"+state.session]
	if snapshot == nil || snapshot["paneId"] != string(paneID) {
		return 0
	}
	serial, _ := snapshot["serial"].(uint64)
	return serial
}

func (s *nativeSidebarRightService) flashShowing(state *rightbarPanelState, tab *rightbarTabRecord) {
	pane, err := dockkit.FindTabPane(state.dock.Layout(), dockkit.TabID(tab.id))
	if err == nil && string(pane.ActiveTabID) == tab.id && (pane.Host == dockkit.HostFloat || state.dock.Expanded()) {
		s.flash(state, pane.ID)
	}
}
func (s *nativeSidebarRightService) toggleFullscreen(target map[string]any) {
	if owner := s.commandService(target); owner != s {
		owner.toggleFullscreen(target)
		return
	}
	state, pane, ok := s.currentTarget(target)
	if !ok || pane.Host == dockkit.HostFloat || !state.dock.Expanded() {
		return
	}
	if s.frameContext != nil {
		s.fullscreenTarget = nativeSidebarCopyOptions(target)
		state.dockUI.fullscreenRequested = true
		s.frameContext.Invalidate()
		return
	}
	if state.dock.Layout().Mode == dockkit.ModeFullscreen {
		state.dock.SetMode(dockkit.ModePush)
	} else {
		state.dock.SetMode(dockkit.ModeFullscreen)
	}
	s.desktop.rightbarDockCommit(state)
}

// History stores committed surface intents; restored records receive a fresh lifetime.
type nativeRightbarHistoryRecord struct {
	ID, Kind, Resource, Title, Address string
	Params                             any
	Revision                           uint64
}
type nativeRightbarHistoryEntry struct {
	Layout    dockkit.LayoutState
	Tabs      []nativeRightbarHistoryRecord
	signature string
}

func rightbarCaptureHistory(state *rightbarPanelState) {
	if state.dock == nil || state.historyRestoring {
		return
	}
	entry := nativeRightbarHistoryEntry{Layout: state.dock.Layout()}
	for _, tab := range state.tabs {
		entry.Tabs = append(entry.Tabs, nativeRightbarHistoryRecord{tab.id, tab.kind, tab.resource, tab.title, tab.navigationAddress, tab.navigationParams, tab.navigationRevision})
	}
	data, err := json.Marshal(entry)
	if err != nil {
		state.dockUI.error = err.Error()
		return
	}
	entry.signature = string(data)
	if len(state.history) > 0 && state.history[state.historyIndex].signature == entry.signature {
		return
	}
	copySurface, err := dockkit.RestoreSurface(entry.Layout, state.minter, 2, state.dock.Bounds(), state.dock.PlacementPolicy())
	if err != nil {
		state.dockUI.error = err.Error()
		return
	}
	entry.Layout = copySurface.Layout()
	tabData, err := json.Marshal(entry.Tabs)
	if err != nil {
		state.dockUI.error = err.Error()
		return
	}
	if err = json.Unmarshal(tabData, &entry.Tabs); err != nil {
		state.dockUI.error = err.Error()
		return
	}
	entry.signature = string(data)
	state.history = append(state.history[:min(state.historyIndex+1, len(state.history))], entry)
	state.historyIndex = len(state.history) - 1
}
func (s *nativeSidebarRightService) historyStep(delta int) error {
	if owner := s.commandService(nil); owner != s {
		return owner.historyStep(delta)
	}
	a := s.desktop
	state := s.sessionState(a.sessionID)
	if state == nil || state.dock == nil || a.nativeMainPanelKey != "" {
		return nil
	}
	next := state.historyIndex + delta
	if next < 0 || next >= len(state.history) {
		return nil
	}
	entry := state.history[next]
	surface, err := dockkit.RestoreSurface(entry.Layout, state.minter, 2, state.dock.Bounds(), state.dock.PlacementPolicy())
	if err != nil {
		return err
	}
	retained := map[string]bool{}
	tabs := []*rightbarTabRecord{}
	for _, saved := range entry.Tabs {
		tab := state.record(saved.ID)
		restored := tab == nil
		if restored {
			tab = &rightbarTabRecord{id: saved.ID, kind: saved.Kind, resource: saved.Resource, title: saved.Title, lifetime: nativeplugin.NewLifetimeSignal(), document: documentPreviewState{wrap: true}}
		}
		tab.navigationAddress, tab.navigationParams, tab.navigationRevision = saved.Address, saved.Params, saved.Revision
		if domain := s.registryOwner().tabDomain; restored && domain != nil {
			domain.restored(state, tab)
		}
		tabs = append(tabs, tab)
		retained[tab.id] = true
	}
	for _, tab := range state.tabs {
		if !retained[tab.id] {
			if tab.lifetime != nil {
				tab.lifetime.Abort("layout intent undone")
			}
			tab.browser.dispose()
			a.detachTerminalRecord(tab)
			delete(s.commands, nativeSidebarOccurrence{state, tab})
		}
	}
	state.dock, state.tabs, state.historyIndex = surface, tabs, next
	state.historyRestoring = true
	defer func() { state.historyRestoring = false }()
	a.syncRestoredRightbarPresentation(state)
	a.rightbarDockCommit(state)
	return nil
}

// Build captures this tester/window's live focus lane; no global active pane is used.
func (a *desktop) nativeSidebarCaptureContext(c *ui.Context) {
	if a.nativePlugins.Rightbar != nil {
		a.nativePlugins.Rightbar.frameContext = c
	}
}
