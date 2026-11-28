# Fixture provenance

- Upstream package: `@deepseek-ai/dsh-client-ui-sidebar-right`
- Upstream path: `.research/upstream/dsh-full/packages/client/ui-sidebar-right`
- This is the acceptance sample that **used to fail the whole package load**
  (`rightbar.session` had no native host). It now compiles; the runtime still has
  to wrap/seated the right column (np-runtime).
- Not copied: the real controller, tab types and service faces. The
  `ctx.contextMenus.register` / `ctx.shortcuts` wiring is an np-integration
  surface, covered by `negative-contextmenus-apply`.
- Mirrored declarations:
  - `rightbar` is `single`/`root` (`ui-layout/src/client/index.ts:89`); its
    registration declares the Session-bound child
    (`ui-sidebar-right/src/client/index.ts:236`).
  - `rightbar.session` is `single`/`session`
    (`ui-sidebar-right/src/client/contract/slots.ts:43`), registered with
    `locale: NS`, a `store` and an `inject(sessionId)` face
    (`ui-sidebar-right/src/client/index.ts:243-260`).
  - `contextMenu.icon` is `keyed`/`root`/inline and `contextMenu.content` is
    `keyed`/`root` (`ui-context-menu/src/client/index.ts:41,43`); every keyed
    entry owes a `key` (`ui-slots/src/index.ts:807-811`).
  - `sidebar.right.pane.tab` / `.tab.title` are `keyed`/`session`
    (`ui-sidebar-right/src/client/contract/slots.ts:59,73`) and are declared as
    children with their own inject face
    (`ui-sidebar-right/src/client/index.ts:246-247`).
  - `export const inject = ['slots', 'locale', 'layout', 'shortcuts', 'contextMenus']`
    (`ui-sidebar-right/src/client/index.ts` service list).
- Expected: compiles. This is the P0 regression guard: the five previously
  missing domains (`main`/`rightbar`/`workspace`/`contextMenu`/`deliverables`)
  are all accepted by the IR validator.
