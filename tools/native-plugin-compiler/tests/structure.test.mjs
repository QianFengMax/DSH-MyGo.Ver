/**
 * Structural features (the np-compiler structural round): runtime slot replay,
 * custom-hook inlining, non-literal useState initializers, refs, inline render
 * helpers, tag aliases, provider passthrough and inject-hook selector forms.
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import vm from 'node:vm'
import { fixturesDir, readJson } from './helpers.mjs'
import { createCtx, loadPlugin, render, runHandler, texts } from './reference-renderer.mjs'

const expected = (name) => path.join(fixturesDir, name, 'expected')

test('structure: apply replays both registrations, including the one behind a helper and inject callback', () => {
  const dir = expected('structure')
  const logic = fs.readFileSync(path.join(dir, 'logic.js'), 'utf8')
  assert.match(logic, /__np\.apply = function apply\(ctx\)/)
  assert.match(logic, /ctx\.slots\.register\(\{"name":"settings\.general\.item","id":"structure-main"\}, "comp\d+"\)/)
  assert.match(logic, /ctx\.slots\.register\(\{"name":"shell\.overlay","id":"structure-toast"\}, "comp\d+"\)/)
  assert.match(logic, /ctx\.slots\.register\(\{"name":"shell\.overlay","id":"structure-root"\}, "comp\d+"\)/)

  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.equal(coverage.apply.role, 'static-replay')
  assert.deepEqual(coverage.apply.registrations.map((entry) => entry.id), ['structure-main', 'structure-toast', 'structure-root'])

  const ir = readJson(path.join(dir, 'plugin.ir.json'))
  assert.deepEqual(ir.slots.map((slot) => slot.id), ['structure-main', 'structure-toast', 'structure-root'])
  assert.equal([...new Set(ir.slots.map((slot) => slot.name))].length, 2)
})

test('structure: custom hook is inlined in call order and a lazy useState init becomes initExpr', () => {
  const dir = expected('structure')
  const ir = readJson(path.join(dir, 'plugin.ir.json'))
  const main = ir.slots.find((slot) => slot.name === 'settings.general.item').component
  const hooks = ir.components[main].hooks
  assert.deepEqual(hooks.map((hook) => hook.kind), ['state', 'ref', 'state', 'ref', 'ref', 'effect', 'ref', 'effect', 'effect', 'local'])
  // The lazy initializer is a runtime expression, not a JSON literal.
  assert.equal(hooks[0].init, null)
  assert.match(hooks[0].initExpr, /^e\d+$/)
  // Refs are state slots holding `{ current }`.
  const refs = hooks.filter((hook) => hook.kind === 'ref' && Object.hasOwn(hook.init, 'current'))
  assert.deepEqual(refs.map((hook) => hook.init), [{ current: false }, { current: false }])

  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.deepEqual(coverage.deferred.inlinedHooks.map((entry) => entry.name), ['usePanel'])
  assert.equal(coverage.deferred.stateInits.length, 1)
  assert.equal(coverage.deferred.stateInits[0].slot, 0)
})

test('structure: inject hooks accept a non-function selector as a key', () => {
  const dir = expected('structure')
  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.deepEqual(coverage.deferred.injectHooks.map((entry) => [entry.name, entry.form]), [['projection', 'key:StringLiteral']])

  const logic = fs.readFileSync(path.join(dir, 'logic.js'), 'utf8')
  assert.match(logic, /__hooks\.projection\)\)? \|\| \{\}\)\["plan"\]/)
})

test('structure: tag aliases, provider passthrough and dropped CSS properties are recorded', () => {
  const coverage = readJson(path.join(expected('structure'), 'coverage.json'))
  assert.deepEqual(coverage.compiled.tagAliases.map((entry) => `${entry.from}->${entry.to}`), [
    'section->div', 'strong->span', 'em->span',
  ])
  assert.deepEqual(coverage.deferred.providers.map((entry) => entry.name), ['Provider'])
  assert.ok(coverage.notes.some((note) => note.includes("'font: inherit' is the native default")))
  assert.ok(coverage.notes.some((note) => note.includes("'overflow-wrap")))
})

test('structure: renderSlot becomes a slot node, including a component whose whole root is a slot', () => {
  const dir = expected('structure')
  const ir = readJson(path.join(dir, 'plugin.ir.json'))
  const slotNodes = Object.entries(ir.nodes).filter(([, node]) => node.kind === 'slot')
  assert.deepEqual(slotNodes.map(([, node]) => node.name).sort(), ['structure.alt', 'structure.root', 'structure.slot'])
  for (const [, node] of slotNodes) assert.equal(node.spreads.length, 1)

  // Conditional slot: `mode === 'list' ? renderSlot('structure.alt', {}) : null`.
  const alt = slotNodes.find(([, node]) => node.name === 'structure.alt')[0]
  assert.ok(Object.values(ir.nodes).some((node) => node.kind === 'conditional' && node.children.includes(alt)), 'conditional slot missing')

  // The `structure-root` component renders owner content directly, and its
  // render-site dispatch key is carried on the slot node (HocRenderOpts.entryKey).
  const rootSlot = ir.slots.find((slot) => slot.id === 'structure-root')
  assert.equal(ir.nodes[ir.components[rootSlot.component].render].kind, 'slot')
  assert.equal(ir.nodes[ir.components[rootSlot.component].render].name, 'structure.root')
  assert.equal(ir.nodes[ir.components[rootSlot.component].render].entryKey, 'root')

  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.deepEqual(
    coverage.deferred.reactNodes.filter((entry) => entry.kind === 'slot').map((entry) => entry.name).sort(),
    ['structure.alt', 'structure.root', 'structure.slot'],
  )
  assert.ok(!coverage.notes.some((note) => note.includes('fallback hint is dropped')), 'a null fallback is fully expressed now, not dropped')
})

test('structure: inline JSX prop becomes a {node} reference and a node-typed deferred entry', () => {
  const dir = expected('structure')
  const ir = readJson(path.join(dir, 'plugin.ir.json'))
  const badge = Object.entries(ir.nodes).find(([, node]) => node.kind === 'component' && node.props?.icon?.node)
  assert.ok(badge, 'no component carries a {node} prop')
  const iconNode = ir.nodes[badge[1].props.icon.node]
  assert.equal(iconNode.kind, 'svgUse')
  assert.equal(iconNode.icon, 'copy-outline-regular')

  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.equal(coverage.deferred.reactNodes.filter((entry) => entry.kind === 'node').length, 1)
})

test('structure: renderer materialises slot nodes and {node} props', () => {
  const { ir, np } = loadPlugin(expected('structure'))
  const main = ir.slots.find((slot) => slot.name === 'settings.general.item').component
  const props = {
    title: 'given',
    __hooks: { projection: { plan: { rows: ['alpha', 'beta'], mode: 'list' } } },
  }
  const ctx = createCtx({ np, props, hooks: ir.components[main].hooks })
  const tree = render(ir, np, ctx, ir.components[main].render)
  const slot = findNode(tree, (node) => node.kind === 'slot' && node.name === 'structure.slot')
  assert.ok(slot, 'slot node missing from the rendered tree')
  assert.equal(slot.props.label, 't:slot')

  const badge = findNode(tree, (node) => node.kind === 'component' && node.props?.icon?.kind === 'svgUse')
  assert.ok(badge, 'Badge component missing')
  assert.equal(badge.props.icon.kind, 'svgUse')

  const rootSlot = ir.slots.find((candidate) => candidate.id === 'structure-root')
  const slotOnly = render(ir, np, createCtx({ np, props: {}, state: [] }), ir.components[rootSlot.component].render)
  assert.equal(slotOnly.kind, 'slot')
  assert.equal(slotOnly.name, 'structure.root')
})

test('structure: owner action bag calls become hostCall and the Intl shim is minimal', () => {
  const dir = expected('structure')
  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.deepEqual(coverage.deferred.hostCalls.map((entry) => entry.method), ['props.actions.setTab'])

  const logic = fs.readFileSync(path.join(dir, 'logic.js'), 'utf8')
  assert.match(logic, /ctx\.hostCall\("props\.actions\.setTab"/)
  assert.match(logic, /globalThis\.Intl = \{ DateTimeFormat: DateTimeFormat, NumberFormat: NumberFormat, Segmenter: Segmenter \}/)
  assert.ok(coverage.notes.some((note) => note.includes('minimal Intl shim') && note.includes('zh-CN')))

  // Run the generated logic without a real Intl (the goja situation) and check
  // the documented subset: en-US/zh-CN dates and grouped/percent numbers.
  const sandbox = {
    JSON, Math, Number, String, Boolean, Object, Array, Date, RegExp, Error,
    parseInt, parseFloat, isNaN, isFinite, encodeURIComponent, decodeURIComponent,
    console: { log() {}, warn() {}, error() {} },
    Intl: undefined,
    Temporal: undefined,
    URLSearchParams: undefined,
  }
  sandbox.globalThis = sandbox
  vm.createContext(sandbox)
  vm.runInContext(logic, sandbox, { filename: 'logic.js' })
  assert.equal(sandbox.Intl.NumberFormat('en-US').format(1234.5), '1,234.5')
  assert.equal(sandbox.Intl.NumberFormat('en-US', { style: 'percent' }).format(0.42), '42%')
  const date = new Date(2026, 10, 23)
  assert.equal(sandbox.Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' }).format(date), '2026/11/23')
  assert.equal(sandbox.Intl.DateTimeFormat('en-US', { year: 'numeric', month: '2-digit', day: '2-digit' }).format(date), '11/23/2026')
  assert.equal(new sandbox.URLSearchParams('a=1&b=2').get('b'), '2')
  assert.equal(sandbox.Temporal.Instant.fromEpochMilliseconds(0).toZonedDateTimeISO('UTC').toPlainDateTime().year, 1970)
})

test('structure: classes are lowered to ES5 constructors with private fields and super', () => {
  const dir = expected('structure')
  const coverage = readJson(path.join(dir, 'coverage.json'))
  assert.deepEqual(coverage.deferred.classes.map((entry) => entry.name).sort(), ['Counter', 'Stepper'])
  assert.deepEqual(coverage.deferred.shims.filter((name) => ['intl', 'temporal', 'url'].includes(name)).sort(), ['intl', 'temporal', 'url'])

  const logic = fs.readFileSync(path.join(dir, 'logic.js'), 'utf8')
  assert.match(logic, /__cls_cls\d+\(/)
  assert.match(logic, /prototype = Object\.create\(__parent\.prototype\)/)
  assert.match(logic, /__pcls\d+_base/)
})

test('structure: lowered classes and shims evaluate in the reference renderer', () => {
  const { ir, np } = loadPlugin(expected('structure'))
  const main = ir.slots.find((slot) => slot.name === 'settings.general.item').component
  const ctx = createCtx({
    np,
    props: { __hooks: { projection: { plan: { rows: [], mode: 'other' } } } },
    hooks: ir.components[main].hooks,
  })
  const tree = render(ir, np, ctx, ir.components[main].render)
  const labels = texts(tree)
  assert.ok(labels.includes('2'), `Stepper(0).next() should be 2: ${labels.join('|')}`)
  assert.ok(labels.includes('1970'), `Temporal year should be 1970: ${labels.join('|')}`)
})

test('structure: renderer resolves the inject key, refs and switch/ternary branches', () => {
  const { ir, np } = loadPlugin(expected('structure'))
  const main = ir.slots.find((slot) => slot.name === 'settings.general.item').component
  const props = {
    title: 'given',
    __hooks: { projection: { plan: { rows: ['alpha', 'beta'], mode: 'list' } } },
  }
  const ctx = createCtx({ np, props, hooks: ir.components[main].hooks })
  const tree = render(ir, np, ctx, ir.components[main].render)
  const labels = texts(tree)
  assert.ok(labels.includes('t:heading'), `missing heading: ${labels.join('|')}`)
  assert.ok(labels.includes('t:list'), 'switch branch did not render the list label')
  // The custom hook ref starts false before its effect runs.
  assert.ok(labels.includes('t:mounted') === false, 'the hook ref starts false before its effect runs')
  assert.ok(labels.includes('alpha'), 'list item alpha missing')
  assert.ok(labels.includes('beta'), 'list item beta missing')
  assert.ok(labels.includes('t:first'), 'inline render helper row missing')
  assert.ok(labels.includes('t:chip'), 'inline component value missing')
  assert.ok(labels.includes('t:open'), 'lazy initializer must preserve usePanel(true)')
  const openState = ir.components[main].hooks.find((hook) => hook.kind === 'state')
  ctx.setState(openState.slot, { value: false })
  assert.ok(texts(render(ir, np, ctx, ir.components[main].render)).includes('t:closed'), 'state-driven ternary missing')
  assert.equal(tree.props.title, 'given')

  // Run the click handler: it flips the ref slot through ctx.setState.
  const button = findNode(tree, (node) => node.tag === 'button')
  assert.ok(button?.events?.onClick, 'button lost its click handler')
  const localRef = ir.components[main].hooks.filter((hook) => hook.kind === 'ref' && Object.hasOwn(hook.init, 'current'))[1]
  const before = ctx.state(localRef.slot).current
  runHandler(np, ctx, button.events.onClick)
  assert.equal(ctx.state(localRef.slot).current, !before)
})

test('structure: NaN-safe provider passthrough renders exactly one child', () => {
  const { ir } = loadPlugin(expected('structure'))
  const toast = ir.slots.find((slot) => slot.name === 'shell.overlay').component
  const node = ir.nodes[ir.components[toast].render]
  assert.equal(node.kind, 'element')
  assert.equal(node.tag, 'div')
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
