package ui_test

import (
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"testing"
)

// The capture runs between frames; frame-only focus queries used here swallow
// text before the input's normal paste handler can run.
func TestClipboardCapturePreservesTextAndTakesUnownedPaste(t *testing.T) {
	text := ""
	outside := 0
	view := ui.NewTester(func(c *ui.Context) {
		c.SetKeyboardCapture(func(input ui.InputEvent) bool {
			if input.Kind != ui.InputKeyDown || input.Mods != ui.Cmd || input.Key != ui.KeyV || ui.ClipboardPasteOwned(c) {
				return false
			}
			outside++
			return true
		})
		ui.Column(c).Fill().Children(func() {
			ui.TextInput(c, &text).Label("clipboard editor")
			ui.Button(c, "clipboard outside").OnClick(func() {})
		})
	}, 400, 240)
	view.Frame()
	if err := view.Click("clipboard editor"); err != nil {
		t.Fatal(err)
	}
	view.SetClipboardData(transfer.TextData("kept text paste"))
	view.Key(ui.Cmd, ui.KeyV)
	view.Frame()
	if text != "kept text paste" || outside != 0 {
		t.Fatalf("capture stole editable paste: text=%q outside=%d", text, outside)
	}
	if err := view.Click("clipboard outside"); err != nil {
		t.Fatal(err)
	}
	view.Key(ui.Cmd, ui.KeyV)
	view.Frame()
	if text != "kept text paste" || outside != 1 {
		t.Fatalf("unowned paste was not captured exactly once: text=%q outside=%d", text, outside)
	}
}
