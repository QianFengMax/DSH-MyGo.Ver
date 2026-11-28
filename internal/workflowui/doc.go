// Package workflowui is the Go port of two official Web client UI packages:
//
//	.research/upstream/dsh-full/packages/client/ui-workflow-run/src/  (all files)
//	.research/upstream/dsh-full/packages/client/ui-skill/src/         (all files)
//
// The package keeps the two halves apart, as the upstream packages do:
//
//   - Data and fold logic. workflow-definition.ts becomes workflow.go: the five
//     statuses, the member/phase/run Chat payload, the four `tool-workflow/*`
//     event families, the fold into one durable state, and the projection that
//     turns state plus event placement into the payload the panel renders.
//     WorkflowRunPanel.tsx's disclosure decisions become disclosure.go: run and
//     phase facts, the initial/advance/collapse state machine, the ownership the
//     panel has over phase choices, and the flattening of the execution tree into
//     the rows a renderer draws.
//   - Rendering. WorkflowRunPanel.tsx and SkillRow.tsx become render.go: the
//     same geometry and colors as WorkflowRunPanel.module.css and
//     SkillRow.module.css, the same Chinese copy as the zh dictionaries, and no
//     knowledge of the host beyond *ui.Context plus Env.
//
// ui-skill's data half is skill.go and skillrow.go: the `skills/list` catalog,
// the `/` candidate filter and rank (the util-text-search rule as the skill
// source applies it to names), the user-only marker, the preview path a
// reference chip opens, the skill tool row's lifecycle model derived only from
// the durable call/result slice, and the user-text `/name` rule.
//
// The package deliberately does not import package main: render functions take
// *ui.Context, an Env value (design tokens, icon source, copy), and owner data,
// and return a ui.Element. Everything the host owns — Session lookup for member
// navigation, opening a child Session, the disclosure of one skill card, the
// right-sidebar preview — arrives as a small callback or interface. WIRING.md
// lists the exact calls the host makes.
//
// Fidelity notes, each a deliberate difference or a surface the official package
// does not have:
//
//   - No text shimmer. A running run header and a running skill row use
//     TextShimmer upstream; the Go port draws the same text and colors without
//     the animation (the same reduction the shared primitives make).
//   - No failure reason and no retry control in the workflow node. The upstream
//     package states that the node "shows identities and statuses only; scripts,
//     outputs, errors, logs, usage, topology, and controls remain outside this
//     surface" (README.md:12, README.md:93). Members carry a status, never error
//     text, and the only action is opening a running child Session. A retry
//     entry would be a MyGo-only extension, so this package does not invent one.
//   - No enable toggle or source marker in the skill list. ui-skill has no such
//     control: the host serves every user-invocable skill, and the only policy
//     marker the UI shows is the 「仅用户」 description prefix for a
//     `modelInvocable: false` skill (index.ts:180-183). The catalog model keeps
//     Source and Provider because the host skill registry publishes them
//     (packages/skill/skill/src/index.ts:71-76), but no official surface renders
//     them; see WIRING.md.
//   - Fuzzy ranking inside the subsequence tier approximates fuzzysort
//     (skill.go), while the tier order itself (prefix, substring, subsequence)
//     is exact.
//   - Phase keys use byte length (`value:<bytes>:<phase>`) where the Web client
//     uses UTF-16 code units; the key stays collision-free, which is its whole
//     contract.
package workflowui
