/** Entry: registers the store-seat component so the compile reaches it. */
import { StoreRow } from './Bad.tsx'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/**
 * Register the row.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.register({ name: 'conversation.session.panel.section', id: 'store-row' }, StoreRow)
}
