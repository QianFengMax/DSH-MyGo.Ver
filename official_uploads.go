package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// composerUpload is one staged file upload's answer: the receipt a prompt binds
// and the durable file reference the Host stored.
type composerUpload struct {
	ReceiptID string `json:"receiptId"`
	File      struct {
		Path string `json:"path"`
		Name string `json:"name"`
	} `json:"file"`
}

// uploadFilePath stages one local file for the open Session.
func (a *desktop) uploadFilePath(path string) (composerUpload, error) {
	return a.uploadPathFor(a.sessionID, path)
}

// uploadPathFor stages one local file for an exact Session through the native
// file-uploads adapter (internal/dsh/native_profile.mjs), which mirrors the
// official Host plugin.
func (a *desktop) uploadPathFor(sessionID, path string) (composerUpload, error) {
	var answer composerUpload
	if a.client == nil || sessionID == "" {
		return answer, fmt.Errorf("请先打开会话，等待 DSH 连接完成")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return answer, err
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	done := make(chan error, 1)
	a.adminCall("fileUploads", "upload", []any{sessionID, encoded, filepath.Base(path)}, func(raw json.RawMessage, callErr error) {
		if callErr == nil {
			callErr = json.Unmarshal(raw, &answer)
		}
		done <- callErr
	})
	if err := <-done; err != nil {
		return composerUpload{}, err
	}
	return answer, nil
}
