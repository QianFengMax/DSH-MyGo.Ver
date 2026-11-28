# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-jobs`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-jobs`
- Not copied: a **minimal shape copy**. The real `JobsSection` renders job rows
  from the `jobs` service; this fixture keeps the registration contract only.
- Mirrored declarations:
  - `conversation.session.panel.section` is `list`/`session`
    (`ui-session-panel/src/client/slots.ts:24`); the indicator is
    `list`/`session`/inline (`:44`).
  - Registration options verbatim from `ui-jobs/src/client/index.ts:40-56`:
    `id`, `order: 300`, `label: () => t('list.aria')`, `locale: NS`,
    `store: createJobsSectionStore()`, `inject: () => ({ hooks, … })`.
  - `store` is the official `StoreDecl` seat (`BaseOptions.store`,
    `ui-slots/src/index.ts:876-877`), `locale` the dictionary namespace seat
    (`:884`), `inject` the business face (`:900`).
  - `ctx.locale.register(NS, dicts)` / `ctx.locale.bind(NS)` are the official
    i18n entry points (`packages/client/locale/src/client/index.ts:379-421,444-460`).
  - `export const inject = ['jobs', 'slots', 'locale']`
    (`ui-jobs/src/client/index.ts:29`).
- Expected: compiles. The IR carries `store` (a logic expression id), `locale`,
  `labelExpr` (thunked label) and `inject` face names; `coverage.deferred`
  records the `store`/`inject` seats and the `job` locale namespace.
