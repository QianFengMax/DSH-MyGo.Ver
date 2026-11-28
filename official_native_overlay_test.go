package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestNativePluginOverlaysRenderShellSeat proves the shell renders the
// `shell.overlay` slot a plugin registers, instead of keeping it catalog-only.
func TestNativePluginOverlaysRenderShellSeat(t *testing.T) {
	stateDir := t.TempDir()
	installNativePluginFixtures(t, stateDir, "structure")
	bindNativePluginPrimitives()
	a := nativePluginPageTestDesktop()
	a.settings.locale = "zh-CN"
	runtimes, failures, dirs, err := loadNativePluginsIn(stateDir, a.nativePluginHostServices())
	if err != nil {
		t.Fatalf("loadNativePluginsIn: %v", err)
	}
	if len(failures) != 0 {
		t.Fatalf("fixture failed to load: %v", failures)
	}
	a.adoptNativePlugins(runtimes, failures, dirs, nil, time.Second)
	t.Cleanup(func() { a.closeNativePlugins() })
	seats := a.nativePluginOverlayRuntimes()
	if len(seats) == 0 {
		t.Fatal("the structure fixture's shell.overlay seat was not found")
	}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Background(workbenchTheme.Background).Children(func() {
			a.nativePluginOverlays(c)
		})
	}, 720, 480)
	if texts := view.Texts(); len(texts) == 0 {
		t.Fatal("shell.overlay rendered nothing")
	}
}
