package userquestions

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeClock is a manual time source for the countdown tests.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

// Now returns the current fake time.
func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Advance moves the fake time forward.
func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// recordingChannel is a WaterfallChannel that records how it settled.
type recordingChannel struct {
	deadline    time.Time
	hasDeadline bool

	resolved   []Answer
	rejections []RejectionCode
	delegated  int
}

func (r *recordingChannel) Deadline() (time.Time, bool) { return r.deadline, r.hasDeadline }

func (r *recordingChannel) Resolve(answer Answer) { r.resolved = append(r.resolved, answer) }

func (r *recordingChannel) Reject(code RejectionCode) { r.rejections = append(r.rejections, code) }

func (r *recordingChannel) Delegate() { r.delegated++ }

// recordingRPC is an RPCChannel with a fixed acceptance.
type recordingRPC struct {
	accepted bool
	err      error
	answers  []Answer
}

func (r *recordingRPC) Answer(answer Answer) (bool, error) {
	r.answers = append(r.answers, answer)
	return r.accepted, r.err
}

// recordingSeat records Hide calls.
type recordingSeat struct{ hides int }

func (s *recordingSeat) Hide() { s.hides++ }

// newTestCard builds a card with a manual clock at epoch 2026-01-01.
func newTestCard(t *testing.T, callID string, questions []Question, options ...CardOption) (*PendingQuestion, *fakeClock) {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	options = append(options, WithClock(clock.Now))
	return NewPendingQuestion("session-1", questions, callID, options...), clock
}

func modeQuestion() []Question {
	return []Question{{
		ID:       "mode",
		Question: "Choose a mode",
		Options:  []Option{{Label: "Fast"}, {Label: "Careful"}},
	}}
}

// TestPendingQuestionPublishesOnlyRealStateChanges mirrors the official
// no-op guards (pending-question.client.spec.ts:78-94).
func TestPendingQuestionPublishesOnlyRealStateChanges(t *testing.T) {
	card, _ := newTestCard(t, "call-1", modeQuestion())
	var notifications int
	card.Subscribe(func() { notifications++ })

	card.SetState(StateOpen)
	card.Timeout()
	card.TakeTime()
	card.TakeTime()
	card.Timeout()
	card.Close()
	card.Close()

	if notifications != 2 {
		t.Errorf("published %d times, want 2 (take time and close)", notifications)
	}
	snapshot := card.Snapshot()
	if snapshot.State != StateOpen {
		t.Errorf("state = %q, want open", snapshot.State)
	}
	if snapshot.Countdown != nil {
		t.Errorf("countdown = %+v, want none", snapshot.Countdown)
	}
	if snapshot.Channel != ChannelNone {
		t.Errorf("channel = %q, want none", snapshot.Channel)
	}
	if !snapshot.Closed {
		t.Error("closed = false, want true")
	}
	if keys := card.LiveKeys(); len(keys) != 1 || keys[0] != card.Key() {
		t.Errorf("live keys = %v, want the card key", keys)
	}
}

// TestPendingQuestionFocusFreezesPristineCountdown covers holdFocus before the
// deadline arrives and releaseFocus resuming the remainder
// (pending-question.client.spec.ts:42-61,115-140).
func TestPendingQuestionFocusFreezesPristineCountdown(t *testing.T) {
	card, clock := newTestCard(t, "call-1", modeQuestion())
	channel := &recordingChannel{deadline: clock.Now().Add(60 * time.Second), hasDeadline: true}
	card.HoldFocus()
	card.AttachWaterfall(channel)

	snapshot := card.Snapshot()
	if snapshot.WaitState != WaitFocused {
		t.Errorf("wait state = %q, want focused", snapshot.WaitState)
	}
	if snapshot.Countdown == nil || snapshot.Countdown.Running || snapshot.Countdown.Remaining != 60*time.Second {
		t.Fatalf("countdown = %+v, want frozen at 60s", snapshot.Countdown)
	}

	clock.Advance(10 * time.Second)
	card.ReleaseFocus()
	snapshot = card.Snapshot()
	if snapshot.WaitState != WaitCounting {
		t.Errorf("wait state = %q, want counting", snapshot.WaitState)
	}
	if snapshot.Countdown == nil || !snapshot.Countdown.Running {
		t.Fatalf("countdown = %+v, want running", snapshot.Countdown)
	}
	if snapshot.Countdown.Remaining != 60*time.Second {
		t.Errorf("remaining = %v, want 60s", snapshot.Countdown.Remaining)
	}
	clock.Advance(5 * time.Second)
	card.Tick()
	if remaining := card.Snapshot().Countdown.Remaining; remaining != 55*time.Second {
		t.Errorf("remaining after 5s = %v, want 55s", remaining)
	}
}

// TestPendingQuestionIndefiniteQuestionHasNoCountdown mirrors the blocking
// question never growing a wait status (pending-question.client.spec.ts:63-76).
func TestPendingQuestionIndefiniteQuestionHasNoCountdown(t *testing.T) {
	card, _ := newTestCard(t, "call-1", modeQuestion())
	card.AttachWaterfall(&recordingChannel{})
	card.HoldFocus()
	card.ReleaseFocus()
	if countdown := card.Snapshot().Countdown; countdown != nil {
		t.Errorf("countdown = %+v, want none", countdown)
	}
}

// TestPendingQuestionHeldAndEditedCardsKeepNoCountdown mirrors a hold or an
// edit that survives a re-delivered timed request
// (pending-question.client.spec.ts:96-113).
func TestPendingQuestionHeldAndEditedCardsKeepNoCountdown(t *testing.T) {
	held, clock := newTestCard(t, "call-1", modeQuestion())
	held.TakeTime()
	held.AttachWaterfall(&recordingChannel{deadline: clock.Now().Add(time.Minute), hasDeadline: true})
	snapshot := held.Snapshot()
	if snapshot.WaitState != WaitWaiting {
		t.Errorf("held wait state = %q, want waiting", snapshot.WaitState)
	}
	if snapshot.Countdown == nil || snapshot.Countdown.Running || snapshot.Countdown.Remaining != 0 {
		t.Errorf("held countdown = %+v, want a frozen zero", snapshot.Countdown)
	}

	edited, clock := newTestCard(t, "call-2", modeQuestion())
	edited.Engage()
	edited.AttachWaterfall(&recordingChannel{deadline: clock.Now().Add(time.Minute), hasDeadline: true})
	snapshot = edited.Snapshot()
	if snapshot.WaitState != WaitEditing {
		t.Errorf("edited wait state = %q, want editing", snapshot.WaitState)
	}
	if snapshot.Countdown == nil || snapshot.Countdown.Running {
		t.Errorf("edited countdown = %+v, want frozen", snapshot.Countdown)
	}
}

// TestPendingQuestionTimeoutSettlesWaterfallWithCode covers the timeout branch:
// the card rejects the waterfall with ASK_TIMED_OUT, drops the deadline and
// stays open (QuestionComposer.tsx:820-852).
func TestPendingQuestionTimeoutSettlesWaterfallWithCode(t *testing.T) {
	card, clock := newTestCard(t, "call-1", modeQuestion())
	channel := &recordingChannel{deadline: clock.Now().Add(time.Second), hasDeadline: true}
	card.AttachWaterfall(channel)

	clock.Advance(2 * time.Second)
	card.Tick()

	if len(channel.rejections) != 1 || channel.rejections[0] != CodeTimedOut {
		t.Fatalf("rejections = %v, want one ASK_TIMED_OUT", channel.rejections)
	}
	snapshot := card.Snapshot()
	if snapshot.State != StateOpen || snapshot.Closed {
		t.Errorf("snapshot state = %q closed=%v, want open and live", snapshot.State, snapshot.Closed)
	}
	if snapshot.Countdown != nil {
		t.Errorf("countdown = %+v, want none after the timeout", snapshot.Countdown)
	}
	if snapshot.Channel != ChannelNone {
		t.Errorf("channel = %q, want none", snapshot.Channel)
	}
	if snapshot.WaitState != WaitCounting {
		t.Errorf("wait state = %q, want counting", snapshot.WaitState)
	}
	if _, running := card.Deadline(); running {
		t.Error("the countdown still runs after the timeout")
	}
	// A settled waterfall detaches once through onSettle; the card then has no
	// channel to submit through.
	if err := card.Answer(Answer{}); !errors.Is(err, ErrNoChannel) {
		t.Errorf("answer after timeout = %v, want ErrNoChannel", err)
	}
}

// TestPendingQuestionTimeoutRespectsHoldEngageFocus checks that a frozen
// countdown never times the request out
// (contract/slots.ts:499-509).
func TestPendingQuestionTimeoutRespectsHoldEngageFocus(t *testing.T) {
	for name, freeze := range map[string]func(*PendingQuestion){
		"held":    func(card *PendingQuestion) { card.TakeTime() },
		"engaged": func(card *PendingQuestion) { card.Engage() },
		"focused": func(card *PendingQuestion) { card.HoldFocus() },
	} {
		t.Run(name, func(t *testing.T) {
			card, clock := newTestCard(t, "call-1", modeQuestion())
			channel := &recordingChannel{deadline: clock.Now().Add(time.Second), hasDeadline: true}
			card.AttachWaterfall(channel)
			freeze(card)
			clock.Advance(2 * time.Second)
			card.Tick()
			card.Timeout()
			if len(channel.rejections) != 0 {
				t.Errorf("rejections = %v, want none while frozen", channel.rejections)
			}
		})
	}
}

// TestPendingQuestionAnswerChannels covers the waterfall, Remote and missing
// channels (contract/slots.ts:523-540).
func TestPendingQuestionAnswerChannels(t *testing.T) {
	answer := Answer{Answers: []AnswerItem{{ID: "mode", Selected: []string{"Fast"}}}}

	waterfallCard, _ := newTestCard(t, "call-1", modeQuestion())
	channel := &recordingChannel{}
	waterfallCard.AttachWaterfall(channel)
	if err := waterfallCard.Answer(answer); err != nil {
		t.Fatalf("waterfall answer: %v", err)
	}
	if len(channel.resolved) != 1 || channel.resolved[0].Answers[0].Selected[0] != "Fast" {
		t.Errorf("resolved = %+v, want the answer batch", channel.resolved)
	}

	rpcCard, _ := newTestCard(t, "call-2", modeQuestion())
	rpc := &recordingRPC{accepted: true}
	rpcCard.AttachRPC(rpc)
	rpcCard.SetState(StateContinued)
	if err := rpcCard.Answer(answer); err != nil {
		t.Fatalf("rpc answer: %v", err)
	}
	if len(rpc.answers) != 1 {
		t.Errorf("rpc answers = %d, want 1", len(rpc.answers))
	}
	if snapshot := rpcCard.Snapshot(); snapshot.Channel != ChannelRPC {
		t.Errorf("channel = %q, want rpc", snapshot.Channel)
	}

	refusing := &recordingRPC{accepted: false}
	rpcCard.AttachRPC(refusing)
	if err := rpcCard.Answer(answer); !errors.Is(err, ErrNotAnswerable) {
		t.Errorf("refused rpc answer = %v, want ErrNotAnswerable", err)
	}

	noChannel, _ := newTestCard(t, "call-3", modeQuestion())
	if err := noChannel.Answer(answer); !errors.Is(err, ErrNoChannel) {
		t.Errorf("answer without a channel = %v, want ErrNoChannel", err)
	}
}

// TestPendingQuestionDismissal covers hide-vs-cancel and the missing-channel
// error (contract/slots.ts:542-555).
func TestPendingQuestionDismissal(t *testing.T) {
	named, _ := newTestCard(t, "call-1", modeQuestion())
	seat := &recordingSeat{}
	named.AttachSeat(seat)
	if named.Dismissal() != DismissHide {
		t.Errorf("named dismissal = %q, want hide", named.Dismissal())
	}
	if err := named.Dismiss(); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	if seat.hides != 1 {
		t.Errorf("seat hides = %d, want 1", seat.hides)
	}

	unnamed, _ := newTestCard(t, "", modeQuestion())
	if unnamed.Dismissal() != DismissCancel {
		t.Errorf("unnamed dismissal = %q, want cancel", unnamed.Dismissal())
	}
	if err := unnamed.Dismiss(); !errors.Is(err, ErrNoCancellation) {
		t.Errorf("dismiss without a channel = %v, want ErrNoCancellation", err)
	}
	channel := &recordingChannel{}
	unnamed.AttachWaterfall(channel)
	if err := unnamed.Dismiss(); err != nil {
		t.Fatalf("dismiss with a channel: %v", err)
	}
	if len(channel.rejections) != 1 || channel.rejections[0] != CodeCancelled {
		t.Errorf("rejections = %v, want one ASK_CANCELLED", channel.rejections)
	}
}

// TestPendingQuestionKindAndPriority checks the plan-review discriminator the
// pending-interaction registry ranks by (client/index.ts:371-373).
func TestPendingQuestionKindAndPriority(t *testing.T) {
	plan := []Question{{
		ID:       "plan",
		Question: "Review the plan",
		Detail:   "# Plan\n\nDo the thing.",
		Options:  []Option{{Label: "Approve"}, {Label: "Refuse"}},
		Intent:   &Intent{Kind: IntentPlanReview, Approve: "Approve"},
	}}
	card, _ := newTestCard(t, "call-1", plan)
	if card.Kind() != KindPlanReview || card.Priority() != PriorityPlanReview {
		t.Errorf("kind = %q priority = %d, want plan-review/2", card.Kind(), card.Priority())
	}
	question, _ := newTestCard(t, "call-2", modeQuestion())
	if question.Kind() != KindQuestion || question.Priority() != PriorityQuestion {
		t.Errorf("kind = %q priority = %d, want question/1", question.Kind(), question.Priority())
	}
}

// TestWaterfallRequestSettlesOnce covers the settle-once channel and the
// delegation sentinel (pending-question.client.spec.ts:19-39).
func TestWaterfallRequestSettlesOnce(t *testing.T) {
	var settles int
	request := NewWaterfallRequest(time.Time{}, false, nil, func(WaterfallChannel) { settles++ })
	answer := Answer{Answers: []AnswerItem{{ID: "mode", Selected: []string{"Fast"}}}}
	request.Channel().Resolve(answer)
	request.Channel().Reject(CodeCancelled)
	request.Channel().Delegate()

	result, err := request.Result()
	if err != nil || len(result.Answers) != 1 || result.Answers[0].ID != "mode" {
		t.Fatalf("result = %+v, %v, want the answer", result, err)
	}
	if settles != 1 {
		t.Errorf("settle callback ran %d times, want 1", settles)
	}
	if request.IsDelegation(err) {
		t.Error("a resolved request reports a delegation")
	}
}

// TestWaterfallRequestAborts checks the delivery lifetime settling the request
// with ASK_ABORTED.
func TestWaterfallRequestAborts(t *testing.T) {
	abort := make(chan struct{})
	close(abort)
	var settles int
	request := NewWaterfallRequest(time.Time{}, false, abort, func(WaterfallChannel) { settles++ })
	_, err := request.Result()
	rejection, ok := AsRejection(err)
	if !ok || rejection.Code != CodeAborted {
		t.Fatalf("err = %v, want ASK_ABORTED", err)
	}
	if settles != 1 {
		t.Errorf("settle callback ran %d times, want 1", settles)
	}
}

// TestWaterfallRequestDelegates checks that a delegation is observable through
// IsDelegation and rejects with the sentinel.
func TestWaterfallRequestDelegates(t *testing.T) {
	request := NewWaterfallRequest(time.Time{}, false, nil, nil)
	request.Channel().Delegate()
	_, err := request.Result()
	if !request.IsDelegation(err) {
		t.Fatalf("err = %v, want the delegation sentinel", err)
	}
}

// TestCardsRegistry covers card lookup, review cards, reveal and disposal
// (QuestionCards, client/index.ts:82-205).
func TestCardsRegistry(t *testing.T) {
	type publication struct {
		key      string
		withdraw func()
	}
	var published []*publication
	publisher := func(card *PendingQuestion, delegate func()) func() {
		entry := &publication{key: card.Key()}
		entry.withdraw = func() {}
		published = append(published, entry)
		return entry.withdraw
	}
	cards := NewCards(publisher)

	first := cards.Ensure("s1", modeQuestion(), "call-1")
	again := cards.Ensure("s1", modeQuestion(), "call-1")
	if first != again {
		t.Error("Ensure created a second card for the same call")
	}
	if keys := cards.KeysFor("s1"); len(keys) != 1 || keys[0] != KeyOf("s1", "call-1") {
		t.Errorf("keys for s1 = %v", keys)
	}
	if len(published) != 1 {
		t.Errorf("published %d cards, want 1", len(published))
	}
	if !cards.Reveal("s1", "call-1") {
		t.Error("Reveal reported no card")
	}
	if cards.Reveal("s1", "unknown") {
		t.Error("Reveal found an unknown call")
	}

	record := []AnswerItem{{ID: "mode", Selected: []string{"Fast"}}}
	// A live card is shown as it stands, never replaced by a stale copy of
	// itself (client/index.ts:172-192).
	if !cards.Review("s1", "call-1", modeQuestion(), record) {
		t.Error("Review refused the live call")
	}
	live, _ := cards.ByCallID("s1", "call-1")
	if live.ReviewAnswers() != nil {
		t.Errorf("the live card gained recorded answers: %+v", live.ReviewAnswers())
	}
	if !cards.Review("s1", "settled-1", modeQuestion(), record) {
		t.Error("Review refused the settled call")
	}
	card, _ := cards.ByCallID("s1", "settled-1")
	if len(card.ReviewAnswers()) != 1 || card.ReviewAnswers()[0].Selected[0] != "Fast" {
		t.Errorf("review answers = %+v", card.ReviewAnswers())
	}

	waterfall := &recordingChannel{}
	card.AttachWaterfall(waterfall)
	cards.Dispose()
	if waterfall.delegated != 1 {
		t.Errorf("dispose delegated %d waterfalls, want 1", waterfall.delegated)
	}
	if len(cards.Values()) != 0 {
		t.Errorf("cards after dispose = %d, want 0", len(cards.Values()))
	}
}

// TestCardsUnnamedRequestGetsFreshKeys checks that a request without a call id
// always gets a fresh card (client/index.ts:105-115).
func TestCardsUnnamedRequestGetsFreshKeys(t *testing.T) {
	cards := NewCards(nil)
	first := cards.Ensure("s1", modeQuestion(), "")
	second := cards.Ensure("s1", modeQuestion(), "")
	if first.Key() == second.Key() {
		t.Errorf("unnamed cards share key %q", first.Key())
	}
	if first.Dismissal() != DismissCancel {
		t.Errorf("unnamed dismissal = %q, want cancel", first.Dismissal())
	}
}

// TestPendingQuestionOutcomes covers the four settled states the host logs:
// pending, submitted, cancelled and timed out, plus a delegated request.
func TestPendingQuestionOutcomes(t *testing.T) {
	submitted, _ := newTestCard(t, "call-1", modeQuestion())
	channel := &recordingChannel{}
	submitted.AttachWaterfall(channel)
	if got := submitted.Outcome(); got != OutcomePending {
		t.Errorf("initial outcome = %q, want pending", got)
	}
	if err := submitted.Answer(Answer{Answers: []AnswerItem{{ID: "mode", Selected: []string{"Fast"}}}}); err != nil {
		t.Fatalf("answer: %v", err)
	}
	if got := submitted.Outcome(); got != OutcomeSubmitted {
		t.Errorf("outcome after answering = %q, want submitted", got)
	}

	timedOut, clock := newTestCard(t, "call-2", modeQuestion())
	timedOut.AttachWaterfall(&recordingChannel{deadline: clock.Now().Add(time.Second), hasDeadline: true})
	clock.Advance(2 * time.Second)
	timedOut.Tick()
	if got := timedOut.Outcome(); got != OutcomeTimedOut {
		t.Errorf("outcome after the countdown = %q, want timed-out", got)
	}

	cancelled, _ := newTestCard(t, "", modeQuestion())
	cancelled.AttachWaterfall(&recordingChannel{})
	if err := cancelled.Dismiss(); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	if got := cancelled.Outcome(); got != OutcomeCancelled {
		t.Errorf("outcome after cancelling = %q, want cancelled", got)
	}

	delegated, _ := newTestCard(t, "call-3", modeQuestion())
	delegated.AttachWaterfall(&recordingChannel{})
	delegated.Delegate()
	if got := delegated.Outcome(); got != OutcomeDelegated {
		t.Errorf("outcome after delegating = %q, want delegated", got)
	}
}
