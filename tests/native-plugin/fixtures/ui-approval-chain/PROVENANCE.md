# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-approval`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-approval`
- Mirrored declaration: `conversation.composer` is `chain`/`session`
  (`ui-conversation/src/client/contract/slots.ts:290`); its registration owes a
  `select` (`ChainSelect`, `ui-slots/src/index.ts:819-824`) and may carry a
  `priority` chain position. The official registration is
  `ui-approval/src/client/index.ts:100`.
- Expected: compiles. `ir.slots[0].select` is a logic selector id (`sN`) and
  `coverage.deferred.slotSeats` records the `select` seat for np-runtime.
