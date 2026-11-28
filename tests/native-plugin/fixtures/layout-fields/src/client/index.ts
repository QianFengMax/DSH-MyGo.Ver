/** Layout-field fixture: position, breakpoints, viewport lengths, contents and fragments. */
import { Main } from './Main.tsx'

interface SlotFace {
  register(options: { name: string }, component: unknown): void
}

interface ClientContext {
  slots: SlotFace
}

export function apply(ctx: ClientContext): void {
  ctx.slots.register({ name: 'layout.demo' }, Main)
}
