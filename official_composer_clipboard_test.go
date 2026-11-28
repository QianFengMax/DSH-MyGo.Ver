package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func composerClipboardTestPNG(t *testing.T) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, 7, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 7; x++ {
			picture.Set(x, y, color.NRGBA{R: uint8(x * 31), G: uint8(y * 47), B: 113, A: 255})
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, picture); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

// Only clipboard input and scheduling are deterministic here; upload itself is
// the production path and reports its real unavailable-runtime failure.
func composerClipboardFixture(t *testing.T, data []byte) {
	t.Helper()
	oldFiles, oldImage, oldRun := composerClipboardFiles, composerClipboardImage, composerRunUpload
	t.Cleanup(func() { composerClipboardFiles, composerClipboardImage, composerRunUpload = oldFiles, oldImage, oldRun })
	composerClipboardFiles = func() ([]string, error) { return nil, nil }
	composerClipboardImage = func() []byte { return data }
	composerRunUpload = func(run func()) { run() }
}

func TestComposerClipboardEmptyAndCorruptKeepDraft(t *testing.T) {
	composerClipboardFixture(t, nil)
	a := &desktop{sessionID: "clipboard", draft: "保留草稿"}
	if a.pasteComposerFiles(nil) || a.addComposerClipboardImage(nil, []byte("corrupt PNG")) {
		t.Fatal("empty/corrupt clipboard was taken")
	}
	if a.draft != "保留草稿" || len(a.composerAttachmentList()) != 0 {
		t.Fatalf("empty/corrupt clipboard changed draft: %q %+v", a.draft, a.composerAttachmentList())
	}
	if a.notice == "" {
		t.Fatal("corrupt image had no visible failure")
	}
}

func TestComposerClipboardRepeatedPastesSnapshotBytesAndKeepFailedDraft(t *testing.T) {
	data := composerClipboardTestPNG(t)
	composerClipboardFixture(t, data)
	a := &desktop{sessionID: "clipboard", draft: "保留正文"}
	for i := 0; i < 2; i++ {
		if !a.pasteComposerFiles(nil) {
			t.Fatal("image paste not accepted")
		}
	}
	items := a.composerAttachmentList()
	if len(items) != 2 || items[0] == items[1] {
		t.Fatalf("repeated paste lost an occurrence: %+v", items)
	}
	for _, item := range items {
		if item.Name != "image.png" || item.MediaType != "image/png" || item.Size != int64(len(data)) || !bytes.Equal(item.ClipboardData, data) || item.preview == nil {
			t.Fatalf("image metadata/content changed: %+v", item)
		}
		if item.Err == "" || item.Uploading || item.ReceiptID != "" {
			t.Fatalf("unavailable runtime was not a failed card: %+v", item)
		}
	}
	data[0] = 0
	if items[0].ClipboardData[0] == 0 || items[1].ClipboardData[0] == 0 {
		t.Fatal("clipboard changed the staged snapshots")
	}
	if a.draft != "保留正文" || !a.composerUploadsPending() || len(a.readyComposerReceipts()) != 0 {
		t.Fatal("failed upload corrupted the draft or enabled send")
	}
}

func TestComposerClipboardRemoveAndClearIgnoreLateUpload(t *testing.T) {
	composerClipboardFixture(t, composerClipboardTestPNG(t))
	var queued []func()
	composerRunUpload = func(run func()) { queued = append(queued, run) }
	a := &desktop{sessionID: "clipboard", draft: "保留正文"}
	a.pasteComposerFiles(nil)
	first := a.composerAttachmentList()[0]
	view := ui.NewTester(func(c *ui.Context) {
		if list := a.composerAttachmentList(); len(list) > 0 {
			a.composerAttachmentCard(c, list[0], a.composerAttachmentCat(c))
		}
	}, 320, 100)
	view.Frame()
	if err := view.Click("移除附件"); err != nil {
		t.Fatalf("pending upload cannot be removed from its card: %v", err)
	}
	view.Frame()
	if len(a.composerAttachmentList()) != 0 {
		t.Fatal("pending upload remove control left the draft attachment")
	}
	a.pasteComposerFiles(nil)
	second := a.composerAttachmentList()[0]
	a.clearComposerAttachments(a.sessionID)
	a.sessionID = "other"
	for _, run := range queued {
		run()
	}
	if a.draft != "保留正文" || len(a.composerFiles) != 0 || first.Err != "" || second.Err != "" || first.ReceiptID != "" || second.ReceiptID != "" {
		t.Fatalf("late upload changed a removed draft: %q %+v %+v", a.draft, first, second)
	}
}

func TestComposerClipboardWindowPastePreservesOtherEditorsAndModalScopes(t *testing.T) {
	composerClipboardFixture(t, composerClipboardTestPNG(t))
	a := &desktop{sessionID: "clipboard", draft: "保留正文"}
	other := ""
	view := ui.NewTester(func(c *ui.Context) {
		a.installOfficialShortcuts(c)
		ui.Column(c).Fill().Children(func() {
			ui.TextInput(c, &other).Label("other editor")
			ui.Button(c, "outside composer").OnClick(func() {})
		})
	}, 800, 400)
	view.Frame()
	if err := view.Click("other editor"); err != nil {
		t.Fatal(err)
	}
	view.SetClipboardData(transfer.TextData("普通粘贴"))
	view.Key(ui.Cmd, ui.KeyV)
	view.Frame()
	if other != "普通粘贴" || a.draft != "保留正文" || len(a.composerAttachmentList()) != 0 {
		t.Fatalf("window stole an editor paste: other=%q draft=%q attachments=%d", other, a.draft, len(a.composerAttachmentList()))
	}
	if err := view.Click("outside composer"); err != nil {
		t.Fatal(err)
	}
	view.Key(ui.Cmd, ui.KeyV)
	view.Frame()
	if len(a.composerAttachmentList()) != 1 || a.draft != "保留正文" {
		t.Fatal("outside paste did not reach exactly one composer")
	}
	a.panel = "settings"
	view.Key(ui.Cmd, ui.KeyV)
	view.Frame()
	if len(a.composerAttachmentList()) != 1 {
		t.Fatal("hidden composer took a paste behind settings")
	}
	a.panel = ""
	a.moreMenuOpen = true
	view.Key(ui.Cmd, ui.KeyV)
	view.Frame()
	if len(a.composerAttachmentList()) != 1 {
		t.Fatal("composer took a paste behind a menu")
	}
}

func TestComposerClipboardImageRoundTripOnInstalledSDK(t *testing.T) {
	for _, viaSession := range []bool{false, true} {
		name := "legacy-send"
		if viaSession {
			name = "session-prompt"
		}
		t.Run(name, func(t *testing.T) { composerClipboardRoundTripOnInstalledSDK(t, viaSession) })
	}
}

func composerClipboardRoundTripOnInstalledSDK(t *testing.T, viaSession bool) {
	cwd := t.TempDir()
	client, ctx := hostServicesClient(t, false, cwd)
	session, err := client.Create(ctx, cwd)
	if err != nil {
		t.Fatal(err)
	}
	data := composerClipboardTestPNG(t)
	composerClipboardFixture(t, data)
	var queued []func()
	composerRunUpload = func(run func()) { queued = append(queued, run) }
	a := &desktop{sessionID: session.ID, client: client, ctx: ctx, draft: "clipboard PNG roundtrip"}
	a.project.Path = cwd
	a.pasteComposerFiles(nil)
	a.pasteComposerFiles(nil)
	// A workspace switch after paste must not redirect the queued upload.
	a.client = nil
	for _, run := range queued {
		run()
	}
	a.client = client
	receipts := a.readyComposerReceipts()
	if len(receipts) != 2 || receipts[0] == receipts[1] || a.composerUploadsPending() {
		t.Fatalf("real image uploads did not independently stage: %+v", a.composerAttachmentList())
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := uploadComposerClipboardImage(canceled, client, session.ID, data, "image/png", "image.png"); err == nil {
		t.Fatal("canceled upload succeeded")
	}
	if _, err := uploadComposerClipboardImage(ctx, client, "missing-session", data, "image/png", "image.png"); err == nil {
		t.Fatal("unknown-session upload succeeded")
	}
	fileBytes := []byte("clipboard generic file exact bytes\r\n")
	filePath := filepath.Join(cwd, "clipboard-file.bin")
	if err := os.WriteFile(filePath, fileBytes, 0600); err != nil {
		t.Fatal(err)
	}
	fileRaw, err := client.Call(ctx, "fileUploads", "upload", session.ID, base64.StdEncoding.EncodeToString(fileBytes), filepath.Base(filePath))
	if err != nil {
		t.Fatal(err)
	}
	var uploadedFile composerUpload
	if err := json.Unmarshal(fileRaw, &uploadedFile); err != nil {
		t.Fatal(err)
	}
	if uploadedFile.ReceiptID == "" {
		t.Fatal("real generic file upload omitted receipt")
	}
	receipts = append(receipts, uploadedFile.ReceiptID)
	// A rejected mixed prompt must release temporary image bindings so exactly
	// these original image and generic-file receipts can be retried.
	send := func(ids []string) error {
		if !viaSession {
			return client.SendWithAttachments(ctx, session.ID, a.draft, "queue", ids)
		}
		content := []any{map[string]any{"type": "text", "text": a.draft}}
		for _, id := range ids {
			content = append(content, map[string]any{"type": "file", "receiptId": id})
		}
		_, err := client.SessionCall(ctx, session.ID, "prompt", []any{content, "queue"})
		return err
	}
	badReceipts := append(append([]string(nil), receipts...), "missing-upload-receipt")
	if err := send(badReceipts); err == nil {
		t.Fatal("invalid receipt prompt succeeded")
	}
	if a.draft != "clipboard PNG roundtrip" || len(a.readyComposerReceipts()) != 2 {
		t.Fatal("failed prompt changed the local draft")
	}
	if err := send(receipts); err != nil {
		t.Fatalf("submit real image receipts: %v", err)
	}
	// Admission precedes durable inbox consumption; wait for the actual turn
	// settlement before reading history, rather than asserting a racing snapshot.
	settled := false
	for !settled {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case event, ok := <-client.Events():
			if !ok {
				t.Fatal("Host event stream closed before clipboard submission settled")
			}
			if event.SessionID != session.ID {
				continue
			}
			if event.Type == "turn/end" {
				t.Logf("clipboard submission event %s: %s", event.Type, event.Raw)
			}
			settled = event.Type == "turn/end"
		}
	}
	opened, err := client.Open(ctx, cwd, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	var refs []map[string]any
	var collect func(any)
	collect = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			if v["mediaType"] == "image/png" && v["attachmentId"] != nil {
				refs = append(refs, v)
				return
			}
			for _, child := range v {
				collect(child)
			}
		case []any:
			for _, child := range v {
				collect(child)
			}
		}
	}
	for _, message := range opened.Messages {
		if message.Role != "user" {
			continue
		}
		var raw map[string]any
		if err := json.Unmarshal(message.Raw, &raw); err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(raw)
		t.Logf("durable user image event: %s", encoded)
		content := raw["data"].(map[string]any)["content"].([]any)
		images, files, texts := 0, 0, 0
		for _, value := range content {
			part := value.(map[string]any)
			switch part["type"] {
			case "text":
				if part["text"] != a.draft {
					t.Fatalf("durable prompt text changed: %+v", part)
				}
				texts++
			case "image":
				images++
			case "file":
				ref := part["attachment"].(map[string]any)
				if ref["name"] != "clipboard-file.bin" || ref["bytes"] != float64(len(fileBytes)) || ref["attachmentId"] == nil {
					t.Fatalf("generic file receipt was nested or metadata changed: %+v", ref)
				}
				paths := raw["nativeAttachmentPaths"].(map[string]any)
				storedPath, ok := paths[ref["attachmentId"].(string)+"/clipboard-file.bin"].(string)
				if !ok {
					t.Fatal("generic file lost its real local host path")
				}
				storedBytes, err := os.ReadFile(storedPath)
				if err != nil || !bytes.Equal(storedBytes, fileBytes) {
					t.Fatalf("generic file bytes changed: %v", err)
				}
				files++
			}
		}
		if texts != 1 || images != 2 || files != 1 {
			t.Fatalf("mixed string/file/image prompt changed: texts=%d images=%d files=%d", texts, images, files)
		}
		collect(raw)
	}
	if len(refs) != 2 {
		t.Fatalf("accepted clipboard images not present twice in durable user history: %+v", opened.Messages)
	}
	wantPicture, _ := png.Decode(bytes.NewReader(data))
	for _, ref := range refs {
		if ref["name"] != "image.png" || ref["width"] != float64(7) || ref["height"] != float64(5) {
			t.Fatalf("stored image metadata changed: %+v", ref)
		}
		stored, err := client.SessionCall(ctx, session.ID, "readAttachment", []any{ref})
		if err != nil {
			t.Fatal(err)
		}
		encoded, ok := stored.(map[string]any)["data"].(string)
		if !ok {
			t.Fatalf("stored image omitted data: %+v", stored)
		}
		storedBytes, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		picture, err := png.Decode(bytes.NewReader(storedBytes))
		if err != nil {
			t.Fatal(err)
		}
		if picture.Bounds() != wantPicture.Bounds() {
			t.Fatal("stored image dimensions changed")
		}
		for y := 0; y < 5; y++ {
			for x := 0; x < 7; x++ {
				wR, wG, wB, wA := wantPicture.At(x, y).RGBA()
				r, g, b, a := picture.At(x, y).RGBA()
				if r != wR || g != wG || b != wB || a != wA {
					t.Fatalf("stored pixel (%d,%d) changed", x, y)
				}
			}
		}
	}
	a.clearComposerAttachments(session.ID)
	if len(a.composerAttachmentList()) != 0 {
		t.Fatal("accepted attachment rail did not clear")
	}
}
