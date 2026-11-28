# Wiring the recommendation cards into the shell

`internal/recommendations` is the native Go replacement for two official browser
plugins, `@deepseek-ai/dsh-client-ui-creation-recommendations` and
`@deepseek-ai/dsh-client-ui-plugin-recommendations`, plus the proposal admission
they share (`packages/interaction/action-cards/src/projection.ts`). It draws the
two card kinds below a completed answer; the Host work behind the buttons
(creating a page, enabling a plugin) stays in the shell.

Nothing here imports the application root package. The shell supplies parsed
proposals, recorded decisions, a palette, two glyphs and gesture handlers.

## 1. Where the card belongs

The official frame renders below the turn's final answer, once the turn has
ended with one (`ui-action-cards/src/client/Card.tsx:92-102`, the
`conversation.chat.turnTail` slot). In the native client that is the same place
the transcript draws an ended turn: after the assistant text, before the next
turn.

`Draw` expects one admitted card. A turn with no admitted card draws nothing —
that is the empty state, not an empty box.

## 2. Reading proposals out of an answer

1. For each assistant text block of the turn, collect the fenced blocks whose
   language is `action-card`, in text order (`fence.ts:51-66`). Markdown
   rendering must hide these blocks (`HiddenCardBlock`,
   `ui-action-cards/src/client/Card.tsx:84-90`).
2. Parse each block's JSON into a `Proposal`:

   ```go
   Proposal{
       CardID: msgID,        // the assistant message id
       Turn:   turn,
       Kind:   recommendations.KindCreation, // or KindPlugin
       Title:  fields["title"], Brief: fields["brief"],
       Details: recommendations.Details{Slot: ..., InitialContent: ..., HasInitialContent: ...},
       Block: blockIndex, Fence: fenceIndex,
   }
   ```

   The creation kind's details carry `slot` (one of `SlotRight`, `SlotPage`,
   `SlotLeft`) and an optional `initialContent`; the plugin kind's carry
   `name`, the catalog package name.
3. `recommendations.Admit(proposals, recommendations.Options{})` filters,
   orders, deduplicates and caps them: at most one card per turn across both
   kinds, so the first valid block of a turn wins.

## 3. Decisions

The frame records every user action as an `action-cards/decision` session event
and reads the latest one per card (`interaction/action-cards/src/index.ts:325-355`,
`interaction/action-cards/src/projection.ts:86-91`). Fold the logged records with
`recommendations.FoldDecisions`, then build the cards:

```go
cards := recommendations.Cards(proposals, decisions, recommendations.Options{})
```

A decision whose card was never admitted draws nothing.

## 4. Per-card browser state

Fill `recommendations.UiState` from the client state of the card's turn view:

| Field | Source |
| --- | --- |
| `Selected` | the location the user picked from the picker this visit, nil before one |
| `Custom` | the written-placement draft, nil before one; keep it so edits survive a redraw |
| `Info` | nil follows the offer and the stored preference; set to override the cost notice |
| `NoticeDismissed` | the stored preference `dsh.creation-recommendations.info-dismissed` (`ui-creation-recommendations/src/client/info-store.ts:7`) |
| `Pending` | the verb whose Host reply is outstanding |
| `Err` | the refusal or lost reply the last action left |
| `Catalog` | the plugin-lifetime `*recommendations.Catalog` (`NewCatalog`) |
| `Lookup` | this card's latest catalog read (see below) |
| `BriefExpanded`, `ContentExpanded` | the folded-text toggles |

The plugin card's catalog read is the Host's `describe(sessionId, cardId)`
(`ui-plugin-recommendations/src/client/mount.ts:31-34`): leave `Lookup` at its
zero value (`LookupPending`) while it is in flight, set `LookupAvailable` with
the returned `CatalogEntry`, `LookupRefused` with the refusal's `Reason`, or
`LookupLost` when the reply never arrived. On an available answer also
`Catalog.Put(entry)`, so a revisited card renders its text at once
(`ui-plugin-recommendations/src/client/Card.tsx:93`).

Offer a plugin only when its catalog entry is eligible —
`CatalogEntry.Eligible()` is the official rule: shipped, optional, present,
healthy and changeable (`plugin-recommendations/src/skill.ts:12-15`).

## 5. Drawing

```go
presentation := recommendations.Present(card, uiState)
element := recommendations.Draw(c, recommendations.Deps{
    Palette: &palette,                       // recommendations.PaletteFor(dark)
    Icons: map[recommendations.IconKey]*ui.SVG{
        recommendations.IconInfo:    triangle, // IconWarningTriangleOutlineRegular
        recommendations.IconChevron: chevron,  // IconChevronDownOutlineRegular
    },
    OnAction:      sendCardAction,   // create/undo/cancel/restore/dismiss/enable
    OnRetryLookup: describeAgain,
    OnOpenPicker:  openLocationMenu,
    OnChoose:      chooseLocation,
    OnCustomText:  editCustomPlacement,
    OnOpenInfo:    toggleCostNotice,
    OnToggleBrief:   toggleBrief,     // BriefExpanded
    OnToggleContent: toggleContent,   // ContentExpanded
    OnOpenDetails: openPluginPage,   // pluginNavigation.openBundle(name)
}, presentation)
```

The drawing follows the three official stylesheets' geometry; `style.go` names
each number with its rule. `Present` is pure — call it every frame and draw the
result, or keep the presentation and redraw only when its inputs change.

## 6. Sending user actions

`OnAction(verb)` is the Host call with the card's id and, for `create` and
`dismiss`, the location from `presentation.SendLocation()`:

- `VerbCreate` (global + writes) — the official registration refuses it as
  `read-only` when the Session sandbox is read-only, and as `invalid-location`
  when the payload is not a listed slot with an optional 1–1000 character
  written placement. Feed every refusal back through `UiState.Err` with the
  same `Reason`; a lost reply is `ReasonTransport`.
- `VerbDismiss` — the shared frame records it, with the placement.
- `VerbUndo`, `VerbCancel`, `VerbRestore` — the creation card's other actions.
- `VerbEnable` — the plugin card's only Host action (global).

The official checks before a handler runs: a live root of the card's Session
(`not-live-root`), a registered kind (`unknown`), a details schema that still
validates (`unavailable`), global Remote access (`access-denied`), and the
read-only sandbox for `writes` verbs (`read-only`). A pending card must reject a
second action; `UiState.Pending` draws that state.

## 7. Locale and analytics

- Copy is the official Simplified Chinese dictionaries of the three locale
  namespaces (`locales.ts` of each package): `Text(namespace, key)` and
  `Format` resolve it, and the dictionaries carry the whole key sets. The other
  seven official locales are not carried here, so a shell running another
  language still shows this copy.
- `Presentation.Track` carries the card's analytics fields — `data-action-card`,
  `data-action` and the creation header's `data-phase`
  (`ui-action-cards/src/client/Card.tsx:124`,
  `ui-creation-recommendations/src/client/Card.tsx:117`). Reporting them is
  optional and stays with the shell.

## 8. Exported API

| Export | Role |
| --- | --- |
| `Kind`, `KindCreation`, `KindPlugin` | the two card actions |
| `Slot`, `Choice`, `ChoiceOption`, `PickerChoices` | page placements and the picker's entries |
| `Phase`, `Application`, `Reason`, `Verb`, `Variant`, `IconKey` | card state and action vocabulary |
| `Details`, `Proposal`, `Proposal.Valid` | one parsed `action-card` block and its kind checks |
| `Decision`, `DecisionData`, `Location`, `Location.Valid` | recorded choices and the placement a Create sends |
| `Card`, `Cards`, `Admit`, `Empty`, `FoldDecisions`, `Options` | admission: filter, order, dedupe, cap, and the empty state |
| `CatalogEntry`, `CatalogEntry.Eligible`, `Catalog`, `NewCatalog` | the plugin card's eligibility rule and remembered catalog text |
| `Lookup`, `LookupStatus`, `UiState` | the browser state a body reads |
| `Presentation`, `Present`, `Presentation.SendLocation` | everything a card draws, derived |
| `Fold`, `FoldWidth` | the frame's folded brief and starting content |
| `Line`, `CostNotice`, `ContentBlock`, `DetailTarget`, `CustomField`, `Controls`, `Placement`, `Footer`, `Action`, `Track` | the presentation's parts |
| `Draw`, `Deps` | drawing into mygo elements |
| `Palette`, `PaletteFor`, `LightPalette`, `DarkPalette` | the design tokens the stylesheets read |
| `Namespace`, `Key`, `Keys`, `Text`, `Format` | the three cards' Chinese copy |
| the `Radius*`, `Button*`, `Title*`, `Body*`, `Small*` metrics | the official stylesheets' numbers |

## 9. Not carried over

- The React bodies' effects (the catalog read on mount, the store writes) become
  the shell's state updates above.
- The settings-row switch that turns new cards off (`ui-action-cards` SettingsRow)
  belongs to the settings UI, not this package.
- The card frame's locale registration and unload cleanup do not exist in Go;
  the shell owns the card's lifetime.
