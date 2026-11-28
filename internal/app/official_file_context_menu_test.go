package app

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

const nativeFileContextDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/context-menu", "entry": "logic.js", "root": "r0"},
	"components": {"c0": {"render": "r0", "hooks": []}},
	"nodes": {"r0": {"kind": "text", "value": "context-menu-body"}},
	"slots": [{"name": "contextMenu.content", "component": "c0", "title": "Context", "key": "fixture.context"}]
}`

func TestNativeFileContextMenuRendersPluginContent(t *testing.T) {
	ir, err := nativeplugin.ParseIR([]byte(nativeFileContextDocument))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	runtime, err := nativeplugin.New(ir, []byte(`(function () { globalThis.__np = {}; })();`), nativeplugin.Options{})
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	dispose := runtime.RegisterSlots()
	t.Cleanup(dispose)
	t.Cleanup(func() { _ = runtime.Close() })
	a := &desktop{fileContextOpen: true, fileContextPath: "notes.txt"}
	view := ui.NewTester(func(c *ui.Context) {
		anchor := ui.ButtonBase(c).Width(120).Height(32).Padding(0, 8).Label("Anchor")
		anchor.Children(func() { ui.Text(c, "Anchor").FontSize(13) })
		a.nativeFileContextMenu(c, anchor, "notes.txt")
	}, 480, 320)
	view.SetLocale("zh-CN")
	if err := view.Click("Anchor"); err != nil {
		t.Fatalf("open context menu: %v", err)
	}
	view.Frame()
	if !view.HasText("context-menu-body") {
		t.Fatalf("context menu = %v", view.Texts())
	}
}

func TestNativeFileMenuDispatchesPluginFileImageAndDirectoryTargets(t *testing.T) {
	for _, kind := range []string{"file", "image", "directory"} {
		t.Run(kind, func(t *testing.T) {
			ir, err := nativeplugin.ParseIR([]byte(nativeFileContextDocument))
			if err != nil {
				t.Fatal(err)
			}
			var ran string
			logic := []byte(`globalThis.__np={apply:function(ctx){['file','image','directory'].forEach(function(kind){ctx.contextMenus.register({id:'plugin-'+kind,target:kind,resolve:function(target,signal){signal.throwIfAborted();return [{id:'run',label:'Plugin '+kind,run:async function(){ctx.log(kind+':'+target.sessionId+':'+target.path)}}]}})})}}`)
			runtime, err := nativeplugin.New(ir, logic, nativeplugin.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer runtime.Close()
			a := &desktop{sessionID: "captured-session"}
			a.nativePlugins.Runtimes = []*nativeplugin.Runtime{runtime}
			source := fileActionSource{Path: "chosen.txt", DirectoryTarget: kind == "directory", ImageTarget: kind == "image"}
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(workbenchTheme)
				c.SetMenuPresentation(ui.PopoverMenus)
				element := ui.ButtonBase(c).Width(180).Height(32).Label("File target")
				element.Children(func() { ui.Text(c, "File target") })
				a.mountFileActionMenu(c, element, source)
			}, 500, 240)
			view.Frame()
			if err := view.RightClick("File target"); err != nil {
				t.Fatal(err)
			}
			expected := "Plugin " + kind
			found := false
			for _, row := range view.Menu() {
				if row == expected {
					found = true
				}
			}
			if !found {
				t.Fatalf("plugin business action absent from %s menu: %v problems=%v", kind, view.Menu(), runtime.Problems())
			}
			if dir := os.Getenv("DSH_COMMAND_MENU_EVIDENCE"); dir != "" {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				image, err := os.Create(filepath.Join(dir, "native-plugin-"+kind+".png"))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(image, view.Image())
				closeErr := image.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
			}
			a.sessionID = "changed-session"
			if err := view.ChooseMenuItem(expected); err != nil {
				t.Fatal(err)
			}
			for _, problem := range runtime.Problems() {
				if problem.Code == "plugin_log" {
					ran = problem.Message
				}
			}
			if !strings.HasPrefix(ran, kind+":captured-session:") {
				t.Fatalf("plugin action used wrong target: %q problems=%v", ran, runtime.Problems())
			}
		})
	}
}
