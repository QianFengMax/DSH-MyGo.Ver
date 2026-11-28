# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-settings-models`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-settings-models`
- Not copied: a **minimal shape copy**. The real section renders provider
  cards and reads `ctx.configForms`; the fixture keeps the slot declarations and
  the registration options only. `ctx.configForms` is covered by
  `negative-configforms-apply`.
- Mirrored declarations:
  - `settings.section` is `list`/`root` (`ui-settings/src/client/contract/slots.ts:81`)
    and the section registration declares its child seats
    (`ui-settings-models/src/client/index.ts:140-160`).
  - `settings.onboarding` is `list`/`root` (`ui-settings/src/client/contract/slots.ts:100`).
  - `settings.models.provider-card` is `keyed`/`root`
    (`ui-settings-models/src/client/slot-contract.ts:33`); every keyed
    registration owes a `key` (`ui-slots/src/index.ts:807-811`).
  - `settings.models.footer` is `list`/`root` (`ui-settings-models/src/client/slot-contract.ts:40`).
  - `locale: NS` (`ui-settings-models/src/client/index.ts:91`) and
    `export const inject = [...]` (`:72`).
- Expected: compiles. `settings.section` carries a `children` table
  (`{"settings.models.provider-card": {kind:"keyed",…}}`), the provider card
  carries a static `key`, the footer an `order`.
