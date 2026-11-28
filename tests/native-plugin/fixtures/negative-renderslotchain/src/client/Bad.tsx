/** Negative fixture: the render-position chain call has no IR form yet. */

export interface ChainHostProps {
  /** Official `PropsRenderSlots.renderSlotChain` (ui-slots/src/index.ts:409-434). */
  readonly renderSlotChain: (name: string, owner: { pending: boolean }) => unknown
}

/**
 * Render the composer chain through a local binding. Must fail the compile: the
 * chain call only lowers in a direct render position (the ReactNode value has no
 * IR form as a component-local), and a hostCall would silently render nothing.
 * @param props - the chain render share.
 * @returns the elected composer.
 */
export function ChainHost(props: ChainHostProps) {
  const composer = props.renderSlotChain('conversation.composer', { pending: true })
  return <div>{composer}</div>
}
