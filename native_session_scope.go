package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"dsh-mygo/internal/dsh"
	"dsh-mygo/internal/nativeplugin"
	"dsh-mygo/internal/sessionlayer"
)

type nativeOlderRequest struct {
	before int64
	epoch  uint64
	done   chan struct{}
	cancel context.CancelFunc
	page   *dsh.SessionHistoryPage
	err    error
	jump   bool
	target int64
}

type nativeSessionScope struct {
	id                      string
	catalog                 *nativeSessionCatalog
	backend                 nativeSessionsBackend
	ctx                     context.Context
	cancel                  context.CancelFunc
	stopParent              func() bool
	connectionMu            sync.Mutex
	feedMu                  sync.Mutex
	mu                      sync.Mutex
	conn                    nativeSessionConnection
	connected               bool
	disposed                bool
	openErr                 error
	state                   map[string]any
	stateSource             *nativeSessionMapSource
	events                  *nativeSessionEvents
	assistant               nativeAssistantStream
	projections             *nativeSessionProjections
	submissions             *nativeSessionSubmissions
	retention               sessionlayer.Info
	epoch                   uint64
	older                   *nativeOlderRequest
	stopEvents              func()
	connectionWake          chan struct{}
	connectionVersion       uint64
	connectionActiveVersion uint64
	connectionDesired       bool
	connectionCancel        context.CancelFunc
	readySignal             chan struct{}
	storeGeneration         uint64
	storeDisposers          map[*nativeplugin.Runtime]func()
}

func nativeColdSessionSnapshot(id string) map[string]any {
	return map[string]any{"sessionId": id, "pendingSubmissions": []any{}, "running": false, "subagent": nil, "removed": false, "openState": "cold", "openError": nil, "hasMore": false, "historyWasPartial": false, "loadingOlder": false, "historyLoadStatus": "idle", "promptError": nil, "blank": true, "lastAgentError": nil, "promptAttempted": false, "awaitingFirstTurn": false}
}
func newNativeSessionScope(ctx context.Context, c *nativeSessionCatalog, id string, backend nativeSessionsBackend) *nativeSessionScope {
	ctx, cancel := context.WithCancel(ctx)
	s := &nativeSessionScope{id: id, catalog: c, backend: backend, ctx: ctx, cancel: cancel, state: nativeColdSessionSnapshot(id), events: newNativeSessionEvents(), projections: newNativeSessionProjections()}
	s.connectionWake = make(chan struct{}, 1)
	s.readySignal = make(chan struct{})
	s.stateSource = newNativeSessionMapSource(s.state)
	s.submissions = newNativeSessionSubmissions(func() { s.publish() })
	s.submissions.SetAcceptedObserver(func() {
		s.mu.Lock()
		s.state["blank"] = false
		s.state["promptAttempted"] = true
		s.mu.Unlock()
		s.publish()
	})
	s.stopParent = context.AfterFunc(c.ctx, cancel)
	s.stopEvents = s.events.Subscribe(func(map[string]any) { s.publish() })
	go s.reconcileConnections()
	return s
}
func (s *nativeSessionScope) Snapshot() map[string]any { return s.stateSource.Snapshot() }
func (s *nativeSessionScope) publish() {
	s.mu.Lock()
	hasMore := s.events.HasMore()
	pending := s.submissions.Snapshot()
	if s.disposed {
		s.mu.Unlock()
		return
	}
	s.state["hasMore"] = hasMore
	if hasMore {
		s.state["historyWasPartial"] = true
	}
	s.state["pendingSubmissions"] = pending
	snapshot := cloneNativeSessionValue(s.state).(map[string]any)
	notify := s.stateSource.value.store(snapshot)
	close(s.readySignal)
	s.readySignal = make(chan struct{})
	s.mu.Unlock()
	notify()
	s.catalog.notifyCatalog()
}
func (s *nativeSessionScope) invalidateHistoryLocked() {
	s.epoch++
	if s.older != nil {
		s.older.cancel()
		s.older = nil
	}
	s.state["historyLoadStatus"] = "idle"
	s.state["loadingOlder"] = false
}
func (s *nativeSessionScope) setConnected(connected bool) error {
	return s.setConnectedContext(s.ctx, connected, 0)
}
func (s *nativeSessionScope) setConnectedContext(ctx context.Context, connected bool, version uint64) error {
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()
	end := s.beginFeed()
	s.mu.Lock()
	if s.disposed || s.ctx.Err() != nil || (version > 0 && s.connectionVersion != version) {
		s.mu.Unlock()
		end()
		return context.Canceled
	}
	if connected && s.connected && s.connectionActiveVersion == version {
		s.mu.Unlock()
		end()
		return nil
	}
	s.invalidateHistoryLocked()
	if !connected {
		conn := s.conn
		s.conn = nil
		s.connected = false
		s.openErr = nil
		s.state["openState"] = "cold"
		s.state["openError"] = nil
		s.mu.Unlock()
		s.events.Clear()
		_, _ = s.assistant.replace(nil, nil)
		s.publish()
		end()
		if conn != nil {
			return conn.Close()
		}
		return nil
	}
	s.state["openState"] = "loading"
	s.state["openError"] = nil
	s.openErr = nil
	s.mu.Unlock()
	s.publish()
	end()
	var conn nativeSessionConnection
	var err error
	if s.backend == nil {
		err = errors.New("sessions: no runtime connected")
	} else {
		conn, err = s.backend.Connect(ctx, s.id)
	}
	end = s.beginFeed()
	s.mu.Lock()
	if s.disposed || s.ctx.Err() != nil || (version > 0 && s.connectionVersion != version) {
		s.mu.Unlock()
		end()
		if conn != nil {
			_ = conn.Close()
		}
		return context.Canceled
	}
	if err != nil {
		s.openErr = err
		s.state["openState"] = "error"
		s.state["openError"] = nativeSessionFailure(err)
		s.mu.Unlock()
		s.publish()
		end()
		return err
	}
	s.conn = conn
	s.connected = true
	s.connectionActiveVersion = version
	s.mu.Unlock()
	s.applyFrameLocked(conn.CurrentSnapshot())
	s.mu.Lock()
	s.state["openState"] = "open"
	s.mu.Unlock()
	s.publish()
	end()
	go s.follow(conn)
	return nil
}
func (s *nativeSessionScope) WaitReady(ctx context.Context, opts sessionlayer.Options) error {
	if !opts.Connection {
		return ctx.Err()
	}
	for {
		s.mu.Lock()
		if s.disposed {
			s.mu.Unlock()
			return context.Canceled
		}
		err := s.openErr
		ready := s.connected && s.connectionActiveVersion == s.connectionVersion && s.state["openState"] == "open"
		changed := s.readySignal
		s.mu.Unlock()
		if err != nil {
			return err
		}
		if ready {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}
func (s *nativeSessionScope) RetentionChanged(info sessionlayer.Info) {
	endIntent := s.beginFeed()
	s.mu.Lock()
	previous := s.retention
	s.retention = info
	if s.disposed {
		s.mu.Unlock()
		endIntent()
		return
	}
	desired := info.ConnectionCount > 0
	retry := desired && info.ConnectionCount > previous.ConnectionCount && s.openErr != nil
	transition := desired != s.connectionDesired || retry
	var cancel context.CancelFunc
	if transition {
		s.connectionVersion++
		s.connectionDesired = desired
		cancel = s.connectionCancel
		if desired {
			s.openErr = nil
			s.state["openError"] = nil
			s.state["openState"] = "loading"
		}
	}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if transition {
		s.publish()
	}
	endIntent()
	if transition {
		select {
		case s.connectionWake <- struct{}{}:
		default:
		}
	}
	if previous.RetainedFacets["conversation"] > 0 && info.RetainedFacets["conversation"] == 0 {
		s.consumeOlder()
		end := s.beginFeed()
		s.mu.Lock()
		busy := s.older != nil || s.state["openState"] != "open"
		s.mu.Unlock()
		if !busy {
			s.events.BufferOlder()
			s.publish()
		}
		end()
	}
	s.catalog.notifyRetention(s.id)
}

// One worker owns connection attempts; a reference only submits its intent.
func (s *nativeSessionScope) reconcileConnections() {
	var applied uint64
	for {
		s.mu.Lock()
		version, desired := s.connectionVersion, s.connectionDesired
		s.mu.Unlock()
		if version == applied {
			select {
			case <-s.ctx.Done():
				return
			case <-s.connectionWake:
				continue
			}
		}
		if s.ctx.Err() != nil {
			return
		}
		if applied > 0 || !desired {
			_ = s.setConnected(false)
		}
		if desired {
			ctx, cancel := context.WithCancel(s.ctx)
			s.mu.Lock()
			if s.connectionVersion != version || s.disposed {
				s.mu.Unlock()
				cancel()
				continue
			}
			s.connectionCancel = cancel
			s.mu.Unlock()
			if err := s.setConnectedContext(ctx, true, version); err != nil {
				cancel()
			}
		}
		applied = version
	}
}
func (s *nativeSessionScope) Dispose() {
	s.cancel()
	if s.stopParent != nil {
		s.stopParent()
	}
	end := s.beginFeed()
	s.mu.Lock()
	if s.disposed {
		s.mu.Unlock()
		end()
		return
	}
	s.disposed = true
	s.invalidateHistoryLocked()
	conn := s.conn
	s.conn = nil
	s.mu.Unlock()
	s.submissions.Dispose()
	if s.stopEvents != nil {
		s.stopEvents()
	}
	s.events.close()
	s.stateSource.close()
	s.projections.close()
	end()
	if conn != nil {
		_ = conn.Close()
	}
	s.catalog.mu.Lock()
	if s.catalog.scopes[s.id] == s {
		delete(s.catalog.scopes, s.id)
	}
	closed := s.catalog.scopeClosed
	s.catalog.mu.Unlock()
	s.catalog.notifyRetention(s.id)
	if closed != nil {
		closed(s)
	}
}
func (s *nativeSessionScope) follow(conn nativeSessionConnection) {
	for event := range conn.Events() {
		if event.Error != nil {
			end := s.beginFeed()
			s.mu.Lock()
			current := !s.disposed && s.connected && s.conn == conn && s.connectionActiveVersion == s.connectionVersion && s.ctx.Err() == nil
			if current {
				if event.Error.Code == "agent/error" {
					s.state["lastAgentError"] = event.Error.Message
				} else {
					s.openErr = &dsh.RequestError{Code: event.Error.Code, Message: event.Error.Message, Details: event.Error.Details}
					s.state["openState"] = "error"
					s.state["openError"] = nativeSessionFailure(s.openErr)
				}
			}
			s.mu.Unlock()
			if current {
				s.publish()
			}
			end()
			continue
		}
		if event.Type == "status" {
			raw, _ := json.Marshal(map[string]any{"type": "status", "running": event.Status == "running"})
			s.applyFrameFrom(conn, raw)
		} else {
			s.applyFrameFrom(conn, event.Raw)
		}
	}
	end := s.beginFeed()
	s.mu.Lock()
	current := !s.disposed && s.connected && s.conn == conn && s.connectionActiveVersion == s.connectionVersion && s.ctx.Err() == nil
	if current {
		s.openErr = errors.New("sessions: journal stream closed")
		s.state["openState"] = "error"
		s.state["openError"] = nativeSessionFailure(s.openErr)
	}
	s.mu.Unlock()
	if current {
		s.publish()
	}
	end()
}
func nativeSessionNumber(value any) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	}
	return 0
}
func (s *nativeSessionScope) beginFeed() func() {
	s.feedMu.Lock()
	flushEvents := s.events.DeferNotifications()
	flushState := s.stateSource.value.DeferNotifications()
	flushProjections := s.projections.DeferNotifications()
	flushCatalog := s.catalog.changed.DeferNotifications()
	return func() { s.feedMu.Unlock(); flushEvents(); flushProjections(); flushState(); flushCatalog() }
}
func (s *nativeSessionScope) applyFrame(raw json.RawMessage) { s.applyFrameFrom(nil, raw) }
func (s *nativeSessionScope) applyFrameFrom(owner nativeSessionConnection, raw json.RawMessage) {
	end := s.beginFeed()
	defer end()
	s.mu.Lock()
	valid := !s.disposed && s.ctx.Err() == nil && (owner == nil || s.conn == owner && s.connected && s.connectionActiveVersion == s.connectionVersion)
	s.mu.Unlock()
	if !valid {
		return
	}
	s.applyFrameLocked(raw)
}
func (s *nativeSessionScope) applyFrameLocked(raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	var frame map[string]any
	if json.Unmarshal(raw, &frame) != nil {
		return
	}
	kind, _ := frame["type"].(string)
	switch kind {
	case "snapshot":
		var payload struct {
			Records         []json.RawMessage `json:"records"`
			HasMore         bool              `json:"hasMore"`
			AssistantStream json.RawMessage   `json:"assistantStream"`
		}
		if json.Unmarshal(raw, &payload) != nil {
			return
		}
		s.mu.Lock()
		s.invalidateHistoryLocked()
		s.mu.Unlock()
		s.events.replaceAssistant(payload.Records, payload.HasMore, &s.assistant, payload.AssistantStream)
		if s.events.Err() != nil {
			s.restartAssistant()
			return
		}
		if block, ok := frame["projections"].(map[string]any); ok {
			values, _ := block["values"].(map[string]any)
			if values != nil {
				s.projections.baseline(values, nativeSessionNumber(block["asOfSeq"]))
			}
		}
		for _, record := range payload.Records {
			var row struct {
				Event json.RawMessage `json:"event"`
			}
			if json.Unmarshal(record, &row) == nil {
				s.submissions.Observe(row.Event)
			}
		}
		if header, ok := frame["header"].(map[string]any); ok {
			s.applySummary(header)
		}
		if value, ok := frame["running"].(bool); ok {
			s.mu.Lock()
			s.state["running"] = value
			s.mu.Unlock()
		}
		s.applyProjectionState()
		s.publish()
	case "assistant-stream":
		encoded, _ := json.Marshal(frame["frame"])
		s.publishAssistant(s.assistant.acceptFrame(encoded))
	case "projection-baseline":
		if block, ok := frame["projections"].(map[string]any); ok {
			if values, ok := block["values"].(map[string]any); ok {
				s.projections.baseline(values, nativeSessionNumber(block["asOfSeq"]))
			}
		}
		s.applyProjectionState()
		s.publish()
	case "projection":
		seq := nativeSessionNumber(frame["seq"])
		if changes, ok := frame["changes"].([]any); ok {
			for _, item := range changes {
				if change, ok := item.(map[string]any); ok {
					key, _ := change["key"].(string)
					value, exists := change["val"]
					if !exists {
						value = change["value"]
					}
					s.projections.apply(key, value, seq)
				}
			}
		} else if key, ok := frame["key"].(string); ok {
			s.projections.apply(key, frame["value"], seq)
		}
		s.applyProjectionState()
		s.publish()
	case "status":
		s.applySummary(frame)
		s.publish()
	case "header":
		s.applySummary(frame)
		s.publish()
	default:
		entry, accepted, err := nativeWindowRecord(raw)
		if err != nil || !accepted {
			return
		}
		s.publishAssistant(s.assistant.acceptDurable(entry))
		if envelope, ok := frame["event"].(map[string]any); ok {
			frame = envelope
			kind, _ = frame["type"].(string)
		}
		s.mu.Lock()
		switch kind {
		case "turn/start":
			s.state["running"] = true
			s.state["blank"] = false
			s.state["awaitingFirstTurn"] = false
		case "turn/end", "turn/finish":
			s.state["running"] = false
		case "agent/error":
			s.state["lastAgentError"] = frame["data"]
		case "session/removed":
			s.state["removed"] = true
		}
		s.mu.Unlock()
		s.submissions.Observe(raw)
		s.publish()
	}
}
func (s *nativeSessionScope) applySummary(summary map[string]any) {
	s.mu.Lock()
	if running, ok := summary["running"].(bool); ok {
		s.state["running"] = running
	}
	if blank, ok := summary["blank"].(bool); ok {
		if blank != true || s.state["promptAttempted"] != true {
			s.state["blank"] = blank
		}
	}
	s.mu.Unlock()
}
func (s *nativeSessionScope) applyProjectionState() {
	values := s.projections.values()
	if metadata, ok := values["sessionListMetadata"].(map[string]any); ok {
		s.applySummary(metadata)
	}
	if identity, ok := values["subagent"].(map[string]any); ok {
		s.mu.Lock()
		s.state["subagent"] = map[string]any{"address": identity}
		s.mu.Unlock()
	}
	if inbox := values["inbox"]; inbox != nil {
		s.submissions.ObserveInbox(inbox, s.projections.seqOf("inbox"))
	}
}
func nativeSessionFailure(err error) map[string]any {
	if err == nil {
		return nil
	}
	code := "session/operation-failed"
	var request *dsh.RequestError
	if errors.As(err, &request) {
		code = request.Code
	}
	return map[string]any{"code": code, "message": err.Error()}
}
func (s *nativeSessionScope) operationContext(ctx context.Context) (context.Context, func()) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(s.ctx, cancel)
	return ctx, func() { stop(); cancel() }
}
func (s *nativeSessionScope) Call(ctx context.Context, method string, args []any) (any, error) {
	if method == "beginSubmission" {
		s.mu.Lock()
		running, _ := s.state["running"].(bool)
		blank, _ := s.state["blank"].(bool)
		disposed := s.disposed
		s.mu.Unlock()
		if disposed {
			return nil, context.Canceled
		}
		if len(args) == 0 {
			return nil, errors.New("beginSubmission: input required")
		}
		input, _ := args[0].(map[string]any)
		return s.submissions.Begin(input, running, blank), nil
	}
	if method == "consumeOlder" {
		return s.consumeOlder(), nil
	}
	ctx, done := s.operationContext(ctx)
	defer done()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch method {
	case "loadOlder":
		deferConsumption := false
		if len(args) > 0 {
			if opts, ok := args[0].(map[string]any); ok {
				deferConsumption, _ = opts["deferConsumption"].(bool)
			}
		}
		return nil, s.loadOlder(ctx, deferConsumption)
	case "loadThrough":
		if len(args) == 0 {
			return nil, errors.New("loadThrough: seq required")
		}
		return nil, s.loadThrough(ctx, nativeSessionNumber(args[0]))
	}
	if s.backend == nil {
		return nil, errors.New("sessions: no runtime connected")
	}
	requestID := ""
	backendArgs := args
	if method == "prompt" {
		if len(args) > 3 {
			requestID, _ = args[3].(string)
		}
		if len(args) >= 2 {
			backendArgs = []any{args[0], args[1]}
			if requestID != "" {
				backendArgs = append(backendArgs, requestID)
			}
		}
		s.mu.Lock()
		s.state["promptError"] = nil
		s.state["lastAgentError"] = nil
		if s.state["blank"] == true {
			s.state["awaitingFirstTurn"] = true
		}
		s.mu.Unlock()
		s.publish()
	}
	value, err := s.backend.Call(ctx, s.id, method, backendArgs)
	if err != nil {
		if method == "prompt" {
			s.submissions.Fail(requestID)
		}
		if method == "prompt" || method == "cancel" {
			op := "send"
			if method == "cancel" {
				op = "stop"
			}
			s.mu.Lock()
			s.state["promptError"] = map[string]any{"op": op, "error": nativeSessionFailure(err)}
			if method == "prompt" {
				s.state["awaitingFirstTurn"] = false
			}
			s.mu.Unlock()
			s.publish()
		}
		return map[string]any{"ok": false, "error": nativeSessionFailure(err)}, nil
	}
	switch method {
	case "prompt":
		s.mu.Lock()
		s.state["promptAttempted"] = true
		s.state["blank"] = false
		s.mu.Unlock()
		s.submissions.Accept(requestID, value)
		s.publish()
	case "rename":
		if result, ok := value.(map[string]any); ok {
			s.projections.apply("title", result["title"], nativeSessionNumber(result["seq"]))
			s.catalog.notifyCatalog()
		}
	case "readAttachment":
		if result, ok := value.(map[string]any); ok {
			if encoded, ok := result["data"].(string); ok {
				data, decodeErr := base64.StdEncoding.DecodeString(encoded)
				if decodeErr != nil {
					return nil, fmt.Errorf("decode attachment: %w", decodeErr)
				}
				result["data"] = data
			}
		}
	}
	return map[string]any{"ok": true, "value": value}, nil
}
