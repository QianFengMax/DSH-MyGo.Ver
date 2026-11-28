package recommendations

import "strings"

// Kind is the card action a recommendation names: the `action` value shared by
// a proposal, its skills and its Host registration
// (creation-recommendations/src/index.ts:30, plugin-recommendations/src/index.ts:25).
type Kind string

// The two recommendation kinds.
const (
	// KindCreation offers a personalized page
	// (ui-creation-recommendations/src/client/mount.ts:25).
	KindCreation Kind = "create_personalized_page"
	// KindPlugin offers an official plugin
	// (ui-plugin-recommendations/src/client/mount.ts:39).
	KindPlugin Kind = "enable_official_plugin"
)

// Valid reports whether kind names a registered recommendation kind.
func (k Kind) Valid() bool {
	return k == KindCreation || k == KindPlugin
}

// Namespace is the locale namespace carrying the kind's copy.
func (k Kind) Namespace() Namespace {
	if k == KindPlugin {
		return NamespacePlugin
	}
	return NamespaceCreation
}

// Slot is a page placement (CreationSlot,
// creation-recommendations/src/types.ts:5).
type Slot string

// The placements, in the picker's official order
// (ui-creation-recommendations/src/client/Card.tsx:53).
const (
	// SlotRight is a right-sidebar view beside this conversation.
	SlotRight Slot = "sidebar-right"
	// SlotPage is a Session view tab beside Chat and Trajectory.
	SlotPage Slot = "page"
	// SlotLeft is a global page opened from the left sidebar.
	SlotLeft Slot = "sidebar-left"
)

// Valid reports whether slot is a placement the Host accepts.
func (s Slot) Valid() bool {
	return s == SlotRight || s == SlotPage || s == SlotLeft
}

// Label is the placement's Simplified Chinese name.
func (s Slot) Label() string {
	return Text(NamespaceCreation, slotKey(s))
}

// Choice is one entry of the creation card's location picker: a placement or
// the "write your own" entry (ui-creation-recommendations/src/client/Card.tsx:15).
type Choice string

// The picker entries, besides the three placements.
const (
	// ChoiceCustom asks the user to describe the placement instead.
	ChoiceCustom Choice = "custom"
)

// ChoiceOption is one picker entry with its copy
// (ui-creation-recommendations/src/client/Card.tsx:53-55).
type ChoiceOption struct {
	// Choice is the entry the shell reports through Deps.OnChoose.
	Choice Choice
	// Label is the entry's title.
	Label string
	// Hint is the entry's second line, an example or effect.
	Hint string
}

// PickerChoices returns the picker's entries in the official order: the three
// placements, then the written one.
func PickerChoices() []ChoiceOption {
	return []ChoiceOption{
		{Choice: Choice(SlotRight), Label: Text(NamespaceCreation, KeySlotRight), Hint: Text(NamespaceCreation, KeySlotRightHint)},
		{Choice: Choice(SlotPage), Label: Text(NamespaceCreation, KeySlotPage), Hint: Text(NamespaceCreation, KeyPageHint)},
		{Choice: Choice(SlotLeft), Label: Text(NamespaceCreation, KeySlotLeft), Hint: Text(NamespaceCreation, KeySlotLeftHint)},
		{Choice: ChoiceCustom, Label: Text(NamespaceCreation, KeyCustom), Hint: Text(NamespaceCreation, KeyCustomHint)},
	}
}

// Phase is a recorded decision phase. The shared `dismissed` is the frame's;
// the others belong to one kind and an unknown phase draws no status
// (ui-creation-recommendations/src/client/Card.tsx:26-28,
// ui-plugin-recommendations/src/client/Card.tsx:44-60).
type Phase string

// The recorded phases.
const (
	// PhaseDismissed is the frame's phase for "Not now".
	PhaseDismissed Phase = "dismissed"

	// PhaseCreating: a Creator run is generating the page.
	PhaseCreating Phase = "creating"
	// PhaseInstalling: the generated page is being installed.
	PhaseInstalling Phase = "installing"
	// PhaseCancelled: a started creation was stopped before installation.
	PhaseCancelled Phase = "cancelled"
	// PhaseInstalled: the page is installed and on.
	PhaseInstalled Phase = "installed"
	// PhaseKept: an earlier build's spelling of installed.
	PhaseKept Phase = "kept"
	// PhaseRemoved: the page was removed; its files remain for restore.
	PhaseRemoved Phase = "removed"
	// PhaseFailed: the latest creation failed.
	PhaseFailed Phase = "failed"
	// PhaseInterrupted: the Session closed during creation.
	PhaseInterrupted Phase = "interrupted"
	// PhaseUnconfirmed: the outcome could not be read; a retry reconciles it.
	PhaseUnconfirmed Phase = "unconfirmed"

	// PhaseEnabled: the plugin is on.
	PhaseEnabled Phase = "enabled"
	// PhaseAlreadyEnabled: the plugin was on before this card.
	PhaseAlreadyEnabled Phase = "already-enabled"
)

// knownPhase reports whether phase carries its own status copy for kind. Only
// these phases produce a status line; any other recorded phase is settled but
// unnamed (ui-creation-recommendations/src/client/Card.tsx:73,
// ui-plugin-recommendations/src/client/Card.tsx:54-59).
func knownPhase(kind Kind, phase Phase) bool {
	switch kind {
	case KindCreation:
		switch phase {
		case PhaseDismissed, PhaseCreating, PhaseInstalling, PhaseCancelled, PhaseInstalled,
			PhaseKept, PhaseRemoved, PhaseFailed, PhaseInterrupted, PhaseUnconfirmed:
			return true
		}
	case KindPlugin:
		switch phase {
		case PhaseDismissed, PhaseAlreadyEnabled, PhaseFailed, PhaseUnconfirmed, PhaseEnabled:
			return true
		}
	}
	return false
}

// openPhase reports whether a recorded phase still offers the card's action.
// A phase outside the list is settled: its body shows a receipt instead of
// controls (ui-creation-recommendations/src/client/Card.tsx:88,
// ui-plugin-recommendations/src/client/Card.tsx:44-45).
func openPhase(kind Kind, phase Phase) bool {
	switch kind {
	case KindCreation:
		return phase == PhaseCancelled || phase == PhaseFailed || phase == PhaseInterrupted || phase == PhaseUnconfirmed
	case KindPlugin:
		return phase == PhaseFailed || phase == PhaseUnconfirmed
	}
	return false
}

// Application is the outcome of the latest profile change
// (ChangeResult['application'], creation-recommendations/src/types.ts:27).
type Application string

// The change outcomes.
const (
	// ApplicationApplied needs no line of its own.
	ApplicationApplied Application = "applied"
	// ApplicationRestartRequired applies after a DSH restart.
	ApplicationRestartRequired Application = "restart-required"
	// ApplicationOverridden was overridden by other configuration.
	ApplicationOverridden Application = "overridden"
	// ApplicationFailed did not apply.
	ApplicationFailed Application = "failed"
	// ApplicationCancelled was cancelled.
	ApplicationCancelled Application = "cancelled"
)

// Reason explains a refusal, an unusable recommendation, or a lost reply. The
// official bodies map a refusal's reason to copy and read any other reason as
// "unavailable" (ui-creation-recommendations/src/client/Card.tsx:30-32,99,
// ui-plugin-recommendations/src/client/Card.tsx:47-51,122).
type Reason string

// The refusal and failure reasons the cards know.
const (
	// ReasonUnknown: no logged proposal, or details that fail the kind's schema.
	ReasonUnknown Reason = "unknown"
	// ReasonUnavailable: the action cannot run here, or the plugin is not offered.
	ReasonUnavailable Reason = "unavailable"
	// ReasonAccessDenied: the connection may not change this profile.
	ReasonAccessDenied Reason = "access-denied"
	// ReasonNotLiveRoot: the card belongs to another conversation.
	ReasonNotLiveRoot Reason = "not-live-root"
	// ReasonClosing: the owning plugin is stopping.
	ReasonClosing Reason = "closing"
	// ReasonReadOnly: the Session is read-only (creation's writes verb).
	ReasonReadOnly Reason = "read-only"
	// ReasonInvalidLocation: Create lacked a usable placement.
	ReasonInvalidLocation Reason = "invalid-location"
	// ReasonSourceMissing: a removed page's files are gone.
	ReasonSourceMissing Reason = "source-missing"
	// ReasonTransport marks a reply that never arrived; the card keeps its
	// state and asks the user to retry (ui-creation-recommendations/src/client/Card.tsx:98-102).
	ReasonTransport Reason = "transport"
	// ReasonLookupFailed marks a plugin card's own failed catalog read
	// (ui-plugin-recommendations/src/client/Card.tsx:113).
	ReasonLookupFailed Reason = "lookup-failed"
)

// creationReasonKey maps a refusal to the creation card's copy; a reason that
// list does not name reads as unavailable
// (ui-creation-recommendations/src/client/Card.tsx:30-32,99).
func creationReasonKey(reason Reason) Key {
	switch reason {
	case ReasonUnknown:
		return KeyUnknown
	case ReasonAccessDenied:
		return KeyAccessDenied
	case ReasonNotLiveRoot:
		return KeyNotLiveRoot
	case ReasonClosing:
		return KeyClosing
	case ReasonUnavailable:
		return KeyUnavailable
	case ReasonInvalidLocation:
		return KeyInvalidLocation
	case ReasonReadOnly:
		return KeyReadOnly
	case ReasonSourceMissing:
		return KeySourceMissing
	case ReasonTransport:
		return KeyTransport
	}
	return KeyUnavailable
}

// pluginReasonKey maps a refusal to the plugin card's copy; a reason that list
// does not name reads as unavailable
// (ui-plugin-recommendations/src/client/Card.tsx:47-51,122).
func pluginReasonKey(reason Reason) Key {
	switch reason {
	case ReasonUnknown:
		return KeyUnknown
	case ReasonUnavailable:
		return KeyUnavailable
	case ReasonAccessDenied:
		return KeyAccessDenied
	case ReasonNotLiveRoot:
		return KeyNotLiveRoot
	case ReasonClosing:
		return KeyClosing
	case ReasonTransport:
		return KeyTransport
	}
	return KeyUnavailable
}

// Verb is one user action of a card. Host verbs are sent by Act; the two
// client-only verbs stay in the browser.
type Verb string

// The actions a card offers.
const (
	// VerbDismiss is the shared "Not now", recorded by the frame's service.
	VerbDismiss Verb = "dismiss"
	// VerbCreate starts a personalized page.
	VerbCreate Verb = "create"
	// VerbUndo removes an installed page, keeping its source files.
	VerbUndo Verb = "undo"
	// VerbCancel stops a running creation before installation.
	VerbCancel Verb = "cancel"
	// VerbRestore reinstalls a removed page from its profile copy.
	VerbRestore Verb = "restore"
	// VerbEnable turns an official plugin on.
	VerbEnable Verb = "enable"
	// VerbRetryLookup is client-only: repeat the card's catalog read
	// (ui-plugin-recommendations/src/client/Card.tsx:146-149).
	VerbRetryLookup Verb = "retry-lookup"
)

// Host reports whether the verb is sent to the Host rather than handled by the
// browser.
func (v Verb) Host() bool {
	return v != VerbRetryLookup
}

// Details are the kind-defined proposal fields: the creation card's placement
// and starting content, or the plugin card's package name
// (creation-recommendations/src/types.ts:8-13,
// plugin-recommendations/src/types.ts:6-9).
type Details struct {
	// Slot is the recommended placement of a creation card.
	Slot Slot
	// InitialContent is existing content the page must start with, shown
	// folded below the plan (ui-creation-recommendations/src/client/Card.tsx:127-130).
	InitialContent string
	// HasInitialContent distinguishes an omitted field from empty content.
	HasInitialContent bool
	// Plugin is the catalog package name a plugin card offers.
	Plugin string
}

// Proposal is one admitted `action-card` block: the fields of the answer block
// plus the position that orders it
// (interaction/action-cards/src/projection.ts:23-30).
type Proposal struct {
	// CardID is the id of the assistant message whose block offered the card
	// (interaction/action-cards/src/types.ts:11-12).
	CardID string
	// Turn is the turn whose answer carries the card.
	Turn int
	// Kind is the card's action.
	Kind Kind
	// Title is the card's title, trimmed non-empty
	// (interaction/action-cards/src/projection.ts:14-19).
	Title string
	// Brief is what the action does, in the user's language.
	Brief string
	// Details are the kind-defined fields.
	Details Details
	// Block is the 0-based index of the answer text block holding the block.
	Block int
	// Fence is the 0-based index of the `action-card` block inside that text.
	Fence int
}

// Valid reports whether the proposal can become a card: a named card, a
// non-negative turn, a title and brief that stay non-empty after trimming, a
// registered kind, and details the kind accepts
// (interaction/action-cards/src/projection.ts:13-19,74-83;
// creation-recommendations/src/index.ts:38; plugin-recommendations/src/index.ts:27).
func (p Proposal) Valid() bool {
	if p.CardID == "" || p.Turn < 0 {
		return false
	}
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Brief) == "" {
		return false
	}
	switch p.Kind {
	case KindCreation:
		return p.Details.Slot.Valid()
	case KindPlugin:
		return strings.TrimSpace(p.Details.Plugin) != ""
	}
	return false
}

// Decision is the latest recorded choice for one card
// (interaction/action-cards/src/types.ts:31-38).
type Decision struct {
	// CardID names the card the decision settles.
	CardID string
	// Phase is the recorded state.
	Phase Phase
	// Data are the kind's recorded fields; the zero value means none were
	// recorded or they failed the kind's schema
	// (ui-creation-recommendations/src/client/Card.tsx:71-72,
	// ui-plugin-recommendations/src/client/Card.tsx:105-106).
	Data DecisionData
}

// DecisionData carries both kinds' recorded fields. A field the kind does not
// record stays zero.
type DecisionData struct {
	// Slot is the placement the user created or dismissed with.
	Slot Slot
	// CustomLocation is the written placement; empty means the picker used
	// a listed placement (creation-recommendations/src/types.ts:22-24).
	CustomLocation string
	// BundleName is the Host-reserved name of the created page.
	BundleName string
	// Application is the outcome of the latest installation or removal.
	Application Application
	// ErrorCode is a failed plugin enable's management code; no diagnostic
	// text is recorded (plugin-recommendations/src/types.ts:19-24).
	ErrorCode string
}

// Card is one admitted proposal with its recorded decision, when one exists:
// the wire value a card body draws.
type Card struct {
	// Proposal is the admitted proposal.
	Proposal Proposal
	// Decision is nil until the user acts on the card.
	Decision *Decision
}

// Location is the placement a Create or Not now sends: the chosen slot, plus a
// written placement when the picker is on "write your own"
// (creation-recommendations/src/index.ts:43,
// ui-creation-recommendations/src/client/Card.tsx:95).
type Location struct {
	// Slot is the placement of a listed choice, or the recommended one when
	// the user wrote a placement instead.
	Slot Slot
	// CustomLocation is the trimmed written placement; empty omits the field.
	CustomLocation string
}

// Valid reports whether the Host accepts the placement: a listed slot, and a
// written placement of one to a thousand characters after trimming
// (creation-recommendations/src/index.ts:37,43).
func (l Location) Valid() bool {
	if !l.Slot.Valid() {
		return false
	}
	if l.CustomLocation == "" {
		return true
	}
	n := len([]rune(strings.TrimSpace(l.CustomLocation)))
	return n >= 1 && n <= CustomLocationMaxLength
}

// CustomLocationMaxLength is the written placement's limit in characters; the
// card's textarea also caps its input there
// (ui-creation-recommendations/src/client/Card.tsx:141, locales.ts:66).
const CustomLocationMaxLength = 1000

// IconKey names one glyph the cards draw, all at 14 DIPs.
type IconKey string

// The glyphs the recommendation cards draw.
const (
	// IconInfo is the warning triangle on the creation card's cost button
	// (ui-creation-recommendations/src/client/Card.tsx:113).
	IconInfo IconKey = "warning-triangle"
	// IconChevron is the chevron on the location picker
	// (ui-creation-recommendations/src/client/Card.tsx:59).
	IconChevron IconKey = "chevron-down"
)

// Variant is the visual family of a card action, following the shared button
// primitives the bodies use.
type Variant string

// The variants a card action uses.
const (
	// VariantGhost has no face until hovered.
	VariantGhost Variant = "ghost"
	// VariantPrimary fills with the brand color.
	VariantPrimary Variant = "primary"
	// VariantOutline draws a hairline stroke.
	VariantOutline Variant = "outline"
)

// Action is one button of a card, with its copy already resolved.
type Action struct {
	// Verb is the action the button sends.
	Verb Verb
	// Label is the button's visible text and accessible name.
	Label string
	// Variant is the button's visual family.
	Variant Variant
	// Disabled refuses input, as while another action is pending.
	Disabled bool
}

// Track holds the card's analytics fields, the values the card's DOM exposes
// as `data-action-card`, `data-action` and the creation header's `data-phase`
// (ui-action-cards/src/client/Card.tsx:124,
// ui-creation-recommendations/src/client/Card.tsx:117). Reporting them is
// optional and stays with the shell.
type Track struct {
	// CardID is `data-action-card`.
	CardID string
	// Action is `data-action`.
	Action Kind
	// Phase is `data-phase`, empty until a decision is recorded.
	Phase Phase
}
