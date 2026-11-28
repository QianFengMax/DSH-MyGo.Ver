package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

type hostDisplayPreferences struct {
	Palette      string  `json:"palette"`
	Terminal     bool    `json:"terminal"`
	Transparency bool    `json:"transparency"`
	Opacity      int     `json:"opacity"`
	Blur         bool    `json:"blur"`
	SidebarOnly  bool    `json:"sidebarOnly"`
	Zoom         float64 `json:"zoom"`
}

type hostDisplayPreferencesPatch struct {
	Palette      *string  `json:"palette"`
	Terminal     *bool    `json:"terminal"`
	Transparency *bool    `json:"transparency"`
	Opacity      *int     `json:"opacity"`
	Blur         *bool    `json:"blur"`
	SidebarOnly  *bool    `json:"sidebarOnly"`
	Zoom         *float64 `json:"zoom"`
}

type hostDisplayPalette struct {
	Canvas, Panel, Surface, Text, Muted, Accent, Border string
	// Secondary and Caption are the label-secondary and label-caption roles
	// (--dsw-alias-label-secondary, --dsw-alias-label-caption). Empty falls
	// back to the same official roles in hostDisplayAliases, not to Text and
	// Muted: a palette without them must not promote the primary label colour
	// into the caption menubar.
	Secondary, Caption string
}

// Default fills and labels are resolved from the desktop-mounted ui-theme
// design-platform.css. Component-specific selector/card/menu roles must remain
// separate; bg-layer-2 must not be replaced by a guessed hover-solid fill.
// Alternate palettes are host customizations and retain their own fill roles.
var hostDisplayPalettes = [...]struct {
	Name        string
	Dark, Light hostDisplayPalette
}{
	{"default", hostDisplayPalette{"#151517", "#1b1b1c", "#2c2c2e", "#f9fafb", "#adb2b8", "#7aaaff", "", "#cfd3d6", "#81858c"}, hostDisplayPalette{"#ffffff", "#f9fafb", "#ffffff", "#0f1115", "#81858c", "#4176e6", "", "#61666b", "#adb2b8"}},
	{"nord", hostDisplayPalette{"#2e3440", "#343c4a", "#434c5e", "#eceff4", "#b8c5d6", "#88c0d0", "", "", ""}, hostDisplayPalette{"#eceff4", "#e5e9f0", "#d8dee9", "#2e3440", "#4c566a", "#375f85", "", "", ""}},
	{"solarized", hostDisplayPalette{"#002b36", "#073642", "#164450", "#eee8d5", "#a4b4b3", "#64b5c5", "", "", ""}, hostDisplayPalette{"#fdf6e3", "#eee8d5", "#e3dcc8", "#073642", "#4a5d62", "#006c82", "", "", ""}},
	{"forest", hostDisplayPalette{"#15211b", "#1c2d23", "#2b3d31", "#e8f4e9", "#b0c9b6", "#8bcea0", "", "", ""}, hostDisplayPalette{"#f4f8f0", "#e8efe2", "#d8e4d0", "#203b29", "#49614d", "#276b3d", "", "", ""}},
	{"amber", hostDisplayPalette{"#211c14", "#2b241a", "#3c3223", "#fff1d6", "#cfbd9d", "#f0bd68", "", "", ""}, hostDisplayPalette{"#fff8eb", "#f3e8d1", "#e8d8b8", "#3c2c13", "#695638", "#875700", "", "", ""}},
	{"github", hostDisplayPalette{"#0d1117", "#010409", "#151b23", "#f0f6fc", "#9198a1", "#4493f8", "#3d444d", "", ""}, hostDisplayPalette{"#ffffff", "#f6f8fa", "#f6f8fa", "#1f2328", "#59636e", "#0969da", "#d1d9e0", "", ""}},
	{"github-dimmed", hostDisplayPalette{"#212830", "#151b23", "#262c36", "#d1d7e0", "#9198a1", "#6cb6ff", "#3d444d", "", ""}, hostDisplayPalette{"#ffffff", "#f6f8fa", "#f6f8fa", "#1f2328", "#59636e", "#0969da", "#d1d9e0", "", ""}},
	{"github-high-contrast", hostDisplayPalette{"#010409", "#151b23", "#151b23", "#ffffff", "#b7bdc8", "#74b9ff", "#b7bdc8", "", ""}, hostDisplayPalette{"#ffffff", "#eff2f5", "#e6eaef", "#010409", "#454c54", "#023b95", "#454c54", "", ""}},
}

func defaultHostDisplayPreferences() hostDisplayPreferences {
	return hostDisplayPreferences{Palette: "default", Opacity: 100, Zoom: 1}
}

func hostDisplayColors(palette string, dark bool) (hostDisplayPalette, error) {
	for _, entry := range hostDisplayPalettes {
		if entry.Name == palette {
			if dark {
				return entry.Dark, nil
			}
			return entry.Light, nil
		}
	}
	return hostDisplayPalette{}, fmt.Errorf("unknown host display palette %q", palette)
}

func validateHostDisplayZoom(zoom float64) error {
	if math.IsNaN(zoom) || math.IsInf(zoom, 0) || zoom < 0.5 || zoom > 2 || math.Abs(zoom*10-math.Round(zoom*10)) > 1e-9 {
		return errors.New("host display zoom must be 0.5..2.0 in steps of 0.1")
	}
	return nil
}

func validateHostDisplayPreferences(p hostDisplayPreferences) error {
	if _, err := hostDisplayColors(p.Palette, false); err != nil {
		return err
	}
	if p.Opacity < 20 || p.Opacity > 100 {
		return errors.New("host display opacity must be 20..100")
	}
	return validateHostDisplayZoom(p.Zoom)
}

func mergeHostDisplayPreferences(current hostDisplayPreferences, patch hostDisplayPreferencesPatch) (hostDisplayPreferences, error) {
	updated := current
	if patch.Palette != nil {
		updated.Palette = *patch.Palette
	}
	if patch.Terminal != nil {
		updated.Terminal = *patch.Terminal
	}
	if patch.Transparency != nil {
		updated.Transparency = *patch.Transparency
		if updated.Transparency && !current.Transparency {
			updated.Opacity, updated.Blur, updated.SidebarOnly = 80, true, true
		}
	}
	if patch.Opacity != nil {
		updated.Opacity = *patch.Opacity
	}
	if patch.Blur != nil {
		updated.Blur = *patch.Blur
	}
	if patch.SidebarOnly != nil {
		updated.SidebarOnly = *patch.SidebarOnly
	}
	if patch.Zoom != nil {
		updated.Zoom = *patch.Zoom
	}
	if err := validateHostDisplayPreferences(updated); err != nil {
		return current, err
	}
	updated.Zoom = math.Round(updated.Zoom*10) / 10
	return updated, nil
}

func hostDisplayPreferencesPath(stateDir string) string {
	return filepath.Join(stateDir, "admin", "host-display.json")
}

func loadHostDisplayPreferences(stateDir string) (hostDisplayPreferences, error) {
	defaults := defaultHostDisplayPreferences()
	if strings.TrimSpace(stateDir) == "" {
		return defaults, errors.New("host display state directory is empty")
	}
	data, err := os.ReadFile(hostDisplayPreferencesPath(stateDir))
	if errors.Is(err, os.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return defaults, fmt.Errorf("read host display preferences: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return defaults, errors.New("host display preferences must be a JSON object")
	}
	for field, value := range fields {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return defaults, fmt.Errorf("host display preference %q cannot be null", field)
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var patch hostDisplayPreferencesPatch
	if err := decoder.Decode(&patch); err != nil {
		return defaults, fmt.Errorf("decode host display preferences: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return defaults, errors.New("host display preferences contain trailing JSON")
	}
	loaded, err := mergeHostDisplayPreferences(defaults, patch)
	if err != nil {
		return defaults, fmt.Errorf("invalid host display preferences: %w", err)
	}
	return loaded, nil
}

func saveHostDisplayPreferences(stateDir string, p hostDisplayPreferences) error {
	if strings.TrimSpace(stateDir) == "" {
		return errors.New("host display state directory is empty")
	}
	if err := validateHostDisplayPreferences(p); err != nil {
		return err
	}
	p.Zoom = math.Round(p.Zoom*10) / 10
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	path := hostDisplayPreferencesPath(stateDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create host display directory: %w", err)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".host-display-*.json")
	if err != nil {
		return fmt.Errorf("create host display temporary file: %w", err)
	}
	temporaryPath := file.Name()
	defer os.Remove(temporaryPath)
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return fmt.Errorf("write host display preferences: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync host display preferences: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close host display preferences: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace host display preferences: %w", err)
	}
	return nil
}

func applyHostDisplayZoom(c *ui.Context, zoom float64) error {
	if err := validateHostDisplayZoom(zoom); err != nil {
		return err
	}
	if c == nil {
		return errors.New("host display zoom requires a UI context")
	}
	c.SetZoom(float32(math.Round(zoom*10) / 10))
	return nil
}
