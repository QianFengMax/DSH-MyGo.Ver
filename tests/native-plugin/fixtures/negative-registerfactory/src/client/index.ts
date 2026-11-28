/**
 * Entry: one real registration (so the render surface exists) plus a factory
 * definition that carries an option outside the official SlotFactoryDef
 * (`ui-slots/src/index.ts:733-760`). The native factory seat records
 * name/scope/locale/slots, so an unknown option must fail instead of being
 * silently dropped.
 */
import { Main } from './Main.tsx'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): unknown
  registerFactory(options: Record<string, unknown>, component: unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/**
 * Register the panel and an invalid factory definition.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.register({ name: 'settings.general.item', id: 'factory-demo' }, Main)
  ctx.slots.registerFactory({ name: 'workspace.toast.content', bogus: true }, Main)
}
