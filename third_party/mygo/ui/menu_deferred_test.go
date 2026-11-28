package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
)

func TestDeferredMenuWaitsForAnswerOrDeadline(t *testing.T) {
	for _, answer := range []bool{true, false} {
		name := "deadline"
		if answer {
			name = "answer"
		}
		t.Run(name, func(t *testing.T) {
			ready, chosen, openings := false, false, 0
			var until time.Time
			tt := coreNewTester(func(c *context) {
				coreColumn(c).Fill().Padding(20).Children(func() {
					coreButton(c, "Report").PopoverMenu(func(m *Menu) {
						if m.Opened() {
							openings++
							until = c.Now().Add(300 * time.Millisecond)
						}
						if !ready && c.Now().Before(until) && m.Defer() {
							c.After(until.Sub(c.Now()))
							return
						}
						label := "Default application"
						if ready {
							label = "Open with Editor"
						}
						if m.Item(label).ID("open").Chosen() {
							chosen = true
						}
					})
				})
			}, 400, 250)
			if err := tt.RightClick("Report"); err != nil {
				t.Fatal(err)
			}
			if len(tt.Menu()) != 0 {
				t.Fatalf("menu appeared before the first answer: %v", tt.Menu())
			}
			tt.Advance(299 * time.Millisecond)
			if len(tt.Menu()) != 0 {
				t.Fatalf("menu appeared before deadline: %v", tt.Menu())
			}
			label := "Default application"
			if answer {
				ready = true
				label = "Open with Editor"
				tt.Frame()
			} else {
				tt.Advance(time.Millisecond)
			}
			if !tt.HasText(label) || openings != 1 {
				t.Fatalf("menu %v, openings %d", tt.Menu(), openings)
			}
			if err := tt.ChooseMenuItem(label); err != nil {
				t.Fatal(err)
			}
			if !chosen || len(tt.Menu()) != 0 {
				t.Fatal("ready menu did not run its action and close")
			}
		})
	}
}

func TestDeferredMenuDismissalDoesNotReopen(t *testing.T) {
	for _, dismissal := range []string{"escape", "outside"} {
		t.Run(dismissal, func(t *testing.T) {
			ready := false
			tt := coreNewTester(func(c *context) {
				coreColumn(c).Fill().Padding(20).Children(func() {
					coreButton(c, "Report").PopoverMenu(func(m *Menu) {
						if !ready && m.Defer() {
							return
						}
						m.Item("Open")
					})
				})
			}, 400, 250)
			if err := tt.RightClick("Report"); err != nil {
				t.Fatal(err)
			}
			if dismissal == "escape" {
				tt.Key(0, KeyEscape)
			} else {
				tt.ClickAt(380, 220)
			}
			ready = true
			tt.Frame()
			if tt.HasText("Open") {
				t.Fatal("answer reopened a dismissed menu")
			}
		})
	}
}

func TestDeferredKeyboardMenuKeepsFirstItemFocus(t *testing.T) {
	ready := false
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Fill().Padding(20).Children(func() {
			coreButton(c, "Report").PopoverMenu(func(m *Menu) {
				if !ready && m.Defer() {
					return
				}
				m.Item("Open")
				m.Item("Reveal")
			})
		})
	}, 400, 250)
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	if err := tt.Click("Report"); err != nil {
		t.Fatal(err)
	}
	tt.Key(Shift, KeyF10)
	ready = true
	tt.Frame()
	wantFocus(t, tt, "Open")
}

func TestSystemMenuDoesNotDefer(t *testing.T) {
	deferred := false
	tt := coreNewTester(func(c *context) {
		coreButton(c, "Report").ContextMenu(func(m *Menu) { deferred = m.Defer(); m.Item("Open") })
	}, 400, 250)
	if err := tt.RightClick("Report"); err != nil {
		t.Fatal(err)
	}
	if deferred || len(tt.Menu()) != 1 {
		t.Fatalf("system menu deferred=%v, menu=%v", deferred, tt.Menu())
	}
}
