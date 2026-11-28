/**
 * Minimal ui-jobs client entry.
 *
 * Mirrors `ui-jobs/src/client/index.ts:29-70`: the service list, the locale
 * registration/binding, and the two Session-panel registrations with their
 * store, locale and injected business face. The store uses the official
 * `defineStore` declaration (`ui-jobs/src/client/jobs-store.ts:34-45`) and the
 * section reads it through `props.useStore` / writes through `props.actions`.
 */
import { defineStore } from '@deepseek-ai/dsh-client-store'

/** Dictionary namespace owned by this plugin (`ui-jobs/src/client/index.ts:23`). */
const NS = 'job'

/** Copy the section renders. */
const en = { 'list.aria': 'Background jobs' }
const zh = { 'list.aria': '后台任务' }

interface JobsSectionStoreState {
  readonly settledOpen: boolean | null
  readonly cleared: Record<string, true>
}

interface SlotFace {
  register(options: unknown, component: unknown): unknown
  inject(name: string, callback: () => unknown): unknown
}

interface LocaleFace {
  register(namespace: string, dictionaries: unknown): unknown
  bind(namespace: string): (key: string, params?: Record<string, unknown>) => string
}

interface ClientContext {
  slots: SlotFace
  effect(callback: () => unknown, label?: string): unknown
  locale: LocaleFace
  jobs: { state: unknown }
}

interface JobsSectionProps {
  readonly useStore: (selector: (state: JobsSectionStoreState) => boolean) => boolean
  readonly actions: { settledOpened(open: boolean): void }
  readonly t: (key: string) => string
}

/** Required services: the job rosters and kill, the slot registry, and dictionaries. */
export const inject = ['jobs', 'slots', 'locale']

/** The jobs section store handle (official `createJobsSectionStore`, ui-jobs/src/client/jobs-store.ts:34-45). */
function createJobsSectionStore() {
  return defineStore({
    init: () => ({ cleared: {}, settledOpen: null }),
    actions: {
      settledOpened: (draft, open) => {
        draft.settledOpen = open
      },
    },
  })
}

/** The Session panel section body, reading the store seat. */
function JobsSection({ useStore, actions, t }: JobsSectionProps) {
  const settled = useStore((state) => state.settledOpen === true)
  return <div onClick={() => { actions.settledOpened(!settled) }}>{t('list.aria')}</div>
}

/** The running-jobs dot on the panel toggle. */
function JobsRunningIndicator() {
  return <span />
}

/**
 * Register the dictionaries, the Session panel section and its running dot.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.effect(() => ctx.locale.register(NS, { zh, en }), 'ui-jobs: dictionaries')
  const t = ctx.locale.bind(NS)
  ctx.slots.inject(
    'conversation.session.panel.section',
    () => ctx.slots.register({
      name: 'conversation.session.panel.section',
      id: 'background-jobs',
      // After change requests (100) and subagents (200).
      order: 300,
      label: () => t('list.aria'),
      locale: NS,
      store: createJobsSectionStore(),
      inject: () => ({
        hooks: { jobs: ctx.jobs.state },
        observe: () => null,
      }),
    }, JobsSection),
  )
  ctx.slots.inject('conversation.session.panel.indicator', () => ctx.slots.register({
    name: 'conversation.session.panel.indicator',
    id: 'background-jobs.running',
    // Below an attention mark, which paints above running dots.
    order: 20,
    locale: NS,
    inject: () => ({ hooks: { jobs: ctx.jobs.state } }),
  }, JobsRunningIndicator))
}
