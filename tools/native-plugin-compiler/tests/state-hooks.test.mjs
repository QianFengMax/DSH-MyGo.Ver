/**
 * useState closed loop on a real official package (`ui-action-cards`,
 * `SettingsRow`): two state hooks are lowered into IR, and the renderer's output
 * changes when those slots change. This is the fixture np-runtime can use to
 * validate hook slots against the Go runtime.
 */
import assert from 'node:assert/strict'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir, readJson } from './helpers.mjs'
import { createCtx, loadPlugin, render, texts } from './reference-renderer.mjs'

const expected = (name) => path.join(fixturesDir, name, 'expected')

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

test('coverage: ui-action-cards lowers two useState slots and records skipped registrations', () => {
  const dir = expected('ui-action-cards')
  const doc = readJson(path.join(dir, 'plugin.ir.json'))
  const hooks = doc.components.comp1.hooks
  assert.deepEqual(hooks.filter((hook) => hook.kind === 'state').map((hook) => hook.init), [false, false])
  assert.equal(hooks.filter((hook) => hook.kind === 'ref').length, 2)
  assert.equal(new Set(hooks.map((hook) => hook.slot)).size, hooks.length)
  assert.deepEqual(doc.slots.map((slot) => slot.name), ['settings.general.item'])

  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.deepEqual(
    coverage.compiled.skippedRegistrations.map((entry) => entry.component).sort(),
    ['ActionCardTail', 'HiddenCardBlock'],
  )
  assert.ok(coverage.compiled.skippedRegistrations.every((entry) => entry.reason.includes('--include-components')))

  const kinds = new Set(Object.values(doc.nodes).map((node) => node.kind))
  for (const kind of ['element', 'text', 'component', 'conditional', 'svgUse']) assert.ok(kinds.has(kind), `missing ${kind}`)

  // Official icon primitives become svgUse artwork, not component refs.
  const icons = Object.values(doc.nodes).filter((node) => node.kind === 'svgUse')
  assert.deepEqual(icons.map((node) => node.icon), ['info-outline-regular'])
  assert.equal(icons[0].props.size, 11)
})

test('render: ui-action-cards SettingsRow state slots drive disabled and the error row', () => {
  const { ir, np } = loadPlugin(expected('ui-action-cards'))
  const hooks = ir.components.comp1.hooks
  const [busySlot, failedSlot] = hooks.filter((hook) => hook.kind === 'state').map((hook) => hook.slot)
  const state = []
  const props = { __hooks: { cardSettings: { status: 'ready', writable: true, value: { enabled: false } } } }
  const ctx = createCtx({ np, props, state, hooks })

  const initial = render(ir, np, ctx, ir.plugin.root)
  const toggle = findNode(initial, (node) => node.kind === 'primitive' && node.ref === 'Switch')
  assert.ok(toggle, 'Switch primitive missing')
  assert.equal(toggle.props.disabled, false)
  assert.equal(toggle.props.checked, false)
  assert.ok(toggle.events.onChange, 'Switch lost its onChange handler')

  // Busy state disables the switch.
  state[busySlot] = true
  const busy = findNode(render(ir, np, ctx, ir.plugin.root), (node) => node.kind === 'primitive' && node.ref === 'Switch')
  assert.equal(busy.props.disabled, true)

  // Failed state renders the alert row.
  state[busySlot] = false
  state[failedSlot] = true
  const failed = render(ir, np, ctx, ir.plugin.root)
  assert.ok(texts(failed).includes('t:settings.error'), 'error row did not render from failed state')
})
