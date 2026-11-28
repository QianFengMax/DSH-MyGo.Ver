//go:build windows

package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
)

func TestRightbarPersistenceFailedAtomicReplacementPreservesOriginal(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	state := rightbarPersistencePanel(filepath.Join(dir, "project"), "s")
	a.persistRightbarPanel(state)
	path := a.rightbarPersistencePath(state)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// An ordinary Windows reader denies replacement while holding its handle.
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	state.dock.SetMode(dockkit.ModeFullscreen)
	a.persistRightbarPanel(state)
	if a.storageError == "" || state.persistence.err == nil {
		t.Fatal("replacement failure was not visible")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("failed atomic replacement damaged original file")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatal("failed replacement leaked temporary file")
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	a.persistRightbarPanel(state)
	restarted := rightbarPersistenceDesktop(t, dir)
	restored := &rightbarPanelState{project: state.project, session: state.session}
	if !restarted.restoreRightbarPanel(restored) || restored.dock.Layout().Mode != dockkit.ModeFullscreen {
		t.Fatal("failed write could not recover after reader closed")
	}
}
