package nativeplugin

import (
	_ "embed"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
)

//go:embed testdata/original-approval-warning/plugin.ir.json
var originalApprovalWarningIR []byte

//go:embed testdata/original-approval-warning/logic.js
var originalApprovalWarningLogic []byte

func TestActualOfficialApprovalWarningNativePaintAndAttach(t *testing.T) {
	document, logic := originalApprovalWarningIR, originalApprovalWarningLogic
	for _, position := range []struct {
		name string
		y    float32
	}{{"top", 20}, {"bottom", 270}} {
		t.Run(position.name, func(t *testing.T) {
			runtime, err := LoadDocument(document, logic, Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { runtime.Close() })
			props := map[string]any{"warning": map[string]any{"label": "Approval warning", "title": "Check command access", "detail": "This command can change files.\n\nReview the request before allowing it."}}
			view := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() { ui.Box(c).Height(position.y); runtime.RenderComponent(c, "comp1", props) })
			}, 400, 320)
			view.SetDark(true)
			if problems := runtime.ProblemsText(); problems != "" {
				t.Fatalf("actual warning initial render: %s", problems)
			}
			if _, found := view.Find("Check command access"); found {
				t.Fatal("panel open before input")
			}
			trigger, mounted := runtime.Ref("r3").Rect()
			if !mounted {
				t.Fatal("actual warning trigger did not mount")
			}
			view.ClickAt(trigger.X+trigger.Width/2, trigger.Y+trigger.Height/2)
			view.Frame()
			state, _ := runtime.State("comp1", 0)
			t.Logf("after click actual trigger=%+v open=%v frames=%d", trigger, state, runtime.Renders())
			if problems := runtime.ProblemsText(); problems != "" {
				t.Fatalf("actual warning after native click: %s", problems)
			}
			if _, found := view.Find("Check command access"); !found {
				t.Fatalf("actual warning title missing: %q", view.Texts())
			}
			anchor, ok := runtime.Ref("r3").Rect()
			if !ok {
				t.Fatal("actual trigger ref missing")
			}
			panel, ok := runtime.Ref("r9").Rect()
			if !ok {
				t.Fatal("actual portal panel ref missing")
			}
			if panel.X < 12 || panel.Y < 68 || panel.X+panel.Width > 388.1 || panel.Y+panel.Height > 308.1 {
				t.Fatalf("actual warning escaped 12 DIP window edge: trigger=%+v panel=%+v", anchor, panel)
			}
			if position.name == "bottom" && panel.Y+panel.Height > anchor.Y-7.9 {
				t.Fatalf("actual warning did not fit above exact trigger: trigger=%+v panel=%+v", anchor, panel)
			}
			if position.name == "top" && panel.Y < anchor.Y+anchor.Height+7.9 {
				t.Fatalf("actual warning did not flip below exact trigger: trigger=%+v panel=%+v", anchor, panel)
			}
			output := filepath.Join(t.TempDir(), "actual-warning-"+position.name+".png")
			if outputDir := os.Getenv("DSH_APPROVAL_WARNING_EVIDENCE"); outputDir != "" {
				output = filepath.Join(outputDir, "actual-warning-"+position.name+".png")
			}
			file, err := os.Create(output)
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(file, view.Image()); err != nil {
				file.Close()
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			t.Logf("compiled unchanged Warning native paint: trigger=%+v panel=%+v screenshot=%s", anchor, panel, output)
		})
	}
}

func actualWarningRuntime(t *testing.T) *Runtime {
	t.Helper()
	runtime, err := LoadDocument(originalApprovalWarningIR, originalApprovalWarningLogic, Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runtime.Close() })
	return runtime
}
func actualWarningProps() map[string]any {
	return map[string]any{"warning": map[string]any{"label": "Approval warning", "title": "Check command access", "detail": "This command can change files.\n\nReview the request before allowing it."}}
}
func assertActualWarningOpen(t *testing.T, view *ui.Tester, runtime *Runtime, open bool) {
	t.Helper()
	view.Frame()
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("actual Warning: %s", problems)
	}
	_, visible := view.Find("Check command access")
	if visible != open {
		t.Fatalf("actual warning open=%v want=%v text=%q", visible, open, view.Texts())
	}
}
func TestActualOfficialApprovalWarningNativeDismissLifecycle(t *testing.T) {
	for _, dismiss := range []string{"escape", "outside-pointer", "window-blur", "modified-escape", "capture-before-local", "local-without-capture", "other-window"} {
		t.Run(dismiss, func(t *testing.T) {
			runtime := actualWarningRuntime(t)
			claims := 0
			captureEnabled := true
			view := ui.NewTester(func(c *ui.Context) {
				c.SetKeyboardCapture(func(input ui.InputEvent) bool {
					if !captureEnabled {
						return false
					}
					return runtime.CaptureWindowInput(c, input, false)
				})
				c.SetKeyboardObserver(func(input ui.InputEvent, prevented bool) bool { return runtime.ObserveWindowInput(c, input, prevented) })
				ui.Column(c).HandleInput(func(input ui.InputEvent) bool {
					if input.Kind == ui.InputKeyDown && input.Key == ui.KeyEscape {
						claims++
						return true
					}
					return false
				}).Children(func() {
					runtime.RenderComponent(c, "comp1", actualWarningProps())
					if trigger := runtime.Ref("r3"); trigger != nil && trigger.slot != nil {
						c.Resolve(trigger.slot.handle).HandleInput(func(input ui.InputEvent) bool {
							if input.Kind == ui.InputKeyDown && input.Key == ui.KeyEscape {
								claims++
								return true
							}
							return false
						})
					}
					ui.ButtonBase(c).Size(120, 30).Label("local Escape claimant").HandleInput(func(input ui.InputEvent) bool {
						if input.Kind == ui.InputKeyDown && input.Key == ui.KeyEscape {
							claims++
							return true
						}
						return false
					}).Children(func() { ui.Text(c, "Local action") })
				})
			}, 400, 320)
			view.SetDark(true)
			trigger, ok := runtime.Ref("r3").Rect()
			if !ok {
				t.Fatal("trigger ref missing")
			}
			view.Move(trigger.X+trigger.Width/2, trigger.Y+trigger.Height/2)
			assertActualWarningOpen(t, view, runtime, true)
			view.ClickAt(trigger.X+trigger.Width/2, trigger.Y+trigger.Height/2)
			view.Frame()
			switch dismiss {
			case "escape":
				view.Key(0, ui.KeyEscape)
			case "capture-before-local":
				// The trigger is inside a focusable native ancestor that claims Escape.
				// Its own onKeyDown must remain unreachable after document capture.
				view.Key(0, ui.KeyEscape)
				if claims != 0 {
					t.Fatalf("local Escape ran %d times before original capture", claims)
				}
			case "local-without-capture":
				captureEnabled = false
				view.Key(0, ui.KeyEscape)
				if claims != 1 {
					t.Fatalf("native local claim not reached in negative control: %d", claims)
				}
			case "outside-pointer":
				view.ClickAt(390, 310)
			case "window-blur":
				view.SetFocused(false)
			case "modified-escape":
				view.Key(ui.Shift, ui.KeyEscape)
			case "other-window":
				unrelated := ui.NewTester(func(c *ui.Context) {
					c.SetKeyboardCapture(func(input ui.InputEvent) bool {
						if !captureEnabled {
							return false
						}
						return runtime.CaptureWindowInput(c, input, false)
					})
					c.SetKeyboardObserver(func(input ui.InputEvent, prevented bool) bool { return runtime.ObserveWindowInput(c, input, prevented) })
					ui.ButtonBase(c).Size(100, 30).Label("Other window").Focus()
				}, 200, 100)
				unrelated.Key(0, ui.KeyEscape)
			}
			staysOpen := dismiss == "modified-escape" || dismiss == "other-window" || dismiss == "local-without-capture"
			assertActualWarningOpen(t, view, runtime, staysOpen)
			if !staysOpen {
				if _, mounted := runtime.Ref("r9").Rect(); mounted {
					t.Fatal("closed actual portal retained native ref")
				}
				// The panel (r9) uses callback ref h9, which writes hook slot 3;
				// the trigger (r3) uses h3 and slot 2 and stays mounted.
				panelRef, _ := runtime.State("comp1", 3)
				ref, ok := panelRef.(*goja.Object)
				if !ok || !goja.IsNull(ref.Get("current")) {
					t.Fatal("original panel callback did not receive null on unmount")
				}
				host := runtime.logic.(*gojaHost)
				host.mu.Lock()
				remaining := len(host.nativeDOM.listeners)
				host.mu.Unlock()
				if remaining != 0 {
					t.Fatalf("original effect cleanup left %d document/window listeners", remaining)
				}
			}
		})
	}
}

func TestActualOfficialApprovalWarningNativePointerGrace(t *testing.T) {
	runtime := actualWarningRuntime(t)
	view := ui.NewTester(func(c *ui.Context) {
		c.SetKeyboardCapture(func(input ui.InputEvent) bool { return runtime.CaptureWindowInput(c, input, false) })
		c.SetKeyboardObserver(func(input ui.InputEvent, prevented bool) bool { return runtime.ObserveWindowInput(c, input, prevented) })
		runtime.RenderComponent(c, "comp1", actualWarningProps())
	}, 400, 320)
	view.SetDark(true)
	trigger, ok := runtime.Ref("r3").Rect()
	if !ok {
		t.Fatal("trigger ref missing")
	}
	view.Move(trigger.X+trigger.Width/2, trigger.Y+trigger.Height/2)
	assertActualWarningOpen(t, view, runtime, true)
	view.Move(395, 310)
	assertActualWarningOpen(t, view, runtime, true)
	view.Advance(100 * time.Millisecond)
	assertActualWarningOpen(t, view, runtime, true)
	panel, ok := runtime.Ref("r9").Rect()
	if !ok {
		t.Fatal("panel ref missing")
	}
	view.Move(panel.X+panel.Width/2, panel.Y+panel.Height/2)
	view.Advance(400 * time.Millisecond)
	assertActualWarningOpen(t, view, runtime, true)
	view.Move(395, 310)
	host := runtime.logic.(*gojaHost)
	host.mu.Lock()
	t.Logf("native grace armed timers=%d now=%v", len(host.nativeDOM.timerEntries), host.nativeDOM.now)
	for id, entry := range host.nativeDOM.timerEntries {
		t.Logf("native timer=%d due=%v owner=%s", id, entry.due, entry.owner)
	}
	host.mu.Unlock()
	view.Advance(500 * time.Millisecond)
	host.mu.Lock()
	t.Logf("native grace after advance timers=%d now=%v", len(host.nativeDOM.timerEntries), host.nativeDOM.now)
	host.mu.Unlock()
	assertActualWarningOpen(t, view, runtime, false)
}
