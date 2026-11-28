/** Synthetic plugin entry: one slot registration so the compiler finds the render surface. */
import { Gaps } from './Gaps.tsx'

/** Services the native runtime would bind for this plugin (slots only in the fixture). */
export const inject = ['slots']

/**
 * Register the gap card.
 * @param ctx - client plugin context.
 */
export function apply(ctx: { slots: { register(options: { name: string, id?: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item', id: 'css-gaps' }, Gaps)
}
