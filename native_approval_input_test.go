package main

import (
	"dsh-mygo/internal/nativeplugin"
	_ "embed"
	"github.com/egoist/mygo/ui"
	"testing"
)

//go:embed internal/nativeplugin/testdata/original-approval-warning/plugin.ir.json
var appApprovalWarningIR []byte

//go:embed internal/nativeplugin/testdata/original-approval-warning/logic.js
var appApprovalWarningLogic []byte

func TestNativeApprovalOriginalCaptureThroughApplicationHooks(t *testing.T) {
	for _, connected := range []bool{true, false} {
		name := "app-capture"
		if !connected {
			name = "missing-runtime-negative-control"
		}
		t.Run(name, func(t *testing.T) {
			runtime, err := nativeplugin.LoadDocument(appApprovalWarningIR, appApprovalWarningLogic, nativeplugin.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer runtime.Close()
			app := &desktop{}
			app.nativePlugins.Runtimes = []*nativeplugin.Runtime{nil, runtime}
			claims := 0
			view := ui.NewTester(func(c *ui.Context) {
				app.installOfficialShortcuts(c)
				ui.Column(c).HandleInput(func(input ui.InputEvent) bool {
					if input.Kind == ui.InputKeyDown && input.Key == ui.KeyEscape {
						claims++
						return true
					}
					return false
				}).Children(func() {
					runtime.RenderComponent(c, "comp1", map[string]any{"warning": map[string]any{"label": "Native approval warning", "title": "Review application capture", "detail": "Original source callback"}})
				})
			}, 400, 320)
			trigger, ok := runtime.Ref("r3").Rect()
			if !ok {
				t.Fatal("original trigger missing")
			}
			view.ClickAt(trigger.X+trigger.Width/2, trigger.Y+trigger.Height/2)
			view.Frame()
			if _, ok := view.Find("Review application capture"); !ok {
				t.Fatal("original Warning failed to open")
			}
			if !connected {
				app.nativePlugins.Runtimes = nil
			}
			view.Key(0, ui.KeyEscape)
			view.Frame()
			_, open := view.Find("Review application capture")
			if connected {
				if open || claims != 0 {
					t.Fatalf("application capture did not precede local Escape: open=%v claims=%d", open, claims)
				}
				if len(app.shortcutState().pending) != 0 {
					t.Fatal("dismissed Escape queued a shell shortcut")
				}
			} else if !open || claims != 0 {
				t.Fatalf("disconnected runtime must leave Warning open under shell Escape capture: open=%v claims=%d", open, claims)
			}
		})
	}
}
