import { Gradient } from './Gradient.tsx'

/** Registers the component whose classes paint linear gradients. */
export function apply(ctx: { slots: { register(options: { name: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item' }, Gradient)
}
