import { defineStore } from '@deepseek-ai/dsh-client-store'

function Relay({ SessionProvider: Provider, reference, innerReference, renderSlot }: any) {
  return <Provider session={reference} empty={() => <span>empty-area</span>}>
    <div><span>ready-area</span>{renderSlot('conversation.approval.detail', { innerReference })}</div>
  </Provider>
}
function Root(props: any) { return <Relay {...props} reference={props.reference} /> }
function Outer({ sessionId, useConversation, SessionProvider, innerReference, renderSlot, useStore, actions }: any) {
  const text = useConversation(value => value.text)
  const count = useStore(state => state.count)
  return <div><span>outer:{sessionId}:{text}:{count}</span><button onClick={() => actions.increment()}>increment</button>
    <SessionProvider session={innerReference} empty={() => <span>inner-empty</span>}>
      <div>{renderSlot('conversation.input.plan')}</div>
    </SessionProvider>
    <span>after:{useConversation(value => value.text)}</span>
  </div>
}
function Inner({ sessionId, useConversation }: any) {
  return <span>inner:{sessionId}:{useConversation(value => value.text)}</span>
}
function createCounter() { return defineStore({ init: () => ({ count: 0 }), actions: { increment: draft => { draft.count += 1 } } }) }
export function apply(ctx: any) {
  const counter = createCounter()
  ctx.slots.register({ name: 'shell.overlay' }, Root)
  ctx.slots.register({ name: 'conversation.approval.detail', store: counter }, Outer)
  ctx.slots.register({ name: 'conversation.input.plan' }, Inner)
}
