/** Negative fixture: the official store seat in a component has no native binding yet. */

export interface StoreRowProps {
  /** Official `PropsStore.useStore` (packages/client/store/src/contract.ts:134-135). */
  readonly useStore: (selector: (state: { open: boolean }) => boolean) => boolean
}

/**
 * Read the store seat from a component whose registration declares no store.
 * Must fail the compile: the runtime only adds the props.useStore seat to a
 * component registered with `store:`.
 * @param props - the store seat.
 * @returns the folded state.
 */
export function StoreRow(props: StoreRowProps) {
  const open = props.useStore((state) => state.open)
  return <div>{open ? 'open' : 'closed'}</div>
}
