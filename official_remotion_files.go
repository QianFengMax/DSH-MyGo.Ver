package main

import (
	"encoding/json"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *desktop) remotionPickAsset() {
	s := &a.remotion
	if s.Selected == nil || s.Busy || s.Dirty || s.Archived {
		return
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.window, Title: "Remotion", Filters: []mygo.FileFilter{{Name: "Remotion media", Extensions: []string{"png", "jpg", "jpeg", "mp3", "wav", "mp4"}}}})
	if err != nil {
		s.Error = err.Error()
		return
	}
	if len(paths) != 0 {
		a.remotionUploadPath(paths[0])
	}
}

func (a *desktop) remotionUploadPath(path string) {
	s := &a.remotion
	if path == "" || s.Selected == nil || s.Busy || s.Dirty || s.Archived {
		return
	}
	a.remotionMutate("upload", map[string]any{"id": s.Selected.ID, "revision": s.Selected.Revision, "path": path}, func(raw json.RawMessage) error { return a.remotion.adoptProject(raw) })
}

func (a *desktop) remotionPickDownload(kind, render string) {
	s := &a.remotion
	if s.Selected == nil || s.Busy || s.Archived || kind == "source" && s.Dirty {
		return
	}
	extension := "zip"
	if kind == "mp4" {
		extension = "mp4"
	}
	name := "remotion-" + s.Selected.ID
	if render != "" {
		name += "-" + render
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.window, Title: "Remotion", DefaultPath: name + "." + extension, Filters: []mygo.FileFilter{{Name: "Remotion", Extensions: []string{extension}}}})
	if err != nil {
		s.Error = err.Error()
		return
	}
	if path != "" {
		a.remotionDownloadPath(kind, render, path)
	}
}

func (a *desktop) remotionDownloadPath(kind, render, path string) {
	s := &a.remotion
	if s.Selected == nil || path == "" || s.Archived || kind == "source" && s.Dirty {
		return
	}
	a.remotionMutate("download", map[string]any{"id": s.Selected.ID, "kind": kind, "render": render, "path": path}, func(raw json.RawMessage) error {
		var saved struct {
			Path  string `json:"path"`
			Bytes int64  `json:"bytes"`
		}
		if err := json.Unmarshal(raw, &saved); err != nil {
			return err
		}
		if saved.Path == "" || saved.Bytes < 1 {
			return fmt.Errorf("Remotion returned no saved file")
		}
		a.remotion.Notice = "已保存 / Saved: " + saved.Path + " (" + remotionBytes(saved.Bytes) + ")"
		return nil
	})
}

func (a *desktop) remotionOpenStudio(c *ui.Context, target string) {
	if !remotionStudioURL(target) {
		a.remotion.Error = remotionText(c, "Studio 地址无效，请重新启动预览。", "Invalid Studio address. Restart the preview.")
		return
	}
	if a.project.Path == "" || a.sessionID == "" {
		a.remotion.Error = remotionText(c, "请先选择一个会话，再打开 Studio。", "Select a session before opening Studio.")
		return
	}
	previous := a.panel
	a.panel = ""
	tab := a.openRightbarRecord("browser", target, false)
	if tab == nil {
		a.panel = previous
		a.remotion.Error = remotionText(c, "请先选择一个会话，再打开 Studio。", "Select a session before opening Studio.")
		return
	}
	if !a.rightbarPaneOpen() {
		a.toggleNativeWorkspacePane(c)
	}
	tab.browser.navigate(a, target)
	c.Invalidate()
}
