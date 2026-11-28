# Fixture provenance

- Upstream packages: `@deepseek-ai/dsh-client-ui-conversation`, `@deepseek-ai/dsh-client-ui-approval`
- Upstream paths: `.research/upstream/dsh-full/packages/client/<name>`
- Why this fixture exists: it pins the three render-position slot call forms the
  runtime now implements, so the compiler cannot regress them into an error or a
  hostCall.
- Mirrored declarations / call sites:
  - `renderSlotChain('conversation.composer', owner, { fallback, overlay })` —
    `chain`/`session` slot (`ui-conversation/src/client/contract/slots.ts:290`),
    official call `ui-conversation/src/client/skeleton/ConversationContent.tsx:187-191`.
    The IR slot node carries the owner as `spreads` and the fallback body as
    `children`; `overlay: true` is recorded as a runtime work item.
  - `renderFactorySlot('conversation.content', input, { slots, fallback })` —
    official `FactoryRenderOpts` (`ui-slots/src/index.ts:733-760`); the IR node
    carries `props.factory`, `props.slots` (caller-selected component ids) and
    the fallback as `children`.
  - `ctx.slots.registerFactory({ name, scope, locale }, ConversationContent)` —
    official `ui-approval/src/client/index.ts:93-96`; replayed by `__np.apply`
    and recorded in `coverage.compiled.factories`.
  - `const Accessory = useFactorySlot('accessory', Accessory)` inside the factory
    definition body (official `useFactorySlot`, `ui-slots/src/index.ts:508-512`):
    lowered to a `factory:accessory` slot node, and the default component becomes
    the factory's `DefaultLocals` (`registerFactory({slots: {...}})`).
- Expected: compiles. `logic.js` contains the `registerFactory` replay call;
  `coverage.deferred.slotSeats` lists `factory-local` and
  `chain-render-option:overlay`.
