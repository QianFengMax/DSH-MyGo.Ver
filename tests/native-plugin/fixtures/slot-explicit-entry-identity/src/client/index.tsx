import { defineStore } from '@deepseek-ai/dsh-client-store'
function SharedRow({ useStore, actions }: any) {
  const label = useStore((state: any) => state.label)
  const count = useStore((state: any) => state.count)
  return <div><span>{label+':'+count}</span><button onClick={() => actions.increment()}>{'Increment '+label}</button></div>
}
function Host({ renderSlot }: any) { return <div>{renderSlot('shell.overlay')}</div> }
export function apply(ctx: any) {
  const left = defineStore({ init: () => ({label:'left', count:0}), actions: { increment: (draft: any) => { draft.count += 1 } } })
  const right = defineStore({ init: () => ({label:'right', count:0}), actions: { increment: (draft: any) => { draft.count += 1 } } })
  ctx.slots.register({name:'shell.overlay', id:'left', store:left}, SharedRow)
  ctx.slots.register({name:'shell.overlay', id:'right', store:right}, SharedRow)
  ctx.slots.register({name:'shell.identity.host'}, Host)
}
