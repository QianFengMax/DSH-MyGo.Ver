package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestMainWindowEnablesDevTools(t *testing.T) {
	// The official desktop keeps DevTools available in packaged builds; the
	// native window enables MyGo's inspector so F12 / Ctrl+Shift+I work.
	options := nativeMainWindowOptions(&desktop{}, false, mygo.Vibrancy(""))
	if options.Page.DevTools != mygo.DevToolsEnabled {
		t.Fatalf("main window DevTools = %v, want enabled", options.Page.DevTools)
	}
}

func TestTranscriptReconcilesStreamingAndReplay(t *testing.T) {
	var tr transcript
	tr.applyAssistantFrame(json.RawMessage(`{"type":"chunk","attemptId":"x","index":1,"chunk":{"type":"text-delta"}}`), "first")
	tr.applyAssistantFrame(json.RawMessage(`{"type":"assistant-stream","frame":{"type":"chunk","attemptId":"x","index":1,"chunk":{"type":"text-delta"}}}`), "first")
	tr.applyAssistantFrame(json.RawMessage(`{"type":"chunk","attemptId":"x","index":2,"chunk":{"type":"text-delta"}}`), " second")
	if len(tr.rows) != 1 || tr.rows[0].Text != "first second" || !tr.rows[0].Live {
		t.Fatalf("stream projection: %+v", tr.rows)
	}
	tr.upsert(transcriptMessage{ID: "10", Role: "assistant", Text: "first second"})
	tr.applyAssistantFrame(json.RawMessage(`{"type":"end","attemptId":"x","outcome":{"kind":"committed","eventType":"assistant/message","seq":10}}`), "")
	tr.upsert(transcriptMessage{ID: "10", Role: "assistant", Text: "first second"})
	if len(tr.rows) != 1 || tr.rows[0].ID != "10" || tr.rows[0].Live {
		t.Fatalf("durable projection: %+v", tr.rows)
	}
	tr.chunk("next", 0, "partial")
	tr.settle("next", 0)
	if len(tr.rows) != 1 || tr.rows[0].ID != "10" {
		t.Fatalf("abandoned projection: %+v", tr.rows)
	}
}

// The command palette is opened from the Plugins page; Escape closes it. It has
// no global entry: the installed client binds Ctrl+K to the session search.
func TestNativePaletteKeyboardDismisses(t *testing.T) {
	a := &desktop{panel: "plugins"}
	test := ui.NewTester(a.view, 820, 540)
	if err := test.Click("命令面板"); err != nil {
		t.Fatalf("plugins page command entry: %v; visible: %q", err, test.Texts())
	}
	if !a.paletteOpen {
		t.Fatal("the plugins page command entry did not open the palette")
	}
	test.Key(0, ui.KeyEscape)
	if a.paletteOpen {
		t.Fatal("Escape did not dismiss the palette")
	}
}

func TestEscapeClosesVisiblePanel(t *testing.T) {
	a := &desktop{panel: "settings"}
	view := ui.NewTester(a.view, 1024, 768)
	view.Key(0, ui.KeyEscape)
	if a.panel != "" {
		t.Fatalf("Escape left panel open: %q", a.panel)
	}
}

func TestLongTranscriptRendersAtMinimumSize(t *testing.T) {
	a := &desktop{sessionID: "session-1", expanded: map[string]bool{}}
	a.project.Path, a.project.Name = `E:\长会话项目`, "长会话项目"
	for i := 0; i < 1800; i++ {
		a.addMessage(strings.Repeat("x", 1)+string(rune(i+100)), "assistant", "包含代码和中文的长会话。\n\n```go\npackage main\n```", "", "done")
	}
	a.timeline.ScrollToEnd()
	test := ui.NewTester(a.view, 820, 540)
	if bounds := test.Image().Bounds(); bounds.Dx() != 820 || bounds.Dy() != 540 {
		t.Fatalf("unexpected viewport: %v", bounds)
	}
}
