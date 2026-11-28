package recommendations

import "sort"

// CatalogEntry is one profile bundle as the plugin manager reports it, the
// fields a plugin card reads (BundleInfo's subset used by
// plugin-recommendations/skill.ts:12-15 and
// plugin-recommendations/src/index.ts:91-95).
type CatalogEntry struct {
	// Name is the package name the proposal's details name.
	Name string
	// Title is the catalog title in the active language; empty falls back to Name
	// (plugin-recommendations/src/index.ts:93).
	Title string
	// Description is the catalog description in the active language; empty draws none.
	Description string
	// Enabled reports whether the plugin is on now.
	Enabled bool
	// Official marks a shipped optional plugin.
	Official bool
	// Optional marks a plugin a profile may leave out.
	Optional bool
	// Availability is the plugin manager's availability; "missing" excludes it.
	Availability string
	// ReadOnlyReason names why the profile cannot change the plugin; empty means it can.
	ReadOnlyReason string
	// Error is the plugin manager's installation error; empty means healthy.
	Error string
}

// AvailabilityMissing is the availability value that keeps a plugin out of the
// catalog a card may offer.
const AvailabilityMissing = "missing"

// Eligible reports whether a card may offer and enable this plugin: shipped
// official optional plugins only, present, healthy and changeable
// (plugin-recommendations/src/skill.ts:12-15).
func (e CatalogEntry) Eligible() bool {
	return e.Official && e.Optional && e.Availability != AvailabilityMissing &&
		e.ReadOnlyReason == "" && e.Error == ""
}

// Catalog remembers catalog text by plugin name for the browser's plugin
// lifetime, so a revisited card renders it before its own lookup returns
// (ui-plugin-recommendations/src/client/mount.ts:25,
// ui-plugin-recommendations/src/client/Card.tsx:76-79,93). Writing the same
// name again replaces its text, as the card's store update does
// (ui-plugin-recommendations/src/client/Card.tsx:93).
type Catalog struct {
	entries map[string]CatalogEntry
}

// NewCatalog returns an empty catalog.
func NewCatalog() *Catalog { return &Catalog{entries: map[string]CatalogEntry{}} }

// Put records one plugin's catalog text under its name.
func (c *Catalog) Put(entry CatalogEntry) {
	if c == nil || entry.Name == "" {
		return
	}
	if c.entries == nil {
		c.entries = map[string]CatalogEntry{}
	}
	// Mirror `{ ...snapshot, [name]: value }`: one entry per name.
	c.entries[entry.Name] = entry
}

// Get reads one plugin's remembered text. Only own entries are read; a browser
// supplied name such as "toString" never reaches an inherited member
// (ui-plugin-recommendations/src/client/Card.tsx:78,
// plugin-recommendations/src/index.ts:31-34).
func (c *Catalog) Get(name string) (CatalogEntry, bool) {
	if c == nil || name == "" {
		return CatalogEntry{}, false
	}
	entry, ok := c.entries[name]
	return entry, ok
}

// Len reports how many plugins the catalog remembers.
func (c *Catalog) Len() int {
	if c == nil {
		return 0
	}
	return len(c.entries)
}

// Options carries the admission limit.
type Options struct {
	// PerTurn caps the cards one turn shows across both kinds. Zero means the
	// official rule: one card per turn, whichever kind's block comes first
	// (plugin-recommendations/README.md:30,
	// interaction/action-cards/src/projection.ts:113,118).
	PerTurn int
}

// perTurn resolves the cap; the official value is one.
func (o Options) perTurn() int {
	if o.PerTurn < 1 {
		return 1
	}
	return o.PerTurn
}

// Admit filters, orders, deduplicates and caps proposals into the cards a
// turn set shows.
//
// Filtering drops a proposal that cannot become a card: a blank title or
// brief, a negative turn, an unregistered kind, or details the kind rejects
// (interaction/action-cards/src/projection.ts:13-19,74-83;
// plugin-recommendations/src/index.ts:27; creation-recommendations/src/index.ts:38).
// Deduplication keeps one proposal per card id, at the position of its first
// appearance and with its last value, as the projection's record spread does
// (interaction/action-cards/src/projection.ts:89,117). Ordering follows the
// turn, then the answer's text blocks and fences in reading order, with the
// card id breaking ties, so the first valid block of a turn is the one a card
// shows (interaction/action-cards/src/fence.ts:51-66,
// ui-action-cards/src/client/Card.tsx:68-75). The cap then admits at most
// options.perTurn cards of each turn.
//
// An empty result is the empty state: the turn draws no card at all
// (ui-action-cards/src/client/Card.tsx:97-102).
func Admit(proposals []Proposal, options Options) []Proposal {
	valid := make([]Proposal, 0, len(proposals))
	for _, proposal := range proposals {
		if proposal.Valid() {
			valid = append(valid, proposal)
		}
	}
	// Record-overwrite deduplication: first position, last value
	// (interaction/action-cards/src/projection.ts:117).
	position := make(map[string]int, len(valid))
	unique := make([]Proposal, 0, len(valid))
	for _, proposal := range valid {
		if at, seen := position[proposal.CardID]; seen {
			unique[at] = proposal
			continue
		}
		position[proposal.CardID] = len(unique)
		unique = append(unique, proposal)
	}
	sort.SliceStable(unique, func(i, j int) bool {
		a, b := unique[i], unique[j]
		if a.Turn != b.Turn {
			return a.Turn < b.Turn
		}
		if a.Block != b.Block {
			return a.Block < b.Block
		}
		if a.Fence != b.Fence {
			return a.Fence < b.Fence
		}
		return a.CardID < b.CardID
	})
	limit := options.perTurn()
	admitted := make([]Proposal, 0, len(unique))
	counts := make(map[int]int, len(unique))
	for _, proposal := range unique {
		if counts[proposal.Turn] >= limit {
			continue
		}
		counts[proposal.Turn]++
		admitted = append(admitted, proposal)
	}
	return admitted
}

// Cards admits the proposals and folds in their recorded decisions, producing
// the cards a Session's turn tails draw. A decision without an admitted
// proposal draws nothing: only proposals become cards
// (interaction/action-cards/src/client/Card.tsx:97-102).
func Cards(proposals []Proposal, decisions map[string]Decision, options Options) []Card {
	admitted := Admit(proposals, options)
	cards := make([]Card, 0, len(admitted))
	for _, proposal := range admitted {
		card := Card{Proposal: proposal}
		if decision, ok := decisions[proposal.CardID]; ok && decision.CardID == proposal.CardID {
			settled := decision
			card.Decision = &settled
		}
		cards = append(cards, card)
	}
	return cards
}

// Empty reports whether nothing is drawn: the turn tail renders no card when
// it admitted none, and when its answer has not ended
// (ui-action-cards/src/client/Card.tsx:97-102).
func Empty(cards []Card) bool { return len(cards) == 0 }

// FoldDecisions folds recorded decisions in log order into the latest decision
// per card; a later record for one card replaces the earlier one
// (interaction/action-cards/src/projection.ts:86-91).
func FoldDecisions(records []Decision) map[string]Decision {
	decisions := make(map[string]Decision, len(records))
	for _, record := range records {
		if record.CardID == "" {
			continue
		}
		decisions[record.CardID] = record
	}
	return decisions
}
