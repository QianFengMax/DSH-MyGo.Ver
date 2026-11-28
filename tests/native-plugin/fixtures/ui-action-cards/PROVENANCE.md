# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-action-cards@0.2.3-alpha.2`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-action-cards`
- Copied verbatim: `package.json` + `src/**` (no source edits).
- Compiled subset: `--include-components SettingsRow`. Its other two slot
  registrations (`ActionCardTail` into `conversation.chat.turnTail` and
  `HiddenCardBlock` into `conversation.chat.markdown.fence`) are excluded and
  listed in `expected/coverage.json` → `compiled.skippedRegistrations`.
  `ActionCardTail` needs ReactNode `children`, `useId` and a block-bodied
  `useMemo` (outside IR v0); `HiddenCardBlock` renders null.
- Why this fixture: it is the only small official package whose registered
  component has **two `useState` hooks** (busy/failed) plus a CSS Module, a
  `Switch` primitive and an inline `onChange` handler — the smallest real
  input that exercises hook-slot lowering and a state-driven re-render.
