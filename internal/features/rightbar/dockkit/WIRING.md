# Wiring `internal/dockkit` into the native UI

This package is the Go port of the official docking surface
(`packages/client/ui-dockkit`). It owns the layout model, the pure geometry, the
panel state machine, and a neutral render tree. It imports **only the standard
library** and no root package.

The official module line numbers this port was written against are recorded in
the final hand-off report and repeated as `file:line` comments on each symbol.
Every rectangle rule below names its origin, so a future diff against upstream
does not need to re-derive them.

## 1. What the package gives you

| File | Contents |
| --- | --- |
| `layout.go` | `LayoutState` model, id minter, initial state, tree readers (`GetPane`, `DockPaneIDs`, `FirstDockPaneID`, `TopRightPaneID`, `NormalizeSizes`, `InsertAt`/`RemoveAt`, …) |
| `rect.go` | `Rect`, `Size`, `FloatRect`, `FloatBounds`, containment/intersection/split helpers |
| `geometry.go` | Dock zones (`ZoneAt`, `ZoneInRect`, `ZoneSplit`), strip insertion slots, drag threshold, divider arithmetic (`DividerSizes`, `ClampSizes`), the split room rule (`HalvesFitOf`), the official limits |
| `float.go` | Floating-panel geometry: `LegalFloatRect`, `ResistedRect`, `UnresistedRect`, `BoundedResize`, `MovedRect`, `ResizedRect`, `FloatRectAt`, `FloatReach` |
| `stack.go` | Multi-panel stacking: `CascadeRect`, `PlaceFloat` (cascade / avoid-overlap), `RaisePane`, `FloatZ`, and the layer constants |
| `docklayout.go` | Dock layout computation: `DockBoxes` (pane, strip, chip row, body), `DockNodeRects`, `DockDividers`, `DividerFromRects`, `FloatBoxes`, `FloatBoxFor`, plus every numeric stylesheet metric |
| `hints.go` | Drop preview geometry and render: `DropHintBoxes`, `RenderDropHints` |
| `machine.go` | `Surface` state machine: expand/collapse, mode, split, open/close, move/reorder/place, float, dock, focus/raise, move/resize, settle, phase and visibility |
| `render.go` | `Render` → `Frame` (docked tree, floating layer, menu) as a neutral `Element` tree with pixel rects, layers and stylesheet values |

## 2. Wiring steps

### 2.1 One `Surface` per session-scoped panel

The official embedder keeps one docking surface per session
(`ui-sidebar-right/client/stores.ts:43` `SurfaceState`). Do the same: hold a
`*dockkit.Surface` beside the session view state.

```go
minter := dockkit.NewIDMinter(0)
surface := dockkit.NewSurface(
    minter,
    func(id dockkit.TabID) dockkit.TabRecord {
        return dockkit.TabRecord{ID: id, Kind: "guide", ContentID: "page:guide", Title: "Guide"}
    },
    dockkit.ModePush,
    2, // the shipped right Sidebar's pane budget; the kit's own cap is dockkit.MaxDockPanes (4)
    dockkit.FloatBounds{Top: 0, Width: viewportW, Height: viewportH},
    dockkit.CascadePlacement, // or dockkit.AvoidOverlap for a native window
)
```

The budget is the embedder's: the official kit caps the docked grid at four and
the shipped Sidebar passes two (`canSplit`, localized "Two panes is the limit").
Set it with `surface.SetBudget`.

### 2.2 Keep the viewport bounds current

```go
surface.SetBounds(dockkit.FloatBounds{
    Top:    windowTopFloor(),      // 0, or titlebarHeight+20 while the OS draws a caption
    Width:  float64(windowW),
    Height: float64(windowH),
})
```

The official floors a floating panel below window chrome with
`--dsh-dockkit-float-top = var(--dsh-windows-titlebar-height) + 20px` and 20px
in fullscreen (`dockkit.module.css:748-754`); `floatBounds()` in
`FloatLayer.tsx:79` computes the same number at gesture start.

### 2.3 Measure the docked surface and render

`Render` needs the surface box (`Area`) and the viewport (`Bounds`). Both are
the root renderer's measurements — dockkit never measures pixels itself.

```go
frame, err := dockkit.Render(surface.Layout(), dockkit.RenderInput{
    Bounds: bounds,
    Area:   dockedArea,            // the panel's content box, after any rail/header
    Labels: labelsFromLocale(t),
    TabBody: func(tab dockkit.TabRecord) []dockkit.Element {
        return bodyForKind(tab.Kind) // already-built elements, or nil
    },
    TabTitle: nil,                 // nil → the chip shows TabRecord.Title
    BudgetSpent: !dockkit.CanSplit(surface.Layout(), surface.Budget()),
    Room: room,                    // see 2.5
}, nil)                            // or a *dockkit.MenuInput for the tab menu
```

Then map `dockkit.Element` onto the root's primitives:

- `Element.Rect` is in viewport coordinates; the docked tree's rects are already
  relative to `Area` in the same space, so an absolute-positioned container is
  the simplest mapping.
- `Element.Layer` is the stacking level inside the surface's own stacking
  context; `Element.Z` orders siblings within a layer.
- `Element.Style` carries the stylesheet's numbers. Token fields hold the
  unresolved `var(--dsw-…)` expression: the root token layer resolves it, the
  same way the web build resolves `dockkit.module.css`.
- `Element.Data` mirrors the official `data-dockkit-*` attributes, so behaviour
  can be keyed on the same names the web tests use.
- `Element.A11y`/`Element.Text` are already localized; dockkit owns no copy.

The tree shape is: `surface → split/cell/pane`, each pane → `strip` (chips,
slots, fill, add, split) + `body` (selected tab content or the empty notice).
The floating layer is `float → floatHeader (title, dock, close) + body +
resize`. A menu is `menu → menuItem…`.

### 2.4 Render only what is expanded

`Render` emits `Frame.Dock == nil` while the docked area is collapsed and keeps
`Frame.Floats`, which is the official rule (a tab is visible when it is active,
selected, and either floating or expanded; `TabLayout.tsx:45`). The collapsed
rail, the expand button, and any body retention are the embedder's: the root
decides whether a hidden body keeps its state. Use `surface.PaneVisible` /
`surface.TabVisible` when the embedder keeps bodies mounted.

### 2.5 Drive the split control with the room rule

The official measure pass reads each pane's strip and asks the room rule whether
two halves would still work (`measure.ts:90`, `geometry.ts:127`). With the boxes
`DockBoxes` already produces, no DOM read is needed:

```go
boxes, _ := dockkit.DockBoxes(layout, area)
room := map[dockkit.PaneID]dockkit.HalvesFit{}
for _, box := range boxes {
    room[box.PaneID] = dockkit.HalvesFitOf(dockkit.PaneMeasure{
        Pane:              box.Rect,
        Strip:             box.Strip,
        ChipsWidth:        chipsWidth(box), // drawn chips, up to the strip's end
        FillWidth:         fillWidth(box),  // the strip's free space
        SplitControlWidth: 0,               // 32 when HideSplitWhenBlocked
    }, dockkit.DefaultSplitMinimums)
}
```

`ChipBoxWidth` (100) is the width the rule budgets for one chip and equals
`DefaultSplitMinimums.Chip`, so passing the drawn chip widths keeps the two in
step. `SplitBlockOf` selects the label: budget first, then width, as the
official `splitBlock` does.

### 2.6 Gesture loop: tab drag

1. Press a chip. Remember the tab id and the press point.
2. On move, require `dockkit.PassedThreshold(startX, startY, x, y)` before any
   preview appears (4px, `geometry.ts:141`).
3. Resolve the target:
   - inside a pane's strip → `dockkit.InsertionIndex(chipRects, x)` gives the
     slot; a slot that preserves the dragged chip's position plans nothing.
   - inside a pane's body → `dockkit.ZoneInRect(paneRect, x, y, dockkit.DockEdgeFraction)`
     (25% bands; the closest edge wins). Under the horizontal regime
     (`dropZones: 'horizontal'`) use the left/right halves instead.
   - outside the surface → a float at
     `dockkit.FloatRectAt(x, y, dockkit.FloatDefaultSize)`.
4. On release, settle one intent. `surface.PlaceTab(tabID, paneID, index)` already
   composes the official decision: a reorder inside the tab's own pane (the caret
   slot counts the dragged chip), a cross-pane move, or a return from a floating
   panel. An edge zone instead plans `surface.SplitPane(target, axis, direction)`
   (after any backfill of the pane the drag would empty) followed by a move into
   the new pane. A release outside the surface calls
   `surface.FloatTab(tabID, &rect)`.
5. While dragging, render the preview with `dockkit.RenderDropHints(body,
   input, activeZone, zones, dockkit.LayerDock)`; `Labels.DropZone` supplies the
   five captions.

The official hint metrics are in `hints.go`: the centre fills the body, the four
edge bands take 40%, the horizontal halves take 50% each and leave 4px at the
seam, every card is inset 8px, the card frame is 1.5px dashed and its caption
13px (`dockkit.module.css:629-746`).

### 2.7 Gesture loop: divider drag

```go
sizes := dockkit.ClampSizes(dockkit.DividerSizes(split.Sizes, index, delta), dockkit.MinPaneFraction)
surface.ResizeSplit(split.ID, sizes, dockkit.MinPaneFraction)
```

`delta` is the pointer travel divided by the split's extent along its axis
(`DockSurface.tsx:157`). Render the preview from the preview sizes instead of the
recorded ones; settle only on release, and skip the intent when the clamped
fractions equal the recorded ones (a click on the divider records nothing).

### 2.8 Gesture loop: floating panel move/resize

```go
gesture := dockkit.FloatGesture{Mode: dockkit.GestureMove, OriginX: px, OriginY: py, Rect: current}
start := dockkit.UnresistedRect(current, bounds) // pick the panel up where it is drawn
gesture.Rect = start
drawn, legal := dockkit.FloatReach(gesture, x, y, bounds, reducedMotion)
// draw at `drawn`; on release:
if !drawn.Equal(legal) {
    // the official component springs from drawn to legal (spring.ts); this
    // port leaves the animation to the embedder — snap or ease to `legal`.
}
surface.MoveFloat(paneID, legal.X, legal.Y)          // or:
surface.ResizeFloat(paneID, legal)                    // bounded + min size
```

`MoveFloat`/`ResizeFloat` also focus and raise the panel, matching the official
operation. A press that reaches the same legal rectangle as the press point is a
click: call `surface.FocusPane` instead.

### 2.9 Expand/collapse and presentation

```go
surface.SetExpanded(true)     // or ToggleExpanded()
surface.SetMode(dockkit.ModeFullscreen) // record only; the embedder positions the surface
```

Floating panels ignore both. The docked layer of a fullscreen surface is 40
(`LayerDockFullscreen`), below floats at 60.

### 2.10 Close and settle

`surface.CloseTab(tabID)` destroys the tab; a floating panel goes with its only
tab. `surface.Settle()` then merges emptied docked panes, innermost first, and
leaves the root pane for the embedder to reseed — the same split the official
planner keeps between an intent and `planSettle` (`planner.ts:382`).

## 3. Labels: locale ownership

`Labels` mirrors `DockLabels` (`contract/adapter.ts:17`). The official copy lives
in `ui-sidebar-right/client/locales.ts`; the keys are the same, the strings are
the embedder's.

| Key | `dockkit.Labels` field | English value in the official dictionary |
| --- | --- | --- |
| `dock.emptyPane` | `EmptyPane` | Empty pane |
| `dock.splitPane` | `SplitPane` | Split |
| `dock.splitPaneDisabled` | `SplitPaneDisabled` | Two panes is the limit |
| `dock.splitPaneNarrow` | `SplitPaneNarrow` | Not enough width to split, widen the sidebar |
| `dock.closeTab` | `CloseTab` | Close |
| `dock.addTab` | `AddTab` | New tab |
| `dock.dockFloat` | `DockFloat` | Send back to the sidebar |
| `dock.closeFloat` | `CloseFloat` | Close |
| `dock.drop.center` | `DropZone[ZoneCenter]` | Move here |
| `dock.drop.left` | `DropZone[ZoneLeft]` | Add left split |
| `dock.drop.right` | `DropZone[ZoneRight]` | Add right split |
| `dock.drop.top` | `DropZone[ZoneTop]` | Add top split |
| `dock.drop.bottom` | `DropZone[ZoneBottom]` | Add bottom split |

The official projection (`labels.ts:22`) also carries shortcut text
(`splitPaneShortcut`, `splitPaneKeys`, `closeTabShortcut`, `closeTabKeys`). This
port leaves shortcuts to the embedder's own tooltip layer, because the native
shell already owns keybinding presentation.

## 4. The official embedder's seats, for reference

The kit declares no slot and no store; the shipped right Sidebar does. These are
the facts a UI wiring needs (they are not re-exported by dockkit):

- Slots (`ui-sidebar-right/client/contract/slots.ts:41-106`):
  `rightbar.session` (session content), `sidebar.right.pane.tab` (keyed tab body),
  `sidebar.right.pane.tab.title` (keyed chip title),
  `sidebar.right.tab.guide` (chain replacing the guide body),
  `sidebar.right.tab.guide.actions` (list), `sidebar.right.tab.guide.entry`
  (keyed guide card), `sidebar.right.tab.menu.item` (list of extra menu rows).
- Store shape (`stores.ts:43-59`):
  `{ bySession: Record<sessionId, { layout: LayoutState, history: History, minted: number }> }`.
  Persistence is per session under the key `dsh.sidebar-right.v1.<sessionId>`
  holding `{ bySession: { [sessionId]: { layout, minted } } }`
  (`persistence.ts:8`). `minted` is the id counter, so a restored surface keeps
  minting unique ids: persist `minter.Used()` with `LayoutState` and seed
  `NewIDMinter(used)`.
- Column geometry (`ui-layout/client/columns.ts`): sidebar min 264, max 420,
  default 280, collapsed rail 56, drawer breakpoint 768; right panel min 300,
  max 70% of the frame, first-open 45%.
- The sidebar publishes the kit's layers on its own panel
  (`--dsh-dockkit-dock-layer: 10`, `--dsh-dockkit-float-layer: 60`,
  `SidebarRight.module.css:39-40`); a fullscreen panel raises the dock layer to
  40 and stays below floats.

## 5. Z layers

| Constant | Value | Meaning |
| --- | --- | --- |
| `LayerDock` | 10 | docked split tree |
| `LayerDockFullscreen` | 40 | docked tree when the panel covers the viewport |
| `LayerFloat` | 60 | floating panels |
| `LayerMenu` | 70 | tab context menu (above every panel) |

Inside one floating panel, `FloatZ(depth, count, lifted)` yields `depth+1` for a
resting panel and `count+1` for the one a gesture has lifted
(`FloatLayer.tsx:372`). The docked divider runs at `LayerDock` with `Z: 1`, and
the drop preview overlay at `Z: 10` inside its pane.

## 6. Numbers to keep in sync with the stylesheet

| Constant | Value | Source |
| --- | --- | --- |
| strip row height | 28 | `.tabStrip` |
| strip top padding | 10 | `.tabStrip` |
| strip start/end padding | 10 / 6 | `.tabStrip` |
| strip gap | 4 | `.tabStrip` |
| header box | 38 | 10 + 28 |
| chip height | 28 | `.tab` |
| chip min / max width | 80 / 170 (content box; +20 padding = 100 floor) | `.tab` |
| chip inline padding | 10 | `.tab` |
| chip close control | 20×20, inset 4 | `.tabClose` |
| strip controls | 28×28 | `.addTab`, `.iconButton` |
| slot between chips | 10 | `.slot` |
| divider seam | 0 wide, 0.5px hairline | `.divider` |
| divider pointer band | 8 | `.divider::after` |
| docked start border | 0.5, column 0 only | `.tabCell[data-dockkit-column='0']` |
| floating resize corner | 20×20 | `.floatResize` |
| empty notice | 12 padding, 13px type | `.empty` |
| menu | min-width 96, padding 4, row 4/7, 12px type | `.menu`, `.menuItem` |
| float default / min size | 380×300 / 220×140 | `constraints.ts` |
| float origin / cascade step | 160,120 / 24 | `planner.ts` |
| edge band | 25% | `DOCK_EDGE_FRACTION` |
| drag threshold | 4 | `DRAG_THRESHOLD` |
| edge resistance | 120 | `FLOAT_RESISTANCE` |
| min pane fraction | 0.12 | `MIN_PANE_FRACTION` |
| split minimums | divider 0, chip 100, body 48 | `SPLIT_MINIMUMS` |

## 7. What this port does not carry

- **Drag frames and pointer ownership.** The official `pointer.ts` gesture
  bookkeeping (pointer capture, one gesture at a time, self-removing window
  listeners) belongs to the root's input layer. dockkit takes plain numbers.
- **The spring animation.** `engine/spring.ts` (damped spring, 0.32s response,
  0.72 damping, 1/480 substep) is not ported. `FloatReach` returns the drawn and
  legal rectangles; the root animates from one to the other, or snaps when the
  platform asks for reduced motion (`reducedMotion` argument).
- **Undo/redo.** The official `Sequencer` and the invertible operation
  vocabulary are not ported; `Surface` transitions are not recorded. An embedder
  that wants undo snapshots `LayoutState` per intent, or ports `sequence.ts`
  against its own operation list.
- **`duplicateTab` and the intent planners.** `PlaceTab` composes the official
  placement decision, but a "duplicate this tab" command and the remaining
  planner entry points (`planSettle` is `Settle`, the rest are the transitions)
  are the embedder's to compose. Duplicating is `OpenTab` with a copy of the
  record and a freshly minted id.
- **Focus management, keyboard navigation, tooltips, and the portalled menu
  container.** The official components own these; dockkit emits the elements and
  the menu geometry (min-width 96, row height 20) and lets the root place the
  popup.
- **Body retention and `inert` handling.** See §2.4.

## 8. Test map

`go test ./internal/dockkit` covers, by file:

- `geometry_test.go` — point tests, zones and their edge precedence, strip
  insertion, drag threshold, divider arithmetic, size clamping (pinned shares,
  normalization, floor), and the room rule against the official fixtures.
- `float_test.go` — the viewport projection (edges, top floor, oversized panels,
  idempotence), resistance shape and monotonicity, its inverse, the bounded
  resize, move/resize arithmetic, drop placement, and the gesture helpers.
- `docklayout_test.go` — proportional tiling (no gaps, no overlaps, the area is
  conserved), nested splits, column-aligned ordering, start-edge border,
  strip/chip-row/body boxes, divider seams and hit bands, floating projection,
  top floor, and error propagation on a broken tree.
- `stack_test.go` — the exact 160/120 + 24 cascade, avoid-overlap (in bounds, no
  overlap, deterministic, cascade fallback), z-order raising, and the layer
  constants' order.
- `machine_test.go` — every transition and guard: expand/collapse/idempotence,
  phase and visibility, budget-limited splits (row growth, column wrap), float
  cascade and explicit rects, docking back (append and explicit slot), focus
  raising, move/resize clamping, split resizing, cross-pane moves, reorders, the
  caret arithmetic `PlaceTab` applies, closing (floating and docked), settling
  (two-way merge, three-way renormalization, empty root), and every error path.
- `render_test.go` — collapsed/expanded frames, pane/strip/chip metrics from the
  stylesheet, split-control states (budget, width, hidden), empty notice, the
  fullscreen layer, menu geometry, dragged-chip opacity, content callbacks, a
  whole-frame containment sweep, and broken-state errors.
- `hints_test.go` — drop hint bands (40% edges, 50% halves with the 4px seam),
  card insets, tiny bodies, the rendered overlay with localized captions, and
  `SplitBlockOf` precedence.
- `values_test.go` — the enum names that reach `data-dockkit-*` attributes and
  locale lookups, and the small value helpers.
