/**
 * Entry: the official `ctx.contextMenus.register` wiring
 * (`ui-sidebar-right/src/client/index.ts:141`) inside `ctx.effect` cannot be
 * replayed natively, so it must fail the compile instead of being dropped.
 */
import { Main } from './Main.tsx'

interface SlotFace {
  register(options: { name: string; id?: string }, component: unknown): unknown
}

interface ClientContext {
  slots: SlotFace
  effect(callback: () => unknown, label?: string): unknown
  contextMenus: { register(contribution: unknown): unknown }
}

/**
 * Register the menu rows and the panel.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.effect(() => ctx.contextMenus.register({ id: 'sidebar.close', target: 'tab', order: 100 }), 'sidebar: menu actions')
  ctx.slots.register({ name: 'contextMenu.content', key: 'tab', id: 'menu-content' }, Main)
}
