package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"testing"
)

func TestKeyboardObserverRunsAfterLocalHandlerAndShortcut(t *testing.T) {
	for _, shortcut := range []bool{false, true} {
		name := "handler"
		if shortcut {
			name = "shortcut"
		}
		t.Run(name, func(t *testing.T) {
			handled, observed := 0, 0
			view := NewTester(func(c *Context) {
				c.SetKeyboardObserver(func(input InputEvent, prevented bool) bool {
					if input.Kind == InputKeyDown && input.Key == KeyEscape {
						observed++
						if !prevented {
							t.Error("locally consumed Escape was exposed as unhandled")
						}
						if !shortcut && handled != 1 {
							t.Error("observer ran before local handler")
						}
					}
					return false
				})
				element := ButtonBase(c).Size(80, 24).Label("local").Focus()
				if shortcut {
					element.OnShortcut(0, KeyEscape, func() { handled++ })
				} else {
					element.HandleInput(func(input InputEvent) bool {
						if input.Kind == InputKeyDown && input.Key == KeyEscape {
							handled++
							return true
						}
						return false
					})
				}
			}, 200, 100)
			view.Frame()
			view.Key(0, KeyEscape)
			view.Frame()
			if handled != 1 || observed != 1 {
				t.Fatalf("local=%d observer=%d", handled, observed)
			}
		})
	}
}

func TestKeyboardObserverConsumesOnlyUnhandledKeys(t *testing.T) {
	observer, catalog := 0, 0
	registerLate := false
	view := NewTester(func(c *Context) {
		c.SetKeyboardObserver(func(input InputEvent, prevented bool) bool {
			if input.Kind == InputKeyDown && input.Key == KeyU {
				if prevented {
					t.Error("unhandled key reported prevented")
				}
				observer++
				registerLate = true
				return true
			}
			return false
		})
		if registerLate {
			c.OnShortcut(0, KeyU, func() { catalog++ })
		}
		Text(c, "plain content")
	}, 200, 100)
	view.Frame()
	view.Key(0, KeyU)
	view.Frame()
	view.Frame()
	if observer != 1 || catalog != 0 {
		t.Fatalf("observer=%d leaked-window-action=%d", observer, catalog)
	}
}

func TestKeyboardObserverReceivesPointerAndElementFocusChanges(t *testing.T) {
	focus, presses, moves := 1, 0, 0
	view := NewTester(func(c *Context) {
		c.SetKeyboardObserver(func(input InputEvent, prevented bool) bool {
			switch input.Kind {
			case InputPointerDown:
				presses++
			case InputFocusChanged:
				moves++
			}
			return false
		})
		Row(c).Children(func() {
			ButtonBase(c).Label("first").Size(70, 24).FocusBind(&focus, 1)
			ButtonBase(c).Label("second").Size(70, 24).FocusBind(&focus, 2)
		})
	}, 200, 100)
	view.Frame()
	moves = 0
	focus = 2
	view.Frame()
	focus = 1
	view.Frame()
	if moves != 2 {
		t.Fatalf("focus changes=%d, want 2", moves)
	}
	if err := view.Click("first"); err != nil {
		t.Fatal(err)
	}
	if presses != 1 || moves != 2 {
		t.Fatalf("presses=%d focus changes=%d", presses, moves)
	}
}

func TestKeyboardObserverReceivesCapturedKeysAndResetInputs(t *testing.T) {
	keys, focus, text := 0, 0, 0
	view := NewTester(func(c *Context) {
		c.SetKeyboardCapture(func(input InputEvent) bool { return input.Kind == InputKeyDown })
		c.SetKeyboardObserver(func(input InputEvent, prevented bool) bool {
			switch input.Kind {
			case InputKeyDown:
				keys++
				if !prevented {
					t.Error("capture consumption was lost")
				}
			case InputFocus, InputBlur:
				focus++
			case InputText, InputCompose:
				text++
			}
			return false
		})
		Text(c, "plain content")
	}, 200, 100)
	view.Frame()
	view.Key(0, KeyEscape)
	view.rt.event(platform.SurfaceEvent{Kind: platform.SurfaceBlur})
	view.rt.event(platform.SurfaceEvent{Kind: platform.SurfaceFocus})
	view.rt.event(platform.SurfaceEvent{Kind: platform.TextInput, Text: "hello"})
	view.rt.event(platform.SurfaceEvent{Kind: platform.TextComposition, Text: "preedit"})
	if keys != 1 || focus != 2 || text != 2 {
		t.Fatalf("keys=%d focus=%d text=%d", keys, focus, text)
	}
}
