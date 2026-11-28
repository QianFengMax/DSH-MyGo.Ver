/**
 * One registration per domain the native host used to refuse: main, workspace
 * and deliverables (the other two, rightbar and contextMenu, are covered by the
 * ui-sidebar-right fixture).
 */

interface SlotFace {
  register(options: unknown, component: unknown): unknown
  inject(name: string, callback: () => unknown): unknown
}

interface ClientContext {
  slots: SlotFace
}

/** Required service: the slot registry. */
export const inject = ['slots']

/** The central panel, dispatched by sidebar entry id. */
function MainPanel() {
  return <div />
}

/** The Conversation shell inside the central panel. */
function ConversationShell() {
  return <div />
}

/** One workspace notice, dispatched by its notice kind. */
function WorkspaceToast() {
  return <div />
}

/** The directory flow of the workspace picker. */
function DirectoryFlow() {
  return <div />
}

/** One file action of a delivery card or a review tab. */
function OpenInApp() {
  return <div />
}

/**
 * Register the workspace-side surfaces.
 * @param ctx - client root context.
 */
export function apply(ctx: ClientContext): void {
  ctx.slots.inject('main', () => ctx.slots.register({
    name: 'main',
    key: 'conversation',
    priority: 0,
  }, MainPanel))
  ctx.slots.inject('main.conversation', () => ctx.slots.register({
    name: 'main.conversation',
    id: 'conversation',
  }, ConversationShell))
  ctx.slots.inject('workspace.toast', () => ctx.slots.register({
    name: 'workspace.toast',
    key: 'saved',
  }, WorkspaceToast))
  ctx.slots.inject('workspace.picker.directoryFlow', () => ctx.slots.register({
    name: 'workspace.picker.directoryFlow',
  }, DirectoryFlow))
  ctx.slots.inject('deliverables.file.actions', () => ctx.slots.register({
    name: 'deliverables.file.actions',
    id: 'open-in-app',
    order: 10,
  }, OpenInApp))
  ctx.slots.inject('deliverables.review.file.actions', () => ctx.slots.register({
    name: 'deliverables.review.file.actions',
    id: 'open-in-app.review',
    order: 10,
  }, OpenInApp))
}
