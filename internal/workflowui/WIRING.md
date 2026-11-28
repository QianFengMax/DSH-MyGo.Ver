# WIRING — internal/workflowui

The `workflowui` package is the Go port of two official Web client packages
(0.2.3-alpha.2):

- `packages/client/ui-workflow-run` — the durable workflow-run Conversation Node
  (`workflow-definition.ts` + `WorkflowRunPanel.tsx` + `locales.ts` +
  `WorkflowRunPanel.module.css`)
- `packages/client/ui-skill` — the `/` skill source, the skill tool row, the
  reference chip rule and the `skill` dictionaries (`client/index.ts`,
  `SkillRow.tsx`, `SkillRow.module.css`, `SkillReference.tsx`,
  `user-text-rules.ts`, `locales.ts`)

It owns the data model, the event fold, the disclosure state machine, the visible
row projection, the candidate filter/rank, the user-text `/name` rule, both
render surfaces and the Chinese/English copy. It imports `package main` not at
all; rendering needs `*ui.Context` plus an `Env`. This file names what the root
package must add.

Everything below is root-package work; the package itself needs no edit to be
wired.

## 1. What the package already gives you

| Official side | Go handle |
|---|---|
| `WorkflowRunStatus`, member/phase/run payload (workflow-definition.ts:11-35) | `Status`, `Member`, `Phase`, `Run` |
| outcome and stop-reason unions (:63-81) | `Outcome`, `StopReason` plus the four/five constants |
| phase key (:54-61) | `PhaseKey` |
| `workflowRunDefinition.match/start/update` (:157-183) | `Event`, `EventKind`, `Match`, `Start`, `Update`, `Apply`, `ErrNotRunStart` |
| `buildViewNode` projection (:95-132, :184-197) | `State`, `MemberState`, `Project`, `Location`, `TurnEnd`, `TurnAbandoned` |
| disclosure facts and state machine (WorkflowRunPanel.tsx:72-181) | `DisclosureMode`, `DisclosureFacts`, `DisclosureState`, `Focus`, `PhaseFacts`, `RunFacts`, `InitialDisclosure`, `AdvanceDisclosure`, `CollapsePending`, `PhaseStatusSummary` |
| member navigation decision (:185-204) | `Sessions`, `ChildSession`, `Subagent`, `NavigableMembers`, `SessionTarget` |
| panel disclosure ownership and row flattening (:350-489) | `Tree`, `NewTree`, `Tree.SetRun`, `Tree.Advance`, `Tree.ToggleRun`, `Tree.TogglePhase`, `Tree.SettleRunBlur`, `Tree.SettlePhaseBlur`, `Tree.VisibleRows`, `Tree.Run`, `Tree.RunDisclosure`, `Tree.PhaseDisclosure`, `Row`, `RowKind` |
| the rendered run panel (:206-489, module.css) | `Panel`, `PanelOptions`, `Env`, `NewEnv`, `Surfaces`, `SurfacesFor` |
| `workflowRun` dictionaries (locales.ts:4-183) | `Copy`, `CopyZH`, `CopyEN` and the `Copy` methods |
| `skills/list` catalog reads (ui-skill/src/client/index.ts:96-222) | `Skill`, `Catalog`, `NewCatalog`, `Catalog.Skills`, `Catalog.Lexicon`, `Catalog.Find`, `Catalog.PreviewPath` |
| `/` candidates and the user-only marker (:171-184) | `Catalog.Candidates`, `Candidate`, `PickText` |
| the shared text-search rule as ui-skill applies it to names (util/text-search/src/index.ts) | `rankSkills` behaviour behind `Catalog.Candidates` |
| the skill tool row model (SkillRow.tsx:29-121) | `ToolBlock`, `ToolContent`, `ToolError`, `RowState`, `RowModel`, `DeriveRow`, `RowSummary`, `RowStateText`, `FirstLine`, `SkillName`, `ResultText` |
| the skill tool row render (SkillRow.tsx:103-174, module.css) | `SkillCard`, `SkillCardProps` |
| the reference rule and chip label (user-text-rules.ts:17-36, SkillReference.tsx:24) | `ScanReference`, `Reference`, `ReferenceLabel` |
| the `skill` dictionaries (locales.ts:4-103) | `CopyZH`/`CopyEN` skill fields |

Two third-party dependencies, neither from the root package: `package ui`
(the renderer) and `internal/nativeplugin/primitives` for the shared design
tokens, `StateDot`, the official product icons and the radius scale.
`golang.org/x/text/unicode/norm` serves the width/diacritic folding; it is
already an indirect requirement in `go.mod`.

## 2. Workflow-run node (root files owned by the conversation/stream blocks)

### 2.1 Fold the durable events

Only top-level calls through `dsh-tool-workflow` produce these records; nested
PTC mode calls and direct `WorkflowEngine` consumers do not (README.md:90). Fold
the Session's `tool-workflow/*` events in log order, one `workflowui.State` per
`runId`, exactly as `ConversationNodeAssembler` folds a Context:

```go
var state *workflowui.State
for _, event := range workflowEventsFor(runID) {
    next, _, err := workflowui.Apply(state, event)   // nil until run-start
    if err != nil { /* fail loud: unknown outcome or stop reason */ }
    state = &next
}
```

`Apply` mirrors `match`/`start`/`update`: it reports whether the event started
the run, an update-only tail stays pending until an older page supplies the
unique start, and an unrelated event returns the state unchanged
(workflow-definition.ts:157-183).

Placement is the other input. Map the enclosing Turn's `turn/end` reason to
`workflowui.TurnEndReason` (`aborted`, `completed`, `interrupted`, `forked`,
`max-tokens`, `error`) and build the location:

```go
location := workflowui.Location{Kind: workflowui.LocationTurn}
if end != nil { location.TurnEnd = &workflowui.TurnEnd{Reason: end.Reason} }
run := workflowui.Project(*state, location)
```

A run without a `run-end` stays `running` after a normal Step or Turn closure;
it becomes `interrupted` only when the Turn closed after a crash or at a fork
boundary (README.md:36; workflow-definition.ts:83-93).

### 2.2 Add the Chat node kind and renderer

`official_stream_nodes.go` already names `workflow-run` in the keyed-seat comment
(:14-18) but has no constant or renderer. Add:

```go
const ChatNodeWorkflowRun ChatNodeKind = "workflow-run" // ui-workflow-run/src/client/index.ts:33-40
```

carry the projected run plus its placement on `chatNode` (a new field beside
`Message`/`Row`), and register one renderer in `init()`:

```go
registerOfficialChatNode(chatNodeRenderer{
    Kind:   ChatNodeWorkflowRun,
    Source: "ui-workflow-run/src/client/WorkflowRunPanel.tsx:350-489",
    Render: func(a *desktop, c *ui.Context, node chatNode) {
        a.workflowRunView(c, node.WorkflowRun, node.WorkflowTree)
    },
})
```

### 2.3 Render it

```go
func (a *desktop) workflowRunView(c *ui.Context, run workflowui.Run, tree *workflowui.Tree) {
    tree.SetRun(run) // before Panel; Panel advances the tree with the current facts
    env := workflowui.NewEnv(a.clientTheme() != "light", a.officialIconSet(), workflowui.CopyZH())
    workflowui.Panel(c, env, tree, workflowui.PanelOptions{
        ParentSessionID: a.sessionID,
        Navigable:       workflowui.NavigableMembers(run, a.workflowSessions(), a.sessionID),
        OpenSession: func(target workflowui.SessionTarget) {
            a.openSubagentSession(target.ParentSessionID, target.ChildSessionID)
        },
    })
}
```

- **Env.** `a.clientTheme() != "light"` is the root's existing dark test
  (`host_display_application.go:107`). The icon set is the same embed the native
  plugin bindings use: `primitives.NewIconSet(officialArtwork,
  "assets/official")` (`native_plugins_integration.go:92`). For the chat font
  preferences set `Env.CodeFamily`/`Env.CodeSize` (the skill instructions card)
  and `Env.FontDelta`/`Env.FontDeltaSecondary` (the `calc(Npx + delta)` values);
  leaving them at the `NewEnv` defaults is the official default and what the
  current build uses.
- **Tree lifetime.** One `*workflowui.Tree` per run id, kept for as long as the
  node stays in the rendered window — this is the official component's `useState`
  (README.md:52). Drop the entry when the node leaves the window, or the map grows
  with the Session. A remount from scratch is correct too: `NewTree(run)`
  reconstructs every initial choice from durable facts (README.md:52).
- **Sessions adapter.** Implement `workflowui.Sessions` over what the root already
  reads: `Child` from the Session list (`byId`), `Subagent` from the child's
  `subagent` identity projection (mode), `Running` from the unified Session
  status with the Session summary's `running` as the fallback. A terminal member,
  a different parent, a missing identity or an inactive child keeps the row
  non-interactive (WorkflowRunPanel.tsx:185-204; README.md:32,92).
- **Focus (optional).** `workflowui.Focus{Run, Phases}` decides whether a normal
  completion defers its automatic close while focus stays inside the content.
  The zero value is a correct, if slightly more eager, panel; a host that tracks
  focus can fill it.
- **Navigation.** `openSubagentSession(parentID, childID)` is the root's existing
  child-session opener (`official_subagent_nav.go:252`), which is the official
  `openSession({parentSessionId, childSessionId, mode})` target
  (WorkflowRunPanel.tsx:277-285).
- **No retry control.** The official node exposes identities and statuses only —
  "scripts, outputs, errors, logs, usage, topology, and controls remain outside
  this surface" (README.md:12,93). Do not add a retry button here; a retry is a
  different product surface.

## 3. Skill surfaces

### 3.1 Catalog

Fetch the host list once per Session through the existing bridge call shape
(`client.Call(ctx, "subagents", "listChildren", …)` in `official_subagent_nav.go:66`
is the template):

```go
result, err := a.client.Call(ctx, "skills", "list", map[string]any{"sessionId": a.sessionID})
```

Map each row to `workflowui.Skill` (`Name`, `Description`, `Path`, `Source`,
`Provider`, `ModelInvocable`, `UserInvocable` — the host `SkillSummary` fields,
`packages/skill/skill/src/index.ts:59-77`) and build one
`workflowui.NewCatalog(skills)`. Cache per session and invalidate exactly where
the official source does (ui-skill/src/client/index.ts:250-255): preset switch
drops that session's entry, plugin-manager change and connection reset drop
everything, disposal drops everything. An addressed subagent child resolves no
skills (`subagentAddressed = true`).

### 3.2 `/` menu group

Render the skill group's candidates from the catalog:

```go
for _, candidate := range catalog.Candidates(query, a.isAddressedChild(), workflowui.CopyZH()) {
    // row title: candidate.Name; secondary text: candidate.Description
    // (the 仅用户 prefix is already in Description)
}
```

`Candidates` filters and ranks with the shared text-search rule over names only
(a blank query keeps host order; descriptions never match; every
whitespace-separated term must match), and `PickText(name)` returns the literal
`"/name "` the pick lands (ui-skill/src/client/index.ts:223-232). For draft
highlighting use `catalog.Lexicon()`; `Catalog.Find` serves any other lookup.

### 3.3 Skill tool row

The root's tool rows dispatch in `official_stream_tools.go`. Add the `skill` row:

```go
block := workflowui.ToolBlock{
    Started: hasResult, CallID: call.ID, ArgsRaw: call.ArgsRaw,
    IsError: result.IsError,
    Error:   &workflowui.ToolError{Name: name, Code: code}, // nil when absent
    Content: skillContentParts(result.Blocks), // host helper: one ToolContent per block
}
model := workflowui.DeriveRow(block)
workflowui.SkillCard(c, env, workflowui.SkillCardProps{
    Model: model, Expanded: a.skillRowExpanded(call.ID), // host-owned *bool
    Inspect: a.inspectCall(call.ID),                    // nil hides the button
})
```

The model derives the name, lifecycle (`running`/`ok`/`error`/`stopped`) and
body only from the frozen call/result slice, never from the live catalog, so
replay stays stable when installed skills change (README.md:38). The host owns
the disclosure state (`ui-tool`'s `useDisclosure`); pass `nil` to render collapsed
and non-interactive when the host has no state for the call. `Inspect` is the
trajectory affordance — pass nil when this build has no trajectory inspector and
the button is absent, as the official optional prop allows
(SkillRow.tsx:164-169).

`ToolContent.Raw` carries a structured part verbatim so `DeriveRow` can
pretty-print it; left nil, the part is marshalled from `Type`/`Text`.

### 3.4 Reference chips

The user-text renderer calls:

```go
if ref, ok := workflowui.ScanReference(text, from, catalog.Lexicon()); ok {
    // chip label: workflowui.ReferenceLabel(ref.Name)  → "/name"
    // activation: path, ok := catalog.PreviewPath("/" + ref.Name)
    //             if ok { a.openFilePreview(path) }
}
```

A name the caller did not confirm never matches; a skill without a `Path` stays
invocable but renders a plain, non-interactive label (README.md:40). The official
chip is inline in the message paragraph; this package supplies the rule and the
label, not the inline layout, which belongs to the host's text renderer.

## 4. Deliberate differences and gaps

- **No text shimmer.** Running run headers and running skill rows are drawn with
  the same text and colors without the `TextShimmer` animation.
- **No failure reason, no retry entry** in the workflow node: see §2.3.
- **No enable toggle and no rendered source marker in the skill UI.** ui-skill has
  neither: the host serves every user-invocable skill, and the only policy marker
  the UI shows is the 「仅用户」 description prefix for a `modelInvocable: false`
  skill (index.ts:180-183). `Skill.Source`/`Skill.Provider` are kept in the model
  because the host registry publishes them, but no official surface renders them;
  a toggle would be a new MyGo product decision, not a port.
- **Fuzzy ordering inside the subsequence tier is approximated.** The tier order
  (prefix → substring → word-start subsequence) is exact; within the subsequence
  tier `search.go` scores by matched span and adjacency instead of fuzzysort, so
  two subsequence-only hits can order differently than the Web client.
- **No hover cross-fades or dotted underlines.** The official leading slot
  cross-fades icon→chevron on hover and a navigable member underlines its label;
  this port draws the resting form and the pointer cursor.
- **No disabled-focusable member row.** The official row renders a focusable
  `aria-disabled` button while focus sits on it, so a completion does not drop
  focus. Here a non-navigable member is a plain row; keyboard focus is not
  retained across the change.
- **The visually hidden state copy takes a clipped 1 DIP box.** The skill row's
  running/failed status text is absolutely positioned in the official DOM so it
  costs no layout; here it is a 1x1 clipped text box, which is one DIP wider than
  the row would otherwise be.
- **Phase keys count bytes.** `PhaseKey` uses `len(string)` where the Web client
  uses UTF-16 code units; the identity stays collision-free.
- **Content-font scaling is a knob, not a rewrite.** `Env.FontDelta` /
  `FontDeltaSecondary` feed every `calc(Npx + delta)` in the stylesheets; the
  current build passes 0.

## 5. Verification

```powershell
$b='E:\mygo-desktop-dsh'; $env:GOTOOLCHAIN='local'; $env:GOMODCACHE="$b\.research\windows-probe\go-mod";
$env:GOCACHE="$b\.research\go-build"; $env:GOPATH="$b\.research\go-path"; $env:GOPROXY='off';
$env:TEMP="$b\.research\tmp"; $env:TMP=$env:TEMP; $env:CGO_ENABLED='0'; $env:GOOS='windows'; $env:GOARCH='amd64'
& "$b\.research\windows-probe\toolchain-950351860e524ba29a6aa554cf2e6127\go\bin\go.exe" test ./internal/workflowui -count=1
```

The render tests read the exported official artwork through
`os.DirFS("../..")` + `assets/official`, the way `package main` hands its embed
in; the layout assertions compare against the constants that cite
`WorkflowRunPanel.module.css` and `SkillRow.module.css` line by line.
