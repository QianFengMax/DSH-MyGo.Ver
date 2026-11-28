// Package recommendations is the native Go implementation of the official
// recommendation cards, @deepseek-ai/dsh-client-ui-creation-recommendations and
// @deepseek-ai/dsh-client-ui-plugin-recommendations
// (.research/upstream/dsh-full/packages/client/ui-creation-recommendations,
// .../ui-plugin-recommendations), with the proposal admission both kinds share
// (packages/interaction/action-cards/src/projection.ts).
//
// The official packages are React plugins. This package keeps their layers
// apart, exactly as the sources do:
//
//   - Admission. Admit filters, orders, deduplicates and caps parsed
//     `action-card` blocks into the cards one turn shows: a blank title or
//     brief, an unregistered kind or details the kind rejects create no card
//     (projection.ts:13-19,74-83), text order across a turn's blocks and fences
//     decides which block comes first (fence.ts:51-66), and at most one card per
//     turn is admitted across both kinds (projection.ts:113,118). Cards folds
//     the recorded decisions in, and FoldDecisions keeps the latest record per
//     card (projection.ts:86-91).
//   - Eligibility. CatalogEntry.Eligible is the plugin card's rule: shipped
//     official optional plugins that are present, healthy and changeable
//     (plugin-recommendations/src/skill.ts:12-15). Catalog remembers catalog
//     text by plugin name for the browser's lifetime
//     (ui-plugin-recommendations/src/client/mount.ts:25,
//     Card.tsx:76-79,93).
//   - Card state. model.go carries the kinds, placements, phases, reasons,
//     verbs and recorded decision data of both card kinds
//     (creation-recommendations/src/types.ts,
//     plugin-recommendations/src/types.ts). Present derives everything a body
//     draws: the offer conditions, status and alert lines, the location picker
//     and written placement, the plugin details target and the buttons with
//     their disabled rules (ui-creation-recommendations/src/client/Card.tsx:69-158,
//     ui-plugin-recommendations/src/client/Card.tsx:70-160). Fold reproduces the
//     frame's folded brief (ui-action-cards/src/client/Card.tsx:40-66).
//   - Drawing. Draw renders a Presentation into mygo elements with Deps: the
//     resolved palette, the two 14 DIP glyphs and the user's gestures. It
//     imports no application package, so the native window and the tests draw
//     the same card.
//
// Style numbers follow the three stylesheets: the shared frame
// (ui-action-cards/src/client/Card.module.css), the creation body
// (ui-creation-recommendations/src/client/Card.module.css) and the plugin body
// (ui-plugin-recommendations/src/client/Card.module.css). style.go names each
// number with its rule.
//
// Copy is the official Simplified Chinese dictionaries of the three locale
// namespaces (locales.ts of each package); Text and Format resolve it, and Keys
// lists a namespace's key set in the official order.
//
// WIRING.md states what the application shell calls and what it must provide.
package recommendations
