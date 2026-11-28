package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Windows ReadImage converts both native PNG and DIB clipboard payloads to PNG.
// The bytes belong to one paste; clipboard changes cannot change a queued upload.
var composerClipboardImage = func() []byte { return mygo.Clipboard.ReadImage() }

func (a *desktop) addComposerClipboardImage(c *ui.Context, data []byte) bool {
	if a.sessionID == "" || a.sending[a.sessionID] || len(data) == 0 {
		return false
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		a.notice = err.Error()
		if c != nil {
			c.Invalidate()
		}
		return false
	}
	item := &composerAttachment{
		Name: "image.png", Size: int64(len(data)), MediaType: "image/png",
		ClipboardData: bytes.Clone(data), preview: ui.NewBitmap(picture),
	}
	if a.composerFiles == nil {
		a.composerFiles = map[string][]*composerAttachment{}
	}
	a.composerFiles[a.sessionID] = append(a.composerFiles[a.sessionID], item)
	a.startComposerUpload(a.sessionID, item)
	if c != nil {
		c.Invalidate()
	}
	return true
}

// uploadComposerClipboardImage uses the workspace runtime that owned this paste,
// even if the user switches workspaces before the background operation starts.
func uploadComposerClipboardImage(ctx context.Context, client *dsh.Client, sessionID string, data []byte, mediaType, name string) (composerUpload, error) {
	if client == nil || sessionID == "" {
		return composerUpload{}, fmt.Errorf("请先打开会话，等待 DSH 连接完成")
	}
	raw, err := client.Call(ctx, "fileUploads", "uploadImage", sessionID, base64.StdEncoding.EncodeToString(data), mediaType, name)
	if err != nil {
		return composerUpload{}, err
	}
	var answer composerUpload
	if err := json.Unmarshal(raw, &answer); err != nil {
		return composerUpload{}, err
	}
	if answer.ReceiptID == "" {
		return composerUpload{}, fmt.Errorf("image upload returned no receipt")
	}
	return answer, nil
}

func (item *composerAttachment) cancelComposerUpload() {
	item.uploadRevision++
	if item.uploadCancel != nil {
		item.uploadCancel()
		item.uploadCancel = nil
	}
}

// captureComposerClipboard is called by the window's sole keyboard capture.
// Editable controls retain their native paste; the composer editor handles its
// own paste through composerRichKey. Menus and modal scopes hide this target.
func (a *desktop) captureComposerClipboard(c *ui.Context, input ui.InputEvent) bool {
	paste := input.Kind == ui.InputKeyDown && input.Key == ui.KeyV && input.Mods == ui.Cmd ||
		input.Kind == ui.InputCommand && input.Text == "paste"
	if !paste || input.Composing || c == nil || ui.ClipboardPasteOwned(c) ||
		a.sessionID == "" || a.opening || a.sending[a.sessionID] ||
		a.panel != "" || a.activeTab != "" || a.shortcutModal(c) != "" {
		return false
	}
	return a.pasteComposerFiles(c)
}
