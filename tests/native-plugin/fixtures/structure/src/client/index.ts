/** Entry: registrations live behind a local helper and a generator inject callback. */
import { Main } from './Main.tsx'
import { Toast } from './Toast.tsx'
import { registerUi } from './ui.ts'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): void
  inject(name: string, callback: () => unknown): void
}

interface ClientContext {
  slots: SlotFace
}

/** Register both surfaces through the helper so static scanning has to follow it. */
export function apply(ctx: ClientContext): void {
  registerUi(ctx)
}
