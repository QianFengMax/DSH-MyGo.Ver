package app

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func TestNativeRightbarDockFlashRendersAndExpiresOnTesterClock(t *testing.T) {
	state := &rightbarPanelState{project: "flash-project", session: "flash-session"}
	state.dock = dockkit.NewSurface(dockkit.NewIDMinter(0), nil, dockkit.ModePush, 2, dockkit.FloatBounds{Top: 60, Width: 360, Height: 240}, dockkit.CascadePlacement)
	state.dock.SetExpanded(true)
	paneID := dockkit.FirstDockPaneID(state.dock.Layout())
	service := &nativeSidebarRightService{}
	a := &desktop{}
	a.nativePlugins.Rightbar = service
	service.desktop = a

	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(&ui.Theme{Background: ui.RGB(28, 30, 34), Border: ui.RGB(60, 64, 70), Accent: ui.RGB(44, 120, 220), Text: ui.RGB(230, 230, 230), TextMuted: ui.RGB(160, 160, 160), Surface: ui.RGB(38, 42, 48), SurfaceHover: ui.RGB(48, 52, 58), SurfacePressed: ui.RGB(55, 59, 65)})
		if state.dock.Expanded() {
			a.rightbarDrawDockNode(c, state, state.dock.Layout().RootID, 360, true)
		}
	}, 360, 240)
	view.Frame()
	baseline := append([]byte(nil), view.Image().Pix...)

	service.flash(state, paneID)
	view.Frame()
	flashed := append([]byte(nil), view.Image().Pix...)
	if bytes.Equal(baseline, flashed) {
		t.Fatal("reveal flash did not change native dock pixels")
	}
	view.Advance(600 * time.Millisecond)
	midway := append([]byte(nil), view.Image().Pix...)
	if bytes.Equal(flashed, midway) || bytes.Equal(baseline, midway) {
		t.Fatal("native dock flash did not visibly fade at the 600 ms midpoint")
	}
	view.Advance(600 * time.Millisecond)
	if expired := view.Image().Pix; !bytes.Equal(baseline, expired) {
		t.Fatal("native dock flash pixels did not return to baseline at 1200 ms")
	}

	service.flash(state, paneID)
	view.Frame()
	if retriggered := view.Image().Pix; bytes.Equal(baseline, retriggered) {
		t.Fatal("a newer flash serial did not retrigger native dock pixels")
	}

	// Removing the owning pane closes MyGo's local animation state. A newer
	// request accumulated while it is absent is seeded on mount, not replayed.
	state.dock.SetExpanded(false)
	view.Frame()
	service.flash(state, paneID)
	state.dock.SetExpanded(true)
	view.Frame()
	if replayed := view.Image().Pix; !bytes.Equal(baseline, replayed) {
		t.Fatal("a flash that predates pane mount replayed after owner cleanup")
	}
}

func TestNativeRightbarDockFlashReducedMotionHoldsUntilExpiry(t *testing.T) {
	state := &rightbarPanelState{project: "flash-project", session: "flash-session"}
	state.dock = dockkit.NewSurface(dockkit.NewIDMinter(0), nil, dockkit.ModePush, 2, dockkit.FloatBounds{Top: 60, Width: 360, Height: 240}, dockkit.CascadePlacement)
	state.dock.SetExpanded(true)
	paneID := dockkit.FirstDockPaneID(state.dock.Layout())
	service := &nativeSidebarRightService{}
	a := &desktop{}
	a.nativePlugins.Rightbar = service
	service.desktop = a

	view := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(&ui.Theme{Background: ui.RGB(28, 30, 34), Border: ui.RGB(60, 64, 70), Accent: ui.RGB(44, 120, 220), Text: ui.RGB(230, 230, 230), TextMuted: ui.RGB(160, 160, 160), Surface: ui.RGB(38, 42, 48), SurfaceHover: ui.RGB(48, 52, 58), SurfacePressed: ui.RGB(55, 59, 65)})
		if state.dock.Expanded() {
			a.rightbarDrawDockNode(c, state, state.dock.Layout().RootID, 360, true)
		}
	}, 360, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	view.Frame()
	baseline := append([]byte(nil), view.Image().Pix...)

	service.flash(state, paneID)
	view.Frame()
	holding := append([]byte(nil), view.Image().Pix...)
	if bytes.Equal(baseline, holding) {
		t.Fatal("reveal flash did not change native dock pixels under reduced motion")
	}
	view.Advance(600 * time.Millisecond)
	if midway := view.Image().Pix; !bytes.Equal(holding, midway) {
		t.Fatal("reduced motion faded before the 1200 ms expiry")
	}
	view.Advance(600 * time.Millisecond)
	if expired := view.Image().Pix; !bytes.Equal(baseline, expired) {
		t.Fatal("reduced-motion flash did not clear at 1200 ms")
	}
}

// This uses an explicit test fixture IR and the public Goja service face. It
// proves native Go rendering, not compilation of the upstream TSX seat.
func rightbarFloatFlashTester(t *testing.T, reduced bool) (*ui.Tester, *desktop, *nativeSidebarRightService, *rightbarPanelState, *rightbarTabRecord, dockkit.PaneID) {
	t.Helper()
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	document := `{"version":0,"plugin":{"name":"contribution/float-flash","entry":"logic.js","root":"launch"},"components":{"launcher":{"render":"launch","hooks":[]},"body":{"render":"body","hooks":[]}},"nodes":{"launch":{"kind":"element","tag":"button","events":{"onClick":"reveal"},"children":["label"]},"label":{"kind":"text","value":"Reveal floating page"},"body":{"kind":"text","value":"Floating page content"}},"slots":[{"name":"sidebar.right.pane.tab","component":"body","key":"contribution/float-flash"}]}`
	source := `(function(){var side;globalThis.__np={apply:function(ctx){side=ctx.sidebarRight;ctx.sidebarRightTabs.register({id:'contribution/float-flash',kind:'float-flash',title:function(){return 'sidebar://float-flash'}})},reveal:function(){side.openTab('float-flash',{destination:'float'})}}})();`
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace()}})
	t.Cleanup(func() { nativeContributionProblems(t, runtime) })
	view := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(&ui.Theme{Background: ui.RGB(28, 30, 34), Border: ui.RGB(60, 64, 70), Accent: ui.RGB(44, 120, 220), Text: ui.RGB(230, 230, 230), TextMuted: ui.RGB(160, 160, 160), Surface: ui.RGB(38, 42, 48), SurfaceHover: ui.RGB(48, 52, 58), SurfacePressed: ui.RGB(55, 59, 65)})
		ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
			a.syncNativeRightbarTab()
			runtime.View(c.Key("producer"))
			a.rightbarFloatingOverlays(c)
		})
	}, 800, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
	if err := view.Click("Reveal floating page"); err != nil {
		t.Fatal(err)
	}
	state := a.rightbarPanelOwner()
	var tab *rightbarTabRecord
	for _, candidate := range state.tabs {
		if candidate.kind == nativeSidebarKind("float-flash") {
			tab = candidate
			break
		}
	}
	if tab == nil {
		t.Fatalf("source did not open the native page: %v", view.Texts())
	}
	pane, err := dockkit.FindTabPane(state.dock.Layout(), dockkit.TabID(tab.id))
	if err != nil || pane.Host != dockkit.HostFloat {
		t.Fatal("public source did not open an actual floating pane")
	}
	paneID := pane.ID
	if err := state.dock.ResizeFloat(paneID, dockkit.FloatRect{X: 160, Y: 90, Width: 420, Height: 300}); err != nil {
		t.Fatal(err)
	}
	a.nativeSidebarRightSetExpanded(false)
	view.Frame()
	if _, ok := view.Find("dock-float-" + string(paneID)); !ok || !view.HasText("Floating page content") {
		t.Fatalf("actual native floating pane did not render: %v", view.Texts())
	}
	nativeContributionProblems(t, runtime)
	return view, a, a.nativePlugins.Rightbar, state, tab, paneID
}

func rightbarFloatFlashPixels(t *testing.T, view *ui.Tester, paneID dockkit.PaneID, name string) []byte {
	t.Helper()
	rect, ok := view.Find("dock-float-" + string(paneID))
	if !ok {
		t.Fatal("actual native floating pane is missing")
	}
	frame := view.Image()
	region := image.Rect(int(rect.X), int(rect.Y), int(rect.X+rect.W), int(rect.Y+rect.H)).Intersect(frame.Bounds())
	if region.Empty() {
		t.Fatal("floating pane pixel region is empty")
	}
	pixels := make([]byte, 0, region.Dx()*region.Dy()*4)
	for y := region.Min.Y; y < region.Max.Y; y++ {
		start := frame.PixOffset(region.Min.X, y)
		pixels = append(pixels, frame.Pix[start:start+region.Dx()*4]...)
	}
	if out := os.Getenv("DSH_MYGO_FLOAT_FLASH_EVIDENCE"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(out, name+".png")
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, frame)
		closeErr := file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		t.Logf("native floating screenshot %s; pane=(%.0f,%.0f %.0fx%.0f)", path, rect.X, rect.Y, rect.W, rect.H)
	}
	return pixels
}

func TestNativeRightbarFloatFlashPublicRevealRendersAndExpiresOnTesterClock(t *testing.T) {
	view, a, service, state, tab, paneID := rightbarFloatFlashTester(t, false)
	baseline := rightbarFloatFlashPixels(t, view, paneID, "normal-0-baseline")
	if err := view.Click("Reveal floating page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	pane, err := dockkit.FindTabPane(state.dock.Layout(), dockkit.TabID(tab.id))
	if err != nil || pane.ID != paneID || pane.Host != dockkit.HostFloat || state.record(tab.id) != tab {
		t.Fatal("public reveal moved or replaced the floating occurrence")
	}
	if service.flashSerial(state, paneID) == 0 {
		t.Fatal("public source reveal did not produce a floating flash serial")
	}
	flashed := rightbarFloatFlashPixels(t, view, paneID, "normal-1-trigger")
	if bytes.Equal(baseline, flashed) {
		t.Fatal("public reveal produced a floating serial but did not change actual native float pixels")
	}
	view.Advance(600 * time.Millisecond)
	midway := rightbarFloatFlashPixels(t, view, paneID, "normal-2-midpoint")
	if bytes.Equal(flashed, midway) || bytes.Equal(baseline, midway) {
		t.Fatal("native float flash did not visibly fade at 600 ms")
	}
	// Retrigger while the previous pulse is in flight: the full pulse must return.
	if err := view.Click("Reveal floating page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	retriggered := rightbarFloatFlashPixels(t, view, paneID, "normal-3-retrigger")
	if !bytes.Equal(flashed, retriggered) {
		t.Fatal("public reveal did not restart the in-flight floating pulse")
	}
	view.Advance(1200 * time.Millisecond)
	if expired := rightbarFloatFlashPixels(t, view, paneID, "normal-4-expired"); !bytes.Equal(baseline, expired) {
		t.Fatal("native float flash pixels did not return to baseline at 1200 ms after retrigger")
	}
	// The existing host's owner must discard local state on unmount. A serial
	// received while absent is seeded on remount rather than replayed.
	a.nativeMainPanelKey = "float-test-hidden"
	view.Frame()
	service.flash(state, paneID)
	a.nativeMainPanelKey = ""
	view.Frame()
	if remounted := rightbarFloatFlashPixels(t, view, paneID, "normal-5-remounted"); !bytes.Equal(baseline, remounted) {
		t.Fatal("a floating flash predating mount replayed after owner cleanup")
	}
	t.Log("public Goja openTab -> existing HostFloat occurrence -> actual rightbarFloatingOverlays pixels; 600 ms fade, in-flight retrigger, 1200 ms expiry and mount skip verified with Advance")
}

func TestNativeRightbarFloatFlashReducedMotionHoldsUntilExpiry(t *testing.T) {
	view, _, _, _, _, paneID := rightbarFloatFlashTester(t, true)
	baseline := rightbarFloatFlashPixels(t, view, paneID, "reduced-0-baseline")
	if err := view.Click("Reveal floating page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	holding := rightbarFloatFlashPixels(t, view, paneID, "reduced-1-trigger")
	if bytes.Equal(baseline, holding) {
		t.Fatal("public reveal did not change actual native float pixels under reduced motion")
	}
	view.Advance(600 * time.Millisecond)
	if midway := rightbarFloatFlashPixels(t, view, paneID, "reduced-2-midpoint"); !bytes.Equal(holding, midway) {
		t.Fatal("reduced-motion float flash faded before 1200 ms expiry")
	}
	view.Advance(600 * time.Millisecond)
	if expired := rightbarFloatFlashPixels(t, view, paneID, "reduced-3-expired"); !bytes.Equal(baseline, expired) {
		t.Fatal("reduced-motion native float flash did not clear at 1200 ms")
	}
	t.Log("public Goja reveal -> actual float pixels; reduced-motion hold at 600 ms and exact 1200 ms expiry verified with Advance")
}
