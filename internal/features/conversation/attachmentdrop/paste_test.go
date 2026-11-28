package attachmentdrop

import "testing"

// clipboardPayload builds the payload of one paste.
func clipboardPayload(items ...PasteItem) *Clipboard {
	return &Clipboard{Items: items}
}

// fileItem is one clipboard file item.
func fileItem(file File) PasteItem { return PasteItem{Kind: "file", File: &file} }

// clipboardFiles keeps clipboard order, skips non-file and unresolvable items,
// and reports the directory members (file-intake.ts:21-34).
func TestClipboardFilesKeepOrderAndReportDirectories(t *testing.T) {
	folder := File{Name: "project", Dir: true}
	shot := imageFile("shot.png", 1)
	clipboard := *clipboardPayload(
		PasteItem{Kind: "string"},
		PasteItem{Kind: "file"},
		PasteItem{Kind: "file", File: &folder, Directory: true},
		fileItem(shot),
	)
	files, directories := ClipboardFiles(clipboard)
	if len(files) != 2 || files[0].Name != "project" || files[1].Name != "shot.png" {
		t.Fatalf("files = %+v", files)
	}
	if len(directories) != 1 || directories[0].Name != "project" {
		t.Fatalf("directories = %+v", directories)
	}
}

// A paste addresses the composer that most recently held focus while it can
// accept files (file-intake.ts:52-56).
func TestPasteRoutesToTheFocusedComposer(t *testing.T) {
	router := NewPasteRouter()
	var mainFiles, sideFiles []File
	var sideDirectories []File
	unregisterMain := router.Register(&PasteTarget{
		ID: "main", Primary: true,
		Add: func(files, _ []File) { mainFiles = append(mainFiles, files...) },
	})
	defer unregisterMain()
	folder := File{Name: "project", Dir: true}
	router.Register(&PasteTarget{
		ID: "side",
		Add: func(files, directories []File) {
			sideFiles = append(sideFiles, files...)
			sideDirectories = append(sideDirectories, directories...)
		},
	})
	router.SetFocus("side")
	shot := imageFile("shot.png", 1)
	result := router.Handle(PasteEvent{Clipboard: clipboardPayload(
		PasteItem{Kind: "file", File: &folder, Directory: true},
		fileItem(shot),
	)})
	if !result.Handled || result.TargetID != "side" {
		t.Fatalf("result = %+v", result)
	}
	if len(sideFiles) != 2 || sideFiles[1].Name != "shot.png" || len(sideDirectories) != 1 {
		t.Fatalf("side files = %+v dirs %+v", sideFiles, sideDirectories)
	}
	if len(mainFiles) != 0 {
		t.Fatalf("main received %+v", mainFiles)
	}
}

// An unaddressed paste falls back to the main Conversation's composer
// (file-intake.ts:52-56).
func TestPasteFallsBackToTheMainComposer(t *testing.T) {
	router := NewPasteRouter()
	var got []File
	router.Register(&PasteTarget{ID: "side", Add: func(files, _ []File) { got = append(got, files...) }})
	router.Register(&PasteTarget{ID: "main", Primary: true, Add: func(files, _ []File) { got = append(got, files...) }})
	result := router.Handle(PasteEvent{Clipboard: clipboardPayload(fileItem(imageFile("shot.png", 1)))})
	if !result.Handled || result.TargetID != "main" || len(got) != 1 {
		t.Fatalf("result = %+v, files = %+v", result, got)
	}
}

// A focused composer that cannot accept files is skipped for the main composer,
// and a paste no composer can take stays with the browser
// (file-intake.ts:162-177).
func TestPasteSkipsRefusingComposers(t *testing.T) {
	router := NewPasteRouter()
	var mainFiles, sideFiles []File
	router.Register(&PasteTarget{ID: "main", Primary: true, Add: func(files, _ []File) { mainFiles = append(mainFiles, files...) }})
	router.Register(&PasteTarget{
		ID: "side", Accepts: func() bool { return false },
		Add: func(files, _ []File) { sideFiles = append(sideFiles, files...) },
	})
	router.SetFocus("side")
	if result := router.Handle(PasteEvent{Clipboard: clipboardPayload(fileItem(imageFile("shot.png", 1)))}); result.TargetID != "main" {
		t.Fatalf("result = %+v", result)
	}
	router.SetFocus("")
	router.Register(&PasteTarget{ID: "refusing-main", Primary: true, Accepts: func() bool { return false }, Add: func([]File, []File) {}})
	// The first main composer still accepts, so the paste still lands.
	if result := router.Handle(PasteEvent{Clipboard: clipboardPayload(fileItem(imageFile("shot.png", 1)))}); !result.Handled {
		t.Fatal("paste with an accepting main composer was not handled")
	}
	router = NewPasteRouter()
	var empty []File
	router.Register(&PasteTarget{ID: "only", Primary: true, Accepts: func() bool { return false }, Add: func(files, _ []File) { empty = append(empty, files...) }})
	if result := router.Handle(PasteEvent{Clipboard: clipboardPayload(fileItem(imageFile("shot.png", 1)))}); result.Handled || len(empty) != 0 {
		t.Fatalf("refusing-only route = %+v, files = %+v", result, empty)
	}
	if len(sideFiles) != 0 || len(mainFiles) != 2 {
		t.Fatalf("routing leaked: main %+v side %+v", mainFiles, sideFiles)
	}
}

// The route leaves a paste alone when an editor or an earlier handler consumed
// it, when the payload carries no file, or when the origin control is editable
// (file-intake.ts:65-77, 98-120).
func TestPasteLeavesConsumedEditableAndEmptyPastes(t *testing.T) {
	router := NewPasteRouter()
	called := 0
	router.Register(&PasteTarget{ID: "main", Primary: true, Add: func([]File, []File) { called++ }})
	shot := clipboardPayload(fileItem(imageFile("shot.png", 1)))
	cases := map[string]PasteEvent{
		"default prevented": {Prevented: true, Clipboard: shot},
		"editable origin":   {OriginEditable: true, Clipboard: shot},
		"no clipboard":      {},
		"no file items":     {Clipboard: clipboardPayload(PasteItem{Kind: "string"})},
		"unresolvable file": {Clipboard: clipboardPayload(PasteItem{Kind: "file"})},
	}
	for name, event := range cases {
		if result := router.Handle(event); result.Handled {
			t.Errorf("%s: handled", name)
		}
	}
	if called != 0 {
		t.Fatalf("target called %d times", called)
	}
}

// A hidden, inert, or modal-covered composer is never addressed
// (file-intake.ts:46-51, 122-160).
func TestPasteSkipsUnaddressableComposers(t *testing.T) {
	router := NewPasteRouter()
	var mainFiles, sideFiles []File
	router.Register(&PasteTarget{ID: "main", Primary: true, Add: func(files, _ []File) { mainFiles = append(mainFiles, files...) }})
	router.Register(&PasteTarget{
		ID: "side", Focused: true,
		Addressable: func() bool { return false },
		Add:         func(files, _ []File) { sideFiles = append(sideFiles, files...) },
	})
	shot := clipboardPayload(fileItem(imageFile("shot.png", 1)))
	if result := router.Handle(PasteEvent{Clipboard: shot}); result.TargetID != "main" {
		t.Fatalf("hidden side composer = %+v", result)
	}
	router2 := NewPasteRouter()
	var hiddenFiles []File
	router2.Register(&PasteTarget{
		ID: "main", Primary: true,
		Addressable: func() bool { return false },
		Add:         func(files, _ []File) { hiddenFiles = append(hiddenFiles, files...) },
	})
	if result := router2.Handle(PasteEvent{Clipboard: shot}); result.Handled || len(hiddenFiles) != 0 {
		t.Fatalf("unaddressable main = %+v", result)
	}
	if len(mainFiles) != 1 || len(sideFiles) != 0 {
		t.Fatalf("first route: main %+v side %+v", mainFiles, sideFiles)
	}
}

// Registration adopts a composer that already holds focus, and the disposer is
// idempotent (file-intake.ts:76-97).
func TestPasteRegistrationAdoptsFocusAndDisposes(t *testing.T) {
	router := NewPasteRouter()
	var mainFiles, sideFiles []File
	mainLeave := router.Register(&PasteTarget{ID: "main", Primary: true, Add: func(files, _ []File) { mainFiles = append(mainFiles, files...) }})
	sideLeave := router.Register(&PasteTarget{ID: "side", Focused: true, Add: func(files, _ []File) { sideFiles = append(sideFiles, files...) }})
	shot := clipboardPayload(fileItem(imageFile("shot.png", 1)))
	if result := router.Handle(PasteEvent{Clipboard: shot}); result.TargetID != "side" {
		t.Fatalf("adopted focus = %+v", result)
	}
	sideLeave()
	sideLeave()
	if result := router.Handle(PasteEvent{Clipboard: shot}); result.TargetID != "main" {
		t.Fatalf("after disposal = %+v", result)
	}
	mainLeave()
	if result := router.Handle(PasteEvent{Clipboard: shot}); result.Handled {
		t.Fatalf("after every disposal = %+v", result)
	}
	if len(mainFiles) != 1 || len(sideFiles) != 1 {
		t.Fatalf("main %+v side %+v", mainFiles, sideFiles)
	}
}

// Focus landing outside every composer card clears the address (file-intake.ts:59-64).
func TestPasteFocusClearedBySetFocus(t *testing.T) {
	router := NewPasteRouter()
	var sideFiles []File
	router.Register(&PasteTarget{ID: "main", Primary: true, Add: func([]File, []File) {}})
	router.Register(&PasteTarget{ID: "side", Add: func(files, _ []File) { sideFiles = append(sideFiles, files...) }})
	router.SetFocus("side")
	router.SetFocus("")
	shot := clipboardPayload(fileItem(imageFile("shot.png", 1)))
	if result := router.Handle(PasteEvent{Clipboard: shot}); result.TargetID != "main" {
		t.Fatalf("result = %+v", result)
	}
	if len(sideFiles) != 0 {
		t.Fatalf("side received %+v", sideFiles)
	}
}
