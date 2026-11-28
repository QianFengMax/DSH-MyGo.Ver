package userquestions

import "sync"

// Publisher publishes one carrier into the composer seat and returns the
// withdrawal of that publication (the `publish` callback QuestionCards takes,
// client/index.ts:118-156). The Session pending-interaction registry is the
// official publisher; a Go host passes its own equivalent.
type Publisher func(p *PendingQuestion, delegate func()) (unpublish func())

// Cards is the Session-scoped registry of answerable question cards
// (QuestionCards, client/index.ts:82-205). A card outlives its seat: closing
// the panel only unpublishes it, which keeps the request answerable from its
// tool call row, so this registry — not the pending-interaction registry —
// decides when a request is over.
type Cards struct {
	mu      sync.Mutex
	publish Publisher
	cards   map[string]*PendingQuestion
	order   []string
	seats   map[string]func()
}

// NewCards returns an empty registry. A nil publisher keeps cards but never
// announces them, which is the headless shape tests use.
func NewCards(publish Publisher) *Cards {
	return &Cards{
		publish: publish,
		cards:   map[string]*PendingQuestion{},
		seats:   map[string]func(){},
	}
}

// ByCallID returns the card of one tool call.
func (c *Cards) ByCallID(sessionID, callID string) (*PendingQuestion, bool) {
	return c.Source(KeyOf(sessionID, callID))
}

// Source returns the card behind one key (the observable state the keyed hook
// reads, client/index.ts:91-94).
func (c *Cards) Source(key string) (*PendingQuestion, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	card, ok := c.cards[key]
	return card, ok
}

// Values returns every registered card in registration order.
func (c *Cards) Values() []*PendingQuestion {
	c.mu.Lock()
	defer c.mu.Unlock()
	cards := make([]*PendingQuestion, 0, len(c.order))
	for _, key := range c.order {
		if card, ok := c.cards[key]; ok {
			cards = append(cards, card)
		}
	}
	return cards
}

// KeysFor returns the keys of every card registered for one Session
// (keysFor, client/index.ts:100-104).
func (c *Cards) KeysFor(sessionID string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := make([]string, 0, len(c.order))
	for _, key := range c.order {
		card, ok := c.cards[key]
		if !ok || card.SessionID() != sessionID {
			continue
		}
		keys = append(keys, key)
	}
	return keys
}

// Ensure returns the card of a tool call, creating and publishing it when
// absent (ensure, client/index.ts:105-115). A request without a call id always
// gets a fresh card.
func (c *Cards) Ensure(sessionID string, questions []Question, callID string) *PendingQuestion {
	if callID != "" {
		if card, ok := c.ByCallID(sessionID, callID); ok {
			return card
		}
	}
	return c.create(sessionID, questions, callID, nil)
}

// create builds one card, publishes it into the seat and registers it. A
// non-nil review makes the card the read-only record of a settled call.
func (c *Cards) create(sessionID string, questions []Question, callID string, review []AnswerItem) *PendingQuestion {
	options := []CardOption{WithSiblings(func() []string { return c.KeysFor(sessionID) })}
	if review != nil {
		options = append(options, WithReview(review))
	}
	card := NewPendingQuestion(sessionID, questions, callID, options...)

	c.mu.Lock()
	c.cards[card.Key()] = card
	c.order = append(c.order, card.Key())
	publish := c.publish
	c.mu.Unlock()

	// A review card has no request left to park: closing it drops the card,
	// and the tool call row builds another one from the same transcript record
	// (client/index.ts:150-153).
	c.seat(card, publish)
	return card
}

// seat publishes one card and remembers its withdrawal.
func (c *Cards) seat(card *PendingQuestion, publish Publisher) {
	if publish == nil {
		return
	}
	unpublish := publish(card, func() { card.Delegate() })
	c.mu.Lock()
	c.seats[card.Key()] = unpublish
	c.mu.Unlock()
	if card.ReviewAnswers() != nil {
		card.AttachSeat(seatFunc(func() {
			// Closing a review card drops it; the tool call row rebuilds it.
			c.Remove(card.Key())
		}))
		return
	}
	card.AttachSeat(seatFunc(func() {
		c.mu.Lock()
		withdraw := c.seats[card.Key()]
		delete(c.seats, card.Key())
		c.mu.Unlock()
		if withdraw != nil {
			withdraw()
		}
	}))
}

// seatFunc adapts a function to the Seat interface.
type seatFunc func()

// Hide implements Seat.
func (f seatFunc) Hide() { f() }

// Reveal shows the panel of one answerable tool call (reveal,
// client/index.ts:158-170) and reports whether a card for that call is still
// answerable.
func (c *Cards) Reveal(sessionID, callID string) bool {
	card, ok := c.ByCallID(sessionID, callID)
	if !ok {
		return false
	}
	c.revealCard(card)
	return true
}

// Review shows one settled tool call's recorded answers as a read-only card. A
// call that still holds a card is shown as it stands, so a live request is
// never replaced by a stale copy of itself (review, client/index.ts:172-192).
func (c *Cards) Review(sessionID, callID string, questions []Question, answers []AnswerItem) bool {
	if answers == nil {
		answers = []AnswerItem{}
	}
	card, ok := c.ByCallID(sessionID, callID)
	if !ok {
		card = c.create(sessionID, questions, callID, answers)
	}
	c.revealCard(card)
	return true
}

// revealCard republishes one card so it wins the seat (a revealed card reaches
// the seat through republishing, client/index.ts:124-136).
func (c *Cards) revealCard(card *PendingQuestion) {
	c.mu.Lock()
	withdraw := c.seats[card.Key()]
	delete(c.seats, card.Key())
	publish := c.publish
	c.mu.Unlock()
	if withdraw != nil {
		withdraw()
	}
	if publish == nil {
		return
	}
	unpublish := publish(card, func() { card.Delegate() })
	c.mu.Lock()
	c.seats[card.Key()] = unpublish
	c.mu.Unlock()
}

// Remove drops one card for good: the projection no longer lists its call
// (remove, client/index.ts:137-144).
func (c *Cards) Remove(key string) {
	c.mu.Lock()
	card, ok := c.cards[key]
	if !ok {
		c.mu.Unlock()
		return
	}
	delete(c.cards, key)
	for index, existing := range c.order {
		if existing == key {
			c.order = append(c.order[:index], c.order[index+1:]...)
			break
		}
	}
	withdraw := c.seats[key]
	delete(c.seats, key)
	c.mu.Unlock()
	card.Close()
	if withdraw != nil {
		withdraw()
	}
}

// Dispose hands every live waterfall back at teardown (dispose,
// client/index.ts:194-204). The pending-interaction registry only drains what
// it currently holds, and a hidden card is not in it, so its Host request would
// wait for its own abort instead.
func (c *Cards) Dispose() {
	for _, card := range c.Values() {
		card.Delegate()
		c.Remove(card.Key())
	}
}
