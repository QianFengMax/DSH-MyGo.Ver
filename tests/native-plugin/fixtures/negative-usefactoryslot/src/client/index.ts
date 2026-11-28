/** Entry: registers the factory host so the compile reaches the factory slot read. */
import { FactoryHost } from './Bad.tsx'

interface SlotFace {
  register(options: { name: string }, component: unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/**
 * Register the factory host.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.register({ name: 'conversation.session' }, FactoryHost)
}
