/**
 * Minimal ui-action-cards client entry.
 *
 * Mirrors `ui-action-cards/src/client/mount.ts:31-62`: the service list, the
 * locale namespace, the turn-tail list entry with its remote-backed inject face,
 * the markdown-fence hoc layer keyed by a module constant, and the settings row.
 */

const ACTION_CARD_FENCE = 'action-card'
const ACTION_CARDS_NS = 'actionCards'

const en = { act: 'Act', settings: 'Action cards' }
const zh = { act: '执行', settings: '操作卡片' }

interface TurnTailInjected {
  readonly sessionId: string
  readonly act: (cardId: string, verb: string) => Promise<unknown>
}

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
  remote: {
    actionCards: {
      act(sessionId: string, cardId: string, verb: string): Promise<{ ok: boolean; value?: unknown }>
    }
  }
}

/** Required services (cordis fiber inject). */
export const inject = ['slots', 'locale', 'remote', 'remote.actionCards', 'configForms']

/** Completed-answer tail that offers the cards. */
function ActionCardTail({ t }: { t: (key: string) => string }) {
  return <div>{t('act')}</div>
}

/** The block that hides the answer content offering cards. */
function HiddenCardBlock() {
  return <div />
}

/** The General settings switch. */
function SettingsRow({ t }: { t: (key: string) => string }) {
  return <div>{t('settings')}</div>
}

/**
 * Register the card surfaces for the plugin lifetime.
 * @param ctx - client plugin context.
 */
export function apply(ctx: ClientContext): void {
  ctx.effect(() => ctx.locale.register(ACTION_CARDS_NS, { zh, en }), 'action-cards: locale')
  ctx.slots.inject('conversation.chat.turnTail', () => ctx.slots.register({
    name: 'conversation.chat.turnTail',
    id: '@deepseek-ai/dsh-client-ui-action-cards',
    locale: ACTION_CARDS_NS,
    inject: (sessionId: string): TurnTailInjected => ({
      sessionId,
      act: async (cardId, verb) => {
        const result = await ctx.remote.actionCards.act(sessionId, cardId, verb)
        return result.ok ? result.value : undefined
      },
    }),
  }, ActionCardTail))
  ctx.slots.inject('conversation.chat.markdown.fence', () => ctx.slots.register(
    { name: 'conversation.chat.markdown.fence', key: ACTION_CARD_FENCE, id: '@deepseek-ai/dsh-client-ui-action-cards/block' },
    HiddenCardBlock,
  ))
  ctx.slots.inject('settings.general.item', () => ctx.slots.register({
    name: 'settings.general.item',
    id: 'action-cards',
    order: 40,
    locale: ACTION_CARDS_NS,
  }, SettingsRow))
}
