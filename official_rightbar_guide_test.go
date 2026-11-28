package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRightbarGuideFitsItsPaneAndScrollsShortSplits(t *testing.T) {
	for _, size := range [][2]int{{474, 587}, {300, 220}, {700, 800}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			a := rightbarFixture(t)
			state := a.rightbarPanelOwner()
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(workbenchTheme)
				ui.Column(c).Size(float32(size[0]), float32(size[1])).Children(func() {
					rightbarGuideBody(a, c)
				})
			}, 1280, 900)
			view.Frame()
			first, ok := view.Find("工作区文件")
			if !ok || first.Y < 14 || first.X < 24 || first.X+first.W > float32(size[0])-24 {
				t.Fatalf("first entry escaped its pane: %+v", first)
			}
			if size[1] >= 500 && first.Y < float32(size[1])*.22 {
				t.Fatalf("guide remained at the top instead of centering in its pane: %+v", first)
			}
			if first.W > 380.1 {
				t.Fatalf("entry widened beyond the official maximum: %+v", first)
			}
			state.guideScroll.Y = math.MaxFloat32
			view.Frame()
			last, ok := view.Find("浏览器")
			if !ok || last.Y < 0 || last.Y+last.H > float32(size[1])-13.9 {
				t.Fatalf("last entry cannot be reached in the split: %+v, scroll=%+v", last, state.guideScroll)
			}
		})
	}
}

func TestRightbarFirstOpenShowsGuideAndReopensChosenPage(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanelOwner()
	for _, tab := range append([]*rightbarTabRecord(nil), state.tabs...) {
		a.removeRightbarRecord(state, tab.id)
	}
	a.nativeWorkspace.sessions[a.sessionID].open = false
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if ui.Button(c, "切换右侧栏").Clicked() {
				a.toggleNativeWorkspacePane(c)
			}
			a.rightbarPane(c)
		})
	}, 1280, 800)
	if err := view.Click("切换右侧栏"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if tab := state.active(); tab == nil || tab.kind != "guide" || !view.HasText("工作区文件") || !view.HasText("新建终端") || view.HasText("文档预览") {
		t.Fatalf("first sidebar open must show the guide: tab=%+v text=%v", tab, view.Texts())
	}
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	chosen := state.active()
	if chosen == nil || chosen.kind != "browser" || len(state.tabs) != 1 || !view.HasText("输入 HTTP(S) 地址开始浏览") {
		t.Fatalf("guide entry did not replace itself with the browser: tabs=%v", state.tabs)
	}
	for range 2 {
		if err := view.Click("切换右侧栏"); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	if state.active() != chosen || !view.HasText("输入 HTTP(S) 地址开始浏览") {
		t.Fatal("reopening the sidebar discarded its chosen page")
	}
}
