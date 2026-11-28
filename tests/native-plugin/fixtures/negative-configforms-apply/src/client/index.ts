/**
 * Entry: the official `ctx.configForms.get` wiring
 * (`ui-settings-models/src/client/index.ts:97`) cannot be replayed natively, so
 * it must fail the compile instead of being dropped from apply().
 */
import { Main } from './Main.tsx'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): unknown
}

interface ClientContext {
  slots: SlotFace
  configForms: { get<T>(namespace: string): T }
}

/**
 * Register the row while its Host configuration is available.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  const form = ctx.configForms.get('session-log-deepseek')
  ctx.slots.register({ name: 'settings.general.item', id: 'config-forms', order: 90 }, Main)
  void form
}
