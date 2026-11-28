/**
 * Minimal ui-settings-models client entry.
 *
 * Mirrors the declaration-side of `ui-settings-models/src/client/index.ts:72-160`:
 * the settings section (with its child-seat declaration), the onboarding seat,
 * the keyed provider card and the list footer.
 */

/** Dictionary namespace owned by this plugin. */
const NS = 'settings.models'

/** Copy the section renders. */
const en = { section: 'Models', onboarding: 'Choose a model', footer: 'Model settings' }
const zh = { section: '模型', onboarding: '选择模型', footer: '模型设置' }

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

/** Required services (`ui-settings-models/src/client/index.ts:72`). */
export const inject = ['slots', 'locale']

/** The settings page body. */
function ModelsSection({ t }: { t: (key: string) => string }) {
  return <section>{t('section')}</section>
}

/** The onboarding page body. */
function ModelsOnboarding() {
  return <div />
}

/** One provider card, dispatched by its provider id. */
function ProviderCard() {
  return <div />
}

/** The card list footer. */
function ModelsFooter({ t }: { t: (key: string) => string }) {
  return <p>{t('footer')}</p>
}

/**
 * Register the models settings surfaces.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.effect(() => ctx.locale.register(NS, { zh, en }), 'ui-settings-models: dictionaries')
  const t = ctx.locale.bind(NS)
  ctx.slots.inject('settings.section', function* () {
    yield ctx.slots.register({
      name: 'settings.section',
      id: 'models',
      order: 20,
      label: () => t('section'),
      locale: NS,
      // Declaring the child seats authorizes this entry to render them and
      // fixes their runtime spec (official ChildrenDecl).
      children: {
        'settings.models.provider-card': { kind: 'keyed', scope: 'root' },
        'settings.models.footer': { kind: 'list', scope: 'root' },
      },
    }, ModelsSection)
    yield ctx.slots.register({
      name: 'settings.onboarding',
      id: 'models.onboarding',
      order: 10,
      locale: NS,
    }, ModelsOnboarding)
    yield ctx.slots.register({
      name: 'settings.models.provider-card',
      key: 'deepseek',
      id: 'models.deepseek',
      priority: 0,
    }, ProviderCard)
    yield ctx.slots.register({
      name: 'settings.models.footer',
      id: 'models.footer',
      order: 90,
      locale: NS,
    }, ModelsFooter)
  })
}
