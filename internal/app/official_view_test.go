package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"dsh-mygo/internal/core/workspace"
	"github.com/egoist/mygo/ui"
)

func nativeViewFixture() *desktop {
	old := "package main\n\nfunc title() string { return \"DSH\" }\n"
	a := &desktop{sessionID: "native-layout-check", sessionTitle: "用 Go 复刻官方前端", expanded: map[string]bool{}, project: workspace.Project{Path: `E:\工作区\前端`, Name: "前端"}}
	a.transcript.set([]transcriptMessage{
		{ID: "u", Role: "user", Kind: "text", Text: "以官方源码为准，用 Go 重写前端。"},
		{ID: "r", Role: "assistant", Kind: "reasoning", Text: "先核对官方会话组件与主题。\n\n保留工具调用的结构。"},
		{ID: "t", Role: "tool", Kind: "tool", Tool: &toolRecord{CallID: "edit-1", Name: "edit", Path: "main.go", Status: "done", Args: json.RawMessage(`{"file_path":"main.go","old_string":"DSH","new_string":"DeepSeek Harness"}`), Detail: "文件已更新。", Added: 1, Removed: 1, Diffs: []fileDiff{{Path: "main.go", OldText: &old, NewText: "package main\n\nfunc title() string { return \"DeepSeek Harness\" }\n"}}}},
		{ID: "a", Role: "assistant", Kind: "text", Text: "布局和输出组件已接入。\n\n| 区域 | 来源 |\n| --- | --- |\n| 侧栏 | 官方布局 |\n| 思考与工具 | 官方会话事件 |\n\n```go\nui.Column(c).FillWidth()\n```"},
	})
	a.transcript.tasks = []taskRecord{{Content: "核对官方源码", Status: "completed"}, {Content: "验收原生窗口", Status: "in_progress"}}
	a.transcript.goal = &goalRecord{Objective: "在 Go 原生窗口复刻官方前端", Phase: "active"}
	return a
}

func TestOfficialFrontendKeepsComposerVisible(t *testing.T) {
	for _, size := range [][2]int{{1448, 838}, {1024, 768}, {820, 540}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			a := nativeViewFixture()
			view := ui.NewTester(a.view, size[0], size[1])
			composer, ok := view.Find("消息")
			if !ok {
				t.Fatalf("composer missing: %v", view.Texts())
			}
			if composer.X < 56 || composer.Y < 40 || composer.Y+composer.H > float32(size[1])+1 || composer.X+composer.W > float32(size[0])+1 || composer.H < 30 {
				t.Fatalf("composer outside %dx%d: %+v", size[0], size[1], composer)
			}
			if err := view.Click("任务"); err != nil {
				t.Fatal(err)
			}
			if !view.HasText("验收原生窗口") {
				t.Fatal("expanded task dock did not display its pending task")
			}
			// Ctrl+K is the installed client's session search, not a palette.
			view.KeyAt(ui.Cmd, ui.KeyK)
			view.Frame()
			if a.paletteOpen {
				t.Fatal("Ctrl+K opened a command palette; the installed client searches sessions")
			}
			if !a.workspaceSearching || !view.HasText("搜索会话名称") {
				t.Fatalf("Ctrl+K did not open the sidebar session search: %q", view.Texts())
			}
		})
	}
}

func TestOfficialToolDisclosureOpensRecordedDiff(t *testing.T) {
	a := nativeViewFixture()
	view := ui.NewTester(a.view, 1448, 838)
	a.timeline.ScrollTo(1, ui.Start)
	view.Frame()
	if err := view.Click("已完成"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("edit · main.go"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("文件已更新。") {
		t.Fatal("tool output was not disclosed")
	}
	if err := view.Click("查看改动 · main.go"); err != nil {
		t.Fatal(err)
	}
	if !a.previewOpen || a.previewDiff == nil {
		t.Fatal("file diff did not open")
	}
	if got := a.previewDiff.New.String(); got != "package main\n\nfunc title() string { return \"DeepSeek Harness\" }\n" {
		t.Fatalf("diff must display the recorded hunk: %q", got)
	}
	view.Key(0, ui.KeyEscape)
	if a.previewOpen {
		t.Fatal("file diff did not close")
	}
}

func TestNativeAttachmentPreservesImageProportions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(image.Rect(0, 0, 200, 400))
	for i := range picture.Pix {
		picture.Pix[i] = 255
	}
	picture.Set(0, 0, color.Black)
	if err := png.Encode(file, picture); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) {
		a.attachmentView(c, attachmentRecord{Name: "附件图", MediaType: "image/png", Path: path, Width: 200, Height: 400})
	}, 500, 500)
	bounds, ok := view.Find("附件图")
	if !ok {
		t.Fatal("local attachment image did not render")
	}
	if bounds.H > 281 || bounds.W > 141 || bounds.W/bounds.H < .49 || bounds.W/bounds.H > .51 {
		t.Fatalf("image should fit and retain its aspect ratio: %+v", bounds)
	}
}
