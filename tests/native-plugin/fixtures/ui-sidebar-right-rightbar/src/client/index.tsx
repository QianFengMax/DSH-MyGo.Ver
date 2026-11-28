/**
 * Minimal ui-sidebar-right client entry.
 *
 * Mirrors `ui-sidebar-right/src/client/index.ts:230-262`: the right column root,
 * its Session-bound seat with its store/locale/inject face, the two keyed
 * context-menu rows and the keyed tab seats declared as children.
 */
import { defineStore } from '@deepseek-ai/dsh-client-store'

const NS = 'sidebarRight'

const en = { tabs: 'Tabs' }
const zh = { tabs: '标签页' }

interface SlotFace {
  register(options: unknown, component: unknown): unknown
  inject(name: string, callback: () => unknown): unknown
}

interface LocaleFace {
  register(namespace: string, dictionaries: unknown): unknown
  bind(namespace: string): (key: string) => string
}

interface ClientContext {
  slots: SlotFace
  effect(callback: () => unknown, label?: string): unknown
  locale: LocaleFace
}

/** Required services (cordis fiber inject). */
export const inject = ['slots', 'locale', 'layout', 'shortcuts', 'contextMenus']

/** The right column's store handle (official `createSidebarRightStore`). */
function createSidebarRightStore() {
  return defineStore({
    init: () => ({ open: true }),
    actions: {
      setOpen: (draft, open) => {
        draft.open = open
      },
    },
  })
}

/** The right column root. */
function RightbarRoot({ children }: { children: unknown }) {
  return <div>{children}</div>
}

/** One Session's right column body. */
function RightbarSeat({ t }: { t: (key: string) => string }) {
  return <div>{t('tabs')}</div>
}

/** The close icon of the tab context menu. */
function IconCloseOutlineRegular() {
  return <span />
}

/** The tab context-menu content. */
function TabMenuContent() {
  return <div />
}

/** A file tab body. */
function FileTab() {
  return <div />
}

/**
 * Register the right column and its menu rows.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.effect(() => ctx.locale.register(NS, { zh, en }), 'ui-sidebar-right: dictionaries')
  const t = ctx.locale.bind(NS)
  const store = createSidebarRightStore()
  ctx.slots.inject('contextMenu.icon', () => ctx.slots.register({
    name: 'contextMenu.icon',
    key: 'sidebar.close',
  }, IconCloseOutlineRegular))
  ctx.slots.inject('contextMenu.content', () => ctx.slots.register({
    name: 'contextMenu.content',
    key: 'tab',
    children: { 'sidebar.right.tab.menu.item': { kind: 'list', scope: 'session' } },
  }, TabMenuContent))
  ctx.slots.inject('rightbar', function* () {
    yield ctx.slots.register({
      name: 'rightbar',
      children: { 'rightbar.session': { kind: 'single', scope: 'session' } },
      inject: () => ({ hooks: {} }),
    }, RightbarRoot)
    yield ctx.slots.register({
      name: 'rightbar.session',
      locale: NS,
      children: {
        'sidebar.right.pane.tab': { kind: 'keyed', scope: 'session', inject: { hooks: { tabInfo: null } } },
        'sidebar.right.pane.tab.title': { kind: 'keyed', scope: 'session' },
      },
      store,
      inject: (sessionId: string) => ({
        sessionId,
        closeTab: (tabId: string) => undefined,
      }),
    }, RightbarSeat)
  })
  ctx.slots.inject('sidebar.right.pane.tab', () => ctx.slots.register({
    name: 'sidebar.right.pane.tab',
    key: 'file',
    locale: NS,
    label: () => t('tabs'),
  }, FileTab))
}
