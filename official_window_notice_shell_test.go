package main

import (
	"os"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBackgroundNoticeEscapeDoesNotReachRunningConversation(t *testing.T) {
	resetWindowChromeForNoticeTest(t)
	a := rightbarFixture(t)
	a.running = map[string]bool{a.sessionID: true}
	dir := t.TempDir()
	if !shellWindow.beginBackgroundNotice(dir) {
		t.Fatal("could not open notice")
	}
	before := a.stopEscape
	view := ui.NewTester(a.view, 1280, 820)
	view.SetLocale("zh-CN")
	view.Frame()
	view.KeyAt(0, ui.KeyEscape)
	view.Frame()
	if open, _ := shellWindow.backgroundNotice(); open {
		t.Fatalf("Escape did not dismiss the modal: %v", view.Texts())
	}
	if !a.running[a.sessionID] || !reflect.DeepEqual(before, a.stopEscape) {
		t.Fatal("modal Escape reached the running conversation's stop shortcut")
	}
	if _, err := os.Stat(backgroundCloseMarker(dir)); !os.IsNotExist(err) {
		t.Fatalf("cancelling the notice wrote its acknowledgement: %v", err)
	}
}
