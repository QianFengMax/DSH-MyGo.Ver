//go:build e2e

package main

import (
	"encoding/json"
	"os"
	"time"
)

// startUploadProbe answers DSH_MYGO_UPLOAD_PROBE with the native file-uploads
// adapter's result, and DSH_MYGO_ATTACH_PROBE by adding a file to the open
// Session's composer rail, so an automated run can prove those paths end to end
// without a human dragging or pasting.
func startUploadProbe(a *desktop) {
	target := os.Getenv("DSH_MYGO_UPLOAD_PROBE")
	attach := os.Getenv("DSH_MYGO_ATTACH_PROBE")
	if target == "" && attach == "" {
		return
	}
	report := os.Getenv("DSH_MYGO_UPLOAD_PROBE_OUT")
	go func() {
		deadline := time.Now().Add(90 * time.Second)
		for time.Now().Before(deadline) {
			if a.client != nil && a.sessionID != "" {
				result := map[string]any{"ok": true, "error": ""}
				if target != "" {
					answer, err := a.uploadFilePath(target)
					result["receiptId"] = answer.ReceiptID
					result["file"] = answer.File
					if err != nil {
						result["ok"] = false
						result["error"] = err.Error()
					}
				}
				if attach != "" {
					apply := func() {
						a.addComposerFiles(nil, []string{attach})
					}
					if a.window != nil {
						a.window.Update(apply)
					} else {
						apply()
					}
					result["attached"] = attach
				}
				data, _ := json.MarshalIndent(result, "", "  ")
				if report != "" {
					_ = os.WriteFile(report, data, 0o600)
				}
				return
			}
			time.Sleep(250 * time.Millisecond)
		}
		if report != "" {
			_ = os.WriteFile(report, []byte(`{"ok":false,"error":"session never became ready"}`), 0o600)
		}
	}()
}
