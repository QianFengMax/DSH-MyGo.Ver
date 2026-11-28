package userquestions

import (
	"errors"
	"sync"
	"time"
)

// WaterfallChannel is one live Host waterfall attached to a card; it settles
// once and then detaches (QuestionWaterfallChannel, contract/slots.ts:126-136).
type WaterfallChannel interface {
	// Deadline returns the Client-clock deadline and whether one was declared;
	// a blocking question has none.
	Deadline() (time.Time, bool)
	// Resolve settles the Host waterfall with the whole answer batch.
	Resolve(answer Answer)
	// Reject settles the Host waterfall with a wire-preserved code.
	Reject(code RejectionCode)
	// Delegate hands the request to the next waterfall listener.
	Delegate()
}

// errDelegated is the sentinel a delegation settles with. It is internal so a
// caller cannot manufacture a delegation by returning a lookalike error.
var errDelegated = errors.New("pending question delegated")

// WaterfallRequest is one forwarded request as the Remote Event listener awaits
// it (QuestionWaterfallRequest, contract/slots.ts:150-161).
type WaterfallRequest struct {
	deadline    time.Time
	hasDeadline bool
	channel     WaterfallChannel
	onSettle    func(WaterfallChannel)

	mu      sync.Mutex
	settled bool
	answer  Answer
	err     error
	done    chan struct{}
}

// channel is the WaterfallChannel of one request; a value type so the request
// and the channel it hands out cannot be copied apart.
type channel struct{ request *WaterfallRequest }

// Deadline implements WaterfallChannel.
func (c channel) Deadline() (time.Time, bool) {
	return c.request.deadline, c.request.hasDeadline
}

// Resolve implements WaterfallChannel.
func (c channel) Resolve(answer Answer) {
	c.request.finish(func() {
		c.request.answer = answer
		c.request.err = nil
	})
}

// Reject implements WaterfallChannel.
func (c channel) Reject(code RejectionCode) {
	c.request.finish(func() {
		c.request.err = NewRejection(code)
	})
}

// Delegate implements WaterfallChannel.
func (c channel) Delegate() {
	c.request.finish(func() {
		c.request.err = errDelegated
	})
}

// NewWaterfallRequest creates the deferred one Remote Event listener settles
// through a card (createWaterfallRequest, contract/slots.ts:172-201).
//
// The request settles exactly once: later resolutions, rejections and
// delegations are ignored. abort is the delivery lifetime of the forwarded
// request; a closed channel settles the request with ASK_ABORTED, and an
// already-closed channel rejects it immediately. onSettle, when non-nil, is
// called once with the channel after settlement so the card can detach it.
func NewWaterfallRequest(
	deadline time.Time,
	hasDeadline bool,
	abort <-chan struct{},
	onSettle func(WaterfallChannel),
) *WaterfallRequest {
	request := &WaterfallRequest{
		deadline:    deadline,
		hasDeadline: hasDeadline,
		onSettle:    onSettle,
		done:        make(chan struct{}),
	}
	request.channel = channel{request: request}
	if abort != nil {
		select {
		case <-abort:
			request.finish(func() { request.err = NewRejection(CodeAborted) })
		default:
			go func() {
				select {
				case <-abort:
					request.finish(func() { request.err = NewRejection(CodeAborted) })
				case <-request.done:
				}
			}()
		}
	}
	return request
}

// Channel returns the channel to attach to a card.
func (r *WaterfallRequest) Channel() WaterfallChannel { return r.channel }

// Done is closed once the request settles.
func (r *WaterfallRequest) Done() <-chan struct{} { return r.done }

// Result returns the settled answer or error, blocking until the request
// settles.
func (r *WaterfallRequest) Result() (Answer, error) {
	<-r.done
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.answer, r.err
}

// IsDelegation reports whether a rejection asks the listener to call next(),
// i.e. whether Channel().Delegate produced it (contract/slots.ts:154-160).
func (r *WaterfallRequest) IsDelegation(err error) bool { return errors.Is(err, errDelegated) }

// finish settles the request once.
func (r *WaterfallRequest) finish(settle func()) {
	r.mu.Lock()
	if r.settled {
		r.mu.Unlock()
		return
	}
	r.settled = true
	settle()
	onSettle := r.onSettle
	r.mu.Unlock()
	close(r.done)
	if onSettle != nil {
		onSettle(r.channel)
	}
}
