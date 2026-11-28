import { Main } from './Main.tsx'

interface SlotFace {
  register(options: { name: string }, component: unknown): void
}

export function apply(ctx: { slots: SlotFace }): void {
  ctx.slots.register({ name: 'node.props.demo' }, Main)
}
