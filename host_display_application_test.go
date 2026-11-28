package main

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestHostDisplayWindowMaterialUsesOfficialStartupCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name        string
		preferences hostDisplayPreferences
		platform    string
		transparent bool
		material    mygo.Vibrancy
	}{
		{"disabled", hostDisplayPreferences{Transparency: false, Blur: true}, "windows", false, mygo.VibrancyNone},
		{"linux unsupported", hostDisplayPreferences{Transparency: true, Blur: true}, "linux", false, mygo.VibrancyNone},
		{"windows transparent", hostDisplayPreferences{Transparency: true, Blur: false}, "windows", true, mygo.VibrancyNone},
		{"windows acrylic", hostDisplayPreferences{Transparency: true, Blur: true}, "windows", true, mygo.VibrancyAcrylic},
		{"macOS under-window", hostDisplayPreferences{Transparency: true, Blur: true}, "darwin", true, mygo.VibrancyUnderWindow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transparent, material := hostDisplayWindowMaterial(tc.preferences, tc.platform)
			if transparent != tc.transparent || material != tc.material {
				t.Fatalf("startup options = transparent:%v material:%q, want transparent:%v material:%q", transparent, material, tc.transparent, tc.material)
			}
		})
	}
}

func TestHostDisplayWindowAppliesTransparentOpacityOnlyFromLaunchSnapshot(t *testing.T) {
	stateDir := t.TempDir()
	initial := hostDisplayPreferences{Palette: "github-high-contrast", Transparency: true, Opacity: 37, Blur: true, SidebarOnly: true, Zoom: 1.3}
	if err := saveHostDisplayPreferences(stateDir, initial); err != nil {
		t.Fatal(err)
	}
	a := &desktop{stateDir: stateDir}
	transparent, material := a.prepareHostDisplayWindow("windows")
	if !transparent || material != mygo.VibrancyAcrylic || !a.nativeSidebarOnlyAtLaunch || a.nativeOpacityAtLaunch != 37 {
		t.Fatalf("native launch snapshot mismatch: transparent=%v material=%q state=%+v", transparent, material, a)
	}
	newOpacity, allPanels := 82, false
	if _, err := a.saveHostDisplayPatch(hostDisplayPreferencesPatch{Opacity: &newOpacity, SidebarOnly: &allPanels}); err != nil {
		t.Fatal(err)
	}
	var backgroundAlpha, chromeAlpha, panelAlpha uint8
	var zoom float32
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.settings.theme = "dark"
		a.applyHostDisplayPreferences(c)
		backgroundAlpha, chromeAlpha, panelAlpha, zoom = c.Theme().Background.A, railChromeBackground.A, railBackground.A, c.Zoom()
		ui.Box(c).Fill()
	}, 800, 500)
	wantChrome := ui.Hex("#ffffff").Alpha(0.37).A
	if backgroundAlpha != 255 || chromeAlpha != wantChrome || panelAlpha != 255 || zoom != 1.3 {
		t.Fatalf("sidebar-only material = canvas:%d chrome:%d content:%d zoom:%v; want 255,%d,255,1.3", backgroundAlpha, chromeAlpha, panelAlpha, zoom, wantChrome)
	}
	view.Frame()
	if backgroundAlpha != 255 || chromeAlpha != wantChrome || panelAlpha != 255 {
		t.Fatalf("saved opacity/pane change altered native appearance before restart: canvas=%d chrome=%d content=%d", backgroundAlpha, chromeAlpha, panelAlpha)
	}
	p, err := loadHostDisplayPreferences(stateDir)
	if err != nil || p.Opacity != 82 || p.SidebarOnly || p.Palette != initial.Palette || p.Zoom != initial.Zoom {
		t.Fatalf("saved controls did not preserve the independent persisted settings: %+v, %v", p, err)
	}
}

func TestHostDisplayWindowAppliesAllPaneOpacityWhenSidebarOnlyWasOffAtLaunch(t *testing.T) {
	stateDir := t.TempDir()
	p := hostDisplayPreferences{Palette: "nord", Transparency: true, Opacity: 80, Blur: false, SidebarOnly: false, Zoom: 1}
	if err := saveHostDisplayPreferences(stateDir, p); err != nil {
		t.Fatal(err)
	}
	a := &desktop{stateDir: stateDir}
	if transparent, material := a.prepareHostDisplayWindow("windows"); !transparent || material != mygo.VibrancyNone {
		t.Fatalf("unexpected startup window options: %v, %q", transparent, material)
	}
	var backgroundAlpha, chromeAlpha, panelAlpha uint8
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.settings.theme = "dark"
		a.applyHostDisplayPreferences(c)
		backgroundAlpha, chromeAlpha, panelAlpha = c.Theme().Background.A, railChromeBackground.A, railBackground.A
		ui.Box(c).Fill()
	}, 800, 500)
	want := ui.Hex("#ffffff").Alpha(0.8).A
	if backgroundAlpha != want || chromeAlpha != want || panelAlpha != want {
		t.Fatalf("non-sidebar-only transparency = canvas %d chrome %d content %d, want %d", backgroundAlpha, chromeAlpha, panelAlpha, want)
	}
	view.Frame()
}

// The applied theme paints the design-platform aliases of the official sheet
// (.research/upstream/dsh-full, 0.2.3-alpha.2,
// packages/client/ui-theme/src/styles/design-platform.css), in both
// appearances. labelSecondary is the caption menubar's idle 「应用 / 编辑」
// colour: --dsw-alias-label-secondary, #cfd3d6 dark and #61666b light, never
// the primary text colour. railChromeBackground (the titlebar fill) and
// railBackground (the sidebar fill) are both --dsw-specific-sidebar-fill, which
// is also the titleBarOverlay colour apps/desktop/src/main.ts:247 feeds the
// native caption.
func TestHostDisplayThemeFollowsOfficialAliases(t *testing.T) {
	cases := []struct {
		theme          string
		base           *ui.Theme
		canvas         ui.Color
		chrome         ui.Color
		surface        ui.Color
		text           ui.Color
		muted          ui.Color
		accent         ui.Color
		danger         ui.Color
		warning        ui.Color
		success        ui.Color
		tooltip        ui.Color
		labelSecondary ui.Color
		labelCaption   ui.Color
	}{
		{
			theme: "dark", base: workbenchTheme,
			canvas: ui.Hex("#151517"), chrome: ui.Hex("#1b1b1c"),
			surface: ui.Hex("#2c2c2e"), text: ui.Hex("#f9fafb"),
			muted: ui.Hex("#adb2b8"), accent: ui.Hex("#7aaaff"),
			danger: ui.Hex("#f25a5a"), warning: ui.Hex("#f59e0b"), success: ui.Hex("#22c55e"),
			tooltip: ui.Hex("#43454a"), labelSecondary: ui.Hex("#cfd3d6"), labelCaption: ui.Hex("#81858c"),
		},
		{
			theme: "light", base: ui.LightTheme(),
			canvas: ui.Hex("#ffffff"), chrome: ui.Hex("#f9fafb"),
			surface: ui.Hex("#ffffff"), text: ui.Hex("#0f1115"),
			muted: ui.Hex("#81858c"), accent: ui.Hex("#4176e6"),
			danger: ui.Hex("#ec1313"), warning: ui.Hex("#f59e0b"), success: ui.Hex("#22c55e"),
			tooltip: ui.Hex("#2c2c2e"), labelSecondary: ui.Hex("#61666b"), labelCaption: ui.Hex("#adb2b8"),
		},
	}
	for _, tc := range cases {
		t.Run(tc.theme, func(t *testing.T) {
			oldRail, oldChrome, oldRow := railBackground, railChromeBackground, activeRow
			oldSecondary, oldCaption, oldMark := labelSecondary, labelCaption, documentMark
			t.Cleanup(func() {
				railBackground, railChromeBackground, activeRow = oldRail, oldChrome, oldRow
				labelSecondary, labelCaption, documentMark = oldSecondary, oldCaption, oldMark
			})
			a := &desktop{stateDir: t.TempDir()}
			a.settings.theme = tc.theme
			var got ui.Theme
			var titlebar, sidebar ui.Color
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(tc.base)
				a.applyHostDisplayPreferences(c)
				got = *c.Theme()
				titlebar, sidebar = railChromeBackground, railBackground
				ui.Box(c).Fill()
			}, 800, 500)
			check := func(role string, got, want ui.Color, token string) {
				t.Helper()
				if got != want {
					t.Errorf("%s = %v, want %v (%s)", role, got, want, token)
				}
			}
			check("theme.Background", got.Background, tc.canvas, "--dsw-alias-bg-base")
			check("theme.Surface", got.Surface, tc.surface, "--dsw-alias-bg-layer-2")
			check("theme.Text", got.Text, tc.text, "--dsw-alias-label-primary")
			check("theme.TextMuted", got.TextMuted, tc.muted, "--dsw-alias-label-tertiary/-secondary")
			check("theme.Accent", got.Accent, tc.accent, "--dsw-alias-link")
			check("theme.Danger", got.Danger, tc.danger, "--dsw-alias-state-error-primary")
			check("theme.Warning", got.Warning, tc.warning, "--dsw-alias-state-warn-primary")
			check("theme.Success", got.Success, tc.success, "--dsw-alias-state-success-primary")
			check("theme.Inverse", got.Inverse, tc.tooltip, "--dsw-alias-tooltip-bg")
			check("theme.InverseText", got.InverseText, ui.Hex("#ffffff"), "--dsw-alias-tooltip-label")
			check("railChromeBackground", titlebar, tc.chrome, "--dsw-specific-sidebar-fill")
			check("railBackground", sidebar, tc.chrome, "--dsw-specific-sidebar-fill")
			check("labelSecondary", labelSecondary, tc.labelSecondary, "--dsw-alias-label-secondary")
			check("labelCaption", labelCaption, tc.labelCaption, "--dsw-alias-label-caption")
			check("documentMark", documentMark, tc.labelSecondary, "--dsw-alias-label-document-preview")
			view.Frame()
		})
	}
}
