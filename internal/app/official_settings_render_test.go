package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// A stored mode is read back, and anything unrecognised falls back to auto
// instead of leaving the app without a renderer.
func TestRenderModeRoundTripsThroughPreferences(t *testing.T) {
	for _, mode := range []string{renderModeAuto, renderModeGPU, renderModeCPU} {
		dir := t.TempDir()
		a := &desktop{stateDir: dir}
		a.settings.renderMode = mode
		a.saveClientPreferences()

		b := &desktop{stateDir: dir}
		b.loadRenderMode()
		if got := b.settings.renderMode; got != mode {
			t.Errorf("stored %q read back as %q", mode, got)
		}
	}
}

func TestRenderModeRejectsUnknownValues(t *testing.T) {
	dir := t.TempDir()
	write := func(t *testing.T, body string) {
		t.Helper()
		path := filepath.Join(dir, "client-preferences.json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(t, `{"theme":"dark","locale":"zh-CN","renderMode":"opengl-magic"}`)
	a := &desktop{stateDir: dir}
	a.loadRenderMode()
	if got := a.settings.renderMode; got != renderModeAuto {
		t.Fatalf("unknown mode became %q, want %q", got, renderModeAuto)
	}
}

func TestRenderProbeIsPersisted(t *testing.T) {
	dir := t.TempDir()
	a := &desktop{stateDir: dir}
	a.settings.renderProbe = renderProbeView{Hardware: true, Renderer: "FD740", ES: true}
	a.saveClientPreferences()

	data, err := os.ReadFile(filepath.Join(dir, "client-preferences.json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored struct {
		RenderProbe renderProbeView `json:"renderProbe"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatalf("preferences are not valid JSON: %v", err)
	}
	if !stored.RenderProbe.Hardware || stored.RenderProbe.Renderer != "FD740" || !stored.RenderProbe.ES {
		t.Fatalf("render probe lost on save: %+v", stored.RenderProbe)
	}

	b := &desktop{stateDir: dir}
	b.loadRenderMode()
	if b.settings.renderProbe.Renderer != "FD740" {
		t.Fatalf("render probe lost on load: %+v", b.settings.renderProbe)
	}
}

// setRenderMode ignores the value already in effect and unknown values, so the
// row cannot write a preference it does not offer.
func TestSetRenderModeKeepsKnownValuesOnly(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	a.settings.renderMode = renderModeAuto
	a.setRenderMode("nonsense")
	if got := a.settings.renderMode; got != renderModeAuto {
		t.Fatalf("unknown mode accepted: %q", got)
	}
	a.setRenderMode(renderModeCPU)
	if got := a.settings.renderMode; got != renderModeCPU {
		t.Fatalf("known mode rejected: %q", got)
	}
}
