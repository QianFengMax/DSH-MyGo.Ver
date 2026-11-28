/** Owner slot content is ReactNode-valued: not representable in IR v0. */
export function Bad(props: { renderFactorySlot: (name: string, data: unknown) => unknown, t: (key: string) => string }) {
  const body = props.renderFactorySlot('conversation.user.text', { text: 'hi' })
  return <div>{body}</div>
}
