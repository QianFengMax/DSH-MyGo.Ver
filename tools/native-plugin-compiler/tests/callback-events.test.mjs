/**
 * Callback props 鈫?node events (lead/np-runtime contract).
 *
 * Official primitives expose some callbacks as props; the IR represents them as
 * node events so the Go renderer can dispatch them. This suite pins:
 *  - the mapping table (SettingsValueField.onEdit 鈫?onChange, SettingsForm.onSave
 *    鈫?onClick, onDiscard 鈫?onDiscard, Toast.onDone 鈫?onDone),
 *  - that the generated `(ctx, eventName, event)` call form still sees `ev.value`,
 *  - that unmapped callback props stay deferred in coverage (never silently lost).
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir, readJson } from './helpers.mjs'
import { createCtx, loadPlugin, render } from './reference-renderer.mjs'

const expected = (name) => path.join(fixturesDir, name, 'expected')

function componentNodes(ir, ref) {
  return Object.entries(ir.nodes).filter(([, node]) => node.kind === 'component' && node.ref === ref)
}

test('callback props: SettingsValueField.onEdit becomes events.onChange with ev.value', () => {
  const dir = expected('ui-settings-shell')
  const { ir, np } = loadPlugin(dir)
  const fields = componentNodes(ir, 'SettingsValueField')
  assert.equal(fields.length, 2)
  for (const [, node] of fields) assert.ok(node.events?.onChange, 'SettingsValueField lost its edit handler')

  const ctx = createCtx({ np, props: {}, state: [] })
  np[fields[0][1].events.onChange](ctx, 'onChange', { type: 'change', value: '1500' })
  assert.deepEqual(ctx._logQueue, ['hostCall:props.edit:["timeoutMs","1500"]'])
})

test('callback props: SettingsForm save/discard and Toast done become node events', () => {
  const shell = loadPlugin(expected('ui-settings-shell'))
  const form = componentNodes(shell.ir, 'SettingsForm')[0][1]
  assert.deepEqual(Object.keys(form.events).sort(), ['onClick', 'onDiscard'])
  const ctx = createCtx({ np: shell.np, props: {}, state: [] })
  shell.np[form.events.onClick](ctx, 'onClick', { type: 'click' })
  shell.np[form.events.onDiscard](ctx, 'onDiscard', { type: 'discard' })
  assert.deepEqual(ctx._logQueue, ['hostCall:props.save:[]', 'hostCall:props.discard:[]'])

  const log = loadPlugin(expected('ui-settings-session-log'))
  const toast = componentNodes(log.ir, 'Toast')[0][1]
  assert.deepEqual(Object.keys(toast.events), ['onDone'])
  const logCtx = createCtx({ np: log.np, props: {}, state: [] })
  log.np[toast.events.onDone](logCtx, 'onDone', { type: 'done' })
  assert.deepEqual(logCtx._logQueue, ['hostCall:props.dismiss:[]'])
})

test('callback props: unmapped callbacks stay deferred and are never silently used', () => {
  const coverage = readJson(path.join(expected('ui-settings-shell'), 'coverage.json'))
  const names = coverage.deferred.callbackProps.map((entry) => entry.name)
  assert.ok(names.includes('onReset'), `onReset should stay deferred, got ${names.join(',')}`)
  assert.ok(!names.includes('onSave'), 'onSave is mapped to onClick and must not be deferred')
  assert.ok(!names.includes('onEdit'), 'onEdit is mapped to onChange and must not be deferred')

  const ir = readJson(path.join(expected('ui-settings-shell'), 'plugin.ir.json'))
  const form = componentNodes(ir, 'SettingsForm')[0][1]
  assert.ok(form.events.onClick, 'SettingsForm lost its save handler')
  // No props value carries a function: IR props stay JSON.
  for (const node of Object.values(ir.nodes)) {
    for (const value of Object.values(node.props ?? {})) {
      assert.notEqual(typeof value, 'function')
    }
  }
})

test('callback props: rendered shell card carries the events for the renderer', () => {
  const { ir, np } = loadPlugin(expected('ui-settings-shell'))
  const ctx = createCtx({
    np,
    props: { view: 'form', __hooks: { shellCard: { writable: true, timeoutMs: { value: '1000' }, maxOutputBytes: { value: '2048' } } } },
    state: [],
  })
  const tree = render(ir, np, ctx, ir.plugin.root)
  const stack = [tree]
  let form
  while (stack.length > 0) {
    const node = stack.pop()
    if (node?.kind === 'primitive' && node.ref === 'SettingsForm') form = node
    if (Array.isArray(node?.children)) stack.push(...node.children)
  }
  assert.ok(form, 'SettingsForm missing from the rendered tree')
  assert.deepEqual(Object.keys(form.events).sort(), ['onClick', 'onDiscard'])
})
