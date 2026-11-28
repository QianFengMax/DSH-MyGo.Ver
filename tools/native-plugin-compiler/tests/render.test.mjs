/**
 * End-to-end semantic check: load the generated `logic.js` in a VM (the way
 * goja would) and render the IR with the reference renderer. This catches
 * broken expression/handler/list lowering that a byte-golden cannot.
 */
import assert from 'node:assert/strict'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir } from './helpers.mjs'
import { createCtx, loadPlugin, render, runHandler, texts } from './reference-renderer.mjs'

const expected = (name) => path.join(fixturesDir, name, 'expected')

test('render: ir-features renders form, list, svg and toggles state', () => {
  const { ir, np } = loadPlugin(expected('ir-features'))
  const hooks = ir.components.comp1.hooks
  const [countSlot, openSlot] = hooks.filter((hook) => hook.kind === 'state').map((hook) => hook.slot)
  const state = []
  const log = []
  const ctx = createCtx({ np, props: { view: 'form' }, state, hooks, log })

  const tree = render(ir, np, ctx, ir.plugin.root)
  assert.equal(tree.kind, 'element')
  assert.equal(tree.tag, 'div')

  const label = texts(tree)
  assert.ok(label.includes('t:title'), `missing title text: ${label.join('|')}`)
  assert.ok(!label.includes('t:detail'), 'detail must start hidden (open=false)')

  // List expression + item scope.
  const list = JSON.stringify(tree)
  assert.ok(list.includes('alpha0'), `list item 0 missing: ${list.slice(0, 400)}`)
  assert.ok(list.includes('beta1'), 'list item 1 missing')

  // svgUse node survives.
  assert.ok(list.includes('chevron-down'), 'svgUse icon missing')

  // Click handler: open flips and count increments.
  const button = findNode(tree, (node) => node.kind === 'primitive' && node.ref === 'Button')
  assert.ok(button, 'Button primitive missing')
  assert.ok(button.events.onClick, 'Button lost its click handler')
  runHandler(np, ctx, button.events.onClick, { type: 'click' })
  assert.equal(state[openSlot], true, 'open state did not flip')
  assert.equal(state[countSlot], 1, 'count state did not increment')

  const after = render(ir, np, ctx, ir.plugin.root)
  assert.ok(texts(after).includes('t:detail'), 'detail did not appear after the click')

  // Effect handler runs its body through ctx.setState.
  const effect = Object.values(ir.components)
    .flatMap((component) => component.hooks)
    .find((hook) => hook.kind === 'effect')
  assert.ok(effect?.run, 'no effect hook with a run handler')
  const fresh = []
  const freshCtx = createCtx({ np, props: { view: 'form' }, state: fresh, hooks })
  render(ir, np, freshCtx, ir.plugin.root)
  runHandler(np, freshCtx, effect.run, {})
  assert.equal(fresh[0], 1, 'effect body did not set state')
})

test('render: ir-features summary branch returns text', () => {
  const { ir, np } = loadPlugin(expected('ir-features'))
  const ctx = createCtx({ np, props: { view: 'summary' }, hooks: ir.components.comp1.hooks })
  const tree = render(ir, np, ctx, ir.plugin.root)
  assert.deepEqual(texts(tree), ['t:empty'])
})

test('render: shell card renders a SettingsForm with two fields and translated labels', () => {
  const { ir, np } = loadPlugin(expected('ui-settings-shell'))
  const ctx = createCtx({
    np,
    props: { view: 'form', __hooks: { shellCard: { writable: true, timeoutMs: { value: '1000' }, maxOutputBytes: { value: '2048' } } } },
    state: [],
  })
  const tree = render(ir, np, ctx, ir.plugin.root)
  const form = findNode(tree, (node) => node.kind === 'primitive' && node.ref === 'SettingsForm')
  assert.ok(form, 'SettingsForm primitive missing')
  assert.equal(form.props.labels.unavailable, 't:unavailable')
  assert.equal(form.props.labels.save, 't:save')
  const fields = form.children ?? []
  assert.equal(form.children.length, 2)
  assert.equal(fields.length, 2, `expected two SettingsValueField children, got ${fields.length}`)
  assert.equal(fields[0].props.id, 'plugin-config-shell-timeout')
  assert.equal(fields[0].props.numeric, true)
  assert.equal(fields[0].props.value, '1000')
  assert.equal(fields[0].props.label, 't:timeoutMs')
})

test('render: session-log toast shows only when a notice exists', () => {
  const { ir, np } = loadPlugin(expected('ui-settings-session-log'))
  const toastSlot = ir.slots.find((slot) => slot.name === 'shell.overlay')
  const component = ir.components[toastSlot.component]

  const hidden = createCtx({ np, props: { __hooks: { mutation: { notice: null } } }, state: [] })
  const hiddenTree = render(ir, np, hidden, component.render)
  assert.equal(texts(hiddenTree).filter(Boolean).length, 0, 'toast must render nothing without a notice')

  const shown = createCtx({ np, props: { __hooks: { mutation: { notice: 'saved', sequence: 3 } } }, state: [] })
  const shownTree = render(ir, np, shown, component.render)
  const toast = findNode(shownTree, (node) => node.kind === 'primitive' && node.ref === 'Toast')
  assert.ok(toast, 'Toast primitive missing')
  assert.equal(toast.props.text, 't:saved')
  assert.deepEqual(toast.props.tone, 'success')
})

function findNode(tree, predicate) {
  if (tree === undefined || tree === null) return undefined
  if (Array.isArray(tree)) {
    for (const child of tree) {
      const found = findNode(child, predicate)
      if (found !== undefined) return found
    }
    return undefined
  }
  if (predicate(tree)) return tree
  return findNode(tree.children, predicate)
}




