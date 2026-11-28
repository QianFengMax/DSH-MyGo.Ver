package nativeplugin

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCompiledSlotExplicitEntriesKeepDataActionsAndDisposers(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	command := exec.Command("node", filepath.Join(root, "tools", "native-plugin-compiler", "dist", "cli.js"), "compile", filepath.Join(root, "tests", "native-plugin", "fixtures", "slot-explicit-entry-identity"), "-o", output, "--apply-effects", "fail")
	command.Env = append(os.Environ(), "NODE_PATH="+filepath.Join(root, "tools", "native-plugin-compiler", "node_modules"))
	if log, err := command.CombinedOutput(); err != nil {
		t.Fatalf("formal compiler: %v: %s", err, log)
	}
	runtime, err := LoadDir(output, Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	unpublish := runtime.RegisterSlots()
	t.Cleanup(unpublish)
	entries := ownSlotContributions(runtime.Slots(), "shell.overlay")
	if len(entries) != 2 || entries[0].Component != entries[1].Component || entries[0].ID != "left" || entries[1].ID != "right" {
		t.Fatalf("two explicit entries of the same compiled component folded: %+v", entries)
	}
	if len(registeredSlotContents("shell.overlay")) != 2 {
		t.Fatalf("publication folded distinct explicit entries: %+v", registeredSlotContents("shell.overlay"))
	}
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() { runtime.RenderSlot(c, "shell.identity.host", nil) })
	}, 600, 360)
	if !view.HasText("left:0") || !view.HasText("right:0") {
		t.Fatalf("separate entry data did not render: %v", view.Texts())
	}
	dir := filepath.Join("..", "..", "..", ".cache", "slot-entry-identity-audit")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	saveImage := func(name string) {
		image, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(image, view.Image()); err != nil {
			image.Close()
			t.Fatal(err)
		}
		if err := image.Close(); err != nil {
			t.Fatal(err)
		}
	}
	saveImage("before-click.png")
	clickStoreCounter(t, view, "Increment left")
	view.Frame()
	if !view.HasText("left:1") || !view.HasText("right:0") {
		t.Fatalf("left callback changed another entry or was lost: %v", view.Texts())
	}
	clickStoreCounter(t, view, "Increment right")
	view.Frame()
	if !view.HasText("left:1") || !view.HasText("right:1") {
		t.Fatalf("right callback changed another entry or was lost: %v", view.Texts())
	}
	// Live registrations use the exact production entrypoint ctx.slots.register
	// calls. Both real compiled rows stay seated while either occurrence retires.
	live := func(id string, source SlotContribution) func() {
		declaration := SlotDecl{Name: source.Name, Component: source.Component, ID: id}
		dispose, err := runtime.seatLive(declaration, SlotOption{Name: source.Name, Component: source.Component, ID: id, HasID: true, Store: source.Store})
		if err != nil {
			t.Fatalf("live distinct entry %s: %v", id, err)
		}
		t.Cleanup(dispose)
		return dispose
	}
	first := live("live-left", entries[0])
	second := live("live-right", entries[1])
	if len(ownSlotContributions(runtime.Slots(), "shell.overlay")) != 4 || len(registeredSlotContents("shell.overlay")) != 4 {
		t.Fatalf("live entries folded: %+v", runtime.Slots())
	}
	first()
	first()
	seen := map[string]bool{}
	for _, entry := range ownSlotContributions(runtime.Slots(), "shell.overlay") {
		seen[entry.ID] = true
	}
	if len(registeredSlotContents("shell.overlay")) != 3 || len(seen) != 3 || seen["live-left"] || !seen["live-right"] || !seen["left"] || !seen["right"] {
		t.Fatalf("one disposer removed another occurrence: %v", seen)
	}
	second()
	view.Frame()
	if len(ownSlotContributions(runtime.Slots(), "shell.overlay")) != 2 || len(registeredSlotContents("shell.overlay")) != 2 || !view.HasText("left:1") || !view.HasText("right:1") {
		t.Fatalf("disposal damaged compiled entries: %+v texts=%v", runtime.Slots(), view.Texts())
	}
	saveImage("compiled-consumer.png")
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("entry consumer diagnostics: %+v", problems)
	}
}
