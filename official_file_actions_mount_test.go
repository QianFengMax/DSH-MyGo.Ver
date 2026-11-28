package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func deliveredFileActionView(a *desktop, path string) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Row(c).FillWidth().Children(func() {
			a.deliveredFileCard(c, presentedDelivery{Path: path}, false)
		})
	}, 500, 180)
}

func TestDeliveredFileActionsMenuDownloadsOriginalBytes(t *testing.T) {
	root := t.TempDir()
	original := []byte("original image bytes")
	if err := os.WriteFile(filepath.Join(root, "chart.png"), original, 0o600); err != nil {
		t.Fatal(err)
	}
	downloads := filepath.Join(root, "home", "Downloads")
	a := &desktop{}
	a.fileActions.downloadsDir = func() (string, error) { return downloads, nil }
	a.project.Path = root
	view := deliveredFileActionView(a, "chart.png")
	view.Frame()
	if err := view.RightClick("chart.png"); err != nil {
		t.Fatal(err)
	}
	if got := view.Menu(); !slices.Equal(got, []string{"在侧边栏打开", "在浮窗中打开", "在文件夹显示", "使用默认应用打开", "复制文件路径", "-", "复制图片", "下载", "另存为…", "-", "添加到对话"}) {
		t.Fatalf("delivered image menu = %v", got)
	}
	if err := view.ChooseMenuItem("下载"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(downloads, "chart.png"))
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("downloaded bytes = %q, error = %v", got, err)
	}
	if a.notice != "下载完成" {
		t.Fatalf("download notice = %q", a.notice)
	}
}

func TestDeliveredFileActionsMenuDisablesMissingSource(t *testing.T) {
	a := &desktop{}
	a.project.Path = t.TempDir()
	view := deliveredFileActionView(a, "missing.png")
	view.Frame()
	if err := view.RightClick("missing.png"); err != nil {
		t.Fatal(err)
	}
	if got := view.Menu(); !slices.Equal(got, []string{"在侧边栏打开", "在浮窗中打开", "在文件夹显示", "使用默认应用打开", "复制文件路径", "-", "复制图片", "下载", "另存为…", "-", "添加到对话"}) {
		t.Fatalf("missing source menu = %v", got)
	}
	for _, label := range []string{"在侧边栏打开", "在浮窗中打开", "在文件夹显示", "使用默认应用打开", "复制图片", "下载", "另存为…", "添加到对话"} {
		if err := view.ChooseMenuItem(label); err == nil {
			t.Fatalf("unavailable source allowed %q", label)
		}
	}
	if a.notice != "" {
		t.Fatalf("disabled action changed notice: %q", a.notice)
	}
}

func TestDeliveredFileActionsMenuKeepsTextFileSaveAs(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "report.txt"), []byte("report"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &desktop{}
	a.project.Path = root
	view := deliveredFileActionView(a, "report.txt")
	view.Frame()
	if err := view.RightClick("report.txt"); err != nil {
		t.Fatal(err)
	}
	if got := view.Menu(); !slices.Equal(got, []string{"在侧边栏打开", "在浮窗中打开", "在文件夹显示", "使用默认应用打开", "复制文件路径", "另存为…", "-", "添加到对话"}) {
		t.Fatalf("delivered text menu = %v", got)
	}
}
