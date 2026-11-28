// Package userquestions is the native Go port of the official Web question
// plugin, packages/client/ui-user-questions (0.2.3-alpha.2), and of the data
// contract it consumes from
// packages/interaction/user-questions/src/types.ts.
//
// It owns the `ask_user_question` card: the pending request's data model, the
// card state machine (projection state plus the foreground wait
// dispositions), the Session-scoped draft store, the answer encoding, the
// rendered card, and the plan-review and late-reply presentations. The Host
// bridge that forwards a `user-questions/request` event, the Remote answer
// calls and the Session projection stay outside this package: they arrive
// through the interfaces declared here (WaterfallChannel, RPCChannel, Seat),
// exactly as the official client reaches them through
// ctx.remote.userQuestions and ctx.sessions.
//
// File map:
//
//	contract.go   request and answer model, rejection codes, answer validation
//	card.go       PendingQuestion state machine and observable snapshot
//	waterfall.go  the settle-once waterfall channel of one forwarded request
//	cards.go      the Session-scoped card registry (QuestionCards)
//	draft.go      the persisted draft store (createQuestionDraftStore)
//	prompt.go     recommended defaults, option choice and the answer encoding
//	plan.go       plan-review narrowing and the plan summary text
//	reply.go      late-reply pairs, answer values and clipboard text
//	locale.go     the `question` namespace dictionaries
//	slot.go       registration descriptors for the three official seats
//	style.go      the CSS numbers of the composer, plan panel and reply view
//	view.go       the question card, minimized and read-only forms
//	planview.go   the plan-review takeover
//	replyview.go  the settled question-and-answer bubble
//
// WIRING.md names the root-package call sites this package expects.
package userquestions

import (
	"errors"
	"fmt"
	"strings"
)

// Option is one selectable answer offered to the user
// (AskUserQuestionOption, interaction/user-questions/src/types.ts:10-15).
type Option struct {
	// Label is the user-facing option label and the value an answer echoes.
	Label string
	// Description is optional extra context a capable UI renders.
	Description string
}

// IntentKind is the presentation-intent tag of a question
// (AskUserQuestionIntent, types.ts:24-52). An intent changes presentation
// only, never the answer encoding.
type IntentKind string

const (
	// IntentPlanReview marks a plan submitted for review; detail is the plan
	// markdown and one named option approves it.
	IntentPlanReview IntentKind = "plan-review"
	// IntentApproval marks a blocking permission decision with fixed actions.
	IntentApproval IntentKind = "approval"
)

// Intent is a caller-declared presentation intent.
type Intent struct {
	// Kind is the intent tag; unknown tags leave the generic flow in charge.
	Kind IntentKind
	// Approve is the option label that approves the plan or grants access.
	Approve string
	// Reject is the option label refusing an approval request.
	Reject string
	// Always is the optional persistent-grant label of an approval request.
	Always string
	// CallID is the logged tool invocation holding the reviewed plan.
	CallID string
}

// Question is one question in a request (AskUserQuestionItem, types.ts:55-70).
type Question struct {
	// ID is the stable caller-provided question id, echoed in the answer.
	ID string
	// Question is the text to display.
	Question string
	// Detail is optional supporting copy kept out of option labels.
	Detail string
	// Header is the optional short heading or group label.
	Header string
	// Options are the choices the UI offers; nil means a free-text question.
	Options []Option
	// MultiSelect allows more than one selected option; the default is
	// single-select.
	MultiSelect bool
	// Intent is the optional presentation intent.
	Intent *Intent
}

// HasOptions reports whether the question offers any choice.
func (q Question) HasOptions() bool { return len(q.Options) > 0 }

// OptionLabels returns the offered labels in offer order.
func (q Question) OptionLabels() []string {
	labels := make([]string, len(q.Options))
	for index, option := range q.Options {
		labels[index] = option.Label
	}
	return labels
}

// Offers reports whether label is one of this question's options.
func (q Question) Offers(label string) bool {
	for _, option := range q.Options {
		if option.Label == label {
			return true
		}
	}
	return false
}

// AnswerItem is the answer to one question (AskUserQuestionAnswerItem,
// types.ts:73-80).
type AnswerItem struct {
	// ID is the answered question id.
	ID string
	// Selected holds the selected option labels; it may accompany Custom text
	// on a multi-select question and is empty on a skipped question.
	Selected []string
	// Custom is the optional free-text answer.
	Custom string
}

// Answer is one structured answer batch covering every question of a request
// (AskUserQuestionAnswer, types.ts:83-86).
type Answer struct {
	// Answers has one item per question, in request order.
	Answers []AnswerItem
}

// UserQuestionState is the projection state of a timed question
// (types.ts:88-89): open while the tool call may still return the answer,
// continued once the answer can only arrive as a new turn.
type UserQuestionState string

const (
	// StateOpen means the tool call may still return the answer.
	StateOpen UserQuestionState = "open"
	// StateContinued means the answer can only arrive as a new turn.
	StateContinued UserQuestionState = "continued"
)

// PendingUserQuestion is one unanswered timed call reconstructed from the
// Session log (types.ts:91-96).
type PendingUserQuestion struct {
	// CallID is the `ask_user_question` tool call.
	CallID string
	// Questions is the request's whole question batch.
	Questions []Question
	// State is the projection state.
	State UserQuestionState
}

// SettledUserQuestion is one timed call and the answers it settled with
// (SettledUserQuestion, types.ts:98-110).
type SettledUserQuestion struct {
	// CallID is the settled call.
	CallID string
	// Answers is the recorded batch, one entry per question.
	Answers []AnswerItem
}

// ProjectionView is one Session's timed-question state as the Client reads it
// (UserQuestionProjectionView, types.ts:112-122).
type ProjectionView struct {
	// Active lists answerable calls in ask order.
	Active []PendingUserQuestion
	// Settled lists settled calls in settlement order.
	Settled []SettledUserQuestion
}

// RejectionCode is a Client rejection code a waterfall carries to the Host;
// the wire preserves the error name and this code (contract/slots.ts:109-124).
type RejectionCode string

const (
	// CodeAborted rejects a request whose delivery lifetime ended.
	CodeAborted RejectionCode = "ASK_ABORTED"
	// CodeCancelled rejects a request the user dismissed.
	CodeCancelled RejectionCode = "ASK_CANCELLED"
	// CodeTimedOut rejects a request whose foreground countdown reached zero.
	CodeTimedOut RejectionCode = "ASK_TIMED_OUT"
)

// rejectionMessages is the model-facing text of each code
// (contract/slots.ts:112-116).
var rejectionMessages = map[RejectionCode]string{
	CodeAborted:   "ask_user_question was aborted before the user answered",
	CodeCancelled: "the user cancelled ask_user_question",
	CodeTimedOut:  "ask_user_question timed out before the user answered",
}

// RejectionError is the wire-preserved user-question rejection
// (`UserQuestionError` in contract/slots.ts:118-124): the Host reads Code, not
// the message.
type RejectionError struct {
	// Code is the rejection the Host branches on.
	Code RejectionCode
	// Message is the fallback text shown when a consumer has no copy of its
	// own.
	Message string
}

// Error returns the rejection message.
func (e *RejectionError) Error() string { return e.Message }

// NewRejection builds the rejection for code.
func NewRejection(code RejectionCode) *RejectionError {
	message, ok := rejectionMessages[code]
	if !ok {
		message = "ask_user_question was rejected: " + string(code)
	}
	return &RejectionError{Code: code, Message: message}
}

// AsRejection reads the rejection out of err.
func AsRejection(err error) (*RejectionError, bool) {
	var rejection *RejectionError
	if errors.As(err, &rejection) {
		return rejection, true
	}
	return nil, false
}

// Errors returned by the card when no channel can carry an operation. Each
// mirrors the message the official carrier rejects with
// (contract/slots.ts:539,553).
var (
	// ErrNoChannel means no channel accepts an answer yet.
	ErrNoChannel = errors.New("no channel accepts an answer yet")
	// ErrNoCancellation means no channel accepts a cancellation yet.
	ErrNoCancellation = errors.New("no channel accepts a cancellation yet")
	// ErrNotAnswerable means the Remote path refused the answer because the
	// question is no longer continued.
	ErrNotAnswerable = errors.New("this question is no longer answerable")
)

// ReasonIncomplete marks a draft that neither answered nor skipped its
// question; the UI reports it as `error.incomplete` (QuestionComposer.tsx:374-380).
const ReasonIncomplete = "incomplete"

// AnswerError reports the first question whose draft does not fit the request
// batch.
type AnswerError struct {
	// Index is the question position in request order, or -1 when the failure
	// concerns the batch rather than one question.
	Index int
	// QuestionID is the offending question id, when known.
	QuestionID string
	// Reason is a stable, non-localized reason token.
	Reason string
}

// Error renders the reason with the question it concerns.
func (e *AnswerError) Error() string {
	if e.QuestionID == "" {
		return "userquestions: " + e.Reason
	}
	return fmt.Sprintf("userquestions: question %q: %s", e.QuestionID, e.Reason)
}

// ValidateAnswer checks one answer batch against the request it answers: one
// answer per question, every selected label offered by its question, no
// duplicate selection, a non-blank custom text, and the protocol's single- vs
// multi-select encoding.
//
// The composer builds every batch through BuildAnswer, so this check exists for
// the wire boundaries that do not (a late reply, a Remote answer or a replayed
// record). It mirrors the invariants the Host's result reader enforces at
// question-reply.ts:168-191.
func ValidateAnswer(questions []Question, answer Answer) error {
	if len(answer.Answers) != len(questions) {
		return &AnswerError{Index: -1, Reason: "the answer batch must cover every question"}
	}
	byID := make(map[string]Question, len(questions))
	for _, question := range questions {
		byID[question.ID] = question
	}
	seen := make(map[string]struct{}, len(answer.Answers))
	for _, item := range answer.Answers {
		question, ok := byID[item.ID]
		if !ok {
			return &AnswerError{Index: -1, QuestionID: item.ID, Reason: "unknown question id"}
		}
		if _, duplicate := seen[item.ID]; duplicate {
			return &AnswerError{Index: -1, QuestionID: item.ID, Reason: "duplicate answer"}
		}
		seen[item.ID] = struct{}{}
		if !question.MultiSelect && len(item.Selected) > 1 {
			return &AnswerError{QuestionID: item.ID, Reason: "a single-select question takes one label"}
		}
		if !question.MultiSelect && len(item.Selected) > 0 && strings.TrimSpace(item.Custom) != "" {
			return &AnswerError{QuestionID: item.ID, Reason: "a single-select question cannot combine a label with custom text"}
		}
		labels := make(map[string]struct{}, len(item.Selected))
		for _, label := range item.Selected {
			if !question.Offers(label) {
				return &AnswerError{QuestionID: item.ID, Reason: fmt.Sprintf("option %q was not offered", label)}
			}
			if _, duplicate := labels[label]; duplicate {
				return &AnswerError{QuestionID: item.ID, Reason: fmt.Sprintf("option %q was selected twice", label)}
			}
			labels[label] = struct{}{}
		}
		if custom := item.Custom; custom != "" && strings.TrimSpace(custom) == "" {
			return &AnswerError{QuestionID: item.ID, Reason: "custom text is blank"}
		}
	}
	return nil
}
