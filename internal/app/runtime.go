package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dsh-mygo/internal/host/dsh"
)

type projectRuntime struct {
	client     *dsh.Client
	active     map[string]struct{}
	ready      chan struct{}
	startupErr error
}

func (a *desktop) reconnect() {
	path := a.project.Path
	if a.hostsAreClosing() || a.connecting || a.client != nil || path == "" {
		return
	}
	a.notice = ""
	runtime, err := a.startProjectRuntime(path)
	if err != nil {
		a.notice = "宿主运行配置无效。" + err.Error()
		return
	}
	a.connecting = runtime.client == nil
	if runtime.client != nil {
		a.client = runtime.client
		a.refreshNativeSessionCatalog()
		a.loadProject()
	}
}

func (a *desktop) follow(path string, r *projectRuntime) {
	client := r.client
	events := client.Events()
	for first := range events {
		batch := []dsh.Event{first}
	gather:
		for len(batch) < 128 {
			select {
			case event, ok := <-events:
				if !ok {
					break gather
				}
				batch = append(batch, event)
			default:
				break gather
			}
		}
		a.updateRuntimeUI(func() {
			if a.runtimes[path] == r {
				for _, event := range batch {
					if event.SessionID != "" {
						r.active[event.SessionID] = struct{}{}
					}
					if a.opening && path == a.project.Path {
						a.openingEvents = append(a.openingEvents, event)
					}
					if path == a.project.Path || event.SessionID != "" {
						a.applyEvent(event)
					}
				}
			}
		})
	}
	if a.appContext().Err() == nil {
		a.updateRuntimeUI(func() {
			if a.runtimes[path] != r {
				return
			}
			delete(a.runtimes, path)
			for session := range r.active {
				delete(a.running, session)
				delete(a.pending, session)
				delete(a.sending, session)
			}
			if a.client == client {
				a.client = nil
				a.refreshNativeSessionCatalog()
				a.selectRevision++
				a.opening, a.stopping = false, false
				a.notice = "与 DSH 的连接已断开。已显示的内容仍可查看。"
			}
			a.publishNativeRemoteGeneration()
			if !a.hostsAreClosing() && a.appContext().Err() == nil && !shellWindow.quitting() {
				if _, err := a.startProjectRuntime(path); err != nil {
					a.handleHostFailure(path, err)
				}
			}
		})
	}
}

func (a *desktop) projectStatus(path string) string {
	r := a.runtimes[path]
	if r == nil {
		return ""
	}
	status := ""
	for id := range r.active {
		if a.pending[id] != nil {
			return "待处理"
		}
		if a.running[id] {
			status = "运行中"
		}
	}
	return status
}

func (a *desktop) showSession(session dsh.Session) {
	a.sessionID, a.sessionTitle = session.ID, session.Title
	a.refreshNativeSessionCatalog()
	a.running[session.ID] = session.State == "running" || a.running[session.ID]
	a.expanded = make(map[string]bool)
	// The current accessibility tree still references timeline.frame until the
	// next render. Keep its storage alive; ScrollToEnd below resets the view.
	a.transcript.set(nil)
	a.resetTrajectoryLog()
	a.sessionMeta.reset()
	a.markdownOptions = nil
	a.previewOpen = false
	a.modelLabel = ""
	for _, m := range session.Messages {
		a.transcript.applyHistory(m)
		a.readDisplayMetadata(m.Raw)
	}
	if session.AgentPreset != "" {
		a.sessionMeta.AgentPreset = session.AgentPreset
	}
	queued := a.openingEvents
	a.openingEvents = nil
	for _, event := range queued {
		if event.SessionID == session.ID {
			a.applyEvent(event)
		}
	}
	a.timeline.ScrollToEnd()
	a.focusInput = true
}

func (a *desktop) addMessage(id, role, text, tool, status string) {
	a.transcript.applyFlat(id, role, text, tool, status)
}

func (a *desktop) cacheSessionMetadata(id string, raw json.RawMessage) *sessionMeta {
	if a.sessionMetas == nil {
		a.sessionMetas = map[string]*sessionMeta{}
	}
	m := a.sessionMetas[id]
	if m == nil {
		m = &sessionMeta{}
		a.sessionMetas[id] = m
	}
	m.apply(raw)
	return m
}

func (a *desktop) readDisplayMetadata(raw json.RawMessage) {
	a.applyTrajectoryEvent(raw)
	a.sessionMeta = *a.cacheSessionMetadata(a.sessionID, raw)
	var event struct {
		Data struct {
			Message struct {
				Source struct {
					Model string `json:"model"`
				} `json:"source"`
			} `json:"message"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &event) == nil && event.Data.Message.Source.Model != "" {
		a.modelLabel = event.Data.Message.Source.Model
	}
	if selected := a.sessionMeta.ModelSelection; selected != nil && selected.Next != nil {
		a.modelLabel = selected.Next.Model
	}
}

func (a *desktop) applyEvent(event dsh.Event) {
	defer a.refreshNativeUiSession()
	switch event.Type {
	case "account", "llm/adapters-updated", "credentials/record-updated", "credentials/reference-updated", "settings/document-updated":
		a.invalidateModelCatalog()
		return
	}
	if event.Type == "schedule/changed" {
		a.scheduleChanged(event.Raw)
		return
	}
	if event.Type == "permission-presets/catalog-changed" {
		a.settings.permissionsLoaded = false
		return
	}
	// The administration runtime forwards each connectorAccounts.watch frame; the
	// Plugins page applies the same validator the Web client uses.
	if event.Type == "connector-accounts" {
		a.applyConnectorAccounts(event.Raw)
		return
	}
	id := event.SessionID
	if id != "" {
		a.cacheSessionMetadata(id, event.Raw)
	}
	switch event.Type {
	case "status":
		if event.Status == "running" {
			a.running[id] = true
		} else {
			delete(a.running, id)
			delete(a.pending, id)
		}
	case "turn/start":
		a.running[id] = true
		if a.completedSessions != nil {
			delete(a.completedSessions, id)
			delete(a.failedSessions, id)
		}
	case "turn/end":
		delete(a.running, id)
		delete(a.pending, id)
		// A turn that ends while the user is looking elsewhere is unread.
		if id != "" && id != a.sessionID {
			if a.completedSessions == nil {
				a.completedSessions = map[string]bool{}
				a.failedSessions = map[string]bool{}
			}
			a.completedSessions[id] = true
		}
	case "error":
		delete(a.running, id)
		delete(a.pending, id)
		if id != "" && id != a.sessionID {
			if a.failedSessions == nil {
				a.completedSessions = map[string]bool{}
				a.failedSessions = map[string]bool{}
			}
			a.failedSessions[id] = true
		}
		if event.Error != nil && (id == a.sessionID || id == "") {
			a.notice = event.Error.Message
		}
	case "approval":
		a.pending[id] = &interaction{
			ID: event.CallID, Label: "DSH 请求授权 · " + event.ToolName, ToolName: event.ToolName,
			Text:    event.Reason,
			Choices: []interactionChoice{{"rejected", "拒绝"}, {"allowed-once", "允许一次"}},
		}
	case "question":
		if p := a.pending[id]; p != nil && p.ID == event.CallID {
			if event.Status == "continued" {
				p.Continued = true
				p.Deadline = time.Time{}
				a.scheduleQuestionCountdown(p)
			}
			break
		}
		if p := questionInteraction(event.CallID, event.Questions); p != nil {
			p.Timed = event.Timed
			a.pending[id] = p
		}
	case "question-wait":
		if p := a.pending[id]; p != nil && p.ID == event.CallID && event.RemainingMs > 0 {
			p.Timed = true
			p.Continued = false
			p.Remaining = time.Duration(event.RemainingMs) * time.Millisecond
			p.Deadline = time.Now().Add(p.Remaining)
			a.scheduleQuestionCountdown(p)
		}
	case "approval-resolved", "question-resolved":
		if p := a.pending[id]; p != nil && p.ID == event.CallID {
			delete(a.pending, id)
		}
	}
	if id != a.sessionID || id == "" {
		return
	}
	a.transcript.applyEvent(event)
	a.readDisplayMetadata(event.Raw)
	switch event.Type {
	case "session/title", "session/title-set", "turn/end":
		a.refreshSessionList()
	}
}

func questionInteraction(id string, raw json.RawMessage) *interaction {
	var questions []questionForm
	if id == "" || json.Unmarshal(raw, &questions) != nil || len(questions) == 0 {
		return nil
	}
	// QuestionComposer's recommendedOptions: the marked single choice (or every
	// marked multi choice) starts as a draft the user can still change.
	for i := range questions {
		question := &questions[i]
		for j := range question.Options {
			if _, recommended := questionOptionCopy(question.Options[j].Label); recommended {
				question.Options[j].Selected = true
				if !question.MultiSelect {
					break
				}
			}
		}
	}
	return &interaction{ID: id, Label: "DSH 等待你的回答", Questions: questions}
}

func (a *desktop) respond(p *interaction, choice string) {
	client, session := a.client, a.sessionID
	if client == nil || p.Submitting || p.ID == "" {
		return
	}
	answers := make([]answerItem, 0, len(p.Questions))
	for i := range p.Questions {
		q := &p.Questions[i]
		// 跳过 is a recorded empty answer, not a missing one (QuestionComposer
		// skipQuestion sends { id, selected: [] }).
		if q.Skipped {
			answers = append(answers, answerItem{ID: q.ID, Selected: []string{}})
			continue
		}
		selected := make([]string, 0, len(q.Options))
		for _, option := range q.Options {
			if option.Selected {
				selected = append(selected, option.Label)
			}
		}
		custom := strings.TrimSpace(q.Custom)
		if len(selected) == 0 && custom == "" {
			p.Notice = "请先完成这道问题。"
			p.Page = i
			return
		}
		answers = append(answers, answerItem{ID: q.ID, Selected: selected, Custom: custom})
	}
	p.Notice = ""
	p.Submitting = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		var err error
		if len(answers) > 0 {
			err = client.AnswerQuestion(ctx, session, p.ID, map[string]any{"answers": answers})
		} else {
			err = client.AnswerApproval(ctx, session, p.ID, choice)
		}
		a.window.Update(func() {
			if a.client != client || a.pending[session] != p {
				return
			}
			if err != nil {
				p.Submitting = false
				a.notice = fmt.Sprintf("操作未确认。%v", err)
			} else {
				delete(a.pending, session)
			}
		})
	}()
}

type answerItem struct {
	ID       string   `json:"id"`
	Selected []string `json:"selected"`
	Custom   string   `json:"custom,omitempty"`
}

type questionForm struct {
	ID          string `json:"id"`
	Header      string `json:"header"`
	Question    string `json:"question"`
	Detail      string `json:"detail"`
	MultiSelect bool   `json:"multiSelect"`
	Skipped     bool   `json:"-"`
	Options     []struct {
		Label       string `json:"label"`
		Description string `json:"description"`
		Selected    bool   `json:"-"`
	} `json:"options"`
	Custom string `json:"-"`
}
