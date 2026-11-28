# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-action-cards`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-action-cards`
- Not copied: a **minimal shape copy**. The real package also ships
  `ActionCardRegistry` and `ctx.configForms` wiring; `ctx.configForms.get` /
  `ctx.reflect.provide` are covered by `negative-configforms-apply`.
- Mirrored declarations:
  - `conversation.chat.turnTail` is `list`/`session`
    (`ui-chat/src/client/contract/slots.ts:506`); its registration passes
    `locale` and an `inject` face whose `act` method calls
    `ctx.remote.actionCards.act` (`ui-action-cards/src/client/mount.ts:48-60`).
  - `conversation.chat.markdown.fence` is `hoc`/`session`
    (`ui-chat/src/client/contract/slots.ts:433`); the fence key is a module
    constant (`ACTION_CARD_FENCE`, `ui-action-cards/src/client/Card.tsx`), which
    the compiler resolves as a static key.
  - `settings.general.item` is `list`/`root`
    (`ui-settings/src/client/contract/slots.ts:115`).
  - `export const inject = ['slots', 'locale', 'remote', 'remote.actionCards', 'configForms']`
    (`ui-action-cards/src/client/mount.ts:31`).
- Expected: compiles. The IR carries `plugin.inject` (including the two remote
  service names), `ir.slots[].inject` face names (`sessionId`, `act`) and the
  hoc fence registration with its static `key`.
