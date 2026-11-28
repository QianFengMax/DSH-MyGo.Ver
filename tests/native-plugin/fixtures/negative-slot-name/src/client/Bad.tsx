/** A slot name must be a static string: the runtime looks content up by name. */
export function Bad(props: { renderSlot: (name: string, data: unknown) => unknown, slotName: string, t: (key: string) => string }) {
  return <div>{props.renderSlot(props.slotName, {})}</div>
}
