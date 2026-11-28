package attachmentdrop

import "testing"

// browserFiles is the transfer of a drag that carries OS files.
func browserFiles(files ...File) DataTransfer {
	return DataTransfer{Types: []string{"Files"}, Files: files}
}

// appToken is the transfer of a drag that started inside the application.
func appToken(token string) DataTransfer {
	return DataTransfer{Types: []string{TokenType}, Token: token}
}

// dragEvent builds one event against a 1200x800 viewport.
func dragEvent(kind DragKind, transfer DataTransfer, target TargetKind, x, y float64) DragEvent {
	return DragEvent{
		Kind:           kind,
		Transfer:       transfer,
		Target:         target,
		X:              x,
		Y:              y,
		ViewportWidth:  1200,
		ViewportHeight: 800,
	}
}

func testFile(name string) File {
	return File{Name: name, MediaType: "application/pdf", Size: 3, ModifiedMS: 1}
}

// The official counter keeps the overlay up while a file drag moves across
// nested descendants (drop-events.ts:50-70): two enters need two leaves.
func TestEnterLeaveCountKeepsOverlayThroughNestedTargets(t *testing.T) {
	tracker := NewTracker()
	enter := dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 40, 40)
	if result := tracker.Handle(enter); !result.PreventDefault || !result.Active || tracker.Depth() != 1 {
		t.Fatalf("first enter = %+v, depth %d", result, tracker.Depth())
	}
	if result := tracker.Handle(enter); !result.Active || tracker.Depth() != 2 {
		t.Fatalf("nested enter = %+v, depth %d", result, tracker.Depth())
	}
	leave := dragEvent(DragLeave, browserFiles(testFile("a.pdf")), TargetDocument, 41, 42)
	if result := tracker.Handle(leave); !result.Active || tracker.Depth() != 1 {
		t.Fatalf("inner leave = %+v, depth %d", result, tracker.Depth())
	}
	if result := tracker.Handle(leave); result.Active || tracker.Depth() != 0 {
		t.Fatalf("outer leave = %+v, depth %d", result, tracker.Depth())
	}
}

// A dragleave of something that is not a file drag cannot decrement the counter:
// the official predicate rejects the transfer before touching it (drop-events.ts:39-45, 63-66).
func TestForeignDragLeaveDoesNotDisturbTheCount(t *testing.T) {
	tracker := NewTracker()
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 10, 10))
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 10, 10))
	text := DataTransfer{Types: []string{"text/plain"}}
	if result := tracker.Handle(dragEvent(DragLeave, text, TargetDocument, 10, 10)); !result.Active || tracker.Depth() != 2 {
		t.Fatalf("text leave changed the count: depth %d", tracker.Depth())
	}
	if result := tracker.Handle(dragEvent(DragEnter, DataTransfer{}, TargetDocument, 10, 10)); result.PreventDefault || tracker.Depth() != 2 {
		t.Fatalf("empty enter changed the count: %+v depth %d", result, tracker.Depth())
	}
	// A drop that carries no file drag is left to the browser and does not reset.
	if result := tracker.Handle(dragEvent(DragDrop, text, TargetDocument, 10, 10)); result.PreventDefault || len(result.Dropped) != 0 || !result.Active {
		t.Fatalf("text drop = %+v", result)
	}
}

// A dragleave that leaves the viewport over the document root resets the
// counter, because the browser can drop the matching leave (drop-events.ts:67-69).
func TestLeaveThroughTheViewportEdgeResets(t *testing.T) {
	tracker := NewTracker()
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 5, 5))
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 6, 6))
	// Inside the viewport the counter simply drops by one.
	if result := tracker.Handle(dragEvent(DragLeave, browserFiles(testFile("a.pdf")), TargetRoot, 10, 10)); !result.Active || tracker.Depth() != 1 {
		t.Fatalf("inner root leave = %+v, depth %d", result, tracker.Depth())
	}
	// Beyond the top-left corner over the root resets regardless of depth.
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 6, 6))
	if result := tracker.Handle(dragEvent(DragLeave, browserFiles(testFile("a.pdf")), TargetRoot, -1, 5)); result.Active || tracker.Depth() != 0 {
		t.Fatalf("edge leave = %+v, depth %d", result, tracker.Depth())
	}
	// The edge rule is the root's alone: the same coordinates elsewhere only
	// decrement the counter and keep the overlay while it is still nested.
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 7, 7))
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 7, 7))
	if result := tracker.Handle(dragEvent(DragLeave, browserFiles(testFile("a.pdf")), TargetDocument, 1200, 800)); !result.Active || tracker.Depth() != 1 {
		t.Fatalf("non-root edge leave = %+v, depth %d", result, tracker.Depth())
	}
}

// Drop forwards the batch in source order, marks the directory members, and
// clears the counter (drop-events.ts:71-81).
func TestDropForwardsFilesAndDirectoriesInSourceOrder(t *testing.T) {
	tracker := NewTracker()
	folder := File{Name: "project", Dir: true, Path: `C:\work\project`}
	note := File{Name: "notes.md", MediaType: "text/markdown", Size: 12}
	pdf := File{Name: "paper.pdf", MediaType: "application/pdf", Size: 9}
	transfer := DataTransfer{
		Types:       []string{"Files"},
		Files:       []File{folder, note, pdf},
		Directories: []File{folder, File{Name: "ghost", Dir: true}},
	}
	tracker.Handle(dragEvent(DragEnter, transfer, TargetDocument, 10, 10))
	tracker.Handle(dragEvent(DragEnter, transfer, TargetDocument, 10, 10))
	if result := tracker.Handle(dragEvent(DragOver, transfer, TargetDocument, 10, 10)); result.DropEffect != DropEffectCopy {
		t.Fatalf("drop effect = %q", result.DropEffect)
	}
	result := tracker.Handle(dragEvent(DragDrop, transfer, TargetDocument, 10, 10))
	if !result.PreventDefault || result.Active || tracker.Depth() != 0 {
		t.Fatalf("drop = %+v, depth %d", result, tracker.Depth())
	}
	if len(result.Dropped) != 3 || result.Dropped[0].Name != "project" || result.Dropped[2].Name != "paper.pdf" {
		t.Fatalf("dropped order = %+v", result.Dropped)
	}
	if len(result.Directories) != 1 || result.Directories[0].Name != "project" {
		t.Fatalf("directories = %+v", result.Directories)
	}
}

// While the view refuses drops, dragover reports none and drop forwards nothing;
// the overlay still shows the blocked state (drop-events.ts:57-62, 76-80).
func TestRefusedDropReportsNoneAndForwardsNothing(t *testing.T) {
	tracker := NewTracker()
	tracker.SetAcceptor(func() bool { return false })
	transfer := browserFiles(testFile("a.pdf"))
	if result := tracker.Handle(dragEvent(DragEnter, transfer, TargetDocument, 10, 10)); !result.Active {
		t.Fatal("blocked drag should still show the overlay")
	}
	if result := tracker.Handle(dragEvent(DragOver, transfer, TargetDocument, 10, 10)); result.DropEffect != DropEffectNone {
		t.Fatalf("drop effect = %q", result.DropEffect)
	}
	result := tracker.Handle(dragEvent(DragDrop, transfer, TargetDocument, 10, 10))
	if !result.PreventDefault || len(result.Dropped) != 0 || result.Active {
		t.Fatalf("blocked drop = %+v", result)
	}
}

// An application-local token drag resolves the original File only over a
// composer card and never shows the full-page overlay (drop-events.ts:41-43,
// 55, 77-78).
func TestApplicationTokenDragResolvesOnlyInsideTheComposer(t *testing.T) {
	original := testFile("original.pdf")
	tracker := NewTracker()
	tracker.SetApplicationFileReader(func(token string) (File, bool) {
		if token == "current" {
			return original, true
		}
		return File{}, false
	})
	transfer := appToken("current")
	if result := tracker.Handle(dragEvent(DragEnter, transfer, TargetDocument, 10, 10)); result.PreventDefault || result.Active {
		t.Fatalf("token enter outside the composer = %+v", result)
	}
	if result := tracker.Handle(dragEvent(DragDrop, transfer, TargetDocument, 10, 10)); result.PreventDefault || len(result.Dropped) != 0 {
		t.Fatalf("token drop outside the composer = %+v", result)
	}
	if result := tracker.Handle(dragEvent(DragEnter, transfer, TargetComposerCard, 10, 10)); !result.PreventDefault || result.Active {
		t.Fatalf("token enter inside the composer = %+v", result)
	}
	if result := tracker.Handle(dragEvent(DragOver, transfer, TargetComposerCard, 10, 10)); !result.PreventDefault || result.DropEffect != DropEffectCopy {
		t.Fatalf("token over = %+v", result)
	}
	result := tracker.Handle(dragEvent(DragDrop, transfer, TargetComposerCard, 10, 10))
	if len(result.Dropped) != 1 || result.Dropped[0].Name != original.Name {
		t.Fatalf("token drop = %+v", result)
	}
	// A foreign token belongs to another window: nothing is forwarded.
	if result := tracker.Handle(dragEvent(DragDrop, appToken("foreign"), TargetComposerCard, 10, 10)); !result.PreventDefault || len(result.Dropped) != 0 {
		t.Fatalf("foreign token drop = %+v", result)
	}
}

// Window dragend clears an aborted drag (drop-events.ts:86).
func TestDragEndClearsAnAbortedDrag(t *testing.T) {
	tracker := NewTracker()
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 10, 10))
	result := tracker.Handle(dragEvent(DragEnd, DataTransfer{}, TargetDocument, 0, 0))
	if result.PreventDefault || result.Active || tracker.Depth() != 0 {
		t.Fatalf("dragend = %+v, depth %d", result, tracker.Depth())
	}
}

// A host that can only report "files are over the page now" per frame drives the
// same overlay state through Observe.
func TestObserveDrivesOverlayForFramePollingHosts(t *testing.T) {
	tracker := NewTracker()
	if changed := tracker.Observe(true); !changed || !tracker.Active() || tracker.Depth() != 1 {
		t.Fatalf("observe present = %v, active %v, depth %d", changed, tracker.Active(), tracker.Depth())
	}
	if changed := tracker.Observe(true); changed {
		t.Fatal("repeated presence reported a change")
	}
	if changed := tracker.Observe(false); !changed || tracker.Active() || tracker.Depth() != 0 {
		t.Fatalf("observe absent = %v, active %v, depth %d", changed, tracker.Active(), tracker.Depth())
	}
	// A raw enter followed by an absent frame also clears the counter.
	tracker.Handle(dragEvent(DragEnter, browserFiles(testFile("a.pdf")), TargetDocument, 10, 10))
	tracker.Observe(false)
	if tracker.Active() || tracker.Depth() != 0 {
		t.Fatalf("observe absent after enter: active %v, depth %d", tracker.Active(), tracker.Depth())
	}
}
