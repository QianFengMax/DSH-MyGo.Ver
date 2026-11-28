/**
 * Minimal chain + factory client entry.
 *
 * Mirrors `ui-conversation/src/client/skeleton/ConversationContent.tsx:29,187-191`
 * (a factory definition body reading a local position, and a chain render with a
 * fallback) and `ui-approval/src/client/index.ts:93-96` (factory registration).
 */

const NS = 'conversation'

interface ChainHostProps {
  readonly sessionId: string
  readonly renderSlotChain: (name: string, owner: Record<string, unknown>, opts?: { fallback?: unknown; overlay?: boolean }) => unknown
  readonly renderFactorySlot: (name: string, input: Record<string, unknown>, opts?: { slots?: Record<string, unknown>; fallback?: unknown }) => unknown
  readonly useFactorySlot: (name: string, fallback?: unknown) => (props: Record<string, unknown>) => unknown
}

interface SlotFace {
  register(options: unknown, component: unknown): unknown
  registerFactory(options: unknown, component: unknown): unknown
  inject(name: string, callback: () => unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/** Required service: the slot registry. */
export const inject = ['slots']

/** The chain's all-decline body (the composer bar). */
function ComposerFallback() {
  return <div />
}

/** A caller-selected local component of the content factory. */
function Accessory() {
  return <span />
}

/** The factory definition body: it reads its `accessory` local position. */
function ConversationContent(props: ChainHostProps) {
  const Accessory = props.useFactorySlot('accessory', AccessoryDefault)
  return (
    <div>
      <Accessory />
    </div>
  )
}

/** The definition's default component for the `accessory` position. */
function AccessoryDefault() {
  return <span />
}

/** A host that dispatches the composer chain and renders the content factory. */
function ChainHost(props: ChainHostProps) {
  return (
    <div>
      {props.renderSlotChain('conversation.composer', { sessionId: props.sessionId }, { fallback: <ComposerFallback />, overlay: true })}
      {props.renderFactorySlot('conversation.content', { sessionId: props.sessionId }, { slots: { accessory: Accessory }, fallback: <ComposerFallback /> })}
    </div>
  )
}

/**
 * Register the host and the content factory definition.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.register({ name: 'conversation.session', id: 'chain-factory-host' }, ChainHost)
  ctx.slots.registerFactory({ name: 'conversation.content', scope: 'session', locale: NS }, ConversationContent)
}
