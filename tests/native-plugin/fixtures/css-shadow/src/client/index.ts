import { Shadow } from './Shadow.tsx'

/** Registers the component whose classes paint box shadows. */
export function apply(ctx: { slots: { register(options: { name: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item' }, Shadow)
}
