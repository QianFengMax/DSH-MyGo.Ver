/** Entry: registers the chain host so the compile reaches the render call. */
import { ChainHost } from './Bad.tsx'

interface SlotFace {
  register(options: { name: string }, component: unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/**
 * Register the chain host.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.register({ name: 'conversation.session' }, ChainHost)
}
