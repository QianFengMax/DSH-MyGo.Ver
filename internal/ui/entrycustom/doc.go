// Package entrycustom is the Go mirror of the DSH client plugin
// @deepseek-ai/dsh-client-ui-entry-customization, whose sources live in
// .research/upstream/dsh-full/packages/client/ui-entry-customization.
//
// The official plugin fills the More menus of three navigation regions with the
// same row set: the left sidebar (sidebar.panellist.actions), the Conversation
// View tabs (conversation.session.header.views.actions), and the right-sidebar
// guide (sidebar.right.tab.guide.actions) (src/client/index.ts:54-65). Each
// region's owner supplies its entries and navigation callbacks; the plugin adds
// the optional "Browse other plugins" row and the always-present "Create your
// plugin" row, and nothing else (src/client/EntryMenuContent.tsx:38-69).
//
// # Mirrored contract
//
//   - Rows. A region lists the entries its owner supplies, subject to one
//     visibility rule: the sidebar lists only unpinned launchers, the
//     Conversation menu lists every folded View, and the guide menu lists no
//     entries at all. Entry order is the owner's registration order; the plugin
//     never sorts or regroups entries, and pinning never reorders them
//     (README.md:31,71). BuildMenu returns the resulting rows.
//   - Entry model. Entry mirrors SidebarPanelActionEntry and
//     ConversationViewActionEntry (ui-sidebar/src/client/contract/slots.ts:
//     142-171, ui-conversation/src/client/contract/slots.ts:523-547). Panel
//     mirrors SidebarPanelMetadata, whose ascending order with registration
//     order as the tie-break is the roster order the sidebar publishes
//     (ui-sidebar/src/client/index.ts:58-62). SortPanels and PanelsToEntries
//     apply those rules.
//   - Pin state. Pins mirrors createPanelPins
//     (ui-sidebar/src/client/panel-pins.ts:21-35): the fixed "plugins" launcher
//     is never unpinned, repeating the current state is a no-op, and unknown ids
//     stay listed so a plugin that returns keeps its pin choice.
//   - Copy. The entryCustomization dictionary ships English, Chinese, Japanese,
//     Spanish, French, German, Russian, and Portuguese in that registration
//     order (src/client/index.ts:30), with the same seven keys as
//     src/client/locales.ts:2-87.
//   - Style. Styles reproduces EntryMenu.module.css:1-32 as structured
//     declarations, and the exported metrics and color tokens are the values a
//     native renderer needs.
//   - Footer actions. Host carries the minimum host surface: an optional
//     menu-dismiss callback, an entry opener, an optional analytics reporter, an
//     optional plugin-navigation opener, and the Creator draft starter. Every
//     action dismisses the menu, reports the product event, and then acts, in
//     that order (EntryMenuContent.tsx:47,63,67; src/client/index.ts:43-52).
//   - Host half. The package's Node half is an empty apply (src/index.ts:1-2),
//     so this package exposes no host-side lifecycle at all.
//
// # Documented differences from the TypeScript package
//
//   - React, slots, and Cordis are not mirrored. BuildMenu returns plain rows and
//     Host holds plain callbacks, so this package imports no root package and no
//     UI package; the host registers the rows into its own slot runtime and
//     renders them with its own primitives.
//   - The official plugin stores nothing: pin choices live in the region owner's
//     in-memory snapshot store, a plugin reload restores defaults, and legacy
//     localStorage values are neither read nor written (README.md:14,68-69).
//     This package keeps that in-memory contract in Pins and adds Settings as an
//     explicit host-level persistence document. Settings carries only the
//     official in-memory fact, the unpinned ids, plus a schema version; nothing
//     reads or writes it implicitly.
//   - The official locale service resolves a missing key through English, the
//     last entry of its per-key fallback chain
//     (packages/client/locale/src/client/index.ts:102-110). Translate does the
//     same and returns the key itself only when English is missing too, which
//     the shipped dictionaries never are.
//   - There is no render side effect: the host owns the menu open state, and
//     Host carries that dismissal so the row actions keep the official order
//     (dismiss, report, act) without this package owning any UI state
//     (src/client/EntryMenuContent.tsx:47,63,67).
package entrycustom
