# np-schema parity fixtures

The two documents both schema owners read, so the Go runtime and the TypeScript
compiler cannot drift:

| file | Go (`internal/nativeplugin`, `ParseIR`) | TypeScript (`validate()` / `cli.js validate`) |
|---|---|---|
| `valid.json` | loads | valid |
| `invalid-child-kind.json` | `ir_slot_kind` at `slots[0].children.rightbar.session.kind` | reports `slots[0].children.rightbar.session.kind` |

`valid.json` names every field the np-compiler schema layer added on top of IR v0:

- `plugin.inject` — the Cordis service list (`export const inject = [...]`).
- `slots[].key` — keyed dispatch key (`contextMenu.icon`).
- `slots[].priority` — cell shadowing rank (`conversation.composer`).
- `slots[].select` — chain routing selector id (`s0`).
- `slots[].children` — the `ChildrenDecl` table (`rightbar.session` declares
  `sidebar.right.pane.tab` as keyed/session with its own inject face).
- `slots[].store`, `slots[].locale`, `slots[].inject`, `slots[].labelExpr` —
  `store` is the declared store name (`ctx.defineStore` in `__np.apply`); a
  logic id remains the runtime's superset spelling.
- `locale` — the document-level dictionary table: `{ns: {lang: {key: text}}}`
  for the 8 official language codes plus the flat `{ns: {key: text}}`
  single-language shorthand. Dictionaries only; `slots[].locale` still names
  the namespace, and `{name}` placeholders stay for runtime interpolation.
- a `slot` node carrying `children` + `entryKey` (hoc dispatch),
- a `children` node (the framework-injected `children` of the instance).

Official sources for the shapes: `packages/client/ui-slots/src/index.ts`
(`SlotKind` :101, `SlotScope` :104, `SlotSpec`/`ChildrenDecl` :165-182,
`KindOptions` :802-846, `BaseOptions` :864-887), each slot's declaring
`interface SlotMap` row (see `tools/native-plugin-compiler/src/slots.ts`).
