package recommendations

import (
	"strings"
	"testing"
)

// creationProposal builds a valid creation proposal at one position in a turn.
func creationProposal(cardID string, turn, block, fence int) Proposal {
	return Proposal{
		CardID: cardID, Turn: turn, Kind: KindCreation, Title: "计数页", Brief: "把任务数一直显示出来",
		Details: Details{Slot: SlotPage}, Block: block, Fence: fence,
	}
}

// pluginProposal builds a valid plugin proposal at one position in a turn.
func pluginProposal(cardID string, turn, block, fence int, plugin string) Proposal {
	return Proposal{
		CardID: cardID, Turn: turn, Kind: KindPlugin, Title: "搜索旧会话", Brief: "帮你找到上周讨论的方案",
		Details: Details{Plugin: plugin}, Block: block, Fence: fence,
	}
}

// cardIDs lists the admitted cards in order.
func cardIDs(proposals []Proposal) []string {
	ids := make([]string, 0, len(proposals))
	for _, proposal := range proposals {
		ids = append(ids, proposal.CardID)
	}
	return ids
}

// equalIDs compares two id lists.
func equalIDs(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("admitted %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("admitted %v, want %v", got, want)
		}
	}
}

// TestAdmitDropsUnusableProposals covers the filter: blank titles and briefs,
// an empty card id, a negative turn, an unregistered kind and details that fail
// the kind's schema create no card
// (interaction/action-cards/src/projection.ts:13-19,74-83,
// plugin-recommendations/src/index.ts:27, creation-recommendations/src/index.ts:38).
func TestAdmitDropsUnusableProposals(t *testing.T) {
	blankTitle := creationProposal("blank-title", 0, 0, 0)
	blankTitle.Title = "   "
	blankBrief := pluginProposal("blank-brief", 0, 0, 0, "official-search")
	blankBrief.Brief = "\n\t"
	noCardID := creationProposal("", 0, 0, 0)
	negativeTurn := creationProposal("negative-turn", -1, 0, 0)
	unknownKind := creationProposal("unknown-kind", 0, 0, 0)
	unknownKind.Kind = "create_something_else"
	noSlot := creationProposal("no-slot", 0, 0, 0)
	noSlot.Details.Slot = ""
	wrongSlot := creationProposal("wrong-slot", 0, 0, 0)
	wrongSlot.Details.Slot = "somewhere"
	noPlugin := pluginProposal("no-plugin", 0, 0, 0, "  ")
	validCreation := creationProposal("creation", 0, 1, 0)
	validPlugin := pluginProposal("plugin", 1, 2, 0, "official-search")

	admitted := Admit([]Proposal{
		blankTitle, blankBrief, noCardID, negativeTurn, unknownKind, noSlot, wrongSlot, noPlugin,
		validCreation, validPlugin,
	}, Options{})
	equalIDs(t, cardIDs(admitted), "creation", "plugin")
}

// TestAdmitOrdersByTurnThenTextPosition covers the order: a turn's own order is
// its text blocks and fences in reading order, with the card id breaking ties,
// and turns are ascending (interaction/action-cards/src/fence.ts:51-66,
// ui-action-cards/src/client/Card.tsx:68-75).
func TestAdmitOrdersByTurnThenTextPosition(t *testing.T) {
	admitted := Admit([]Proposal{
		creationProposal("turn-1-second-block", 1, 1, 0),
		pluginProposal("turn-2", 2, 0, 0, "official-search"),
		creationProposal("turn-1-second-fence", 1, 0, 1),
		creationProposal("turn-1-first", 1, 0, 0),
	}, Options{PerTurn: 10})
	equalIDs(t, cardIDs(admitted),
		"turn-1-first", "turn-1-second-fence", "turn-1-second-block", "turn-2")

	tied := Admit([]Proposal{
		creationProposal("card-b", 0, 0, 0),
		creationProposal("card-a", 0, 0, 0),
	}, Options{PerTurn: 10})
	equalIDs(t, cardIDs(tied), "card-a", "card-b")
}

// TestAdmitDeduplicatesByCardID covers the record spread: one proposal per card
// id, at the position of its first appearance and with its last value
// (interaction/action-cards/src/projection.ts:89,117).
func TestAdmitDeduplicatesByCardID(t *testing.T) {
	first := creationProposal("card", 0, 0, 0)
	first.Title = "旧标题"
	last := creationProposal("card", 0, 1, 0)
	last.Title = "新标题"
	other := creationProposal("other", 0, 2, 0)

	admitted := Admit([]Proposal{first, other, last}, Options{PerTurn: 2})
	equalIDs(t, cardIDs(admitted), "card", "other")
	if admitted[0].Title != "新标题" {
		t.Fatalf("deduplicated title = %q, want the last value %q", admitted[0].Title, "新标题")
	}
}

// TestAdmitCapsOneCardPerTurnAcrossKinds covers the cap: the first valid block
// of a turn is its card, of either kind, and a later block of that turn creates
// none (plugin-recommendations/README.md:30,
// interaction/action-cards/src/projection.ts:113,118).
func TestAdmitCapsOneCardPerTurnAcrossKinds(t *testing.T) {
	proposals := []Proposal{
		creationProposal("page", 0, 0, 0),
		pluginProposal("search", 0, 1, 0, "official-search"),
		creationProposal("later-turn", 1, 0, 0),
	}
	equalIDs(t, cardIDs(Admit(proposals, Options{})), "page", "later-turn")
	equalIDs(t, cardIDs(Admit(proposals, Options{PerTurn: 2})), "page", "search", "later-turn")

	pluginFirst := []Proposal{
		pluginProposal("search", 0, 0, 0, "official-search"),
		creationProposal("page", 0, 1, 0),
	}
	equalIDs(t, cardIDs(Admit(pluginFirst, Options{})), "search")
}

// TestAdmitEmptyState covers the empty state: no usable proposal draws no card
// at all (ui-action-cards/src/client/Card.tsx:97-102).
func TestAdmitEmptyState(t *testing.T) {
	if admitted := Admit(nil, Options{}); len(admitted) != 0 {
		t.Fatalf("admitted %v from no proposals, want none", cardIDs(admitted))
	}
	invalid := creationProposal("invalid", 0, 0, 0)
	invalid.Details.Slot = ""
	if admitted := Admit([]Proposal{invalid}, Options{}); len(admitted) != 0 {
		t.Fatalf("admitted %v from invalid proposals, want none", cardIDs(admitted))
	}
	if cards := Cards(nil, nil, Options{}); !Empty(cards) {
		t.Fatalf("Cards(nil) = %v, want empty", cards)
	}
	if Empty([]Card{{Proposal: creationProposal("card", 0, 0, 0)}}) {
		t.Fatal("Empty reported a card as empty")
	}
}

// TestCardsFoldsAdmittedDecisions covers the card view: an admitted proposal
// carries the latest decision recorded for its id, and a decision without an
// admitted proposal draws nothing (ui-action-cards/src/client/Card.tsx:69-79).
func TestCardsFoldsAdmittedDecisions(t *testing.T) {
	proposals := []Proposal{creationProposal("card", 0, 0, 0)}
	decisions := map[string]Decision{
		"card":       {CardID: "card", Phase: PhaseInstalled, Data: DecisionData{Slot: SlotPage}},
		"unadmitted": {CardID: "unadmitted", Phase: PhaseDismissed},
	}
	cards := Cards(proposals, decisions, Options{})
	if len(cards) != 1 {
		t.Fatalf("Cards = %d cards, want 1", len(cards))
	}
	if cards[0].Decision == nil || cards[0].Decision.Phase != PhaseInstalled {
		t.Fatalf("card decision = %+v, want the installed decision", cards[0].Decision)
	}
	if got := Cards([]Proposal{creationProposal("other", 0, 0, 0)}, decisions, Options{}); got[0].Decision != nil {
		t.Fatalf("card without a decision carries %+v, want nil", got[0].Decision)
	}
}

// TestFoldDecisionsKeepsLatest covers the decision fold: a later record for one
// card replaces the earlier one (interaction/action-cards/src/projection.ts:86-91).
func TestFoldDecisionsKeepsLatest(t *testing.T) {
	folded := FoldDecisions([]Decision{
		{CardID: "card", Phase: PhaseCreating},
		{CardID: "", Phase: PhaseFailed},
		{CardID: "card", Phase: PhaseInstalled},
		{CardID: "other", Phase: PhaseDismissed},
	})
	if len(folded) != 2 {
		t.Fatalf("folded %d decisions, want 2", len(folded))
	}
	if folded["card"].Phase != PhaseInstalled {
		t.Fatalf("card phase = %q, want %q", folded["card"].Phase, PhaseInstalled)
	}
}

// TestEligibleCoversThePluginCardRule covers the catalog rule: shipped official
// optional plugins that are present, healthy and changeable
// (plugin-recommendations/src/skill.ts:12-15).
func TestEligibleCoversThePluginCardRule(t *testing.T) {
	eligible := CatalogEntry{Name: "official-search", Official: true, Optional: true, Availability: "available"}
	if !eligible.Eligible() {
		t.Fatal("a shipped optional plugin is not eligible")
	}
	cases := []struct {
		name  string
		entry CatalogEntry
	}{
		{"unofficial", CatalogEntry{Name: "third-party", Optional: true}},
		{"required", CatalogEntry{Name: "core", Official: true}},
		{"missing", CatalogEntry{Name: "gone", Official: true, Optional: true, Availability: AvailabilityMissing}},
		{"read-only", CatalogEntry{Name: "locked", Official: true, Optional: true, ReadOnlyReason: "profile locked"}},
		{"broken", CatalogEntry{Name: "broken", Official: true, Optional: true, Error: "install failed"}},
	}
	for _, c := range cases {
		if c.entry.Eligible() {
			t.Errorf("%s: Eligible() = true, want false", c.name)
		}
	}
}

// TestCatalogDeduplicatesByName covers the remembered catalog text: one entry
// per plugin name, last write wins, and an unknown name reads as missing
// (ui-plugin-recommendations/src/client/Card.tsx:76-79,93).
func TestCatalogDeduplicatesByName(t *testing.T) {
	catalog := NewCatalog()
	catalog.Put(CatalogEntry{Name: "official-search", Title: "会话搜索", Description: "检索过去的会话"})
	catalog.Put(CatalogEntry{Name: "official-search", Title: "会话搜索", Description: "检索过去的会话", Enabled: true})
	if catalog.Len() != 1 {
		t.Fatalf("catalog holds %d entries, want 1", catalog.Len())
	}
	entry, ok := catalog.Get("official-search")
	if !ok || !entry.Enabled {
		t.Fatalf("catalog entry = %+v, %v, want the last write", entry, ok)
	}
	if _, ok := catalog.Get("toString"); ok {
		t.Fatal("catalog found an inherited member")
	}
	if _, ok := catalog.Get(""); ok {
		t.Fatal("catalog found an empty name")
	}
	var none *Catalog
	if _, ok := none.Get("official-search"); ok || none.Len() != 0 {
		t.Fatal("a nil catalog served an entry")
	}
}

// TestFoldShortensLongText covers the frame's fold: text within the budget has
// no preview, a longer one ends with an ellipsis, wide graphemes count twice,
// and whitespace collapses (ui-action-cards/src/client/Card.tsx:40-66).
func TestFoldShortensLongText(t *testing.T) {
	if preview, folded := Fold("条条"); folded || preview != "" {
		t.Fatalf("two wide graphemes folded to %q", preview)
	}
	long := ""
	for i := 0; i < 131; i++ {
		long += "条"
	}
	preview, folded := Fold(long)
	if !folded {
		t.Fatal("131 wide graphemes did not fold")
	}
	if want := FoldWidth / 2; len([]rune(preview)) != want+1 || []rune(preview)[want] != '…' {
		t.Fatalf("preview = %q, want %d wide graphemes and an ellipsis", preview, want)
	}
	// Whitespace runs collapse before the width is counted, so a padded text
	// that still fits has no preview either.
	if preview, folded := Fold("  a  b\tc  "); folded || preview != "" {
		t.Fatalf("padded short text folded to %q", preview)
	}
	if _, folded := Fold("   "); folded {
		t.Fatal("blank text folded")
	}
}

// TestLocationValidity covers the placement a Create sends: a listed slot, and
// a written placement of one to a thousand characters after trimming
// (creation-recommendations/src/index.ts:37,43,213).
func TestLocationValidity(t *testing.T) {
	cases := []struct {
		name     string
		location Location
		want     bool
	}{
		{"listed", Location{Slot: SlotRight}, true},
		{"written", Location{Slot: SlotPage, CustomLocation: "  左侧入口  "}, true},
		{"blank written", Location{Slot: SlotPage, CustomLocation: " \n "}, false},
		{"no slot", Location{CustomLocation: "左侧入口"}, false},
		{"unknown slot", Location{Slot: "somewhere"}, false},
		{"at the limit", Location{Slot: SlotPage, CustomLocation: strings.Repeat("条", CustomLocationMaxLength)}, true},
		{"over the limit", Location{Slot: SlotPage, CustomLocation: strings.Repeat("条", CustomLocationMaxLength+1)}, false},
	}
	for _, c := range cases {
		if got := c.location.Valid(); got != c.want {
			t.Errorf("%s: Valid() = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestPickerChoicesKeepTheOfficialOrder covers the picker's entries: the three
// placements in order, then the written one
// (ui-creation-recommendations/src/client/Card.tsx:53-55).
func TestPickerChoicesKeepTheOfficialOrder(t *testing.T) {
	want := []Choice{Choice(SlotRight), Choice(SlotPage), Choice(SlotLeft), ChoiceCustom}
	choices := PickerChoices()
	if len(choices) != len(want) {
		t.Fatalf("picker offers %d entries, want %d", len(choices), len(want))
	}
	for i, option := range choices {
		if option.Choice != want[i] {
			t.Fatalf("entry %d = %q, want %q", i, option.Choice, want[i])
		}
		if option.Label == "" || option.Hint == "" {
			t.Fatalf("entry %q has no copy: %+v", option.Choice, option)
		}
	}
	if choices[3].Label != "自行撰写" || choices[1].Label != "会话 Tab" {
		t.Fatalf("picker copy = %+v, want the official names", choices)
	}
}
