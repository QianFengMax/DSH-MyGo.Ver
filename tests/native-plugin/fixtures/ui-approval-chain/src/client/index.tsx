/**
 * Minimal ui-approval client entry: the chain contribution into
 * `conversation.composer` with the routing selector of
 * `ui-approval/src/client/index.ts:100`.
 */

interface ComposerOwner {
  readonly pending: boolean
  readonly mode: string
}

interface SlotFace {
  register(options: unknown, component: unknown): unknown
  inject(name: string, callback: () => unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/** Required service: the slot registry. */
export const inject = ['slots']

/** The approval composer that takes over while a request is pending. */
function ApprovalComposer({ matched }: { matched: string }) {
  return <div>{matched}</div>
}

/**
 * Register the approval composer chain entry.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.inject('conversation.composer', () => ctx.slots.register({
    name: 'conversation.composer',
    // Chain routing: the first non-null selector result elects this entry and
    // becomes its `matched` prop (official ChainSelect).
    select: (owner: ComposerOwner) => (owner.pending ? 'approval' : null),
    priority: 10,
  }, ApprovalComposer))
}
