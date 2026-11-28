package recommendations

import "strings"

// LookupStatus is the state of a plugin card's latest catalog read
// (ui-plugin-recommendations/src/client/Card.tsx:80-84). Its zero value is
// pending, so a card that has not read the catalog yet holds the final layout
// with a placeholder and disabled actions.
type LookupStatus uint8

// The catalog read's states.
const (
	// LookupPending: no answer yet.
	LookupPending LookupStatus = iota
	// LookupAvailable: the Host returned the plugin's catalog text.
	LookupAvailable
	// LookupRefused: the Host refused the read with Reason.
	LookupRefused
	// LookupLost: the reply never arrived.
	LookupLost
)

// Lookup is one card's latest catalog read.
type Lookup struct {
	// Status is the read's state.
	Status LookupStatus
	// Entry is the catalog text of an available plugin.
	Entry CatalogEntry
	// Reason explains a refusal; empty reads as unavailable.
	Reason Reason
}

// UiState is the browser state a card body reads besides its proposal and
// recorded decision: the state a React body keeps in `useState`, the frame's
// folded-text toggles, and the plugin-lifetime catalog store
// (ui-creation-recommendations/src/client/Card.tsx:74-82,
// ui-plugin-recommendations/src/client/Card.tsx:76-85).
type UiState struct {
	// Selected is the placement the user picked this visit; nil keeps the
	// recorded or recommended one.
	Selected *Choice
	// Custom is the written-placement draft; nil keeps the recorded one.
	Custom *string
	// Info overrides the cost notice's open state; nil follows the offer and
	// the stored preference (ui-creation-recommendations/src/client/Card.tsx:89).
	Info *bool
	// NoticeDismissed is the browser's stored preference for the cost notice
	// (ui-creation-recommendations/src/client/info-store.ts:7).
	NoticeDismissed bool
	// Pending is the action awaiting its reply; empty when idle
	// (ui-creation-recommendations/src/client/Card.tsx:81).
	Pending Verb
	// Err is the refusal or lost reply the last action left; empty for none
	// (ui-creation-recommendations/src/client/Card.tsx:82).
	Err Reason
	// Catalog remembers catalog text by plugin name across cards.
	Catalog *Catalog
	// Lookup is this card's latest catalog read.
	Lookup Lookup
	// BriefExpanded and ContentExpanded are the frame's folded-text toggles,
	// shared with the bodies through the Folded component
	// (ui-action-cards/src/client/Card.tsx:48-66).
	BriefExpanded   bool
	ContentExpanded bool
}

// Line is one status or alert line of a card body.
type Line struct {
	// Text is the line's copy.
	Text string
	// Bold draws the line at the notice's emphasized weight.
	Bold bool
	// Alert marks `role="alert"`; otherwise the line is `role="status"`.
	Alert bool
}

// CostNotice is the creation card's creation-method notice: a header button
// that opens the panel, and the panel itself
// (ui-creation-recommendations/src/client/Card.tsx:106-124).
type CostNotice struct {
	// Icon is the button's glyph.
	Icon IconKey
	// Label is the button's accessible name and tooltip.
	Label string
	// Open draws the panel below the header.
	Open bool
	// Lines are the panel's paragraphs, in order.
	Lines []Line
}

// ContentBlock is a folded block of text under the plan: the page's starting
// content, whose toggle names the whole block
// (ui-creation-recommendations/src/client/Card.tsx:127-130).
type ContentBlock struct {
	// Label is the block's caption.
	Label string
	// Text is the whole content.
	Text string
	// Preview is the folded text; meaningful only while Folded.
	Preview string
	// Folded reports that Text exceeds the preview budget.
	Folded bool
	// Expanded draws Text instead of Preview.
	Expanded bool
	// ExpandLabel and CollapseLabel name the toggle.
	ExpandLabel   string
	CollapseLabel string
}

// DetailTarget is the plugin card's details button: catalog title and
// description in one click target that opens the plugin's page without
// enabling it (ui-plugin-recommendations/src/client/Card.tsx:132-138).
type DetailTarget struct {
	// Plugin is the package name the shell opens.
	Plugin string
	// Label is the button's accessible name, naming the plugin.
	Label string
	// Title is the catalog title, or the proposal's title while the catalog
	// text is unavailable.
	Title string
	// Description is the catalog description.
	Description string
	// HasDescription draws the description line, which the body reserves
	// while the first lookup is pending.
	HasDescription bool
	// Placeholder draws a skeleton instead of text.
	Placeholder bool
}

// CustomField is the written-placement textarea
// (ui-creation-recommendations/src/client/Card.tsx:139-143).
type CustomField struct {
	// Label is the field's label.
	Label string
	// Placeholder is its example.
	Placeholder string
	// Value is the shell's draft, which the textarea binds so edits survive
	// a redraw.
	Value *string
	// MaxLength caps the input in characters.
	MaxLength int
	// Disabled refuses input while another action is pending.
	Disabled bool
}

// Controls is the creation card's open state: the location picker, the written
// placement when chosen, and the footer's actions
// (ui-creation-recommendations/src/client/Card.tsx:134-151).
type Controls struct {
	// Label is the picker's caption, "添加到".
	Label string
	// Slot is the placement a Create sends; with a written placement it stays
	// the recorded or recommended slot
	// (ui-creation-recommendations/src/client/Card.tsx:85).
	Slot Slot
	// Location is the picker's current entry.
	Location Choice
	// Value is the picker button's text.
	Value string
	// Icon is the picker's chevron.
	Icon IconKey
	// Choices are the picker's entries, in order.
	Choices []ChoiceOption
	// Disabled refuses the picker while an action is pending.
	Disabled bool
	// Custom is the written-placement field, present only for ChoiceCustom.
	Custom *CustomField
	// Actions are the footer's buttons.
	Actions []Action
}

// Placement is the creation card's settled receipt: the recorded placement and
// the one action its phase still offers
// (ui-creation-recommendations/src/client/Card.tsx:152-157).
type Placement struct {
	// Text is "添加到 · <placement>".
	Text string
	// Actions are the receipt's buttons.
	Actions []Action
}

// Footer is the plugin card's scope line and actions
// (ui-plugin-recommendations/src/client/Card.tsx:143-157).
type Footer struct {
	// Scope states that enabling affects every conversation.
	Scope string
	// Actions are the footer's buttons.
	Actions []Action
}

// Presentation is everything drawing one recommendation card needs: the
// frame's summary, the kind's body sections and the buttons, with copy already
// resolved. The zero Present draws is the empty state: no card at all.
type Presentation struct {
	// CardID is the card the presentation belongs to.
	CardID string
	// Kind is the card's action.
	Kind Kind
	// Fallback draws only the frame's summary and Not now, because the card's
	// details failed the kind's schema
	// (ui-creation-recommendations/src/client/Card.tsx:83,
	// ui-plugin-recommendations/src/client/Card.tsx:100-101).
	Fallback bool
	// Track holds the analytics fields the shell may report.
	Track Track
	// Heading is the body's own header title.
	Heading string
	// Badge is the plugin card's "官方" badge; empty draws none.
	Badge string
	// Phase is the recorded phase, empty when none.
	Phase Phase
	// PhaseText is the creation header's phase copy, empty when the phase has
	// no copy.
	PhaseText string
	// Title is the frame's summary title, the proposal's title.
	Title string
	// Brief is the frame's summary brief, unmodified.
	Brief string
	// BriefPreview is the folded brief; meaningful only while BriefFolded.
	BriefPreview string
	// BriefFolded reports that Brief exceeds the preview budget.
	BriefFolded bool
	// BriefExpanded draws the whole brief instead of the preview.
	BriefExpanded bool
	// Info is the creation card's cost notice.
	Info *CostNotice
	// Initial is the folded starting content, when the proposal carries any.
	Initial *ContentBlock
	// Detail is the plugin card's details button.
	Detail *DetailTarget
	// Loading holds the plugin card's layout while its first catalog read is
	// pending (ui-plugin-recommendations/src/client/Card.tsx:131).
	Loading bool
	// Lines are the body's status and alert lines, in draw order.
	Lines []Line
	// Controls is the creation card's open state.
	Controls *Controls
	// Placement is the creation card's settled receipt.
	Placement *Placement
	// Footer is the plugin card's scope line and actions.
	Footer *Footer
}

// SendLocation returns the placement a Create or Not now of this card sends:
// the picker's effective slot plus the trimmed written placement
// (ui-creation-recommendations/src/client/Card.tsx:95,97).
func (p Presentation) SendLocation() Location {
	if p.Controls == nil {
		return Location{}
	}
	location := Location{Slot: p.Controls.Slot}
	if p.Controls.Location == ChoiceCustom && p.Controls.Custom != nil && p.Controls.Custom.Value != nil {
		location.CustomLocation = strings.TrimSpace(*p.Controls.Custom.Value)
	}
	return location
}

// Present derives everything one card draws from its proposal, its recorded
// decision and the browser state. A card whose details fail its kind's schema
// presents the frame's fallback, as the bodies return it
// (ui-creation-recommendations/src/client/Card.tsx:83,
// ui-plugin-recommendations/src/client/Card.tsx:100-101).
func Present(card Card, ui UiState) Presentation {
	proposal := card.Proposal
	presentation := Presentation{
		CardID: proposal.CardID, Kind: proposal.Kind,
		Title: proposal.Title, Brief: proposal.Brief,
		Track: Track{CardID: proposal.CardID, Action: proposal.Kind},
	}
	presentation.BriefPreview, presentation.BriefFolded = Fold(proposal.Brief)
	presentation.BriefExpanded = ui.BriefExpanded
	if card.Decision != nil {
		presentation.Phase = card.Decision.Phase
		presentation.Track.Phase = card.Decision.Phase
	}
	if !proposal.Valid() {
		return presentFallback(card, presentation)
	}
	if proposal.Kind == KindPlugin {
		return presentPlugin(card, ui, presentation)
	}
	return presentCreation(card, ui, presentation)
}

// presentFallback draws the frame's own body: title, brief, a dismissed
// receipt, and Not now while unacted
// (ui-action-cards/src/client/Card.tsx:129-156).
func presentFallback(card Card, presentation Presentation) Presentation {
	presentation.Fallback = true
	if card.Decision == nil {
		presentation.Footer = &Footer{Actions: []Action{{
			Verb: VerbDismiss, Label: Text(NamespaceFrame, KeyDismiss), Variant: VariantGhost,
		}}}
		return presentation
	}
	if card.Decision.Phase == PhaseDismissed {
		presentation.Lines = []Line{{Text: Text(NamespaceFrame, KeyDismissed)}}
	}
	return presentation
}

// presentCreation draws the personalized page body: the cost notice, the
// starting content, the location choice while the card is open, and the
// receipt once it is settled (ui-creation-recommendations/src/client/Card.tsx:69-158).
func presentCreation(card Card, ui UiState, presentation Presentation) Presentation {
	namespace := NamespaceCreation
	details := card.Proposal.Details
	var data DecisionData
	if card.Decision != nil {
		data = card.Decision.Data
	}
	phase := presentation.Phase
	known := knownPhase(KindCreation, phase)
	presentation.Heading = Text(namespace, KeyHeading)
	if known {
		presentation.PhaseText = Text(namespace, phaseKey(phase))
	}
	recordedSlot := data.Slot
	if !recordedSlot.Valid() {
		recordedSlot = details.Slot
	}
	effectiveSlot := recordedSlot
	location := Choice(recordedSlot)
	if data.CustomLocation != "" {
		location = ChoiceCustom
	}
	if ui.Selected != nil {
		location = *ui.Selected
		if location != ChoiceCustom {
			effectiveSlot = Slot(location)
		}
	}
	// The recorded placement, or the draft when one is being written
	// (ui-creation-recommendations/src/client/Card.tsx:87).
	customLocation := data.CustomLocation
	if ui.Custom != nil {
		customLocation = *ui.Custom
	}
	offer := card.Decision == nil || openPhase(KindCreation, phase)
	infoOpen := offer && !ui.NoticeDismissed
	if ui.Info != nil {
		infoOpen = *ui.Info
	}
	installed := phase == PhaseInstalled || phase == PhaseKept
	busy := ui.Pending != ""

	presentation.Info = &CostNotice{
		Icon: IconInfo, Label: Text(namespace, KeyCreationInfo), Open: infoOpen,
		Lines: []Line{
			{Text: Text(namespace, KeyCreationMethod)},
			{Text: Text(namespace, KeyCreationCost), Bold: true},
			{Text: Text(namespace, KeyCreationBackground)},
		},
	}
	if data.BundleName != "" {
		presentation.Info.Lines = append(presentation.Info.Lines, Line{Text: Text(namespace, KeySourceRetained)})
	}
	if details.HasInitialContent {
		preview, folded := Fold(details.InitialContent)
		presentation.Initial = &ContentBlock{
			Label: Text(namespace, KeyInitialContent), Text: details.InitialContent,
			Preview: preview, Folded: folded, Expanded: ui.ContentExpanded,
			ExpandLabel: Text(namespace, KeyExpandContent), CollapseLabel: Text(namespace, KeyCollapseContent),
		}
	}
	// The application outcome has its own copy; the phase copy of failed and
	// cancelled describes creation instead
	// (ui-creation-recommendations/src/client/Card.tsx:34-37,131-132).
	if data.Application != "" && data.Application != ApplicationApplied && phase != PhaseFailed {
		if key := applicationKey(data.Application); key != "" {
			presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, key)})
		}
	}
	if ui.Err != "" {
		presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, creationReasonKey(ui.Err)), Alert: true})
	}
	if offer {
		presentation.Controls = creationControls(card, ui, effectiveSlot, location, customLocation, busy)
		return presentation
	}
	placementText := Text(namespace, KeyLocation) + " · " + recordedPlacement(recordedSlot, data.CustomLocation)
	placement := &Placement{Text: placementText}
	switch {
	case phase == PhaseCreating:
		label := Text(namespace, KeyCancel)
		if ui.Pending == VerbCancel {
			label = Text(namespace, KeyCancelling)
		}
		placement.Actions = append(placement.Actions, Action{Verb: VerbCancel, Label: label, Variant: VariantGhost, Disabled: busy})
	case installed:
		placement.Actions = append(placement.Actions, Action{Verb: VerbUndo, Label: Text(namespace, KeyUndo), Variant: VariantGhost, Disabled: busy})
	case phase == PhaseRemoved:
		label := Text(namespace, KeyRestore)
		if ui.Pending == VerbRestore {
			label = Text(namespace, KeyRestoring)
		}
		placement.Actions = append(placement.Actions, Action{Verb: VerbRestore, Label: label, Variant: VariantPrimary, Disabled: busy})
	}
	presentation.Placement = placement
	return presentation
}

// creationControls builds the location picker and footer of an open creation
// card: Not now always, and Create whose label becomes 开始创建… while pending,
// 重新创建 once a decision exists, and which stays disabled for an empty
// written placement (ui-creation-recommendations/src/client/Card.tsx:134-151).
func creationControls(card Card, ui UiState, slot Slot, location Choice, customLocation string, busy bool) *Controls {
	namespace := NamespaceCreation
	controls := &Controls{
		Label: Text(namespace, KeyLocation), Slot: slot, Location: location,
		Value: Text(namespace, choiceKey(location)), Icon: IconChevron,
		Choices: PickerChoices(), Disabled: busy,
	}
	if location == ChoiceCustom {
		// The field binds the shell's draft, so an edit survives the redraw
		// that follows it (ui-creation-recommendations/src/client/Card.tsx:141-142).
		value := customLocation
		controls.Custom = &CustomField{
			Label: Text(namespace, KeyCustomLabel), Placeholder: Text(namespace, KeyCustomPlaceholder),
			Value: &value, MaxLength: CustomLocationMaxLength, Disabled: busy,
		}
		if ui.Custom != nil {
			controls.Custom.Value = ui.Custom
		}
	}
	createLabel := Text(namespace, KeyCreate)
	if ui.Pending == VerbCreate {
		createLabel = Text(namespace, KeyStarting)
	} else if card.Decision != nil {
		createLabel = Text(namespace, KeyRetry)
	}
	createDisabled := busy || location == ChoiceCustom && strings.TrimSpace(customLocation) == ""
	controls.Actions = []Action{
		{Verb: VerbDismiss, Label: Text(namespace, KeyDismiss), Variant: VariantGhost, Disabled: busy},
		{Verb: VerbCreate, Label: createLabel, Variant: VariantPrimary, Disabled: createDisabled},
	}
	return controls
}

// recordedPlacement names the placement a settled card shows: the written
// placement when one was recorded, otherwise the slot's name
// (ui-creation-recommendations/src/client/Card.tsx:153).
func recordedPlacement(slot Slot, customLocation string) string {
	if customLocation != "" {
		return customLocation
	}
	return slot.Label()
}

// presentPlugin draws the official plugin body: its catalog text as one
// details target, the recorded status and failure copy, and Enable or Not now,
// or a retry of the catalog read (ui-plugin-recommendations/src/client/Card.tsx:70-160).
func presentPlugin(card Card, ui UiState, presentation Presentation) Presentation {
	namespace := NamespacePlugin
	details := card.Proposal.Details
	plugin := strings.TrimSpace(details.Plugin)
	var data DecisionData
	if card.Decision != nil {
		data = card.Decision.Data
	}
	phase := presentation.Phase
	presentation.Heading = Text(namespace, KeyHeading)
	presentation.Badge = Text(namespace, KeyOfficial)
	busy := ui.Pending != ""
	settled := card.Decision != nil && !openPhase(KindPlugin, phase)
	// A settled card keeps its recorded outcome; a later catalog change does
	// not reopen or relabel it (ui-plugin-recommendations/src/client/Card.tsx:107-111).
	entry, hasEntry := ui.Catalog.Get(plugin)
	switch ui.Lookup.Status {
	case LookupAvailable:
		if !hasEntry {
			entry, hasEntry = ui.Lookup.Entry, true
		}
	case LookupLost, LookupRefused:
		// This card's own refused or lost read decides what it offers, even
		// when remembered text exists (ui-plugin-recommendations/src/client/Card.tsx:102).
		entry, hasEntry = CatalogEntry{}, false
	}
	loading := ui.Lookup.Status == LookupPending && !hasEntry
	presentation.Loading = loading
	title := card.Proposal.Title
	if hasEntry && entry.Title != "" {
		title = entry.Title
	}
	presentation.Detail = &DetailTarget{
		Plugin: plugin, Label: Format(namespace, KeyDetailsFor, map[string]string{"title": title}),
		Title: title, Placeholder: loading,
	}
	if hasEntry {
		presentation.Detail.Description = entry.Description
		presentation.Detail.HasDescription = true
	} else if loading {
		presentation.Detail.HasDescription = true
	}
	if card.Decision == nil {
		if hasEntry && entry.Enabled {
			presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, KeyAlreadyEnabled)})
		}
	} else if knownPhase(KindPlugin, phase) {
		presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, pluginStatusKey(phase, data))})
	}
	if phase == PhaseFailed && data.ErrorCode != "" {
		key := KeyManagementError
		if data.ErrorCode == "incompatible-version" {
			key = KeyVersionError
		}
		presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, key), Alert: true})
	}
	var problem Reason
	if !settled {
		switch ui.Lookup.Status {
		case LookupLost:
			problem = ReasonLookupFailed
		case LookupRefused:
			problem = ui.Lookup.Reason
			if problem == "" {
				problem = ReasonUnavailable
			}
		}
	}
	if problem != "" {
		key := pluginReasonKey(problem)
		if problem == ReasonLookupFailed {
			key = KeyLookupFailed
		}
		presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, key), Alert: true})
	}
	offered := !settled && !(hasEntry && entry.Enabled)
	enable := offered && (hasEntry || loading)
	if offered && ui.Err != "" {
		presentation.Lines = append(presentation.Lines, Line{Text: Text(namespace, pluginReasonKey(ui.Err)), Alert: true})
	}
	if !offered {
		return presentation
	}
	footer := &Footer{Scope: Text(namespace, KeyScope)}
	if problem != "" {
		footer.Actions = append(footer.Actions, Action{
			Verb: VerbRetryLookup, Label: Text(namespace, KeyRetryLookup), Variant: VariantGhost, Disabled: busy,
		})
	}
	dismissLabel := Text(namespace, KeyDismiss)
	if ui.Pending == VerbDismiss {
		dismissLabel = Text(namespace, KeyWorking)
	}
	footer.Actions = append(footer.Actions, Action{
		Verb: VerbDismiss, Label: dismissLabel, Variant: VariantGhost, Disabled: busy || loading,
	})
	if enable {
		enableLabel := Text(namespace, KeyEnable)
		if ui.Pending == VerbEnable {
			enableLabel = Text(namespace, KeyWorking)
		} else if card.Decision != nil {
			enableLabel = Text(namespace, KeyRetry)
		}
		footer.Actions = append(footer.Actions, Action{
			Verb: VerbEnable, Label: enableLabel, Variant: VariantPrimary, Disabled: busy || loading,
		})
	}
	presentation.Footer = footer
	return presentation
}

// pluginStatusKey is the copy of a settled plugin phase: a restart-required
// enable reads as such rather than as plainly enabled
// (ui-plugin-recommendations/src/client/Card.tsx:53-60).
func pluginStatusKey(phase Phase, data DecisionData) Key {
	if phase == PhaseEnabled && data.Application == ApplicationRestartRequired {
		return KeyRestartRequired
	}
	return phaseKey(phase)
}
