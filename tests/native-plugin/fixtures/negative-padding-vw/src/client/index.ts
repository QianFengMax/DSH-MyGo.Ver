import { Bad } from './Bad.tsx'

/** Registers the component whose stylesheet uses an unsupported property. */
export function apply(ctx: { slots: { register(options: { name: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item' }, Bad)
}
