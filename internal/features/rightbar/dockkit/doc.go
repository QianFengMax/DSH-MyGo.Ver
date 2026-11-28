// Package dockkit is the Go port of the DSH docking surface, the official
// @deepseek-ai/dsh-client-ui-dockkit package
// (packages/client/ui-dockkit/src). It carries the three parts of that package
// a native renderer needs and nothing that belongs to an embedder:
//
//   - Pure geometry: drop-zone resolution, strip insertion slots, the split
//     "room rule", divider arithmetic, floating-panel rectangles, the viewport
//     projection and edge resistance, and the viewport-bounded resize. No
//     I/O, no time, no globals; every function is a total function of its
//     arguments, so the layout rules are asserted without a window.
//   - Dock layout computation: the official docked tree is laid out by CSS flex
//     (flex-grow = each split's fraction, a zero-width divider). This package
//     resolves those fractions into pixel rectangles, plus the tab-strip and
//     body boxes the stylesheet would produce.
//   - A panel state machine: the docked area's expanded/collapsed state and a
//     floating panel's lifecycle (float, dock, focus/raise, move, resize,
//     close), with the official guards (pane budget, floating panes ignore
//     collapse, only a floating pane has a rectangle).
//
// # Mirrored contract
//
//   - LayoutState is the official normalized split tree: a node table keyed by
//     id, a tab table, a docked root, floating panes in bottom-to-top z order,
//     the focused pane, whether the docked area is expanded, and how it is
//     presented. A floating panel is a pane whose host is Float, capacity one
//     tab, drawn without a strip.
//   - Constants are the official ones: four docked panes at most, a 0.12
//     minimum pane fraction, a 25% edge band, a 380x300 default float and a
//     220x140 minimum, a 4px drag threshold, 120px of edge resistance, a
//     160/120 float origin with a 24px cascade step, and the stylesheet's
//     divider 0 / chip 100 / body 48 split minimums.
//   - Harness facts keep their official names in spirit: drop zones are
//     center/top/right/bottom/left, zones split row/column before/after, the
//     floating z order is the Floats slice and a focus raises the pane.
//
// # Documented differences from the TypeScript engine
//
//   - Only the operations the panel state machine needs are carried (split,
//     open/close tab, move tab, reorder tab, place tab, focus, resize, float,
//     unfloat, move/resize float, setExpanded, setMode). The official
//     inverse-carrying operation vocabulary, its history sequencer, and the
//     intent planners are not mirrored; the embedder keeps its own undo policy.
//     Every operation that is carried follows the official model rules and
//     throws the same kind of error on a broken precondition.
//   - React is absent. The render layer emits a neutral Element tree with pixel
//     rectangles, z layers, and the stylesheet's numeric values; the embedder
//     maps it onto its own widget toolkit. Text arrives through Labels, tab
//     bodies through TabRenderer, so this package owns no copy and no content.
//   - The official layout leans on CSS for the docked rectangles and on
//     getBoundingClientRect for measurement. Go has neither, so DockBoxes
//     resolves the split fractions arithmetically. A split's extent is divided
//     exactly in proportion to its fractions; the divider owns no layout room
//     (SPLITMinimums.Divider is 0, mirroring the stylesheet), so no rounding
//     budget is needed and the halves abut exactly.
//   - Floating panels are projected into the viewport at draw time
//     (LegalFloatRect) exactly as the official .float rule clamps with
//     min()/max(). A recorded rectangle may therefore sit outside the viewport;
//     only the projection is bounded.
//   - Placement of a new floating panel is the official cascade
//     (160 + 24 * index, 120 + 24 * index). Overlapping panels are the official
//     behavior, so the cascade is the default; AvoidOverlap is offered as an
//     explicit policy because a native window cannot rely on a shadow to tell
//     two panels apart.
//   - The render tree is a projection, not a retained DOM. A collapsed surface
//     emits no docked tree, while the official component keeps every tab
//     container mounted and slides the docked items off the frame's edge so
//     bodies keep their state (ui-sidebar-right shell/SidebarRight.module.css).
//     Body retention is the embedder's, since only it owns content state.
//     Likewise only the selected tab's body is emitted: the official tree also
//     holds unselected containers, hidden with `[hidden]`, for the same
//     retention reason.
//   - The official locale dictionaries live in the embedder
//     (ui-sidebar-right/client/locales.ts). This package carries the same key
//     names as a Go Labels struct but no copy: the caller supplies the strings.
package dockkit
