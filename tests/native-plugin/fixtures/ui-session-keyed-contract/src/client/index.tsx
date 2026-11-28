function AccessBody({ useSessionAccess, useAccess, usePlans, useConversation }: any) {
  const allowed = useSessionAccess('s1', 'session/prompt')
  const scoped = useAccess('session/prompt')
  const projection = usePlans('plan', value => value.title)
  const member = usePlans('plan', 'title')
  const text = useConversation(value => value.text)
  return <div>{allowed ? 'allowed' : 'denied'}:{scoped ? 'scope-allowed' : 'scope-denied'}:{projection}:{member}:{text}</div>
}
export function apply(ctx: any) {
  ctx.slots.register({ name: 'conversation.approval.detail' }, AccessBody)
}
