package app

import (
	"fmt"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

// nativeLayoutService owns main selection, navigation cancellation and the
// rightbar occupant's presentation report. DockKit still owns tab expansion.
type nativeLayoutService struct {
	desktop       *desktop
	panel         string
	subs          map[int]func()
	nextSub       int
	navigation    *nativeplugin.LifetimeSignal
	rightShown    bool
	rightTrack    bool
	rightFull     bool
	rightReported bool
	rightSession  string
	rightProject  string
}

func (a *desktop) nativeLayoutFace() *nativeLayoutService {
	if a.nativeLayout == nil {
		a.nativeLayout = &nativeLayoutService{desktop: a, subs: map[int]func(){}}
	}
	return a.nativeLayout
}

func (s *nativeLayoutService) snapshot() map[string]any {
	if s.panel == "" {
		return map[string]any{"activePanelId": nil}
	}
	return map[string]any{"activePanelId": s.panel}
}

func (s *nativeLayoutService) subscribe(listener func()) func() {
	s.nextSub++
	id := s.nextSub
	s.subs[id] = listener
	return func() { delete(s.subs, id) }
}

func (s *nativeLayoutService) cancelNavigation() {
	if s.navigation != nil {
		s.navigation.Abort(nil)
		s.navigation = nil
	}
}

func (s *nativeLayoutService) beginNavigation() *nativeplugin.LifetimeSignal {
	s.cancelNavigation()
	s.navigation = nativeplugin.NewLifetimeSignal()
	return s.navigation
}

func (s *nativeLayoutService) selectPanel(id any) error {
	key, _ := id.(string)
	if id != nil && (key == "" || !nativeMainPanelExists(key)) {
		return fmt.Errorf("layout.selectPanel: main panel %q is not registered", id)
	}
	s.cancelNavigation()
	s.panel = key
	s.desktop.nativeMainPanelKey = key
	listeners := make([]func(), 0, len(s.subs))
	for _, listener := range s.subs {
		listeners = append(listeners, listener)
	}
	for _, listener := range listeners {
		listener()
	}
	if s.desktop.window != nil {
		s.desktop.window.Invalidate()
	}
	return nil
}

func (s *nativeLayoutService) BindNativeService(binding *nativeplugin.ServiceBinding) any {
	return map[string]any{
		"panelInfo": map[string]any{
			"get":         s.snapshot,
			"getSnapshot": s.snapshot,
			"subscribe":   func(listener func()) func() { return binding.Observe(s.subscribe, listener) },
		},
		"selectPanel":     s.selectPanel,
		"beginNavigation": func() any { return s.beginNavigation().BindNativeService(binding) },
		"toggleSidebar": func() {
			if s.desktop.window != nil {
				s.desktop.window.Update(func() { s.desktop.toggleExpandedSidebar() })
			}
		},
		"openRightbar":  func(track, fullscreen bool) { s.desktop.reportNativeRightbarPresentation(true, track, fullscreen) },
		"closeRightbar": func() { s.desktop.reportNativeRightbarPresentation(false, false, false) },
	}
}

func (a *desktop) reportNativeRightbarPresentation(shown, track, fullscreen bool) {
	s := a.nativeLayoutFace()
	changed := !s.rightReported || s.rightShown != shown || s.rightTrack != track || s.rightFull != fullscreen || s.rightSession != a.sessionID || s.rightProject != a.project.Path
	s.rightShown, s.rightTrack, s.rightFull = shown, shown && track, shown && fullscreen
	s.rightReported, s.rightSession, s.rightProject = true, a.sessionID, a.project.Path
	if changed && a.window != nil {
		a.window.Invalidate()
	}
}

// nativeRightbarPresentation reads the current occupant's frame report. A
// Session switch cannot reuse a report from the previously mounted occupant.
func (a *desktop) nativeRightbarPresentation() (shown, track, fullscreen, reported bool) {
	s := a.nativeLayout
	if a.nativeMainPanelKey != "" {
		return false, false, false, true
	}
	if s == nil || !s.rightReported || s.rightSession != a.sessionID || s.rightProject != a.project.Path {
		return false, false, false, false
	}
	return s.rightShown, s.rightTrack, s.rightFull, true
}

// clearNativeRightbarPresentation is called after its occupant commits a new
// expanded state, allowing the frame to derive that state until the next report.
func (a *desktop) clearNativeRightbarPresentation(project, session string) {
	if s := a.nativeLayout; s != nil && s.rightProject == project && s.rightSession == session {
		s.rightReported = false
	}
}

func (a *desktop) disposeNativeLayout() {
	if a.nativeLayout != nil {
		a.nativeLayout.cancelNavigation()
		a.nativeLayout.rightReported = false
	}
}

// nativeMainPanelExists reports whether a keyed main contribution is registered.
func nativeMainPanelExists(key string) bool {
	for _, contribution := range nativeplugin.Contributions("main") {
		if contribution.Key == key {
			return true
		}
	}
	return false
}

// nativeMainPanel draws the selected plugin main panel, or returns false when
// the key no longer names a live contribution.
func (a *desktop) nativeMainPanel(c *ui.Context) bool {
	for _, contribution := range nativeplugin.Contributions("main") {
		if contribution.Key == a.nativeMainPanelKey {
			ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
				contribution.Render(c, nil)
			})
			return true
		}
	}
	a.nativeMainPanelKey = ""
	if a.nativeLayout != nil {
		a.nativeLayout.panel = ""
	}
	return false
}
