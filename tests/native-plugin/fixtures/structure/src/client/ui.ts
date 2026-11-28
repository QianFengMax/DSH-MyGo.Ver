/** Registers the surfaces; reached through `apply`, including nested in an inject callback. */
import { Main } from './Main.tsx'
import { SlotRoot, Toast } from './Toast.tsx'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): void
  inject(name: string, callback: () => unknown): void
}

interface ClientContext {
  slots: SlotFace
}

/** Register the settings section and the shell overlay toast. */
export function registerUi(ctx: ClientContext): void {
  ctx.slots.register({ name: 'settings.general.item', id: 'structure-main' }, Main)
  ctx.slots.inject('shell.overlay', function* () {
    yield ctx.slots.register({ name: 'shell.overlay', id: 'structure-toast' }, Toast)
    yield ctx.slots.register({ name: 'shell.overlay', id: 'structure-root' }, SlotRoot)
  })
}
