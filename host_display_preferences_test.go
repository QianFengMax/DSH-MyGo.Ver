package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHostDisplayMissingFileUsesDefaultsWithoutWriting(t *testing.T) {
	stateDir := t.TempDir()
	got, err := loadHostDisplayPreferences(stateDir)
	want := hostDisplayPreferences{Palette: "default", Opacity: 100, Zoom: 1}
	if err != nil || got != want {
		t.Fatalf("missing preferences = %+v, %v; want %+v", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(stateDir, "admin")); !os.IsNotExist(err) {
		t.Fatalf("loading defaults created state: %v", err)
	}
}

func TestHostDisplayOfficialPaletteNamesAndRoles(t *testing.T) {
	want := []string{"default", "nord", "solarized", "forest", "amber", "github", "github-dimmed", "github-high-contrast"}
	var names []string
	for _, entry := range hostDisplayPalettes {
		names = append(names, entry.Name)
		for _, dark := range []bool{false, true} {
			colors, err := hostDisplayColors(entry.Name, dark)
			if err != nil || colors.Canvas == "" || colors.Panel == "" || colors.Surface == "" || colors.Text == "" || colors.Muted == "" || colors.Accent == "" {
				t.Fatalf("palette %q dark=%v: %+v, %v", entry.Name, dark, colors, err)
			}
		}
	}
	if !slices.Equal(names, want) {
		t.Fatalf("palette names = %q, want %q", names, want)
	}
	nord, _ := hostDisplayColors("nord", true)
	if nord.Canvas != "#2e3440" || nord.Accent != "#88c0d0" || nord.Border != "" {
		t.Fatalf("official Nord roles changed: %+v", nord)
	}
	contrast, _ := hostDisplayColors("github-high-contrast", false)
	if contrast.Canvas != "#ffffff" || contrast.Text != "#010409" || contrast.Border != "#454c54" {
		t.Fatalf("official high-contrast roles changed: %+v", contrast)
	}
}

func TestHostDisplayValidationBoundaries(t *testing.T) {
	for tick := 5; tick <= 20; tick++ {
		for _, opacity := range []int{20, 80, 100} {
			p := defaultHostDisplayPreferences()
			p.Zoom, p.Opacity = float64(tick)/10, opacity
			if err := validateHostDisplayPreferences(p); err != nil {
				t.Fatalf("valid zoom=%v opacity=%d: %v", p.Zoom, opacity, err)
			}
		}
	}
	cases := []struct {
		name   string
		change func(*hostDisplayPreferences)
	}{
		{"empty palette", func(p *hostDisplayPreferences) { p.Palette = "" }},
		{"unknown palette", func(p *hostDisplayPreferences) { p.Palette = "dracula" }},
		{"palette case", func(p *hostDisplayPreferences) { p.Palette = "Nord" }},
		{"opacity below official minimum", func(p *hostDisplayPreferences) { p.Opacity = 19 }},
		{"zero opacity", func(p *hostDisplayPreferences) { p.Opacity = 0 }},
		{"excess opacity", func(p *hostDisplayPreferences) { p.Opacity = 101 }},
		{"zero zoom", func(p *hostDisplayPreferences) { p.Zoom = 0 }},
		{"low zoom", func(p *hostDisplayPreferences) { p.Zoom = 0.4 }},
		{"high zoom", func(p *hostDisplayPreferences) { p.Zoom = 2.1 }},
		{"zoom step", func(p *hostDisplayPreferences) { p.Zoom = 1.25 }},
		{"nan zoom", func(p *hostDisplayPreferences) { p.Zoom = math.NaN() }},
		{"infinite zoom", func(p *hostDisplayPreferences) { p.Zoom = math.Inf(1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := defaultHostDisplayPreferences()
			tc.change(&p)
			if err := validateHostDisplayPreferences(p); err == nil {
				t.Fatalf("accepted invalid preferences: %+v", p)
			}
		})
	}
}

func TestHostDisplayTransparencyMergePreservesSubsequentEdits(t *testing.T) {
	on, off, opacity, zoom := true, false, 37, 1.2
	base := defaultHostDisplayPreferences()
	p, err := mergeHostDisplayPreferences(base, hostDisplayPreferencesPatch{Transparency: &on})
	if err != nil || !p.Transparency || p.Opacity != 80 || !p.Blur || !p.SidebarOnly {
		t.Fatalf("enabling transparency did not apply official preset: %+v, %v", p, err)
	}
	p, err = mergeHostDisplayPreferences(p, hostDisplayPreferencesPatch{Opacity: &opacity, Blur: &off, SidebarOnly: &off, Zoom: &zoom})
	if err != nil || !p.Transparency || p.Opacity != 37 || p.Blur || p.SidebarOnly || p.Zoom != 1.2 {
		t.Fatalf("transparent customization lost: %+v, %v", p, err)
	}
	p, err = mergeHostDisplayPreferences(p, hostDisplayPreferencesPatch{Terminal: &on})
	if err != nil || !p.Terminal || p.Opacity != 37 || p.Blur || p.SidebarOnly {
		t.Fatalf("unrelated patch reset transparent customization: %+v, %v", p, err)
	}
	p, err = mergeHostDisplayPreferences(p, hostDisplayPreferencesPatch{Transparency: &off})
	if err != nil || p.Transparency || p.Opacity != 37 {
		t.Fatalf("disabling transparency discarded retained settings: %+v, %v", p, err)
	}
	bad := 1.25
	got, err := mergeHostDisplayPreferences(p, hostDisplayPreferencesPatch{Zoom: &bad})
	if err == nil || got != p {
		t.Fatalf("invalid patch changed preferences: %+v, %v", got, err)
	}
}

func TestHostDisplayRealFileRoundTripAndReplace(t *testing.T) {
	stateDir := t.TempDir()
	want := hostDisplayPreferences{Palette: "github", Terminal: true, Transparency: true, Opacity: 20, Blur: false, SidebarOnly: false, Zoom: 1.7}
	for _, p := range []hostDisplayPreferences{want, {Palette: "nord", Opacity: 100, Zoom: 0.5}} {
		if err := saveHostDisplayPreferences(stateDir, p); err != nil {
			t.Fatal(err)
		}
		got, err := loadHostDisplayPreferences(stateDir)
		if err != nil || got != p {
			t.Fatalf("disk round trip = %+v, %v; want %+v", got, err, p)
		}
	}
	path := filepath.Join(stateDir, "admin", "host-display.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	keys := []string{"palette", "terminal", "transparency", "opacity", "blur", "sidebarOnly", "zoom"}
	if len(object) != len(keys) {
		t.Fatalf("unexpected persisted fields: %s", data)
	}
	for _, key := range keys {
		if _, ok := object[key]; !ok {
			t.Fatalf("persisted field %q missing: %s", key, data)
		}
	}
	bad := defaultHostDisplayPreferences()
	bad.Zoom = 2.1
	if err := saveHostDisplayPreferences(stateDir, bad); err == nil {
		t.Fatal("invalid save succeeded")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, after) {
		t.Fatalf("invalid save changed existing file: %q, %v", after, err)
	}
	other, err := loadHostDisplayPreferences(t.TempDir())
	if err != nil || other != defaultHostDisplayPreferences() {
		t.Fatalf("display settings leaked to another state directory: %+v, %v", other, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != "host-display.json" {
		t.Fatalf("temporary save files remain: %v, %v", entries, err)
	}
}

func TestHostDisplayPartialFileAndMalformedInput(t *testing.T) {
	cases := []struct {
		name, data string
		want       hostDisplayPreferences
		invalid    bool
	}{
		{"empty object", `{}`, defaultHostDisplayPreferences(), false},
		{"transparency preset", `{"transparency":true}`, hostDisplayPreferences{Palette: "default", Transparency: true, Opacity: 80, Blur: true, SidebarOnly: true, Zoom: 1}, false},
		{"explicit minimum and false", `{"transparency":true,"opacity":20,"blur":false,"sidebarOnly":false}`, hostDisplayPreferences{Palette: "default", Transparency: true, Opacity: 20, Zoom: 1}, false},
		{"broken JSON", `{`, hostDisplayPreferences{}, true},
		{"null document", `null`, hostDisplayPreferences{}, true},
		{"array document", `[]`, hostDisplayPreferences{}, true},
		{"unknown field", `{"fontSize":14}`, hostDisplayPreferences{}, true},
		{"null field", `{"zoom":null}`, hostDisplayPreferences{}, true},
		{"fraction opacity", `{"opacity":80.5}`, hostDisplayPreferences{}, true},
		{"opacity range", `{"opacity":101}`, hostDisplayPreferences{}, true},
		{"zoom step", `{"zoom":1.25}`, hostDisplayPreferences{}, true},
		{"wrong boolean", `{"terminal":"true"}`, hostDisplayPreferences{}, true},
		{"palette outside allowlist", `{"palette":"night"}`, hostDisplayPreferences{}, true},
		{"trailing JSON", `{} {}`, hostDisplayPreferences{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stateDir := t.TempDir()
			path := hostDisplayPreferencesPath(stateDir)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.data), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := loadHostDisplayPreferences(stateDir)
			if tc.invalid {
				if err == nil || got != defaultHostDisplayPreferences() {
					t.Fatalf("invalid file returned %+v, %v", got, err)
				}
			} else if err != nil || got != tc.want {
				t.Fatalf("loaded %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestHostDisplayIOFailuresDoNotLeaveTemporaryFiles(t *testing.T) {
	if _, err := loadHostDisplayPreferences(""); err == nil {
		t.Fatal("empty read directory accepted")
	}
	if err := saveHostDisplayPreferences("", defaultHostDisplayPreferences()); err == nil {
		t.Fatal("empty write directory accepted")
	}
	stateDir := t.TempDir()
	path := hostDisplayPreferencesPath(stateDir)
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := loadHostDisplayPreferences(stateDir); err == nil {
		t.Fatal("read error was suppressed")
	}
	if err := saveHostDisplayPreferences(stateDir, defaultHostDisplayPreferences()); err == nil {
		t.Fatal("directory was replaced by a preference file")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || !entries[0].IsDir() {
		t.Fatalf("failed save left temporary files: %v, %v", entries, err)
	}
}

// The default palette carries the design-platform aliases of the workspace
// official source (.research/upstream/dsh-full, 0.2.3-alpha.2
// packages/client/ui-theme/src/styles/design-platform.css); the 0.2.2 copy
// under .research/official-022 resolves every one of them identically.
func TestHostDisplayDefaultPaletteMatchesOfficialAliases(t *testing.T) {
	dark, err := hostDisplayColors("default", true)
	if err != nil {
		t.Fatal(err)
	}
	wantDark := hostDisplayPalette{
		Canvas:    "#151517", // --dsw-alias-bg-base = neutral-bluish-950
		Panel:     "#1b1b1c", // --dsw-specific-sidebar-fill = neutral-bluish-900
		Surface:   "#2c2c2e", // --dsw-alias-bg-layer-2 = neutral-bluish-850
		Text:      "#f9fafb", // --dsw-alias-label-primary = neutral-bluish-50
		Muted:     "#adb2b8", // --dsw-alias-label-tertiary = neutral-bluish-400
		Accent:    "#7aaaff", // --dsw-alias-link = deepseek-400
		Secondary: "#cfd3d6", // --dsw-alias-label-secondary = neutral-bluish-300
		Caption:   "#81858c", // --dsw-alias-label-caption = neutral-bluish-600
	}
	if dark != wantDark {
		t.Fatalf("default dark palette = %+v, want %+v", dark, wantDark)
	}
	light, err := hostDisplayColors("default", false)
	if err != nil {
		t.Fatal(err)
	}
	wantLight := hostDisplayPalette{
		Canvas:    "#ffffff", // --dsw-alias-bg-base = neutral-bluish-00
		Panel:     "#f9fafb", // --dsw-specific-sidebar-fill = neutral-bluish-50
		Surface:   "#ffffff", // --dsw-alias-bg-layer-2 = neutral-bluish-00
		Text:      "#0f1115", // --dsw-alias-label-primary = neutral-bluish-1000
		Muted:     "#81858c", // --dsw-alias-label-tertiary = neutral-bluish-600
		Accent:    "#4176e6", // --dsw-alias-link = deepseek-500
		Secondary: "#61666b", // --dsw-alias-label-secondary = neutral-bluish-700
		Caption:   "#adb2b8", // --dsw-alias-label-caption = neutral-bluish-400
	}
	if light != wantLight {
		t.Fatalf("default light palette = %+v, want %+v", light, wantLight)
	}
}

// A dark value in a light palette is the black-block regression this block
// fixes: every light surface must stay light and every light label dark.
func TestHostDisplayLightPalettesKeepLightSurfaces(t *testing.T) {
	for _, entry := range hostDisplayPalettes {
		colors := entry.Light
		for role, value := range map[string]string{"Canvas": colors.Canvas, "Panel": colors.Panel, "Surface": colors.Surface} {
			if luminance := hostDisplayRelativeLuminance(ui.Hex(value)); luminance < 0.5 {
				t.Fatalf("palette %q light %s = %s, luminance %.2f; want a light surface", entry.Name, role, value, luminance)
			}
		}
		if luminance := hostDisplayRelativeLuminance(ui.Hex(colors.Text)); luminance > 0.2 {
			t.Fatalf("palette %q light Text = %s, luminance %.2f; want dark label text", entry.Name, colors.Text, luminance)
		}
	}
}

func TestHostDisplayApplyZoomUsesNativeContext(t *testing.T) {
	zoom := 1.2
	var got float32
	var applyErr error
	view := ui.NewTester(func(c *ui.Context) {
		applyErr = applyHostDisplayZoom(c, zoom)
		got = c.Zoom()
		ui.Box(c).Fill()
	}, 400, 200)
	if applyErr != nil || math.Abs(float64(got)-zoom) > 1e-6 {
		t.Fatalf("native zoom = %v, %v; want %v", got, applyErr, zoom)
	}
	zoom = 2
	view.Frame()
	if applyErr != nil || got != 2 {
		t.Fatalf("native zoom did not update: %v, %v", got, applyErr)
	}
	zoom = 1.25
	view.Frame()
	if applyErr == nil || got != 2 {
		t.Fatalf("invalid zoom changed native context: %v, %v", got, applyErr)
	}
	if err := applyHostDisplayZoom(nil, 1); err == nil {
		t.Fatal("nil UI context accepted")
	}
}
