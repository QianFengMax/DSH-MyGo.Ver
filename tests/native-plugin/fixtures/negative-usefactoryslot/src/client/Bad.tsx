/** Negative fixture: a factory-local default outside a factory definition body. */

export interface FactoryHostProps {
  /** Official `useFactorySlot` (ui-slots/src/index.ts:508-512). */
  readonly useFactorySlot: (name: string, fallback: unknown) => (props: Record<string, unknown>) => unknown
}

/** A default component a factory definition would use. */
function FallbackBody() {
  return <div />
}

/**
 * Read a factory local position with a default component while the component is
 * a plain slot registration (not a registerFactory definition). Must fail: the
 * default belongs to the factory definition's DefaultLocals table.
 * @param props - the factory component seat.
 * @returns the selected component.
 */
export function FactoryHost(props: FactoryHostProps) {
  const Body = props.useFactorySlot('body', FallbackBody)
  return <Body />
}
