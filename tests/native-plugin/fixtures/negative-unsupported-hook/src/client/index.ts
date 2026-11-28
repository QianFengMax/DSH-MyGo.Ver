import { Bad } from './Bad.tsx'

/** Registers the component that calls a hook outside the supported set. */
export function apply(ctx: { slots: { register(options: { name: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item' }, Bad)
}
