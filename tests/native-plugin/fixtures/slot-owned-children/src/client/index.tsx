import { defineStore } from '@deepseek-ai/dsh-client-store'

function Parent({ renderSlot }: any) {
  return <div><span>compiled parent</span><div>{renderSlot('shell.owned.child')}</div></div>
}
function Child({ renderSlot, useStore, actions }: any) {
  const count = useStore((state: any) => state.count)
  return <div><span>{'compiled child:'+count}</span><button onClick={() => actions.increment()}>Increment owned child</button><div>{renderSlot('shell.owned.leaf')}</div></div>
}
function Leaf() { return <span>compiled leaf</span> }
function Independent() { return <span>independent extension</span> }

export function apply(ctx: any) {
  const counter = defineStore({ init: () => ({ count: 0 }), actions: { increment: (draft: any) => { draft.count += 1 } } })
  ctx.slots.register({ name: 'shell.overlay', id: 'owned-parent', children: { 'shell.owned.child': { kind: 'single', scope: 'root' } } }, Parent)
  ctx.slots.register({ name: 'shell.owned.child', store: counter, children: { 'shell.owned.leaf': { kind: 'single', scope: 'root' } } }, Child)
  ctx.slots.register({ name: 'shell.owned.leaf' }, Leaf)
  ctx.slots.register({ name: 'shell.owned.independent' }, Independent)
}
