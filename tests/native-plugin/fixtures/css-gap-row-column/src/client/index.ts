import { GapRowColumn } from './GapRowColumn.tsx'

/** Registers the component whose classes set separate row and column gaps. */
export function apply(ctx: { slots: { register(options: { name: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item' }, GapRowColumn)
}
