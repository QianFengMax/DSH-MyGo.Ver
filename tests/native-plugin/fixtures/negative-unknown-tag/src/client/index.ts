import { Bad } from './Bad.tsx'

/** Registers the bad component so the compiler must compile it. */
export function apply(ctx: { slots: { register(options: { name: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item' }, Bad)
}
