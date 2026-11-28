package app

import (
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
)

// The right column's layout and divider, driven through the UI as the frame
// draws it: view.go's row with a growing centre column, then the rightbar. The
// expected numbers are ui-layout/columns.ts' (300px floor, 70% ceiling, 45%
// first open, 400px centre floor) and AppFrame.tsx's gesture (frozen drag base,
// `setRightbar(base - dx)`, an 8px band centred on the seam).

// rightbarLayoutProbe renders the frame's row and records the right panel's
// resolved width every frame.
type rightbarLayoutProbe struct {
	view     *ui.Tester
	width    float32
	openKind string
}

func newRightbarLayoutProbe(t *testing.T, a *desktop, frameWidth, frameHeight int) *rightbarLayoutProbe {
	t.Helper()
	p := &rightbarLayoutProbe{}
	p.view = ui.NewTester(func(c *ui.Context) {
		if p.openKind != "" {
			kind := p.openKind
			p.openKind = ""
			a.rightbarOpenTab(c, kind)
		}
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			// The centre column the right track makes room for; it owns the
			// divider's overhang.
			ui.Column(c).Grow(1).MinWidth(0).Background(c.Theme().Background).Label("rightbar-test-center")
			p.width = a.rightbarPanelWidth(c)
			a.rightbarPane(c)
		})
	}, frameWidth, frameHeight)
	p.view.Frame()
	return p
}

// seam is the x the divider sits on for the width the panel draws at.
func (p *rightbarLayoutProbe) seam(frameWidth float32) float32 { return frameWidth - p.width }

// drag presses the divider at fromX and lets go at toX.
func (p *rightbarLayoutProbe) drag(fromX, toX, y float32) {
	p.view.Press(fromX, y)
	p.view.Move(toX, y)
	p.view.Release(toX, y)
}

// TestRightbarDefaultWidthTakes45Percent: before any drag the panel takes
// RIGHTBAR_DEFAULT_RATIO of the frame, clamped by the 300px floor and the 70%
// ceiling and cut to the room the 400px centre floor leaves
// (columns.ts:55-64, stores.ts:134, AppFrame.tsx:184).
func TestRightbarDefaultWidthTakes45Percent(t *testing.T) {
	for _, tc := range []struct {
		frame int
		want  float32
	}{
		{2400, 1080}, // 45% of 2400; 70% = 1680 and the centre still fits
		{1400, 630},  // 45% of 1400
		{1401, 630},  // first-open preference rounds to the nearest pixel
		{699, 0},     // under the 300px floor even with Windows' fully hidden left column
	} {
		a := rightbarFixture(t)
		probe := newRightbarLayoutProbe(t, a, tc.frame, 700)
		if probe.width != tc.want {
			t.Fatalf("frame %d: rightbar width = %v, want %v", tc.frame, probe.width, tc.want)
		}
	}
}

// TestRightbarDragResizesAndClamps: a drag moves the panel by the pointer
// travel, widening when it goes left (AppFrame.tsx:259), and the preference
// stays inside RIGHTBAR_MIN..70% of the frame (stores.ts:125-128,
// columns.ts:27-31).
func TestRightbarDragResizesAndClamps(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(3000)
	probe := newRightbarLayoutProbe(t, a, int(frame), 700)
	if probe.width != 1350 {
		t.Fatalf("first open width = %v, want 1350 (45%% of 3000)", probe.width)
	}

	// Left by 150 widens by 150: the base is the width drawn at the press.
	probe.drag(probe.seam(frame), probe.seam(frame)-150, 350)
	if probe.width != 1500 {
		t.Fatalf("after dragging 150 left: width = %v, want 1500", probe.width)
	}

	// Far enough right that the preference would go negative: the 300px floor.
	probe.drag(probe.seam(frame), 2990, 350)
	if probe.width != rightbarMinWidth {
		t.Fatalf("after dragging past the floor: width = %v, want %v", probe.width, rightbarMinWidth)
	}

	// Far enough left to pass the ceiling: 70% of the frame, with the saved
	// preference itself clamped there.
	probe.drag(probe.seam(frame), 10, 350)
	if want := frame * rightbarMaxRatio; probe.width != want {
		t.Fatalf("after dragging past the ceiling: width = %v, want %v", probe.width, want)
	}
	if !rightbarWidthPreference.set || rightbarWidthPreference.px != frame*rightbarMaxRatio {
		t.Fatalf("saved preference = %+v, want %v", rightbarWidthPreference, frame*rightbarMaxRatio)
	}
}

// TestRightbarDragBaseIsFrozen: every frame resolves the same base minus the
// whole travel, as the official gesture freezes the drag base so deltas do not
// compound (AppFrame.tsx:202-204,257-260). Sub-pixel moves must accumulate
// instead of each rounding away.
func TestRightbarDragBaseIsFrozen(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(2400)
	probe := newRightbarLayoutProbe(t, a, int(frame), 700)
	seam := probe.seam(frame)
	probe.view.Press(seam, 350)
	probe.view.Move(seam-0.6, 350)
	if probe.width != 1081 {
		t.Fatalf("moved 0.6 left: width = %v, want 1081", probe.width)
	}
	probe.view.Move(seam-1.2, 350)
	if probe.width != 1081 {
		t.Fatalf("moved 1.2 left: width = %v, want 1081", probe.width)
	}
	probe.view.Move(seam-1.8, 350)
	if probe.width != 1082 {
		t.Fatalf("moved 1.8 left: width = %v, want 1082", probe.width)
	}
	probe.view.Release(seam-1.8, 350)
	if probe.width != 1082 {
		t.Fatalf("after release: width = %v, want 1082", probe.width)
	}
}

// TestRightbarDoubleClickKeepsWidth: the official frame handle only drags
// (AppFrame.tsx:113-124); clicking twice must not reset the user's width.
func TestRightbarDoubleClickKeepsWidth(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(3000)
	probe := newRightbarLayoutProbe(t, a, int(frame), 700)
	probe.drag(probe.seam(frame), probe.seam(frame)-150, 350)
	if probe.width != 1500 {
		t.Fatalf("dragged width = %v, want 1500", probe.width)
	}
	seam := probe.seam(frame)
	probe.view.ClickAt(seam, 350)
	probe.view.ClickAt(seam, 350)
	if probe.width != 1500 {
		t.Fatalf("double click changed width to %v; only dragging may change it", probe.width)
	}
	probe.drag(probe.seam(frame), probe.seam(frame)+100, 350)
	if probe.width != 1400 {
		t.Fatalf("drag after double click: width = %v, want 1400", probe.width)
	}
}

// TestRightbarDividerBandAndPointer: the divider is an 8px band centred on the
// panel's start edge, the dockkit row divider's band
// (dockkit.module.css:75-80), carrying the official col-resize pointer
// (AppFrame.module.css:227), and its overhang over the centre column takes the
// press (AppFrame.module.css:214-218).
func TestRightbarDividerBandAndPointer(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(2400)
	probe := newRightbarLayoutProbe(t, a, int(frame), 700)
	seam := probe.seam(frame)
	for _, offset := range []float32{-3.9, 3.9} {
		for _, y := range []float32{1, 350, 699} {
			probe.view.Move(seam+offset, y)
			if got := probe.view.Cursor(); got != ui.CursorResizeColumn {
				t.Fatalf("pointer at seam%+v, y=%v = %v, want col-resize", offset, y, got)
			}
		}
	}
	for _, offset := range []float32{-4.1, 4.1} {
		probe.view.Move(seam+offset, 350)
		if got := probe.view.Cursor(); got == ui.CursorResizeColumn {
			t.Fatalf("pointer outside the 8px band at seam%+v still resizes", offset)
		}
	}
	// 3px into the centre column: the overhang still takes the press.
	probe.view.Press(seam-3, 350)
	probe.view.Move(seam-3-67, 350)
	probe.view.Release(seam-3-67, 350)
	if want := float32(1080 + 67); probe.width != want {
		t.Fatalf("drag started 3px over the centre column: width = %v, want %v", probe.width, want)
	}
}

// TestRightbarWidthPreferenceSurvivesSessionAndClose: the saved width is the
// root layout store's, not a Session's (stores.ts:29-33,69-77): switching
// Sessions and closing the panel keep it.
func TestRightbarWidthPreferenceSurvivesSessionAndClose(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(2400)
	probe := newRightbarLayoutProbe(t, a, int(frame), 700)
	probe.drag(probe.seam(frame), probe.seam(frame)-234, 350)
	if probe.width != 1314 {
		t.Fatalf("dragged width = %v, want 1314", probe.width)
	}

	// Closing keeps the preference.
	a.nativeWorkspace.sessions[a.sessionID].open = false
	probe.view.Frame()
	if !rightbarWidthPreference.set || rightbarWidthPreference.px != 1314 {
		t.Fatalf("closed panel forgot its width: %+v", rightbarWidthPreference)
	}
	a.nativeWorkspace.sessions[a.sessionID].open = true

	// Another Session, same window: the panel comes back at the saved width.
	a.sessionID = "rightbar-other-session"
	a.nativeWorkspace.sessions[a.sessionID] = &nativeWorkspaceSession{id: a.sessionID, open: true}
	probe.view.Frame()
	if probe.width != 1314 || !probe.view.HasText("收起右侧边栏") {
		t.Fatalf("after a Session switch: visible panel width = %v, want 1314", probe.width)
	}
}

// TestRightbarStripOfficialMetrics: a 38px header with the 28px chip band at its
// bottom, 10px start inset, chips 100..190px wide with a 10px slot between them,
// and 28px strip-end controls (dockkit.module.css:239-250,320-337,353-391,448-462,
// 508-528).
func TestRightbarStripOfficialMetrics(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(2400)
	probe := newRightbarLayoutProbe(t, a, int(frame), 700)
	panelStart := probe.seam(frame)

	files, ok := probe.view.Find("文件")
	if !ok {
		t.Fatalf("no files chip: %v", probe.view.Texts())
	}
	if files.Y != rightbarTabStripPadTop {
		t.Fatalf("chip top = %v, want the strip's %v top inset", files.Y, rightbarTabStripPadTop)
	}
	if files.H != rightbarTabChipHeight {
		t.Fatalf("chip height = %v, want %v", files.H, rightbarTabChipHeight)
	}
	if files.Y+files.H != rightbarTabStripHeight {
		t.Fatalf("chip bottom = %v, want the strip's %v height", files.Y+files.H, rightbarTabStripHeight)
	}
	// The panel's start border is 0.5px, then the strip's 10px inset.
	if want := panelStart + 0.5 + rightbarTabStripPadTop; files.X != want {
		t.Fatalf("chip starts at %v, want %v", files.X, want)
	}
	if files.W < rightbarTabChipMinWidth || files.W > rightbarTabChipMaxWidth {
		t.Fatalf("chip width = %v, want %v..%v", files.W, rightbarTabChipMinWidth, rightbarTabChipMaxWidth)
	}

	// 10px slots between the chips: the second chip starts a slot after the
	// first one ends.
	terminal, ok := probe.view.Find("终端")
	if !ok {
		t.Fatalf("no terminal chip: %v", probe.view.Texts())
	}
	if gap := terminal.X - (files.X + files.W); gap != rightbarTabSlotWidth {
		t.Fatalf("chip gap = %v, want the %v slot", gap, rightbarTabSlotWidth)
	}
	if terminal.Y != files.Y || terminal.H != files.H {
		t.Fatalf("chips disagree on the band: files %+v, terminal %+v", files, terminal)
	}

	// The add, fullscreen and collapse controls: 28px squares on the same band
	// (the add control is disabled, so its label is the tooltip's, not a text).
	for _, label := range []string{"新标签页", "全屏", "收起右侧边栏"} {
		rect, ok := probe.view.Find(label)
		if !ok {
			t.Fatalf("no %q control: %v", label, probe.view.Texts())
		}
		if rect.W != dockkit.StripControlSize || rect.H != dockkit.StripControlSize {
			t.Fatalf("%q control = %vx%v, want 28x28", label, rect.W, rect.H)
		}
	}

	// The body starts below the 38px strip: the files body's path row is the
	// next element.
	if path, ok := probe.view.Find(a.project.Path); ok && path.Y < rightbarTabStripHeight {
		t.Fatalf("files body starts at %v, inside the %v strip", path.Y, rightbarTabStripHeight)
	}
}

// TestRightbarStripScrollsOnTheWheel: the kit's chip box does not shrink under
// its 100px floor; what no longer fits scrolls there on the wheel with no bar
// drawn (dockkit.module.css:252-275). At a 900px frame the 4th chip sits outside
// the 405px panel until the strip scrolls.
func TestRightbarStripScrollsOnTheWheel(t *testing.T) {
	a := rightbarFixture(t)
	const frame = float32(900)
	probe := newRightbarLayoutProbe(t, a, int(frame), 620)
	if probe.width != 405 {
		t.Fatalf("panel width = %v, want 405 (45%% of 900)", probe.width)
	}
	if err := probe.view.Click("文档预览"); err == nil {
		t.Fatal("the 4th chip was reachable before the strip scrolled")
	}
	probe.view.Wheel(probe.seam(frame)+60, 20, 0, 200)
	if err := probe.view.Click("文档预览"); err != nil {
		t.Fatalf("the 4th chip is still unreachable after scrolling: %v", err)
	}
	probe.view.Frame()
	if !probe.view.HasText("在「文件」标签页里选择一个文件") {
		t.Fatalf("document tab body missing: %v", probe.view.Texts())
	}
}

// TestRightbarTabSwitchStillWorks: the strip's chips keep switching the body
// after the layout change.
func TestRightbarTabSwitchStillWorks(t *testing.T) {
	a := rightbarFixture(t)
	probe := newRightbarLayoutProbe(t, a, 1400, 620)
	if !probe.view.HasText(a.project.Path) {
		t.Fatalf("files body missing before switching: %v", probe.view.Texts())
	}
	if err := probe.view.Click("终端"); err != nil {
		t.Fatal(err)
	}
	probe.view.Frame()
	if a.rightbarPanel().tab != "terminal" {
		t.Fatalf("selected tab = %q, want terminal", a.rightbarPanel().tab)
	}
	if !probe.view.HasText("新建终端") {
		t.Fatalf("terminal body missing after switching: %v", probe.view.Texts())
	}
	if err := probe.view.Click("文件"); err != nil {
		t.Fatal(err)
	}
	probe.view.Frame()
	if !probe.view.HasText(a.project.Path) {
		t.Fatalf("files body missing after switching back: %v", probe.view.Texts())
	}
}

// First opening saves a px preference, not a live ratio (stores.ts:134).
func TestRightbarFirstOpenWidthSurvivesResizeAndClose(t *testing.T) {
	a := rightbarFixture(t)
	probe := newRightbarLayoutProbe(t, a, 2400, 700)
	if probe.width != 1080 {
		t.Fatalf("first open width = %v, want 1080", probe.width)
	}
	probe.view.SetSize(3000, 700)
	probe.view.Frame()
	if probe.width != 1080 {
		t.Fatalf("resize rewrote first-open width to %v, want 1080", probe.width)
	}
	probe.view.SetSize(1400, 700)
	probe.view.Frame()
	if probe.width != 720 {
		t.Fatalf("squeezed width = %v, want 720 after the 400px center and 280px sidebar", probe.width)
	}
	probe.view.SetSize(3000, 700)
	probe.view.Frame()
	if probe.width != 1080 {
		t.Fatalf("widening did not restore the saved width: %v", probe.width)
	}
	a.nativeWorkspace.sessions[a.sessionID].open = false
	probe.view.Frame()
	probe.view.SetSize(2600, 700)
	a.nativeWorkspace.sessions[a.sessionID].open = true
	probe.view.Frame()
	if probe.width != 1080 {
		t.Fatalf("reopen rewrote first-open width to %v, want 1080", probe.width)
	}
}

// A layout reading while closed must not initialize the first-open preference.
func TestRightbarClosedWidthReadingDoesNotSeedPreference(t *testing.T) {
	a := rightbarFixture(t)
	a.nativeWorkspace.sessions[a.sessionID].open = false
	probe := newRightbarLayoutProbe(t, a, 2400, 700)
	probe.view.SetSize(3000, 700)
	a.nativeWorkspace.sessions[a.sessionID].open = true
	probe.view.Frame()
	if probe.width != 1350 {
		t.Fatalf("first open after closed resize = %v, want 1350", probe.width)
	}
}

// columns.ts:59-63: 299px of room removes the track; 300px admits it.
// This probes the rightbar-owned row, not the lead-owned full shell.
func TestRightbarAvailableFloorRemovesOnlyItsLayoutTrack(t *testing.T) {
	for _, room := range []int{299, 300, 301} {
		a := rightbarFixture(t)
		a.narrowExpanded = true // explicit 280px left-column preference
		const sidebar = 280
		frame := sidebar + 400 + room
		probe := newRightbarLayoutProbe(t, a, frame, 700)
		want := float32(room)
		if room < 300 {
			want = 0
		}
		if probe.width != want {
			t.Fatalf("available=%d: rightbar width=%v, want %v", room, probe.width, want)
		}
		center, ok := probe.view.Find("rightbar-test-center")
		if !ok || center.W != float32(frame)-want {
			t.Fatalf("available=%d: center=%+v found=%v, want width %v", room, center, ok, float32(frame)-want)
		}
		if room < 300 {
			if probe.view.HasText("收起右侧边栏") {
				t.Fatal("rightbar chrome remains while its track is hidden")
			}
			probe.view.Move(float32(frame)-1, 350)
			if probe.view.Cursor() == ui.CursorResizeColumn {
				t.Fatal("resize handle remains while its track is hidden")
			}
		}
	}
}

// A newly selected off-screen chip must become clickable without a wheel;
// selecting one already in view does not move the strip (TabPanel.tsx:203-238).
func TestRightbarActiveTabRevealsWithoutOverridingWheel(t *testing.T) {
	a := rightbarFixture(t)
	probe := newRightbarLayoutProbe(t, a, 900, 620)
	if err := probe.view.Click("文档预览"); err == nil {
		t.Fatal("expected the fourth chip to start outside the chip box")
	}
	probe.openKind = "text" // use the same open action as a content request
	probe.view.Frame()
	if err := probe.view.Click("文档预览"); err != nil {
		t.Fatalf("new active chip is still unreachable: %v", err)
	}
	if !probe.view.HasText("在「文件」标签页里选择一个文件") {
		t.Fatalf("selected document body missing: %v", probe.view.Texts())
	}
	probe.view.Wheel(probe.seam(900)+60, 20, 0, -200)
	probe.view.Frame()
	if err := probe.view.Click("文档预览"); err == nil {
		t.Fatal("unchanged active chip was forced into view after the user's wheel")
	}
	if err := probe.view.Click("文件"); err != nil {
		t.Fatalf("wheel did not leave the first chip reachable: %v", err)
	}
	probe.view.Frame()
	if !probe.view.HasText(a.project.Path) {
		t.Fatalf("files body missing after selecting the visible chip: %v", probe.view.Texts())
	}
}
