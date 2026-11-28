package userquestions

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"sync/atomic"
	"time"
)

// Clock returns the current time; a card reads it for every countdown frame and
// tests replace it.
type Clock func() time.Time

// WaitState is the user-visible foreground wait presentation of a card
// (QuestionCardSnapshot.waitState, contract/slots.ts:203-219).
type WaitState string

const (
	// WaitCounting is a pristine countdown that is running.
	WaitCounting WaitState = "counting"
	// WaitFocused is a countdown frozen because the answer surface has focus.
	WaitFocused WaitState = "focused"
	// WaitEditing is a countdown frozen forever because the user edited a draft.
	WaitEditing WaitState = "editing"
	// WaitWaiting is an indefinite wait the user asked for.
	WaitWaiting WaitState = "waiting"
	// WaitContinued is a question whose work already continued.
	WaitContinued WaitState = "continued"
)

// ChannelKind names the channel a submission would use right now
// (QuestionCardSnapshot.channel, contract/slots.ts:215-216).
type ChannelKind string

const (
	// ChannelWaterfall submits through the live Host waterfall.
	ChannelWaterfall ChannelKind = "waterfall"
	// ChannelRPC submits through the Remote path of a continued question.
	ChannelRPC ChannelKind = "rpc"
	// ChannelNone has no channel to accept an answer.
	ChannelNone ChannelKind = "none"
)

// Countdown is the foreground countdown presentation. The card owns the
// ticking, so a hidden panel keeps counting and still times out.
type Countdown struct {
	// Remaining is the time left; zero once frozen by a hold or an edit.
	Remaining time.Duration
	// Running reports whether the deadline is live; false while a hold or an
	// edit froze it.
	Running bool
}

// Snapshot is the reactive card state every mounted presentation reads
// (QuestionCardSnapshot, contract/slots.ts:203-219).
type Snapshot struct {
	// State mirrors the projection row; open until the projection says
	// otherwise.
	State UserQuestionState
	// WaitState is the user-visible foreground wait presentation.
	WaitState WaitState
	// Countdown is absent for a request that carried no deadline.
	Countdown *Countdown
	// Channel is the channel a submission would use right now.
	Channel ChannelKind
	// Closed is set once the card left the registry.
	Closed bool
}

// Dismissal reports what closing the panel does
// (PendingQuestion.dismissal, contract/slots.ts:244-250).
type Dismissal string

const (
	// DismissHide withdraws the panel; a tool-call-keyed card stays reachable
	// from its tool call row.
	DismissHide Dismissal = "hide"
	// DismissCancel ends the request; a card the Host never named has no way
	// back.
	DismissCancel Dismissal = "cancel"
)

// CardKind is the presentation discriminator of a card
// (`pending.kind`, client/index.ts:372).
type CardKind string

const (
	// KindQuestion is the generic question flow.
	KindQuestion CardKind = "question"
	// KindPlanReview is the plan decision card.
	KindPlanReview CardKind = "plan-review"
)

// Outcome is what the card's request has settled as. The card starts pending:
// submitting the batch settles it as answered, dismissing an unnamed request as
// cancelled, and the local countdown as timed out. The value mirrors the three
// wire rejection codes plus the answer path, so a host can log the request's
// fate without re-deriving it from the channel.
type Outcome string

const (
	// OutcomePending means the request is still waiting for the user.
	OutcomePending Outcome = "pending"
	// OutcomeSubmitted means the batch went through the waterfall or the
	// Remote path.
	OutcomeSubmitted Outcome = "submitted"
	// OutcomeCancelled means the user cancelled the whole request
	// (ASK_CANCELLED).
	OutcomeCancelled Outcome = "cancelled"
	// OutcomeTimedOut means the foreground countdown reached zero
	// (ASK_TIMED_OUT).
	OutcomeTimedOut Outcome = "timed-out"
	// OutcomeDelegated means the card handed its request to the next listener.
	OutcomeDelegated Outcome = "delegated"
)

// PriorityQuestion and PriorityPlanReview are the Session pending-interaction
// priorities the plugin publishes (client/index.ts:371-373): a plan review wins
// the seat against any pending question.
const (
	PriorityQuestion   = 1
	PriorityPlanReview = 2
)

// RPCChannel is the Remote answer path of a continued question
// (QuestionRpcChannel, contract/slots.ts:138-142): it steers the answer into
// the agent and reports whether the question is still answerable.
type RPCChannel interface {
	// Answer returns false when the question is no longer continued. It
	// rejects when a reply is already queued.
	Answer(answer Answer) (bool, error)
}

// QuestionSeat is the composer seat a card occupies while it is visible
// (QuestionSeat, contract/slots.ts:144-148).
type QuestionSeat interface {
	// Hide withdraws the card from the registry without ending the request.
	Hide()
}

// PendingQuestion is one answerable Client card (PendingQuestion,
// contract/slots.ts:221-556). A card keyed by tool call is created by whichever
// source arrives first, the forwarded waterfall or the Session projection, and
// removed only when the projection no longer lists the call.
type PendingQuestion struct {
	sessionID string
	questions []Question
	callID    string
	review    []AnswerItem
	key       string
	kind      CardKind
	dismiss   Dismissal
	clock     Clock
	siblings  func() []string

	mu           sync.Mutex
	state        UserQuestionState
	outcome      Outcome
	waterfall    WaterfallChannel
	rpc          RPCChannel
	seat         QuestionSeat
	timedWait    bool
	deadline     time.Time
	hasDeadline  bool
	remaining    time.Duration
	hasRemaining bool
	focused      bool
	engaged      bool
	held         bool
	closed       bool
	snapshot     Snapshot
	listeners    map[int]func()
	nextListener int
}

// CardOption configures a card at construction.
type CardOption func(*PendingQuestion)

// WithSiblings supplies the keys of every card currently registered for the
// Session, for draft pruning (liveKeys, contract/slots.ts:308-314).
func WithSiblings(siblings func() []string) CardOption {
	return func(p *PendingQuestion) { p.siblings = siblings }
}

// WithReview supplies the recorded answers of a settled call, making the card a
// read-only review card.
func WithReview(answers []AnswerItem) CardOption {
	return func(p *PendingQuestion) { p.review = answers }
}

// WithClock replaces the time source, which tests use to drive the countdown
// deterministically.
func WithClock(clock Clock) CardOption {
	return func(p *PendingQuestion) {
		if clock != nil {
			p.clock = clock
		}
	}
}

// unnamedQuestionPrefix is a reload-unique prefix so an unnamed legacy card
// cannot reuse a persisted draft (contract/slots.ts:104-107).
var unnamedQuestionPrefix = func() string {
	var seed [16]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(seed[:])
}()

// unnamedQuestionSequence numbers the cards of one process, as the official
// module counter does.
var unnamedQuestionSequence atomic.Int64

// NewPendingQuestion builds one card.
//
// callID is the tool call identity when the Host named one; an empty callID
// means a blocking request, whose dismissal cancels the request instead of
// hiding the panel.
func NewPendingQuestion(sessionID string, questions []Question, callID string, options ...CardOption) *PendingQuestion {
	card := &PendingQuestion{
		sessionID: sessionID,
		questions: questions,
		callID:    callID,
		clock:     time.Now,
		state:     StateOpen,
		outcome:   OutcomePending,
		listeners: map[int]func(){},
	}
	card.kind = KindQuestion
	if _, ok := PlanReviewOf(questions); ok {
		card.kind = KindPlanReview
	}
	card.dismiss = DismissHide
	if callID == "" {
		card.dismiss = DismissCancel
		card.key = "question:" + unnamedQuestionPrefix + ":" + itoa(unnamedQuestionSequence.Add(1))
	} else {
		card.key = KeyOf(sessionID, callID)
	}
	for _, option := range options {
		option(card)
	}
	card.snapshot = card.buildSnapshot()
	return card
}

// KeyOf returns the card key of a tool call, shared by every source that names
// one (PendingQuestion.keyOf, contract/slots.ts:296-306).
func KeyOf(sessionID, callID string) string {
	return "question:" + sessionID + ":" + callID
}

// itoa formats a sequence number without pulling strconv's general surface into
// the hot path.
func itoa(value int64) string {
	const digits = "0123456789"
	if value == 0 {
		return "0"
	}
	var buffer [20]byte
	index := len(buffer)
	for value > 0 {
		index--
		buffer[index] = digits[value%10]
		value /= 10
	}
	return string(buffer[index:])
}

// SessionID returns the Agent/Session identity owning the request.
func (p *PendingQuestion) SessionID() string { return p.sessionID }

// Questions returns the request's question list.
func (p *PendingQuestion) Questions() []Question { return p.questions }

// CallID returns the tool call identity; it is empty for a blocking request
// that carried no wait.
func (p *PendingQuestion) CallID() string { return p.callID }

// ReviewAnswers returns the recorded answers of a settled call; nil on a live
// card.
func (p *PendingQuestion) ReviewAnswers() []AnswerItem { return p.review }

// Key returns the render identity and draft key of the card.
func (p *PendingQuestion) Key() string { return p.key }

// Kind returns the presentation discriminator.
func (p *PendingQuestion) Kind() CardKind { return p.kind }

// Priority returns the Session pending-interaction priority.
func (p *PendingQuestion) Priority() int {
	if p.kind == KindPlanReview {
		return PriorityPlanReview
	}
	return PriorityQuestion
}

// Dismissal returns what closing the panel does.
func (p *PendingQuestion) Dismissal() Dismissal { return p.dismiss }

// LiveKeys returns the draft keys still live in this Session, this card
// included; the draft store must keep only these.
func (p *PendingQuestion) LiveKeys() []string {
	p.mu.Lock()
	siblings := p.siblings
	p.mu.Unlock()
	if siblings == nil {
		return []string{p.key}
	}
	return siblings()
}

// Subscribe registers a state listener and returns its removal.
func (p *PendingQuestion) Subscribe(listener func()) (unsubscribe func()) {
	if listener == nil {
		return func() {}
	}
	p.mu.Lock()
	id := p.nextListener
	p.nextListener++
	p.listeners[id] = listener
	p.mu.Unlock()
	return func() {
		p.mu.Lock()
		delete(p.listeners, id)
		p.mu.Unlock()
	}
}

// Snapshot returns the current card state.
func (p *PendingQuestion) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.snapshot
}

// AttachWaterfall attaches the live waterfall of a forwarded request
// (attachWaterfall, contract/slots.ts:386-401). A hold or an edit that already
// froze the card keeps it without a countdown.
func (p *PendingQuestion) AttachWaterfall(channel WaterfallChannel) {
	if channel == nil {
		return
	}
	deadline, hasDeadline := channel.Deadline()
	now := p.clock()
	p.mu.Lock()
	p.waterfall = channel
	p.timedWait = hasDeadline
	if !p.held && !p.engaged {
		p.deadline = deadline
		p.hasDeadline = hasDeadline
		if p.focused && hasDeadline {
			p.remaining = max(0, deadline.Sub(now))
			p.hasRemaining = true
			p.hasDeadline = false
		}
	}
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// DetachWaterfall drops a waterfall channel that settled or was cancelled; the
// card stays (detachWaterfall, contract/slots.ts:403-413).
func (p *PendingQuestion) DetachWaterfall(channel WaterfallChannel) {
	p.mu.Lock()
	if p.waterfall != channel {
		p.mu.Unlock()
		return
	}
	p.waterfall = nil
	p.timedWait = false
	p.deadline = time.Time{}
	p.hasDeadline = false
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// HasWaterfall reports whether a live waterfall is attached.
func (p *PendingQuestion) HasWaterfall() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.waterfall != nil
}

// AttachRPC attaches the Remote answer path used once the question is
// continued (attachRpc, contract/slots.ts:423-430).
func (p *PendingQuestion) AttachRPC(channel RPCChannel) {
	p.mu.Lock()
	p.rpc = channel
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// AttachSeat attaches the composer seat this card is published into
// (attachSeat, contract/slots.ts:432-438).
func (p *PendingQuestion) AttachSeat(seat QuestionSeat) {
	p.mu.Lock()
	p.seat = seat
	p.mu.Unlock()
}

// Outcome reports what the request has settled as. A pending card has not
// settled through this Client.
func (p *PendingQuestion) Outcome() Outcome {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.outcome
}

// SetState copies the projection row state (setState,
// contract/slots.ts:440-448).
func (p *PendingQuestion) SetState(state UserQuestionState) {
	p.mu.Lock()
	if p.state == state {
		p.mu.Unlock()
		return
	}
	p.state = state
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// TakeTime stops this Client's countdown indefinitely; the waterfall then waits
// like a blocking question (takeTime, contract/slots.ts:450-458).
func (p *PendingQuestion) TakeTime() {
	p.mu.Lock()
	if p.held {
		p.mu.Unlock()
		return
	}
	p.held = true
	p.focused = false
	p.remaining = 0
	p.hasRemaining = false
	p.deadline = time.Time{}
	p.hasDeadline = false
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// HoldFocus freezes a pristine countdown while the answer surface has focus
// (holdFocus, contract/slots.ts:460-470).
func (p *PendingQuestion) HoldFocus() {
	now := p.clock()
	p.mu.Lock()
	if p.held || p.engaged || p.focused {
		p.mu.Unlock()
		return
	}
	if p.hasDeadline {
		p.remaining = max(0, p.deadline.Sub(now))
		p.hasRemaining = true
	}
	p.deadline = time.Time{}
	p.hasDeadline = false
	p.focused = true
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// ReleaseFocus resumes a pristine countdown after the answer surface loses
// focus (releaseFocus, contract/slots.ts:472-482).
func (p *PendingQuestion) ReleaseFocus() {
	now := p.clock()
	p.mu.Lock()
	if !p.focused {
		p.mu.Unlock()
		return
	}
	p.focused = false
	if p.timedWait && p.hasRemaining {
		p.deadline = now.Add(p.remaining)
		p.hasDeadline = true
	}
	p.remaining = 0
	p.hasRemaining = false
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// Engage keeps the first edited draft answerable without a foreground deadline
// (engage, contract/slots.ts:484-497).
func (p *PendingQuestion) Engage() {
	now := p.clock()
	p.mu.Lock()
	if p.held || p.engaged {
		p.mu.Unlock()
		return
	}
	if !p.hasRemaining && p.hasDeadline {
		p.remaining = max(0, p.deadline.Sub(now))
		p.hasRemaining = true
	}
	p.engaged = true
	p.focused = false
	p.deadline = time.Time{}
	p.hasDeadline = false
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// Timeout settles the local countdown with ASK_TIMED_OUT and keeps the card
// (timeout, contract/slots.ts:499-509). A held, edited or focused card never
// times out, and a card with no waterfall has nothing to settle.
func (p *PendingQuestion) Timeout() {
	p.mu.Lock()
	if p.held || p.engaged || p.focused {
		p.mu.Unlock()
		return
	}
	channel := p.waterfall
	if channel == nil {
		p.mu.Unlock()
		return
	}
	p.waterfall = nil
	p.timedWait = false
	p.deadline = time.Time{}
	p.hasDeadline = false
	p.remaining = 0
	p.hasRemaining = false
	p.outcome = OutcomeTimedOut
	listeners := p.publishLocked()
	p.mu.Unlock()
	channel.Reject(CodeTimedOut)
	notify(listeners)
}

// Delegate hands a live waterfall to the next listener when this presentation
// domain unloads (delegate, contract/slots.ts:511-514).
func (p *PendingQuestion) Delegate() {
	p.mu.Lock()
	channel := p.waterfall
	if channel != nil {
		p.outcome = OutcomeDelegated
	}
	p.mu.Unlock()
	if channel != nil {
		channel.Delegate()
	}
}

// Close marks the card removed from the registry; the mounted composer clears
// its draft on this (close, contract/slots.ts:516-521).
func (p *PendingQuestion) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// Closed reports whether the card left the registry.
func (p *PendingQuestion) Closed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

// Answer submits the whole answer batch through the live waterfall, or through
// the Remote path once the question is continued (answer,
// contract/slots.ts:523-540).
func (p *PendingQuestion) Answer(answer Answer) error {
	p.mu.Lock()
	waterfall := p.waterfall
	rpc := p.rpc
	state := p.state
	if waterfall != nil {
		p.outcome = OutcomeSubmitted
	}
	p.mu.Unlock()
	if waterfall != nil {
		waterfall.Resolve(answer)
		return nil
	}
	if state == StateContinued && rpc != nil {
		accepted, err := rpc.Answer(answer)
		if err != nil {
			return err
		}
		if !accepted {
			return ErrNotAnswerable
		}
		p.mu.Lock()
		p.outcome = OutcomeSubmitted
		p.mu.Unlock()
		return nil
	}
	return ErrNoChannel
}

// Dismiss closes the panel. A tool-call-keyed card only leaves the composer
// seat: the request stands, the countdown keeps running here, and the tool call
// row reopens it. A card the Host never named ends its request instead
// (dismiss, contract/slots.ts:542-555).
func (p *PendingQuestion) Dismiss() error {
	if p.dismiss == DismissHide {
		p.mu.Lock()
		seat := p.seat
		p.mu.Unlock()
		if seat != nil {
			seat.Hide()
		}
		return nil
	}
	p.mu.Lock()
	waterfall := p.waterfall
	if waterfall != nil {
		p.outcome = OutcomeCancelled
	}
	p.mu.Unlock()
	if waterfall == nil {
		return ErrNoCancellation
	}
	waterfall.Reject(CodeCancelled)
	return nil
}

// Deadline returns the live countdown deadline and whether one is running. A
// host calls it to schedule Tick.
func (p *PendingQuestion) Deadline() (time.Time, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.deadline, p.hasDeadline
}

// Tick advances the card's own countdown. A host calls it once per frame or per
// second: it times the card out at its deadline, and otherwise republishes the
// remaining time.
func (p *PendingQuestion) Tick() {
	now := p.clock()
	p.mu.Lock()
	if !p.hasDeadline {
		p.mu.Unlock()
		return
	}
	deadline := p.deadline
	p.mu.Unlock()
	if !now.Before(deadline) {
		p.Timeout()
		return
	}
	p.mu.Lock()
	listeners := p.publishLocked()
	p.mu.Unlock()
	notify(listeners)
}

// buildSnapshot derives the current snapshot; the caller holds the lock.
func (p *PendingQuestion) buildSnapshot() Snapshot {
	channelKind := ChannelNone
	switch {
	case p.waterfall != nil:
		channelKind = ChannelWaterfall
	case p.state == StateContinued && p.rpc != nil:
		channelKind = ChannelRPC
	}
	waitState := WaitCounting
	switch {
	case p.state == StateContinued:
		waitState = WaitContinued
	case p.held:
		waitState = WaitWaiting
	case p.engaged:
		waitState = WaitEditing
	case p.focused:
		waitState = WaitFocused
	}
	var countdown *Countdown
	if p.timedWait {
		remaining := p.remaining
		running := p.hasDeadline
		if p.hasDeadline {
			remaining = max(0, p.deadline.Sub(p.clock()))
		}
		countdown = &Countdown{Remaining: remaining, Running: running}
	}
	return Snapshot{
		State:     p.state,
		WaitState: waitState,
		Countdown: countdown,
		Channel:   channelKind,
		Closed:    p.closed,
	}
}

// publishLocked rebuilds the snapshot and returns the listeners to notify; the
// caller holds the lock and notifies after releasing it.
func (p *PendingQuestion) publishLocked() []func() {
	p.snapshot = p.buildSnapshot()
	listeners := make([]func(), 0, len(p.listeners))
	for _, listener := range p.listeners {
		listeners = append(listeners, listener)
	}
	return listeners
}

// notify calls every listener outside the card's lock.
func notify(listeners []func()) {
	for _, listener := range listeners {
		listener()
	}
}
