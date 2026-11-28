# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-brand-official`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-brand-official`
- Not copied: this is a **minimal shape copy**, not the package. The real package
  draws the whale on a `<canvas>` with a ref callback and reads
  `window.getSelection()`; none of that is part of the slot contract this
  fixture proves.
- Mirrored declarations:
  - `conversation.hero.frame` is `hoc`/`root`
    (`ui-conversation/src/client/contract/slots.ts:294`) and its layer component
    receives the framework-injected `children` prop
    (`ui-slots/src/index.ts:377-378`), rendered as `{children}`.
  - `sidebar.brand.mark` / `sidebar.brand.name` are `single`/`root`
    (`ui-sidebar/src/client/contract/slots.ts:43,48`).
  - `export const inject = ['slots']` (`ui-brand-official/src/client/index.ts:10`).
  - `ctx.slots.inject(name, () => ctx.slots.register(...))` and the generator
    form are verbatim from `ui-brand-official/src/client/index.ts:15-25`.
- Expected: compiles. The IR carries `plugin.inject`, three `ir.slots` entries,
  a `children` node inside the hoc layer, and `coverage.deferred.slotSeats`
  entries `children-node` (runtime must wrap a hoc slot's owner content).
