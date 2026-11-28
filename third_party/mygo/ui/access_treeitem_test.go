package ui

import "testing"

func TestTreeItemPreservesNestedActionControls(t *testing.T) {
	var rowClicks, actionClicks int
	view := NewTester(func(c *Context) {
		Column(c).Role(RoleTree).Children(func() {
			row := ButtonBase(c).Row().Role(RoleTreeItem).Label("Workspace").Height(32)
			row.Children(func() {
				Text(c, "Workspace")
				if Button(c, "More").Clicked() {
					actionClicks++
				}
			})
			if row.Clicked() {
				rowClicks++
			}
		})
	}, 320, 160)
	if _, ok := view.AccessByRole(RoleTreeItem, "Workspace"); !ok {
		t.Fatal("tree item is absent")
	}
	if _, ok := view.AccessByRole(RoleButton, "More"); !ok {
		t.Fatal("tree item swallowed its nested action")
	}
	if err := view.Click("More"); err != nil {
		t.Fatal(err)
	}
	if actionClicks != 1 || rowClicks != 0 {
		t.Fatalf("nested action=%d, parent row=%d", actionClicks, rowClicks)
	}
}
