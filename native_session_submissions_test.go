package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func submissionTestBegin(s *nativeSessionSubmissions, input map[string]any, running bool) (string, func()) {
	handle := s.Begin(input, running, !running)
	return handle["requestId"].(string), handle["abandon"].(func())
}

func submissionTestMessage(requestID string, refs ...any) map[string]any {
	content := []any{map[string]any{"type": "text", "text": "submitted"}}
	for index, ref := range refs {
		kind := "image"
		if index%2 == 1 {
			kind = "file"
		}
		content = append(content, map[string]any{"type": kind, "attachment": ref})
	}
	return map[string]any{"source": map[string]any{"kind": "user", "rpcId": requestID}, "content": content}
}

func submissionTestEvent(t *testing.T, s *nativeSessionSubmissions, kind string, seq int64, data any) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"type": kind, "seq": seq, "data": data})
	if err != nil {
		t.Fatal(err)
	}
	s.Observe(raw)
}

func submissionTestInbox(target string, messages ...any) map[string]any {
	return map[string]any{"next-turn": []any{}, "next-step": []any{}, target: messages}
}

func submissionTestIDs(s *nativeSessionSubmissions) []string {
	ids := make([]string, 0)
	for _, value := range s.Snapshot() {
		ids = append(ids, value.(map[string]any)["requestId"].(string))
	}
	return ids
}

func TestNativeSessionSubmissionsBeginInvisibleUntilAccepted(t *testing.T) {
	changes, accepts := 0, 0
	var s *nativeSessionSubmissions
	s = newNativeSessionSubmissions(func() { changes++; _ = s.Snapshot() })
	preview := map[string]any{"previewUrl": "blob:image"}
	attachments := []any{map[string]any{"type": "image", "value": preview}}
	before := time.Now().UnixMilli()
	id, _ := submissionTestBegin(s, map[string]any{
		"mode": "queue", "text": "hello", "attachments": attachments,
		"onAccept": func(value any) {
			accepts++
			if value != nil {
				t.Errorf("onAccept value = %v", value)
			}
		},
	}, false)
	if len(id) != 36 || id[14] != '4' {
		t.Fatalf("request identity = %q", id)
	}
	if got := s.Snapshot(); len(got) != 0 || changes != 0 || accepts != 0 {
		t.Fatalf("unaccepted echo was published: %v, changes=%d, accepts=%d", got, changes, accepts)
	}
	preview["previewUrl"] = "caller mutation"
	s.Accept(id, map[string]any{"accepted": true})
	s.Accept(id, map[string]any{"accepted": true})
	echo := s.Snapshot()[0].(map[string]any)
	if echo["requestId"] != id || echo["text"] != "hello" || echo["placement"] != "transcript" || accepts != 1 || changes != 1 {
		t.Fatalf("accepted echo = %v, accepts=%d, changes=%d", echo, accepts, changes)
	}
	if stamp := echo["time"].(int64); stamp < before || stamp > time.Now().UnixMilli() {
		t.Fatalf("submission time = %d", stamp)
	}
	image := echo["attachments"].([]any)[0].(map[string]any)["value"].(map[string]any)
	if image["previewUrl"] != "blob:image" {
		t.Fatalf("input attachment was not captured: %v", image)
	}
	echo["text"], image["previewUrl"] = "snapshot mutation", "changed"
	current := s.Snapshot()[0].(map[string]any)
	if current["text"] != "hello" || current["attachments"].([]any)[0].(map[string]any)["value"].(map[string]any)["previewUrl"] != "blob:image" {
		t.Fatalf("snapshot mutation escaped: %v", current)
	}
	s.Accept("unregistered", map[string]any{"accepted": true})
	if got := submissionTestIDs(s); !reflect.DeepEqual(got, []string{id}) {
		t.Fatalf("unregistered prompt manufactured echo: %v", got)
	}
}

func TestNativeSessionSubmissionsTwoPromptsCompleteOutOfOrder(t *testing.T) {
	s := newNativeSessionSubmissions(nil)
	var calls []string
	first, _ := submissionTestBegin(s, map[string]any{"mode": "queue", "text": "first", "onAccept": func(any) { calls = append(calls, "first") }}, false)
	second, _ := submissionTestBegin(s, map[string]any{"mode": "queue", "text": "second", "onAccept": func(any) { calls = append(calls, "second") }}, false)
	s.Accept(second, map[string]any{"accepted": true})
	if got := submissionTestIDs(s); !reflect.DeepEqual(got, []string{second}) {
		t.Fatalf("second completion = %v", got)
	}
	s.Accept(first, map[string]any{"accepted": true})
	if got := submissionTestIDs(s); !reflect.DeepEqual(got, []string{first, second}) || !reflect.DeepEqual(calls, []string{"second", "first"}) {
		t.Fatalf("Begin ordering = %v, acceptance ordering = %v", got, calls)
	}
	submissionTestEvent(t, s, "user/message", 10, submissionTestMessage(second))
	if got := submissionTestIDs(s); !reflect.DeepEqual(got, []string{first}) {
		t.Fatalf("second admission removed wrong prompt: %v", got)
	}
	submissionTestEvent(t, s, "user/message", 11, submissionTestMessage(first))
	if len(s.Snapshot()) != 0 {
		t.Fatal("admitted prompts retained echoes")
	}
}

func TestNativeSessionSubmissionsPlacementCapturesRunningAndMode(t *testing.T) {
	for _, tc := range []struct {
		name, mode, placement string
		running, blank        bool
	}{
		{"idle queue", "queue", "transcript", false, true},
		{"idle steer", "steer", "transcript", false, false},
		{"running queue", "queue", "queued", true, false},
		{"running steer", "steer", "steering", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newNativeSessionSubmissions(nil)
			handle := s.Begin(map[string]any{"mode": tc.mode}, tc.running, tc.blank)
			s.Accept(handle["requestId"].(string), map[string]any{"accepted": true})
			if got := s.Snapshot()[0].(map[string]any)["placement"]; got != tc.placement {
				t.Fatalf("placement = %v, want %s", got, tc.placement)
			}
		})
	}
}

func TestNativeSessionSubmissionsDurableBeforeReceiptNeverReappears(t *testing.T) {
	s := newNativeSessionSubmissions(nil)
	accepts := 0
	var retirements []any
	refs := []any{map[string]any{"id": "image"}, map[string]any{"id": "file"}, map[string]any{"id": "last-image"}}
	id, abandon := submissionTestBegin(s, map[string]any{
		"mode": "queue", "onAccept": func(any) { accepts++ },
		"onRetire": func(value any) { retirements = append(retirements, value) },
	}, false)
	submissionTestEvent(t, s, "user/message", 0, submissionTestMessage(id, refs...))
	s.Accept(id, map[string]any{"accepted": true})
	submissionTestEvent(t, s, "user/message", 0, submissionTestMessage(id, refs...))
	abandon()
	s.Fail(id)
	s.Dispose()
	want := []any{map[string]any{"reason": "observed", "attachments": refs}}
	if len(s.Snapshot()) != 0 || accepts != 0 || !reflect.DeepEqual(retirements, want) {
		t.Fatalf("late receipt revived echo: snapshot=%v accepts=%d retirements=%v", s.Snapshot(), accepts, retirements)
	}
}

func TestNativeSessionSubmissionsInboxAcceptsBeforePromptReceipt(t *testing.T) {
	for _, tc := range []struct {
		mode, target, placement string
		running                 bool
	}{
		{"queue", "next-turn", "transcript", false},
		{"steer", "next-step", "steering", true},
		{"queue", "next-turn", "queued", true},
	} {
		t.Run(tc.placement, func(t *testing.T) {
			var calls []string
			s := newNativeSessionSubmissions(nil)
			id, _ := submissionTestBegin(s, map[string]any{
				"mode": tc.mode, "onAccept": func(any) { calls = append(calls, "accepted") },
				"onRetire": func(value any) { calls = append(calls, value.(map[string]any)["reason"].(string)) },
			}, tc.running)
			message := submissionTestMessage(id)
			submissionTestEvent(t, s, "agent/inbox/spliced", 2, map[string]any{"target": tc.target, "start": 0, "inserted": []any{message}})
			if len(s.Snapshot()) != 1 || !reflect.DeepEqual(calls, []string{"accepted"}) {
				t.Fatalf("durable inbox acceptance = %v / %v", s.Snapshot(), calls)
			}
			s.Accept(id, map[string]any{"accepted": true})
			s.ObserveInbox(submissionTestInbox(tc.target, message), 2)
			if tc.placement == "queued" {
				if len(s.Snapshot()) != 0 || !reflect.DeepEqual(calls, []string{"accepted", "observed"}) {
					t.Fatalf("queue handoff = %v / %v", s.Snapshot(), calls)
				}
			} else {
				if len(s.Snapshot()) != 1 || !reflect.DeepEqual(calls, []string{"accepted"}) {
					t.Fatalf("Chat echo retired before admission: %v / %v", s.Snapshot(), calls)
				}
				submissionTestEvent(t, s, "user/message", 3, message)
			}
			s.Accept(id, map[string]any{"accepted": true})
			submissionTestEvent(t, s, "user/message", 4, message)
			if !reflect.DeepEqual(calls, []string{"accepted", "observed"}) {
				t.Fatalf("callbacks repeated: %v", calls)
			}
		})
	}
}

func TestNativeSessionSubmissionsQueuedProjectionBeforeReceipt(t *testing.T) {
	s := newNativeSessionSubmissions(nil)
	var calls []string
	id, _ := submissionTestBegin(s, map[string]any{
		"mode": "queue", "onAccept": func(any) { calls = append(calls, "accepted") },
		"onRetire": func(value any) { calls = append(calls, value.(map[string]any)["reason"].(string)) },
	}, true)
	s.ObserveInbox(submissionTestInbox("next-turn", submissionTestMessage(id)), 1)
	s.Accept(id, map[string]any{"accepted": true})
	if len(s.Snapshot()) != 0 || !reflect.DeepEqual(calls, []string{"accepted", "observed"}) {
		t.Fatalf("queue-before-receipt = %v / %v", s.Snapshot(), calls)
	}
}

func TestNativeSessionSubmissionsChatWaitsForClaimWatermark(t *testing.T) {
	for _, mode := range []string{"queue", "steer"} {
		for _, projectionFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/projection-first=%t", mode, projectionFirst), func(t *testing.T) {
				s := newNativeSessionSubmissions(nil)
				var retirements []any
				id, abandon := submissionTestBegin(s, map[string]any{"mode": mode, "onRetire": func(value any) { retirements = append(retirements, value) }}, mode == "steer")
				s.Accept(id, map[string]any{"accepted": true})
				target := "next-turn"
				if mode == "steer" {
					target = "next-step"
				}
				refs := []any{map[string]any{"id": "admitted-image"}, map[string]any{"id": "admitted-file"}}
				message := submissionTestMessage(id, refs...)
				queued := submissionTestInbox(target, message)
				empty := submissionTestInbox(target)
				if projectionFirst {
					s.ObserveInbox(queued, 2)
				}
				submissionTestEvent(t, s, "agent/inbox/spliced", 2, map[string]any{"target": target, "start": 0, "inserted": []any{message}})
				submissionTestEvent(t, s, "agent/inbox/spliced", 3, map[string]any{"target": target, "start": 0, "removedCount": 1, "inserted": []any{}})
				if projectionFirst {
					s.ObserveInbox(empty, 3)
				}
				submissionTestEvent(t, s, "user/message", 4, message)
				if !projectionFirst {
					submissionTestEvent(t, s, "turn/end", 5, map[string]any{})
					abandon()
					s.Fail(id)
					s.ObserveInbox(queued, 2)
					if len(s.Snapshot()) != 1 || len(retirements) != 0 {
						t.Fatalf("admitted echo disappeared before claim watermark: %v / %v", s.Snapshot(), retirements)
					}
					s.ObserveInbox(empty, 3)
				}
				want := []any{map[string]any{"reason": "observed", "attachments": refs}}
				if len(s.Snapshot()) != 0 || !reflect.DeepEqual(retirements, want) {
					t.Fatalf("watermark handoff = %v / %v", s.Snapshot(), retirements)
				}
				s.ObserveInbox(queued, 2)
				s.Accept(id, map[string]any{"accepted": true})
				if len(s.Snapshot()) != 0 || len(retirements) != 1 {
					t.Fatal("stale projection or late receipt resurrected handoff")
				}
			})
		}
	}
}

func TestNativeSessionSubmissionsSpliceIndexesCancellationAndFailedClaim(t *testing.T) {
	for _, outcome := range []string{"canceled", "unadmitted claim"} {
		t.Run(outcome, func(t *testing.T) {
			s := newNativeSessionSubmissions(nil)
			var retirements []any
			id, _ := submissionTestBegin(s, map[string]any{"mode": "queue", "onRetire": func(value any) { retirements = append(retirements, value) }}, false)
			submissionTestEvent(t, s, "agent/inbox/spliced", 1, map[string]any{"target": "next-turn", "start": 0, "inserted": []any{submissionTestMessage(id)}})
			submissionTestEvent(t, s, "agent/inbox/spliced", 2, map[string]any{"target": "next-turn", "start": 0, "inserted": []any{submissionTestMessage("other")}})
			data := map[string]any{"target": "next-turn", "start": 1, "removedCount": 1, "inserted": []any{}}
			if outcome == "canceled" {
				data["outcome"] = "canceled"
			}
			submissionTestEvent(t, s, "agent/inbox/spliced", 3, data)
			if outcome != "canceled" {
				if len(s.Snapshot()) != 1 {
					t.Fatal("claim retired before a context/end boundary")
				}
				submissionTestEvent(t, s, "request/context", 4, map[string]any{})
			}
			if len(s.Snapshot()) != 0 || !reflect.DeepEqual(retirements, []any{map[string]any{"reason": "failed"}}) {
				t.Fatalf("removed occurrence did not retire failed: %v / %v", s.Snapshot(), retirements)
			}
		})
	}
}

func TestNativeSessionSubmissionsFailureAbandonDisposeAndLateReceipt(t *testing.T) {
	for _, path := range []string{"fail", "abandon", "dispose", "begin-after-dispose"} {
		t.Run(path, func(t *testing.T) {
			s := newNativeSessionSubmissions(nil)
			accepts := 0
			var retirements []any
			if path == "begin-after-dispose" {
				s.Dispose()
			}
			id, abandon := submissionTestBegin(s, map[string]any{
				"mode": "queue", "onAccept": func(any) { accepts++ },
				"onRetire": func(value any) { retirements = append(retirements, value) },
			}, false)
			switch path {
			case "fail":
				s.Fail(id)
			case "abandon":
				abandon()
			case "dispose":
				s.Dispose()
			}
			abandon()
			s.Accept(id, map[string]any{"accepted": true})
			s.ObserveInbox(submissionTestInbox("next-turn", submissionTestMessage(id)), 1)
			submissionTestEvent(t, s, "user/message", 2, submissionTestMessage(id))
			s.Dispose()
			if len(s.Snapshot()) != 0 || accepts != 0 || !reflect.DeepEqual(retirements, []any{map[string]any{"reason": "failed"}}) {
				t.Fatalf("%s result: snapshot=%v accepts=%d retirements=%v", path, s.Snapshot(), accepts, retirements)
			}
		})
	}
}

func TestNativeSessionSubmissionsDisposeKeepsAdmittedOutcome(t *testing.T) {
	s := newNativeSessionSubmissions(nil)
	var retirements []any
	id, _ := submissionTestBegin(s, map[string]any{"mode": "queue", "onRetire": func(value any) { retirements = append(retirements, value) }}, false)
	message := submissionTestMessage(id, map[string]any{"id": "image"})
	submissionTestEvent(t, s, "agent/inbox/spliced", 1, map[string]any{"target": "next-turn", "inserted": []any{message}})
	submissionTestEvent(t, s, "agent/inbox/spliced", 2, map[string]any{"target": "next-turn", "removedCount": 1})
	submissionTestEvent(t, s, "user/message", 3, message)
	if len(retirements) != 0 {
		t.Fatal("retired ahead of claim watermark")
	}
	s.Dispose()
	s.Dispose()
	want := []any{map[string]any{"reason": "observed", "attachments": []any{map[string]any{"id": "image"}}}}
	if len(s.Snapshot()) != 0 || !reflect.DeepEqual(retirements, want) {
		t.Fatalf("disposed admission = %v / %v", s.Snapshot(), retirements)
	}
}

func TestNativeSessionSubmissionsCallbacksMayReenter(t *testing.T) {
	var s *nativeSessionSubmissions
	var calls []string
	s = newNativeSessionSubmissions(func() { _ = s.Snapshot() })
	id, _ := submissionTestBegin(s, map[string]any{
		"onAccept": func(any) {
			calls = append(calls, "accept")
			for _, echo := range s.Snapshot() {
				s.Fail(echo.(map[string]any)["requestId"].(string))
			}
		},
		"onRetire": func(value any) { calls = append(calls, value.(map[string]any)["reason"].(string)); _ = s.Snapshot() },
	}, false)
	done := make(chan struct{})
	go func() { s.Accept(id, map[string]any{"accepted": true}); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("callbacks deadlocked on submission owner")
	}
	if len(s.Snapshot()) != 0 || !reflect.DeepEqual(calls, []string{"accept", "failed"}) {
		t.Fatalf("reentrant callbacks = %v / %v", s.Snapshot(), calls)
	}
}

func TestNativeSessionSubmissionsAcceptedObserverPrecedesPublication(t *testing.T) {
	for _, path := range []string{"receipt", "inbox", "queued inbox", "inbox event"} {
		t.Run(path, func(t *testing.T) {
			var calls []string
			var s *nativeSessionSubmissions
			s = newNativeSessionSubmissions(func() { calls = append(calls, "changed"); _ = s.Snapshot() })
			s.SetAcceptedObserver(func() { calls = append(calls, "observer"); _ = s.Snapshot() })
			id, _ := submissionTestBegin(s, map[string]any{"mode": "queue", "onAccept": func(any) { calls = append(calls, "onAccept") }}, path == "queued inbox")
			message := submissionTestMessage(id)
			switch path {
			case "receipt":
				s.Accept(id, map[string]any{"accepted": true})
			case "inbox", "queued inbox":
				s.ObserveInbox(submissionTestInbox("next-turn", message), 2)
			case "inbox event":
				submissionTestEvent(t, s, "agent/inbox/spliced", 2, map[string]any{"target": "next-turn", "inserted": []any{message}})
			}
			s.Accept(id, map[string]any{"accepted": true})
			s.ObserveInbox(submissionTestInbox("next-turn", message), 3)
			want := []string{"observer", "changed", "onAccept"}
			if path == "queued inbox" {
				want = append(want, "changed")
			}
			if !reflect.DeepEqual(calls, want) {
				t.Fatalf("acceptance edge order = %v, want %v", calls, want)
			}
		})
	}
}

func TestNativeSessionSubmissionsRetiredRequestsDoNotNotifyAcceptanceObserver(t *testing.T) {
	for _, path := range []string{"durable", "fail", "abandon", "dispose"} {
		t.Run(path, func(t *testing.T) {
			observed := 0
			s := newNativeSessionSubmissions(nil)
			s.SetAcceptedObserver(func() { observed++ })
			id, abandon := submissionTestBegin(s, map[string]any{"mode": "queue"}, false)
			switch path {
			case "durable":
				submissionTestEvent(t, s, "user/message", 1, submissionTestMessage(id))
			case "fail":
				s.Fail(id)
			case "abandon":
				abandon()
			case "dispose":
				s.Dispose()
			}
			s.Accept(id, map[string]any{"accepted": true})
			s.ObserveInbox(submissionTestInbox("next-turn", submissionTestMessage(id)), 2)
			if observed != 0 {
				t.Fatalf("retired %s request notified acceptance %d times", path, observed)
			}
		})
	}
}

func TestNativeSessionSubmissionsIgnoreStaleInboxAndForeignSources(t *testing.T) {
	s := newNativeSessionSubmissions(nil)
	accepted := 0
	id, _ := submissionTestBegin(s, map[string]any{"mode": "queue", "onAccept": func(any) { accepted++ }}, false)
	s.ObserveInbox(submissionTestInbox("next-turn"), 5)
	s.ObserveInbox(submissionTestInbox("next-turn", submissionTestMessage(id)), 4)
	foreign := submissionTestMessage(id)
	foreign["source"] = map[string]any{"kind": "agent", "rpcId": id}
	s.ObserveInbox(submissionTestInbox("next-turn", foreign, submissionTestMessage("another-request")), 6)
	submissionTestEvent(t, s, "user/message", 7, foreign)
	if len(s.Snapshot()) != 0 || accepted != 0 {
		t.Fatalf("stale or foreign row accepted request: %v / %d", s.Snapshot(), accepted)
	}
	s.ObserveInbox(submissionTestInbox("next-turn", submissionTestMessage(id)), 8)
	if len(s.Snapshot()) != 1 || accepted != 1 {
		t.Fatalf("current Inbox failed to accept: %v / %d", s.Snapshot(), accepted)
	}
}

func TestNativeSessionSubmissionsConcurrentSettlementOnlyOnce(t *testing.T) {
	s := newNativeSessionSubmissions(nil)
	var accepted, retired, changes, observed atomic.Int64
	s.changed = func() { changes.Add(1); _ = s.Snapshot() }
	s.SetAcceptedObserver(func() { observed.Add(1); _ = s.Snapshot() })
	const count = 80
	ids := make([]string, count)
	perAccepted := make([]atomic.Int64, count)
	perRetired := make([]atomic.Int64, count)
	for index := range ids {
		ids[index], _ = submissionTestBegin(s, map[string]any{
			"mode": "queue", "onAccept": func(any) { accepted.Add(1); perAccepted[index].Add(1) },
			"onRetire": func(any) { retired.Add(1); perRetired[index].Add(1) },
		}, false)
	}
	var workers sync.WaitGroup
	for _, id := range ids {
		workers.Add(3)
		go func() { defer workers.Done(); s.Accept(id, map[string]any{"accepted": true}); s.Accept(id, nil) }()
		go func() { defer workers.Done(); s.Fail(id); s.Fail(id) }()
		go func() {
			defer workers.Done()
			raw, _ := json.Marshal(map[string]any{"type": "user/message", "seq": 1, "data": submissionTestMessage(id)})
			s.Observe(raw)
			_ = s.Snapshot()
		}()
	}
	workers.Wait()
	s.Dispose()
	for index, id := range ids {
		if perAccepted[index].Load() > 1 || perRetired[index].Load() != 1 {
			t.Fatalf("request %s: accepted=%d retired=%d", id, perAccepted[index].Load(), perRetired[index].Load())
		}
	}
	if got := retired.Load(); got != count {
		t.Fatalf("retired %d requests, want %d", got, count)
	}
	if accepted.Load() > count || observed.Load() != accepted.Load() || len(s.Snapshot()) != 0 || changes.Load() < count {
		t.Fatalf("concurrent settlement: accepted=%d observed=%d retired=%d changes=%d snapshot=%v", accepted.Load(), observed.Load(), retired.Load(), changes.Load(), s.Snapshot())
	}
}
