package sessionstate

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// SubmissionInput is the typed request to create a client-side submission echo.
type SubmissionInput struct {
	Mode        string
	Text        string
	Attachments []any
	OnAccept    func()
	OnRetire    func(SubmissionRetirement)
}

// SubmissionRetirement is the terminal outcome delivered to a submitter.
// Attachments is populated only for observed submissions and may be empty.
type SubmissionRetirement struct {
	Reason      string
	Attachments []any
}

// Submissions owns client-only echoes. Host results are unwrapped
// before Accept; this object never sends RPCs or calls a JavaScript runtime.
// Changed and typed callbacks run outside mu, in mutation order.
type Submissions struct {
	mu               sync.Mutex
	changed          func()
	acceptedObserver func()
	entries          map[string]*nativeSubmission
	order            []string
	inboxSeq         int64
	hasInboxSeq      bool
	disposed         bool
	effects          []func()
	dispatching      bool
}

type nativeSubmission struct {
	echo     map[string]any
	accepted bool
	receipt  *nativeSubmissionInboxReceipt
	admitted []any
	onAccept func()
	onRetire func(SubmissionRetirement)
}

type nativeSubmissionInboxReceipt struct {
	target string
	seq    int64
	index  int // -1 means the occurrence was claimed or removed.
}

func NewSubmissions(changed func()) *Submissions {
	return &Submissions{changed: changed, entries: make(map[string]*nativeSubmission)}
}

// SetAcceptedObserver installs the scope's acceptance edge. It runs once per
// accepted request, outside mu and before Changed or the submitter's onAccept.
func (s *Submissions) SetAcceptedObserver(observer func()) {
	s.mu.Lock()
	s.acceptedObserver = observer
	s.mu.Unlock()
}

// Begin registers an invisible echo. Only a successful prompt call or an
// Inbox occurrence publishes it; running state determines queued placement.
func (s *Submissions) Begin(input SubmissionInput, running bool) string {
	requestID := nativeSubmissionID()
	placement := "transcript"
	if running {
		placement = "queued"
		if input.Mode == "steer" {
			placement = "steering"
		}
	}
	s.mu.Lock()
	if s.disposed {
		if input.OnRetire != nil {
			s.effects = append(s.effects, func() { input.OnRetire(SubmissionRetirement{Reason: "failed"}) })
		}
	} else {
		if s.entries == nil {
			s.entries = make(map[string]*nativeSubmission)
		}
		s.entries[requestID] = &nativeSubmission{
			echo: map[string]any{
				"requestId": requestID, "placement": placement, "time": time.Now().UnixMilli(),
				"text": input.Text, "attachments": nativeSubmissionCopyList(input.Attachments),
			},
			onAccept: input.OnAccept, onRetire: input.OnRetire,
		}
		s.order = append(s.order, requestID)
	}
	s.mu.Unlock()
	s.drainEffects()
	return requestID
}

// Snapshot returns accepted echoes in Begin order and never exposes owned maps.
func (s *Submissions) Snapshot() []any {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]any, 0, len(s.order))
	for _, requestID := range s.order {
		if entry := s.entries[requestID]; entry != nil && entry.accepted {
			result = append(result, nativeSubmissionCopy(entry.echo))
		}
	}
	return result
}

// Accept marks a matching request accepted after its prompt call succeeds.
// It does not manufacture an echo for a prompt sent without Begin or revive a retired one.
func (s *Submissions) Accept(requestID string) {
	s.mu.Lock()
	if !s.disposed {
		s.acceptLocked(requestID)
	}
	s.mu.Unlock()
	s.drainEffects()
}

func (s *Submissions) Fail(requestID string) {
	s.mu.Lock()
	if entry := s.entries[requestID]; entry != nil && entry.admitted == nil {
		s.finishLocked(requestID, SubmissionRetirement{Reason: "failed"})
	}
	s.mu.Unlock()
	s.drainEffects()
}

// Observe reconciles an event after the scope publishes it to its event source.
func (s *Submissions) Observe(event json.RawMessage) {
	var frame struct {
		Type string         `json:"type"`
		Seq  int64          `json:"seq"`
		Data map[string]any `json:"data"`
	}
	if json.Unmarshal(event, &frame) != nil {
		return
	}
	s.mu.Lock()
	if !s.disposed {
		switch frame.Type {
		case "agent/inbox/spliced":
			target, _ := frame.Data["target"].(string)
			start := nativeSubmissionInt(frame.Data["start"])
			removedCount := nativeSubmissionInt(frame.Data["removedCount"])
			inserted := nativeSubmissionList(frame.Data["inserted"])
			outcome, _ := frame.Data["outcome"].(string)
			for _, requestID := range append([]string(nil), s.order...) {
				entry := s.entries[requestID]
				receipt := entry.receipt
				if receipt == nil || receipt.target != target || receipt.index < 0 || receipt.seq >= frame.Seq {
					continue
				}
				removed := receipt.index >= start && receipt.index < start+removedCount
				if removed && outcome == "canceled" {
					if entry.admitted == nil {
						s.finishLocked(requestID, SubmissionRetirement{Reason: "failed"})
					}
					continue
				}
				receipt.seq = frame.Seq
				if removed {
					receipt.index = -1
				} else if receipt.index >= start {
					receipt.index += len(inserted) - removedCount
				}
			}
			s.insertionsLocked(target, inserted, start, frame.Seq)
		case "request/context", "turn/end":
			for _, requestID := range append([]string(nil), s.order...) {
				entry := s.entries[requestID]
				if entry.admitted == nil && entry.receipt != nil && entry.receipt.index < 0 && entry.receipt.seq < frame.Seq {
					s.finishLocked(requestID, SubmissionRetirement{Reason: "failed"})
				}
			}
		case "user/message":
			requestID := nativeSubmissionRequestID(frame.Data)
			if entry := s.entries[requestID]; entry != nil {
				entry.admitted = nativeSubmissionAttachments(frame.Data["content"])
				s.retireAdmittedLocked(requestID)
			}
		}
	}
	s.mu.Unlock()
	s.drainEffects()
}

// ObserveInbox follows the projection store's higher-sequence-wins rule. Queue
// echoes leave when the queue owns their row; Chat echoes wait for admission and
// any known claim watermark so stale Inbox rows cannot reveal a duplicate.
func (s *Submissions) ObserveInbox(value any, seq int64) {
	inbox, ok := value.(map[string]any)
	if !ok {
		return
	}
	s.mu.Lock()
	if !s.disposed && (!s.hasInboxSeq || seq > s.inboxSeq) {
		s.inboxSeq, s.hasInboxSeq = seq, true
		for _, target := range []string{"next-turn", "next-step"} {
			messages := nativeSubmissionList(inbox[target])
			s.insertionsLocked(target, messages, 0, seq)
			for _, value := range messages {
				message, _ := value.(map[string]any)
				requestID := nativeSubmissionRequestID(message)
				if entry := s.entries[requestID]; entry != nil && entry.echo["placement"] == "queued" {
					s.finishLocked(requestID, SubmissionRetirement{Reason: "observed", Attachments: nativeSubmissionAttachments(message["content"])})
				}
			}
		}
		for _, requestID := range append([]string(nil), s.order...) {
			s.retireAdmittedLocked(requestID)
		}
	}
	s.mu.Unlock()
	s.drainEffects()
}

func (s *Submissions) Dispose() {
	s.mu.Lock()
	if !s.disposed {
		s.disposed = true
		for _, requestID := range append([]string(nil), s.order...) {
			entry := s.entries[requestID]
			retirement := SubmissionRetirement{Reason: "failed"}
			if entry.admitted != nil {
				retirement = SubmissionRetirement{Reason: "observed", Attachments: nativeSubmissionCopyList(entry.admitted)}
			}
			s.finishLocked(requestID, retirement)
		}
	}
	s.mu.Unlock()
	s.drainEffects()
}

func (s *Submissions) acceptLocked(requestID string) {
	entry := s.entries[requestID]
	if entry == nil || entry.accepted {
		return
	}
	entry.accepted = true
	if observer := s.acceptedObserver; observer != nil {
		s.effects = append(s.effects, observer)
	}
	s.changedLocked()
	if callback := entry.onAccept; callback != nil {
		s.effects = append(s.effects, callback)
	}
}

func (s *Submissions) insertionsLocked(target string, messages []any, start int, seq int64) {
	for index, value := range messages {
		message, _ := value.(map[string]any)
		requestID := nativeSubmissionRequestID(message)
		entry := s.entries[requestID]
		if entry == nil || (entry.receipt != nil && entry.receipt.seq > seq) {
			continue
		}
		entry.receipt = &nativeSubmissionInboxReceipt{target: target, seq: seq, index: start + index}
		s.acceptLocked(requestID)
	}
}

func (s *Submissions) retireAdmittedLocked(requestID string) {
	entry := s.entries[requestID]
	if entry == nil || entry.admitted == nil {
		return
	}
	if receipt := entry.receipt; receipt != nil && receipt.index < 0 && (!s.hasInboxSeq || s.inboxSeq < receipt.seq) {
		return
	}
	s.finishLocked(requestID, SubmissionRetirement{Reason: "observed", Attachments: nativeSubmissionCopyList(entry.admitted)})
}

func (s *Submissions) finishLocked(requestID string, retirement SubmissionRetirement) {
	entry := s.entries[requestID]
	if entry == nil {
		return
	}
	delete(s.entries, requestID)
	for index, id := range s.order {
		if id == requestID {
			s.order = append(s.order[:index], s.order[index+1:]...)
			break
		}
	}
	s.changedLocked()
	if callback := entry.onRetire; callback != nil {
		s.effects = append(s.effects, func() { callback(retirement) })
	}
}

func (s *Submissions) changedLocked() {
	if s.changed != nil {
		s.effects = append(s.effects, s.changed)
	}
}

// A callback can read or mutate this object. Queueing under mu preserves each
// request's accept-before-retire order without holding mu while callbacks run.
func (s *Submissions) drainEffects() {
	s.mu.Lock()
	if s.dispatching {
		s.mu.Unlock()
		return
	}
	s.dispatching = true
	for len(s.effects) > 0 {
		effect := s.effects[0]
		s.effects[0] = nil
		s.effects = s.effects[1:]
		s.mu.Unlock()
		effect()
		s.mu.Lock()
	}
	s.dispatching = false
	s.mu.Unlock()
}

func nativeSubmissionID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		panic(fmt.Errorf("generate submission identity: %w", err))
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[:4], value[4:6], value[6:8], value[8:10], value[10:])
}

func nativeSubmissionRequestID(message map[string]any) string {
	source, _ := message["source"].(map[string]any)
	if source["kind"] != "user" {
		return ""
	}
	requestID, _ := source["rpcId"].(string)
	return requestID
}

func nativeSubmissionAttachments(content any) []any {
	refs := make([]any, 0)
	for _, value := range nativeSubmissionList(content) {
		block, _ := value.(map[string]any)
		if block["type"] != "image" && block["type"] != "file" {
			continue
		}
		if attachment, ok := block["attachment"].(map[string]any); ok && attachment != nil {
			refs = append(refs, nativeSubmissionCopy(attachment))
		}
	}
	return refs
}

func nativeSubmissionList(value any) []any {
	switch value := value.(type) {
	case []any:
		return value
	case []map[string]any:
		result := make([]any, len(value))
		for i := range value {
			result[i] = value[i]
		}
		return result
	default:
		return nil
	}
}

func nativeSubmissionCopyList(value any) []any {
	result := make([]any, 0)
	for _, item := range nativeSubmissionList(value) {
		result = append(result, nativeSubmissionCopy(item))
	}
	return result
}

func nativeSubmissionCopy(value any) any {
	switch value := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(value))
		for key, item := range value {
			result[key] = nativeSubmissionCopy(item)
		}
		return result
	case []any, []map[string]any:
		return nativeSubmissionCopyList(value)
	default:
		return value
	}
}

func nativeSubmissionInt(value any) int {
	switch value := value.(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	default:
		return 0
	}
}
