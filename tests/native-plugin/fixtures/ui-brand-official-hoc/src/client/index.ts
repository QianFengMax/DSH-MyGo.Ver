/**
 * Minimal ui-brand-official client entry.
 *
 * Mirrors `ui-brand-official/src/client/index.ts:10-25`: the `inject` service
 * list, the `ctx.slots.inject` wrapper around every registration, and the
 * generator form for the two brand seats.
 */
import { PixelFrame } from './PixelFrame.tsx'
import { OfficialBrandMark, OfficialBrandName } from './Brand.tsx'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): unknown
  inject(name: string, callback: () => unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/** Required service: the UI slot registry (official ui-brand-official/src/client/index.ts:10). */
export const inject = ['slots']

/**
 * Fill the sidebar brand seats and frame the blank home with the hero layer.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.inject('conversation.hero.frame', () => ctx.slots.register({
    name: 'conversation.hero.frame',
    id: 'pixel-whale',
  }, PixelFrame))
  ctx.slots.inject('sidebar.brand.mark', () =>
    ctx.slots.inject('sidebar.brand.name', function* () {
      yield ctx.slots.register({ name: 'sidebar.brand.mark' }, OfficialBrandMark)
      yield ctx.slots.register({ name: 'sidebar.brand.name' }, OfficialBrandName)
    }))
}
