package sessionstate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// Window owns one contiguous durable window and its transient tail.
// Older pages are retained separately when a conversation facet releases them.
// Notifications run serially in revision order outside the window mutex.
type Window struct {
	mu              sync.Mutex
	entries         []nativeWindowEntry
	buffered        []nativeWindowEntry
	bufferedHasMore bool
	hasMore         bool
	pending         map[int64]nativeWindowEntry
	revision        int
	change          map[string]any
	subs            map[int]func(map[string]any)
	next            int
	closed          bool
	err             error
	deferCount      int
	draining        bool
	notifications   []nativeWindowNotification
}

type nativeWindowNotification struct {
	snapshot  map[string]any
	listeners []func(map[string]any)
}

type nativeWindowEntry struct {
	value       map[string]any
	raw         json.RawMessage
	first, last int64
	order       float64
	durable     bool
	managed     bool // assistant fold owns retirement, including successful Step end
	settlement  bool
	kind        string
	attempt     string
	turn, step  string
}

func NewWindow() *Window {
	return &Window{subs: make(map[int]func(map[string]any)), pending: make(map[int64]nativeWindowEntry)}
}

// Replace installs a history cut, retaining a contiguous live suffix that arrived
// ahead of that cut. A replacement retires the previous local older-page buffer.
func (s *Window) Replace(records []json.RawMessage, hasMore bool) {
	s.replaceAssistant(records, hasMore, nil, nil)
}

func (s *Window) replaceAssistant(records []json.RawMessage, hasMore bool, assistant *Assistant, baseline json.RawMessage) {
	page, err := nativeWindowRecords(records)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if err != nil {
		s.err = err
		s.mu.Unlock()
		return
	}
	old := s.entries
	last := nativeWindowLast(page)
	queued := make([]nativeWindowEntry, 0, len(s.pending)+len(old))
	for _, entry := range old {
		if entry.durable && entry.last > last {
			queued = append(queued, entry)
		}
	}
	for _, entry := range s.pending {
		queued = append(queued, entry)
	}
	for _, entry := range queued {
		if entry.last > last && entry.first <= last {
			s.err = fmt.Errorf("replacement cut %d partially overlaps queued range %d..%d", last, entry.first, entry.last)
			s.mu.Unlock()
			return
		}
	}
	replacement := Window{entries: page, pending: make(map[int64]nativeWindowEntry)}
	replacement.queueLocked(queued)
	replacement.flushLocked()
	replacement.entries = nativeWindowSettle(replacement.entries)
	if assistant != nil {
		transient, err := assistant.replace(replacement.entries, baseline)
		if err != nil {
			s.err = err
			s.mu.Unlock()
			return
		}
		replacement.entries = append(replacement.entries, transient...)
		sort.SliceStable(replacement.entries, func(i, j int) bool { return replacement.entries[i].order < replacement.entries[j].order })
	}
	s.entries = replacement.entries
	s.pending = replacement.pending
	s.buffered = nil
	s.hasMore = hasMore
	s.err = nil
	s.publishLocked("replace", s.entries)
}

// Clear drops the visible window and all queued/buffered history on disconnect.
// Subscriptions remain attached so a later connection can replace this source.
func (s *Window) Clear() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.entries = nil
	s.buffered = nil
	s.bufferedHasMore = false
	s.pending = make(map[int64]nativeWindowEntry)
	s.hasMore = false
	s.err = nil
	s.publishLocked("replace", nil)
}

// Append accepts a wire record or a bare live event. Durable duplicates never
// publish; out-of-order events wait until their preceding durable range arrives.
func (s *Window) Append(event json.RawMessage) {
	entry, accepted, err := nativeWindowRecord(event)
	s.appendEntry(entry, accepted, err, "")
}

// ReplaceAssistant installs one atomic history and assistant baseline pair.
// The owning session serializes assistant operations and defers notifications
// while committing its related state; callbacks must run after its mutex unlocks.
func (s *Window) ReplaceAssistant(records []json.RawMessage, hasMore bool, assistant *Assistant, baseline json.RawMessage) {
	s.replaceAssistant(records, hasMore, assistant, baseline)
}

// ApplyAssistantFrame folds one live frame and publishes its resulting window
// change. A true result requests a fresh atomic history/baseline pair.
func (s *Window) ApplyAssistantFrame(assistant *Assistant, raw json.RawMessage) bool {
	return s.publishAssistant(assistant.acceptFrame(raw))
}

// AppendAssistantEvent admits a durable or transient wire record through the
// assistant fold. Invalid/control records return accepted=false without changing
// state. rebaseline requests transport recovery; no internal entry escapes.
func (s *Window) AppendAssistantEvent(assistant *Assistant, raw json.RawMessage) (accepted, rebaseline bool) {
	entry, accepted, err := nativeWindowRecord(raw)
	if err != nil || !accepted {
		return false, false
	}
	return true, s.publishAssistant(assistant.acceptDurable(entry))
}

func (s *Window) publishAssistant(result nativeAssistantResult) bool {
	if result.rebaseline {
		return true
	}
	if result.entry != nil {
		s.appendEntry(*result.entry, true, nil, result.retire)
	} else if result.retire != "" {
		s.appendEntry(nativeWindowEntry{}, false, nil, result.retire)
	}
	return false
}

func (s *Window) appendEntry(entry nativeWindowEntry, accepted bool, err error, retire string) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if err != nil {
		s.err = err
		s.mu.Unlock()
		return
	}
	if !accepted && retire == "" {
		s.mu.Unlock()
		return
	}
	s.err = nil
	before := append([]nativeWindowEntry(nil), s.entries...)
	if !accepted {
		// Abandonment only retires rows; it never creates a durable cursor.
	} else if !entry.durable {
		if nativeWindowTransientSettled(entry, before) || nativeWindowContains(before, entry) {
			s.mu.Unlock()
			return
		}
		s.entries = append(append([]nativeWindowEntry(nil), before...), entry)
		sort.SliceStable(s.entries, func(i, j int) bool { return s.entries[i].order < s.entries[j].order })
	} else {
		last := nativeWindowLast(before)
		if entry.last <= last {
			s.mu.Unlock()
			return
		}
		if entry.first <= last {
			s.err = fmt.Errorf("session event range %d..%d partially overlaps cursor %d", entry.first, entry.last, last)
			s.mu.Unlock()
			return
		}
		s.pending[entry.first] = entry
		if len(before) == 0 && len(s.pending) == 1 {
			s.entries = append(s.entries, entry)
			delete(s.pending, entry.first)
		} else {
			s.flushLocked()
		}
		s.entries = nativeWindowSettle(s.entries)
	}
	if retire != "" {
		kept := make([]nativeWindowEntry, 0, len(s.entries))
		attempt, _ := json.Marshal(retire)
		for _, candidate := range s.entries {
			if !candidate.durable && candidate.attempt == string(attempt) {
				continue
			}
			kept = append(kept, candidate)
		}
		s.entries = kept
	}
	if nativeWindowEqual(before, s.entries) {
		s.mu.Unlock()
		return
	}
	kind, delta := nativeWindowDelta(before, s.entries, "append")
	s.publishLocked(kind, delta)
}

// Prepend joins an older page, tolerating a repeated page/snapshot boundary.
// Invalid or disconnected pages leave the published window and hasMore intact.
func (s *Window) Prepend(records []json.RawMessage, hasMore bool) {
	page, err := nativeWindowRecords(records)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if err != nil {
		s.err = err
		s.mu.Unlock()
		return
	}
	before := s.entries
	merged, err := nativeWindowNormalize(append(append([]nativeWindowEntry(nil), page...), before...))
	if err != nil {
		s.err = err
		s.mu.Unlock()
		return
	}
	s.entries = nativeWindowSettle(merged)
	s.err = nil
	// A local buffer always precedes this visible cut, independently of Host metadata.
	hasMore = hasMore || len(s.buffered) > 0
	changed := s.hasMore != hasMore || !nativeWindowEqual(before, s.entries)
	s.hasMore = hasMore
	if !changed {
		s.mu.Unlock()
		return
	}
	kind, delta := nativeWindowDelta(before, s.entries, "prepend")
	s.publishLocked(kind, delta)
}

// BufferOlder keeps the official ordinary tail page visible: at least 50
// messages crossing at least two turn/start boundaries. It never discards data.
func (s *Window) BufferOlder() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	start := nativeWindowTailStart(s.entries)
	if start == 0 {
		s.mu.Unlock()
		return
	}
	for _, entry := range s.entries[:start] {
		if !entry.durable {
			s.mu.Unlock()
			return
		}
	}
	if len(s.buffered) == 0 {
		s.bufferedHasMore = s.hasMore
	}
	s.buffered = append(s.buffered, s.entries[:start]...)
	s.entries = append([]nativeWindowEntry(nil), s.entries[start:]...)
	s.hasMore = true
	s.publishLocked("replace", s.entries)
}

// TakeBuffered transfers the nearest older local page to the caller. The caller
// must pass it to Prepend after its consumption/generation check; taking alone
// does not publish or move the visible cursor (matching deferred history reads).
func (s *Window) TakeBuffered() (records []json.RawMessage, hasMore bool, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || len(s.buffered) == 0 {
		return nil, false, false
	}
	start := nativeWindowTailStart(s.buffered)
	for _, entry := range s.buffered[start:] {
		records = append(records, append(json.RawMessage(nil), entry.raw...))
	}
	s.buffered = s.buffered[:start]
	return records, start > 0 || s.bufferedHasMore, true
}

func (s *Window) HasBuffered() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.buffered) > 0
}

// BaseSeq is the inclusive first durable cursor, including a folded record span.
// An empty window has beforeSeq 0. Transient fractional seqs never enter cursors.
func (s *Window) BaseSeq() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entry := range s.entries {
		if entry.durable {
			return entry.first
		}
	}
	return 0
}

func (s *Window) LastSeq() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nativeWindowLast(s.entries)
}

func (s *Window) HasMore() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hasMore
}

// GapThrough identifies an unapplied live tail that needs a durable repair page.
func (s *Window) GapThrough() (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := int64(-1)
	for _, entry := range s.pending {
		if entry.last > last {
			last = entry.last
		}
	}
	return last, len(s.pending) > 0
}

// Err exposes a rejected malformed, overlapping, or disconnected wire page.
func (s *Window) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *Window) Snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}

func (s *Window) snapshotLocked() map[string]any {
	change := s.change
	if change == nil {
		change = map[string]any{"kind": "replace", "entries": nativeWindowValues(s.entries)}
	}
	return map[string]any{"entries": nativeWindowValues(s.entries), "hasMore": s.hasMore, "revision": s.revision, "change": nativeWindowClone(change)}
}

// DeferNotifications holds publication callbacks while the caller commits under
// its own mutex. Release that mutex before invoking the returned idempotent end.
// Nested holds must all end before queued revisions are dispatched.
func (s *Window) DeferNotifications() func() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.deferCount++
	s.mu.Unlock()
	var once sync.Once
	return func() {
		drain := false
		once.Do(func() {
			s.mu.Lock()
			s.deferCount--
			drain = s.beginDrainLocked()
			s.mu.Unlock()
		})
		if drain {
			s.drainNotifications()
		}
	}
}

// publishLocked commits one immutable revision to the FIFO, then unlocks.
func (s *Window) publishLocked(kind string, delta []nativeWindowEntry) {
	s.revision++
	s.change = map[string]any{"kind": kind, "entries": nativeWindowValues(delta)}
	notification := nativeWindowNotification{snapshot: s.snapshotLocked(), listeners: make([]func(map[string]any), 0, len(s.subs))}
	for _, listener := range s.subs {
		notification.listeners = append(notification.listeners, listener)
	}
	s.notifications = append(s.notifications, notification)
	drain := s.beginDrainLocked()
	s.mu.Unlock()
	if drain {
		s.drainNotifications()
	}
}

func (s *Window) beginDrainLocked() bool {
	if s.closed || s.deferCount > 0 || s.draining || len(s.notifications) == 0 {
		return false
	}
	s.draining = true
	return true
}

func (s *Window) drainNotifications() {
	// A caller may recover a listener panic; leave the source drainable afterwards.
	defer func() {
		if value := recover(); value != nil {
			s.mu.Lock()
			s.draining = false
			s.mu.Unlock()
			panic(value)
		}
	}()
	for {
		s.mu.Lock()
		if s.closed || s.deferCount > 0 || len(s.notifications) == 0 {
			s.draining = false
			s.mu.Unlock()
			return
		}
		notification := s.notifications[0]
		s.notifications[0] = nativeWindowNotification{}
		s.notifications = s.notifications[1:]
		s.mu.Unlock()
		for _, listener := range notification.listeners {
			listener(nativeWindowClone(notification.snapshot).(map[string]any))
		}
	}
}

func (s *Window) Subscribe(listener func(map[string]any)) func() {
	if listener == nil {
		return func() {}
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.next++
	id := s.next
	s.subs[id] = listener
	s.mu.Unlock()
	return func() { s.mu.Lock(); delete(s.subs, id); s.mu.Unlock() }
}

func (s *Window) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.notifications = nil
	s.subs = nil
	s.pending = nil
	s.buffered = nil
}

func (s *Window) queueLocked(entries []nativeWindowEntry) {
	last := nativeWindowLast(s.entries)
	for _, entry := range entries {
		if entry.last > last && entry.first > last {
			s.pending[entry.first] = entry
		}
	}
}

func (s *Window) flushLocked() {
	last := nativeWindowLast(s.entries)
	for {
		entry, ok := s.pending[last+1]
		if !ok {
			break
		}
		s.entries = append(s.entries, entry)
		delete(s.pending, last+1)
		last = entry.last
	}
	for first, entry := range s.pending {
		if entry.last <= last {
			delete(s.pending, first)
		}
	}
	sort.SliceStable(s.entries, func(i, j int) bool { return s.entries[i].order < s.entries[j].order })
}

func nativeWindowRecords(records []json.RawMessage) ([]nativeWindowEntry, error) {
	entries := make([]nativeWindowEntry, 0, len(records))
	for _, raw := range records {
		entry, accepted, err := nativeWindowRecord(raw)
		if err != nil {
			return nil, err
		}
		if accepted {
			entries = append(entries, entry)
		}
	}
	return nativeWindowNormalize(entries)
}

func nativeWindowRecord(raw json.RawMessage) (nativeWindowEntry, bool, error) {
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nativeWindowEntry{}, false, fmt.Errorf("decode session record: %w", err)
	}
	envelope := raw
	if inner, ok := wire["event"]; ok {
		envelope = inner
	}
	var event struct {
		Type      string          `json:"type"`
		SurfaceOp json.RawMessage `json:"surfaceOp"`
		Seq       json.RawMessage `json:"seq"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(envelope, &event); err != nil {
		return nativeWindowEntry{}, false, fmt.Errorf("decode session envelope: %w", err)
	}
	if event.Type == "" || nativeWindowControl(event.Type) {
		return nativeWindowEntry{}, false, nil
	}
	entry := nativeWindowEntry{durable: event.Type != "assistant/live-chunk", kind: event.Type}
	var surfaceOp string
	appendSurface := len(event.SurfaceOp) == 0 || json.Unmarshal(event.SurfaceOp, &surfaceOp) == nil && (surfaceOp == "" || surfaceOp == "append")
	entry.settlement = event.Type == "assistant/attempt" || (event.Type == "assistant/message" && appendSurface)
	if len(event.Seq) == 0 || bytes.Equal(event.Seq, []byte("null")) {
		return nativeWindowEntry{}, false, nil
	}
	if err := json.Unmarshal(event.Seq, &entry.order); err != nil {
		return entry, false, fmt.Errorf("invalid session seq: %w", err)
	}
	if entry.durable {
		if err := json.Unmarshal(event.Seq, &entry.first); err != nil || entry.first < 0 {
			return entry, false, fmt.Errorf("invalid durable session seq %s", event.Seq)
		}
		entry.last = entry.first
		seq := entry.first
		if spanRaw, ok := wire["span"]; ok && !bytes.Equal(spanRaw, []byte("null")) {
			var span struct {
				First *int64 `json:"firstSeq"`
				Last  *int64 `json:"lastSeq"`
			}
			if err := json.Unmarshal(spanRaw, &span); err != nil {
				return entry, false, fmt.Errorf("invalid session span: %w", err)
			}
			if span.First != nil {
				entry.first = *span.First
			}
			if span.Last != nil {
				entry.last = *span.Last
			}
			if entry.first < 0 || entry.last < entry.first || seq < entry.first || seq > entry.last {
				return entry, false, fmt.Errorf("invalid session range %d..%d for seq %d", entry.first, entry.last, seq)
			}
		}
	}
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return entry, false, err
	}
	if _, ok := wire["event"]; !ok {
		value = map[string]any{"event": value}
	}
	if entry.durable {
		value["type"] = "event"
		var seq int64
		_ = json.Unmarshal(event.Seq, &seq)
		value["event"].(map[string]any)["seq"] = seq
		if span, ok := value["span"].(map[string]any); ok {
			span["firstSeq"] = entry.first
			span["lastSeq"] = entry.last
		}
	} else {
		value["type"] = "transient"
	}
	entry.value = value
	entry.raw, _ = json.Marshal(value)
	var data map[string]json.RawMessage
	// Plugin-owned event data may be any JSON value, not necessarily an object.
	_ = json.Unmarshal(event.Data, &data)
	entry.attempt = nativeWindowScalar(data["attemptId"])
	entry.turn = nativeWindowScalar(data["turn"])
	entry.step = nativeWindowScalar(data["step"])
	return entry, true, nil
}

func nativeWindowControl(kind string) bool {
	switch kind {
	case "snapshot", "projection", "projection-baseline", "header", "status", "assistant-stream", "opened", "control", "heartbeat", "ping", "pong", "ready":
		return true
	}
	return false
}

func nativeWindowScalar(raw json.RawMessage) string {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	return string(raw)
}

func nativeWindowNormalize(entries []nativeWindowEntry) ([]nativeWindowEntry, error) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].order == entries[j].order {
			return entries[i].last > entries[j].last
		}
		return entries[i].order < entries[j].order
	})
	// Span order, rather than the representative event.seq, owns durable cursors.
	durable := make([]nativeWindowEntry, 0, len(entries))
	transient := make([]nativeWindowEntry, 0)
	for _, entry := range entries {
		if entry.durable {
			durable = append(durable, entry)
		} else if !nativeWindowContains(transient, entry) {
			transient = append(transient, entry)
		}
	}
	sort.SliceStable(durable, func(i, j int) bool {
		if durable[i].first == durable[j].first {
			return durable[i].last > durable[j].last
		}
		return durable[i].first < durable[j].first
	})
	out := make([]nativeWindowEntry, 0, len(entries))
	for _, entry := range durable {
		if len(out) > 0 {
			previous := out[len(out)-1]
			if entry.last <= previous.last {
				continue
			}
			if entry.first != previous.last+1 {
				return nil, fmt.Errorf("discontinuous session ranges %d..%d and %d..%d", previous.first, previous.last, entry.first, entry.last)
			}
		}
		out = append(out, entry)
	}
	out = append(out, transient...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].order < out[j].order })
	return nativeWindowSettle(out), nil
}

func nativeWindowLast(entries []nativeWindowEntry) int64 {
	last := int64(-1)
	for _, entry := range entries {
		if entry.durable && entry.last > last {
			last = entry.last
		}
	}
	return last
}

func nativeWindowContains(entries []nativeWindowEntry, entry nativeWindowEntry) bool {
	for _, candidate := range entries {
		if bytes.Equal(candidate.raw, entry.raw) {
			return true
		}
	}
	return false
}

func nativeWindowSettle(entries []nativeWindowEntry) []nativeWindowEntry {
	out := make([]nativeWindowEntry, 0, len(entries))
	for _, entry := range entries {
		if !entry.durable && nativeWindowTransientSettled(entry, entries) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func nativeWindowTransientSettled(entry nativeWindowEntry, entries []nativeWindowEntry) bool {
	if entry.managed {
		return false
	}
	for _, durable := range entries {
		if !durable.durable || !durable.settlement {
			continue
		}
		if durable.order < entry.order {
			continue
		}
		if entry.attempt != "" && durable.attempt != "" {
			if entry.attempt == durable.attempt {
				return true
			}
			continue
		}
		if entry.turn != "" && entry.step != "" && entry.turn == durable.turn && entry.step == durable.step {
			return true
		}
	}
	return false
}

func nativeWindowTailStart(entries []nativeWindowEntry) int {
	messages, turns := 0, 0
	for i := len(entries) - 1; i > 0; i-- {
		switch entries[i].kind {
		case "user/message", "assistant/message":
			messages++
		case "turn/start":
			turns++
			if messages >= 50 && turns >= 2 {
				return i
			}
		}
	}
	return 0
}

func nativeWindowDelta(before, after []nativeWindowEntry, preferred string) (string, []nativeWindowEntry) {
	if len(after) >= len(before) {
		difference := len(after) - len(before)
		if preferred == "prepend" && nativeWindowEqual(before, after[difference:]) {
			return "prepend", after[:difference]
		}
		if preferred == "append" && nativeWindowEqual(before, after[:len(before)]) {
			return "append", after[len(before):]
		}
	}
	return "replace", after
}

func nativeWindowEqual(a, b []nativeWindowEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !bytes.Equal(a[i].raw, b[i].raw) {
			return false
		}
	}
	return true
}

func nativeWindowValues(entries []nativeWindowEntry) []any {
	values := make([]any, 0, len(entries))
	for _, entry := range entries {
		values = append(values, nativeWindowClone(entry.value))
	}
	return values
}

func nativeWindowClone(value any) any {
	switch value := value.(type) {
	case json.Number:
		if integer, err := value.Int64(); err == nil {
			return integer
		}
		if number, err := value.Float64(); err == nil {
			return number
		}
		return value
	case map[string]any:
		out := make(map[string]any, len(value))
		for k, v := range value {
			out[k] = nativeWindowClone(v)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, v := range value {
			out[i] = nativeWindowClone(v)
		}
		return out
	default:
		return value
	}
}
