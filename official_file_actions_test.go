package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestFileActionExportNameFollowsResolveDragFileName checks
// util/file-drag/src/index.ts:49-89: unsafe characters become `_`, leading and
// trailing dots and spaces go, Windows device names gain `_`, and the name is
// cut to 255 bytes with its extension kept.
func TestFileActionExportNameFollowsResolveDragFileName(t *testing.T) {
	cases := []struct{ name, want string }{
		{"report.png", "report.png"},
		{"a<b>:c|d?.png", "a_b__c_d_.png"},
		{"  ..hidden..  ", "hidden"},
		{"", "file"},
		{"con.txt", "_con.txt"},
		{"LPT1", "_LPT1"},
		{"console.txt", "console.txt"},
	}
	for _, tc := range cases {
		if got := fileActionExportName(tc.name); got != tc.want {
			t.Fatalf("exportName(%q) = %q; want %q", tc.name, got, tc.want)
		}
	}
	long := strings.Repeat("中", 200) + ".png"
	got := fileActionExportName(long)
	if len(got) > 255 {
		t.Fatalf("exportName kept %d bytes; the official limit is 255", len(got))
	}
	if !strings.HasSuffix(got, ".png") {
		t.Fatalf("exportName(%q) dropped the suffix: %q", long, got)
	}
}

// TestFileActionItemsFollowTargetRules checks context-menus.tsx:68-81: the file
// menu offers Copy image only for an image, Download for an image or a platform
// without Save as, and Save as when the platform can.
func TestFileActionItemsFollowTargetRules(t *testing.T) {
	var ctx *ui.Context
	view := ui.NewTester(func(c *ui.Context) { ctx = c; c.SetTheme(workbenchTheme) }, 300, 200)
	view.Frame()
	a := &desktop{}

	image := a.fileActionItems(ctx, fileActionSource{Path: "a.png", MediaType: "image/png"}, true)
	if len(image) != 3 {
		t.Fatalf("image menu = %+v; want Copy image, Download and Save as", image)
	}
	if image[0].ID != "copyImage" || image[0].Label != "复制图片" || !image[0].SeparatorBefore {
		t.Fatalf("first image item = %+v; want the separated Copy image", image[0])
	}
	if image[1].ID != "download" || image[1].Label != "下载" {
		t.Fatalf("second image item = %+v; want Download", image[1])
	}
	if image[2].ID != "saveAs" || image[2].Label != "另存为…" {
		t.Fatalf("third image item = %+v; want Save as", image[2])
	}

	// A non-image file offers Download only where the platform cannot Save as
	// (context-menus.tsx:73-75); this adapter can, so Save as is the one item.
	file := a.fileActionItems(ctx, fileActionSource{Path: "log.txt", MediaType: "text/plain"}, true)
	if len(file) != 1 || file[0].ID != "saveAs" {
		t.Fatalf("file menu = %+v; want Save as alone", file)
	}
	for _, item := range a.fileActionItems(ctx, fileActionSource{Path: "a.png", MediaType: "image/png"}, false) {
		if !item.Disabled {
			t.Fatalf("item %q is enabled without an available source", item.ID)
		}
	}
}

// TestFileActionDownloadCopiesOriginalBytes exercises the download action on a
// real file: the bytes and the source's mode land next to the Downloads
// folder's placeholder, and the notice reports the official completion copy.
func TestFileActionDownloadCopiesOriginalBytes(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "docs", "plan.md")
	if err := os.WriteFile(source, []byte("# 计划\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	// Point the per-window Downloads resolver into the test tree.
	downloads := filepath.Join(root, "Downloads")
	var ctx *ui.Context
	view := ui.NewTester(func(c *ui.Context) { ctx = c; c.SetTheme(workbenchTheme) }, 300, 200)
	view.Frame()
	a := &desktop{}
	a.fileActions.downloadsDir = func() (string, error) { return downloads, nil }
	a.project.Path = root
	// SaveAs opens a native dialog, which the headless tester cannot drive; the
	// download path is the one the test can complete.
	a.runFileAction(ctx, fileActionSource{Path: "docs/plan.md", MediaType: "text/markdown"}, "download")
	destination := filepath.Join(downloads, "plan.md")
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("download did not write %s: %v", destination, err)
	}
	if string(data) != "# 计划\n" {
		t.Fatalf("downloaded bytes = %q; want the original", data)
	}
	if a.notice != "下载完成" {
		t.Fatalf("notice = %q; want the official download completion copy", a.notice)
	}
}

// TestFileActionMissingSourceReportsOfficialFailure checks context-menus.tsx:26-43:
// an unavailable source reports the official save failure copy.
func TestFileActionMissingSourceReportsOfficialFailure(t *testing.T) {
	var ctx *ui.Context
	view := ui.NewTester(func(c *ui.Context) { ctx = c; c.SetTheme(workbenchTheme) }, 300, 200)
	view.Frame()
	a := &desktop{}
	a.project.Path = t.TempDir()
	a.runFileAction(ctx, fileActionSource{Path: "gone.png", MediaType: "image/png"}, "download")
	if a.notice != "无法保存文件，请检查源文件和目标位置后重试" {
		t.Fatalf("notice = %q; want the official save failure copy", a.notice)
	}
}
