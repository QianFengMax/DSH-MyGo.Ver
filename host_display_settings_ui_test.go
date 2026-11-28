package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

func newHostDisplaySettingsTester(a *desktop, zoom *float32) *ui.Tester {
	view := ui.NewTester(func(c *ui.Context) {
		c.SetMenuPresentation(ui.PopoverMenus)
		ui.Column(c).Fill().Padding(20).Children(func() { a.hostDisplaySettingsView(c) })
		if zoom != nil {
			*zoom = c.Zoom()
		}
	}, 1280, 1100)
	view.SetLocale("en")
	return view
}

func readDisplayUIFile(t *testing.T, a *desktop) hostDisplayPreferences {
	t.Helper()
	p, err := loadHostDisplayPreferences(a.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if p != a.hostDisplay {
		t.Fatalf("readback %+v differs from UI state %+v", p, a.hostDisplay)
	}
	return p
}

func clickDisplayControl(t *testing.T, view *ui.Tester, role ui.Role, name string) {
	t.Helper()
	info, ok := view.AccessByRole(role, name)
	if !ok || info.Disabled {
		t.Fatalf("control %q absent/disabled: %+v", name, info)
	}
	r := info.Bounds
	view.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

func TestHostDisplaySettingsUISelectAndSwitchesPersistWithoutProviderChanges(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	providerPath := a.nativeHostProfilePath()
	provider := []byte("plugins:\n  model-service:\n    providers:\n      keep:\n        apiKey: unchanged\n")
	if err := os.MkdirAll(filepath.Dir(providerPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(providerPath, provider, 0o600); err != nil {
		t.Fatal(err)
	}
	view := newHostDisplaySettingsTester(a, nil)
	clickDisplayControl(t, view, ui.RolePopUpButton, "Palette")
	if err := view.Click("nord"); err != nil {
		t.Fatal(err)
	}
	if p := readDisplayUIFile(t, a); p.Palette != "nord" || p.Zoom != 1 || p.Opacity != 100 {
		t.Fatalf("palette selection changed unrelated fields: %+v", p)
	}
	clickDisplayControl(t, view, ui.RoleSwitch, "Terminal mode")
	if p := readDisplayUIFile(t, a); !p.Terminal || p.Palette != "nord" || !a.sidebarCollapsed {
		t.Fatalf("terminal switch was not saved/applied: %+v", p)
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		clickDisplayControl(t, view, ui.RoleSwitch, "Transparency")
		p := readDisplayUIFile(t, a)
		if !p.Transparency || p.Opacity != 80 || !p.Blur || !p.SidebarOnly || !p.Terminal || p.Palette != "nord" {
			t.Fatalf("transparency preset/preservation failed: %+v", p)
		}
		clickDisplayControl(t, view, ui.RoleSwitch, "Blur")
		clickDisplayControl(t, view, ui.RoleSwitch, "Sidebar only")
		p = readDisplayUIFile(t, a)
		if p.Blur || p.SidebarOnly || p.Opacity != 80 || !p.Transparency || p.Palette != "nord" {
			t.Fatalf("individual switches did not preserve other fields: %+v", p)
		}
		if !view.HasText("Native transparency requires a full quit and restart. Blur depends on system support; the current window is not updated live.") {
			t.Fatal("missing restart/platform explanation")
		}
	}
	after, err := os.ReadFile(providerPath)
	if err != nil || !bytes.Equal(after, provider) {
		t.Fatalf("provider file changed: %q, %v", after, err)
	}
	entries, err := os.ReadDir(filepath.Join(a.stateDir, "admin"))
	if err != nil || len(entries) != 2 {
		t.Fatalf("display UI wrote files outside own configuration: %v, %v", entries, err)
	}
}

func TestHostDisplaySettingsUIAllEightPaletteSelections(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	view := newHostDisplaySettingsTester(a, nil)
	for _, name := range []string{"nord", "solarized", "forest", "amber", "github", "github-dimmed", "github-high-contrast", "default"} {
		clickDisplayControl(t, view, ui.RolePopUpButton, "Palette")
		if err := view.Click(name); err != nil {
			t.Fatalf("select %s: %v", name, err)
		}
		if p := readDisplayUIFile(t, a); p.Palette != name {
			t.Fatalf("palette = %q, want %q", p.Palette, name)
		}
	}
}

func TestHostDisplaySettingsUISlidersHaveRealRangesAndPersist(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	p := hostDisplayPreferences{Palette: "forest", Terminal: true, Transparency: true, Opacity: 80, Blur: true, SidebarOnly: true, Zoom: 1}
	if err := saveHostDisplayPreferences(a.stateDir, p); err != nil {
		t.Fatal(err)
	}
	var zoom float32
	view := newHostDisplaySettingsTester(a, &zoom)
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		info, ok := view.AccessByRole(ui.RoleSlider, "Opacity")
		if !ok || info.Min != 20 || info.Max != 100 || info.Step != 1 {
			t.Fatalf("opacity slider range: %+v", info)
		}
		r := info.Bounds
		view.Press(r.X+r.W/2, r.Y+r.H/2)
		view.Move(r.X+r.W/3, r.Y+r.H/2)
		view.Release(r.X+r.W/3, r.Y+r.H/2)
		if got := readDisplayUIFile(t, a); got.Opacity <= 20 || got.Opacity >= 80 || got.Palette != "forest" {
			t.Fatalf("opacity drag did not persist a new value: %+v", got)
		}
		clickDisplayControl(t, view, ui.RoleSlider, "Opacity")
		view.Key(0, ui.KeyHome)
		if got := readDisplayUIFile(t, a); got.Opacity != 20 || got.Palette != "forest" || !got.Blur || !got.SidebarOnly {
			t.Fatalf("opacity lower boundary/preservation failed: %+v", got)
		}
		view.Key(0, ui.KeyEnd)
		if got := readDisplayUIFile(t, a); got.Opacity != 100 {
			t.Fatalf("opacity upper boundary not saved: %+v", got)
		}
	}
	info, ok := view.AccessByRole(ui.RoleSlider, "Zoom")
	if !ok || info.Min != 0.5 || info.Max != 2 || info.Step != 0.1 {
		t.Fatalf("zoom slider range: %+v", info)
	}
	clickDisplayControl(t, view, ui.RoleSlider, "Zoom")
	view.Key(0, ui.KeyHome)
	view.Key(0, ui.KeyRight)
	got := readDisplayUIFile(t, a)
	if got.Zoom != 0.6 || math.Abs(float64(zoom)-0.6) > 1e-6 || got.Palette != "forest" || !got.Terminal {
		t.Fatalf("zoom step/file/native context mismatch: %+v, native=%v", got, zoom)
	}
	view.Key(0, ui.KeyEnd)
	if got := readDisplayUIFile(t, a); got.Zoom != 2 || zoom != 2 {
		t.Fatalf("zoom upper boundary not applied: %+v native=%v", got, zoom)
	}
}

func TestHostDisplaySettingsUIPreservesLatestDiskFields(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	view := newHostDisplaySettingsTester(a, nil)
	fresh := defaultHostDisplayPreferences()
	fresh.Palette, fresh.Opacity, fresh.Zoom = "amber", 37, 0.8
	if err := saveHostDisplayPreferences(a.stateDir, fresh); err != nil {
		t.Fatal(err)
	}
	clickDisplayControl(t, view, ui.RoleSwitch, "Terminal mode")
	got := readDisplayUIFile(t, a)
	fresh.Terminal = true
	if got != fresh {
		t.Fatalf("UI patch overwrote a newer disk setting: %+v want %+v", got, fresh)
	}
	fresh.Terminal = false
	if err := saveHostDisplayPreferences(a.stateDir, fresh); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Reload display preferences"); err != nil {
		t.Fatal(err)
	}
	if got := readDisplayUIFile(t, a); got.Terminal || a.sidebarCollapsed {
		t.Fatalf("reload did not restore terminal sidebar state: %+v, collapsed=%v", got, a.sidebarCollapsed)
	}
}

func TestHostDisplaySettingsUIInvalidFileCannotBeOverwritten(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	path := hostDisplayPreferencesPath(a.stateDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	broken := []byte(`{"palette":"unknown"}`)
	if err := os.WriteFile(path, broken, 0o600); err != nil {
		t.Fatal(err)
	}
	view := newHostDisplaySettingsTester(a, nil)
	info, ok := view.AccessByRole(ui.RoleSwitch, "Terminal mode")
	if !ok || !info.Disabled || a.hostDisplayError == "" {
		t.Fatalf("invalid config not surfaced/disabled: %+v error=%q", info, a.hostDisplayError)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, broken) {
		t.Fatalf("invalid config was overwritten: %q, %v", after, err)
	}
	if err := saveHostDisplayPreferences(a.stateDir, defaultHostDisplayPreferences()); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Reload display preferences"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	info, ok = view.AccessByRole(ui.RoleSwitch, "Terminal mode")
	if !ok || info.Disabled || a.hostDisplayError != "" {
		t.Fatalf("reload did not recover: %+v error=%q", info, a.hostDisplayError)
	}
}
