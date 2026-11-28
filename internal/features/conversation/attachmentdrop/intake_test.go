package attachmentdrop

import (
	"errors"
	"testing"
)

// fakeHost is the two-method dependency the intake may rely on.
type fakeHost struct {
	accept    bool
	submitted []Batch
	err       error
}

func (h *fakeHost) CanAcceptDrop() bool { return h.accept }

func (h *fakeHost) SubmitBatch(batch Batch) error {
	if h.err != nil {
		return h.err
	}
	h.submitted = append(h.submitted, batch)
	return nil
}

// newTestIntake builds an intake whose uploads settle immediately.
func newTestIntake(t *testing.T, host *fakeHost, opts Options) *Intake {
	t.Helper()
	if opts.Submit == nil {
		opts.Submit = okSubmitter()
	}
	intake, err := NewIntake(host, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(intake.Queue().Wait)
	return intake
}

// A drop that passes validation enters the composer once and starts the uploads
// in source order (ui-conversation/src/client/apply.ts:498-538,
// service.ts:335-353).
func TestDropSubmitsTheBatchAndQueuesUploads(t *testing.T) {
	host := &fakeHost{accept: true}
	intake := newTestIntake(t, host, Options{})
	folder := File{Name: "project", Dir: true, Path: `/work/project`}
	pdf := plainFile("paper.pdf", 3)
	transfer := DataTransfer{Types: []string{"Files"}, Files: []File{folder, pdf}, Directories: []File{folder}}
	if result := intake.HandleDrag(dragEvent(DragEnter, transfer, TargetDocument, 10, 10)); !result.Active {
		t.Fatal("drop overlay did not activate")
	}
	result := intake.HandleDrag(dragEvent(DragDrop, transfer, TargetDocument, 10, 10))
	if !result.PreventDefault {
		t.Fatal("drop was not prevented")
	}
	if intake.Overlay().Active {
		t.Fatal("drop overlay stayed after the drop")
	}
	if len(host.submitted) != 1 {
		t.Fatalf("submitted = %+v", host.submitted)
	}
	batch := host.submitted[0]
	if len(batch.Files) != 2 || batch.Files[0].Name != "project" || batch.Files[1].Name != "paper.pdf" {
		t.Fatalf("batch files = %+v", batch.Files)
	}
	if len(batch.Directories) != 1 || batch.Directories[0].Name != "project" {
		t.Fatalf("batch directories = %+v", batch.Directories)
	}
	intake.Queue().Wait()
	uploads := intake.Queue().Uploads()
	if len(uploads) != 1 || uploads[0].File.Name != "paper.pdf" {
		t.Fatalf("uploads = %+v: a directory must not upload", uploads)
	}
	if _, ok := intake.Notice(); ok {
		t.Fatal("accepted drop left a refusal notice")
	}
}

// The intake pre-check refuses the batch before the Host sees it and announces
// the limit (InputBar.tsx:247-275).
func TestDropRefusedByPreflightShowsTheLimit(t *testing.T) {
	host := &fakeHost{accept: true}
	intake := newTestIntake(t, host, Options{})
	files := make([]File, 21)
	for i := range files {
		files[i] = imageFile("shot"+string(rune('a'+i))+".png", 1)
	}
	if intake.Add(files, nil) {
		t.Fatal("over-limit batch was accepted")
	}
	if len(host.submitted) != 0 {
		t.Fatalf("refused batch reached the host: %+v", host.submitted)
	}
	notice, ok := intake.Notice()
	if !ok || notice.Text != "一条消息最多添加 20 张图片" {
		t.Fatalf("notice = %+v, ok %v", notice, ok)
	}
	if notice.Sequence == 0 {
		t.Fatal("notice sequence was not assigned")
	}
	// A fresh refusal restarts the toast lifetime.
	intake.Add(files, nil)
	second, _ := intake.Notice()
	if second.Sequence <= notice.Sequence {
		t.Fatalf("sequence did not advance: %d then %d", notice.Sequence, second.Sequence)
	}
	intake.DismissNotice()
	if _, ok := intake.Notice(); ok {
		t.Fatal("dismissed notice is still present")
	}
}

// A per-file failure refuses the whole batch before submission.
func TestDropRefusedByPerFileValidationSkipsTheHost(t *testing.T) {
	host := &fakeHost{accept: true}
	limits := DefaultLimits()
	limits.MaxFileBytes = 4
	intake := newTestIntake(t, host, Options{Limits: limits})
	if intake.Add([]File{plainFile("ok.pdf", 4), plainFile("big.pdf", 5)}, nil) {
		t.Fatal("oversized file was accepted")
	}
	if len(host.submitted) != 0 {
		t.Fatalf("refused batch reached the host: %+v", host.submitted)
	}
	notice, _ := intake.Notice()
	if notice.Text != "单个文件不能超过 4B" {
		t.Fatalf("notice = %+v", notice)
	}
	if len(intake.Queue().Uploads()) != 0 {
		t.Fatal("refused batch reached the upload queue")
	}
}

// A composer that refuses the batch shows the blocked-drop copy
// (apply.ts:529-532).
func TestDropRefusedByHostShowsTheBlockedCopy(t *testing.T) {
	host := &fakeHost{accept: true, err: errors.New("already submitting")}
	intake := newTestIntake(t, host, Options{})
	if intake.Add([]File{plainFile("paper.pdf", 3)}, nil) {
		t.Fatal("host-refused batch was accepted")
	}
	notice, ok := intake.Notice()
	if !ok || notice.Text != "当前无法添加文件或图片" || notice.Key != KeyDropBlocked {
		t.Fatalf("notice = %+v, ok %v", notice, ok)
	}
	if len(intake.Queue().Uploads()) != 0 {
		t.Fatal("host-refused batch entered the upload queue")
	}
}

// The overlay names the invitation, the limits, and the blocked state
// (ComposerAttachments.tsx:56-61, labels.ts:40-50).
func TestOverlayReflectsAcceptanceAndLimits(t *testing.T) {
	host := &fakeHost{accept: true}
	intake := newTestIntake(t, host, Options{})
	if overlay := intake.Overlay(); overlay.Active || overlay.Disabled {
		t.Fatalf("idle overlay = %+v", overlay)
	}
	transfer := browserFiles(plainFile("paper.pdf", 3))
	intake.HandleDrag(dragEvent(DragEnter, transfer, TargetDocument, 10, 10))
	overlay := intake.Overlay()
	if !overlay.Active || overlay.Disabled {
		t.Fatalf("active overlay = %+v", overlay)
	}
	if overlay.Title != "文件或图片拖动到此处即可添加" || overlay.Desc != "图片限制：最多 20 张，每张 50MB" {
		t.Fatalf("overlay copy = %q / %q", overlay.Title, overlay.Desc)
	}
	host.accept = false
	overlay = intake.Overlay()
	if !overlay.Active || !overlay.Disabled || overlay.Desc != "" || overlay.Title != "当前无法添加文件或图片" {
		t.Fatalf("disabled overlay = %+v", overlay)
	}
	if result := intake.HandleDrag(dragEvent(DragDrop, transfer, TargetDocument, 10, 10)); len(result.Dropped) != 0 {
		t.Fatalf("refused drop = %+v", result)
	}
}

// The composer pre-check reads the drafts already in the rail
// (InputBar.tsx:256-271); Facts supplies that projection.
func TestPreflightSeesTheExistingRailThroughFacts(t *testing.T) {
	host := &fakeHost{accept: true}
	intake := newTestIntake(t, host, Options{
		Facts: Facts{Images: func() (int, int64) { return 20, 0 }},
	})
	if intake.Add([]File{imageFile("shot.png", 1)}, nil) {
		t.Fatal("batch above the rail limit was accepted")
	}
	notice, _ := intake.Notice()
	if notice.Text != "一条消息最多添加 20 张图片" {
		t.Fatalf("notice = %+v", notice)
	}
}

// A continuable child composer accepts images only (InputBar.tsx:251-255).
func TestContinuableComposerRefusesGenericFiles(t *testing.T) {
	host := &fakeHost{accept: true}
	intake := newTestIntake(t, host, Options{Facts: Facts{Continuable: func() bool { return true }}})
	if intake.Add([]File{plainFile("notes.md", 3)}, nil) {
		t.Fatal("generic file accepted in a continuable composer")
	}
	notice, _ := intake.Notice()
	if notice.Text != "仅支持 PNG、JPG、WebP、GIF 格式的图片" {
		t.Fatalf("notice = %+v", notice)
	}
	if !intake.Add([]File{imageFile("shot.png", 3)}, nil) {
		t.Fatal("image refused in a continuable composer")
	}
}

// A routed paste reaches the same validation path as a drop
// (file-intake.ts:74-76).
func TestPasteRoutesIntoTheIntake(t *testing.T) {
	host := &fakeHost{accept: true}
	intake := newTestIntake(t, host, Options{})
	intake.Paste().Register(&PasteTarget{
		ID: "main", Primary: true,
		Add: func(files, directories []File) { intake.Add(files, directories) },
	})
	result := intake.HandlePaste(PasteEvent{Clipboard: clipboardPayload(fileItem(plainFile("paper.pdf", 3)))})
	if !result.Handled || len(host.submitted) != 1 {
		t.Fatalf("paste result = %+v, submitted = %+v", result, host.submitted)
	}
	intake.Queue().Wait()
	if uploads := intake.Queue().Uploads(); len(uploads) != 1 || uploads[0].Status != StatusReady {
		t.Fatalf("uploads = %+v", uploads)
	}
}

// The intake refuses to exist without its two dependencies.
func TestNewIntakeRequiresHostAndSubmitter(t *testing.T) {
	if _, err := NewIntake(nil, Options{Submit: okSubmitter()}); !errors.Is(err, ErrNoHost) {
		t.Fatalf("nil host error = %v", err)
	}
	if _, err := NewIntake(&fakeHost{}, Options{}); !errors.Is(err, ErrNoSubmitter) {
		t.Fatalf("nil submitter error = %v", err)
	}
}

// The queue is bound to the intake's lifetime: cancelling Options.Context
// through the queue's context happens in the shell, so the intake exposes the
// queue for that shutdown.
func TestIntakeExposesTheQueue(t *testing.T) {
	intake := newTestIntake(t, &fakeHost{accept: true}, Options{})
	if intake.Queue() == nil || intake.Tracker() == nil || intake.Validator() == nil || intake.Paste() == nil {
		t.Fatal("intake dependency face is incomplete")
	}
	if intake.Validator().Limits().MaxImagesPerMessage != 20 {
		t.Fatalf("default limits not applied: %+v", intake.Validator().Limits())
	}
	if intake.Catalog().Text(KeyDropTitle, Params{}) == "" {
		t.Fatal("catalog missing")
	}
}
