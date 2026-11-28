# Fixture provenance

- Upstream packages: `@deepseek-ai/dsh-client-ui-workspace`,
  `@deepseek-ai/dsh-client-ui-conversation`, `@deepseek-ai/dsh-client-ui-deliverables`,
  `@deepseek-ai/dsh-client-ui-open-in-app`
- Upstream paths: `.research/upstream/dsh-full/packages/client/<name>`
- Why this fixture exists: `main`, `workspace` and `deliverables` were three of
  the five slot domains the native host did not accept, so every package
  registering into them failed to load as a whole. This fixture registers one
  entry per domain and per declared kind.
- Mirrored declarations:
  - `main` is `keyed`/`root` (`ui-layout/src/client/index.ts:75`) — keyed
    registrations owe a `key` (`ui-slots/src/index.ts:807-811`).
  - `main.conversation` is `single`/`session-maybe`
    (`ui-conversation/src/client/contract/slots.ts:229`).
  - `workspace.toast` is `keyed`/`root`
    (`ui-workspace/src/client/contract/toast.ts:53`); registered with its key
    from `ui-workspace/src/client/toast/register.ts:25`.
  - `workspace.picker.directoryFlow` is `single`/`root`
    (`ui-workspace/src/client/contract/slots.ts:157`).
  - `deliverables.file.actions` / `deliverables.review.file.actions` are
    `list`/`session` (`ui-deliverables/src/client/file-actions.ts:8,19`),
    registered by `ui-open-in-app/src/client/index.ts:143`.
- Expected: compiles. Together with `ui-sidebar-right-rightbar` this proves all
  five previously missing domains load.
