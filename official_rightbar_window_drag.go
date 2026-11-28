package main

import (
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Native move/size loops include resize, keyboard movement and cancellation.
// Only an actual move ending at a new position can return a pane.
type rightbarWindowMove struct {
	active, moved, canceled bool
	initial                 mygo.Rectangle
}

func (m *rightbarWindowMove) begin(bounds mygo.Rectangle) {
	*m = rightbarWindowMove{active: true, initial: bounds}
}

func (m *rightbarWindowMove) finish(bounds mygo.Rectangle) bool {
	moved := m.active && m.moved && !m.canceled && (bounds.X != m.initial.X || bounds.Y != m.initial.Y)
	*m = rightbarWindowMove{}
	return moved
}

func (w *rightbarNativeWindow) setReturnHover(hover bool) {
	root := w.app
	if hover && !w.closing {
		if root.rightbar.returning == w {
			return
		}
		root.rightbar.returning = w
	} else {
		if root.rightbar.returning != w {
			return
		}
		root.rightbar.returning = nil
	}
	if root.window != nil && !root.window.IsDestroyed() {
		root.window.Invalidate()
	}
}

func (a *desktop) rightbarReturnPreview(c *ui.Context) {
	w := a.rightbar.returning
	if w == nil || w.closing {
		return
	}
	width, _ := c.Size()
	if width < 180 {
		return
	}
	ui.Overlay(c, func() {
		ui.Column(c.Key("native-return-preview")).Label("sidebar-return-preview").Absolute().Top(56).End(16).
			Width(min(360, width-32)).Padding(12, 16).Gap(4).Background(c.Theme().Surface).
			BorderWidth(1).BorderColor(c.Theme().Accent).Radius(8).Children(func() {
			appText(c, rightbarCopy(c, "松开以返回原对话", "Release to return to the original conversation")).FontSize(13)
			appText(c, filepath.Base(w.owner.project)+" · "+w.owner.session).FontSize(12).SingleLine().TextColor(c.Theme().TextMuted)
		})
	})
}
