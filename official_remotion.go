package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// The installed dsh-remotion workbench owns projects, revisions, assets and jobs.
// These records project its MediaWorkbench.fetch response without inventing state.
type remotionFields struct {
	Template string `json:"template"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Format   string `json:"format"`
	Duration int    `json:"duration"`
}
type remotionAsset struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	File  string `json:"file"`
	Kind  string `json:"kind"`
	Bytes int64  `json:"bytes"`
}
type remotionRender struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
	Bytes    int64  `json:"bytes"`
	Created  string `json:"created"`
}
type remotionProject struct {
	remotionFields
	ID       string           `json:"id"`
	Revision int              `json:"revision"`
	Updated  string           `json:"updated"`
	Assets   []remotionAsset  `json:"assets"`
	Renders  []remotionRender `json:"renders"`
}
type remotionJob struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	ProjectID string   `json:"projectId"`
	Revision  int      `json:"revision"`
	State     string   `json:"state"`
	Stage     string   `json:"stage"`
	Lines     []string `json:"lines"`
	URL       string   `json:"url"`
	Output    string   `json:"output"`
}
type remotionEnvironment struct {
	Ready   bool   `json:"ready"`
	Version string `json:"version"`
	Node    string `json:"node"`
	Hint    string `json:"hint"`
}
type remotionCatalog struct {
	Projects         []remotionProject `json:"projects"`
	ArchivedProjects []remotionProject `json:"archivedProjects"`
	Templates        []struct {
		ID string `json:"id"`
		ZH string `json:"zh"`
		EN string `json:"en"`
	} `json:"templates"`
	Environment remotionEnvironment `json:"environment"`
	Jobs        []remotionJob       `json:"jobs"`
}
type remotionForm struct {
	Template, Title, Body, Format, Duration string
}

// remotionState belongs to the desktop administration plane, like the plugin's
// original left sidebar workbench. Project/session switches do not own its data.
type remotionState struct {
	Initialized, Loading, Busy, Closed         bool
	Catalog                                    remotionCatalog
	Selected                                   *remotionProject
	Form                                       remotionForm
	Creating, Dirty, Archived                  bool
	Query, Section, Error, Notice              string
	ConfirmAction, ConfirmID, PendingSelection string
	Scroll                                     ui.ScrollState
	epoch, readVersion                         uint64
	pollTimer                                  *time.Timer
	call                                       func(string, map[string]any, func(json.RawMessage, error))
}

func remotionFormFor(p remotionProject) remotionForm {
	return remotionForm{p.Template, p.Title, p.Body, p.Format, strconv.Itoa(p.Duration)}
}

func (f remotionForm) fields() (remotionFields, error) {
	duration, err := strconv.Atoi(strings.TrimSpace(f.Duration))
	if err != nil || duration < 3 || duration > 30 {
		return remotionFields{}, fmt.Errorf("时长需为 3–30 整秒。 / Duration must be 3–30 whole seconds.")
	}
	if strings.TrimSpace(f.Title) == "" {
		return remotionFields{}, fmt.Errorf("请填写标题。 / Enter a title.")
	}
	return remotionFields{f.Template, f.Title, f.Body, f.Format, duration}, nil
}

func (a *desktop) remotionCall(method string, payload map[string]any, done func(json.RawMessage, error)) {
	s := &a.remotion
	epoch := s.epoch
	complete := func(raw json.RawMessage, err error) {
		if a.remotion.Closed || a.remotion.epoch != epoch {
			return
		}
		done(raw, err)
	}
	if s.call != nil {
		s.call(method, payload, complete)
		return
	}
	a.adminCall("remotionWorkbench", method, []any{payload}, complete)
}

func (a *desktop) remotionRefresh() {
	s := &a.remotion
	if s.Closed || s.Loading || s.Busy {
		return
	}
	s.Initialized, s.Loading = true, true
	s.readVersion++
	version := s.readVersion
	a.remotionCall("request", map[string]any{"action": "list"}, func(raw json.RawMessage, err error) {
		s := &a.remotion
		if version != s.readVersion {
			return
		}
		s.Loading = false
		if err != nil {
			s.Error = err.Error()
			return
		}
		var catalog remotionCatalog
		if err := json.Unmarshal(raw, &catalog); err != nil {
			s.Error = "Remotion: " + err.Error()
			return
		}
		s.Catalog, s.Error = catalog, ""
		if s.Selected != nil && !s.Dirty {
			if p := s.project(s.Selected.ID); p != nil {
				s.Selected, s.Form = p, remotionFormFor(*p)
			}
		}
		a.remotionSchedulePoll()
	})
}

func (s *remotionState) project(id string) *remotionProject {
	rows := s.Catalog.Projects
	if s.Archived {
		rows = s.Catalog.ArchivedProjects
	}
	for _, p := range rows {
		if p.ID == id {
			copy := p
			return &copy
		}
	}
	return nil
}

func (a *desktop) remotionSelect(id string) {
	s := &a.remotion
	if s.Busy {
		return
	}
	if s.Dirty {
		s.PendingSelection = id
		return
	}
	s.PendingSelection, s.Error, s.Notice, s.ConfirmAction, s.ConfirmID = "", "", "", "", ""
	if id == "reload" {
		if s.Selected != nil && !s.Archived {
			a.remotionMutate("request", map[string]any{"action": "get", "id": s.Selected.ID}, func(raw json.RawMessage) error { return a.remotion.adoptProject(raw) })
		}
		return
	}
	if id == "library" {
		s.Selected, s.Creating, s.Dirty, s.Section = nil, false, false, "project"
		return
	}
	if id == "new" {
		s.Selected, s.Creating, s.Archived = nil, true, false
		s.Form = remotionForm{Template: "title", Format: "landscape", Duration: "8"}
		s.Section = "project"
		return
	}
	if p := s.project(id); p != nil {
		s.Selected, s.Form, s.Creating, s.Dirty = p, remotionFormFor(*p), false, false
		s.Section = "project"
	}
}

func (a *desktop) remotionMutate(method string, payload map[string]any, done func(json.RawMessage) error) {
	s := &a.remotion
	if s.Busy || s.Closed {
		return
	}
	// A read begun before a committed mutation cannot replace the resulting state.
	s.readVersion++
	s.Loading, s.Busy, s.Error, s.Notice = false, true, "", ""
	a.remotionCall(method, payload, func(raw json.RawMessage, err error) {
		s := &a.remotion
		s.Busy = false
		if err != nil {
			s.Error = err.Error()
			return
		}
		if done != nil {
			if err := done(raw); err != nil {
				s.Error = err.Error()
				return
			}
		}
		a.remotionRefresh()
	})
}

func (s *remotionState) adoptProject(raw json.RawMessage) error {
	var p remotionProject
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	if p.ID == "" || p.Revision < 1 {
		return fmt.Errorf("Remotion returned an invalid project")
	}
	s.Selected, s.Form, s.Dirty, s.Creating = &p, remotionFormFor(p), false, false
	return nil
}

func (a *desktop) remotionSave() {
	s := &a.remotion
	fields, err := s.Form.fields()
	if err != nil {
		s.Error = err.Error()
		return
	}
	payload := map[string]any{"action": "create", "fields": fields}
	if !s.Creating {
		if s.Selected == nil || s.Archived {
			return
		}
		payload["action"], payload["id"], payload["revision"] = "update", s.Selected.ID, s.Selected.Revision
	}
	a.remotionMutate("request", payload, func(raw json.RawMessage) error { return a.remotion.adoptProject(raw) })
}

func (a *desktop) remotionStart(kind string) {
	s := &a.remotion
	payload := map[string]any{"action": kind}
	if kind != "prepare" {
		if s.Selected == nil || s.Dirty || s.Archived {
			return
		}
		payload["id"], payload["revision"] = s.Selected.ID, s.Selected.Revision
	}
	a.remotionMutate("request", payload, func(raw json.RawMessage) error {
		var job remotionJob
		if err := json.Unmarshal(raw, &job); err != nil {
			return err
		}
		if job.ID == "" {
			return fmt.Errorf("Remotion returned no job")
		}
		a.remotion.Catalog.Jobs = append([]remotionJob{job}, a.remotion.Catalog.Jobs...)
		a.remotion.Section = "jobs"
		return nil
	})
}

func (a *desktop) remotionCancel(id string) {
	a.remotionMutate("request", map[string]any{"action": "cancel", "job": id}, nil)
}

func (a *desktop) remotionConfirm() {
	s := &a.remotion
	if s.Selected == nil {
		return
	}
	action, id := s.ConfirmAction, s.ConfirmID
	s.ConfirmAction, s.ConfirmID = "", ""
	payload := map[string]any{"action": action, "id": s.Selected.ID, "revision": s.Selected.Revision}
	if action == "removeAsset" {
		payload["asset"] = id
	} else if action == "archive" || action == "restore" {
		payload["confirmed"] = true
	} else {
		return
	}
	a.remotionMutate("request", payload, func(raw json.RawMessage) error {
		if action == "removeAsset" {
			return a.remotion.adoptProject(raw)
		}
		a.remotion.Selected, a.remotion.Creating, a.remotion.Dirty = nil, false, false
		return nil
	})
}

func (a *desktop) remotionMoveImage(id string, direction int) {
	s := &a.remotion
	if s.Selected == nil || s.Dirty || s.Archived {
		return
	}
	ids, index := []string{}, -1
	for _, asset := range s.Selected.Assets {
		if asset.Kind == "image" {
			if asset.ID == id {
				index = len(ids)
			}
			ids = append(ids, asset.ID)
		}
	}
	if index < 0 || index+direction < 0 || index+direction >= len(ids) {
		return
	}
	ids[index], ids[index+direction] = ids[index+direction], ids[index]
	a.remotionMutate("request", map[string]any{"action": "reorderImages", "id": s.Selected.ID, "revision": s.Selected.Revision, "imageIds": ids}, func(raw json.RawMessage) error { return a.remotion.adoptProject(raw) })
}

func (s *remotionState) running() bool {
	for _, job := range s.Catalog.Jobs {
		if job.State == "running" {
			return true
		}
	}
	return false
}

func (a *desktop) remotionSchedulePoll() {
	s := &a.remotion
	if s.Closed || s.pollTimer != nil || !s.running() || a.window == nil {
		return
	}
	epoch, window := s.epoch, a.window
	s.pollTimer = time.AfterFunc(time.Second, func() {
		window.Update(func() {
			s := &a.remotion
			if s.Closed || s.epoch != epoch {
				return
			}
			s.pollTimer = nil
			if s.Busy || s.Loading {
				a.remotionSchedulePoll()
				return
			}
			a.remotionRefresh()
		})
	})
}

func (a *desktop) remotionClose() {
	s := &a.remotion
	s.Closed = true
	s.epoch++
	if s.pollTimer != nil {
		s.pollTimer.Stop()
		s.pollTimer = nil
	}
}

func remotionStudioURL(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Port() == "" {
		return false
	}
	return u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1"
}

func remotionText(c *ui.Context, zh, en string) string {
	if officialLanguageID(c.Locale()) == "zh" {
		return zh
	}
	return en
}
