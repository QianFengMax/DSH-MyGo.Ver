/**
 * np-schema layer: the slot domains and IR fields added so the official plugin
 * interface is a superset. Every assertion here is a field the runtime side
 * reads (`internal/plugins/nativeplugin/ir.go`); the shared parity documents in
 * `tests/native-plugin/fixtures/np-schema-parity` are read by the Go tests too
 * (`ir_schema_test.go`), so the two schemas cannot drift.
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir, makeTempDir, readJson, runCli } from './helpers.mjs'

function compileFixture(name, args = []) {
  const pkgDir = path.join(fixturesDir, name)
  const outDir = makeTempDir(`schema-${name}`)
  const result = runCli(['compile', pkgDir, '-o', outDir, ...args])
  assert.equal(result.status, 0, `compile failed:\n${result.stderr}`)
  return {
    outDir,
    ir: readJson(path.join(outDir, 'plugin.ir.json')),
    coverage: readJson(path.join(outDir, 'coverage.json')),
    logic: fs.readFileSync(path.join(outDir, 'logic.js'), 'utf8'),
  }
}

function slotNamed(ir, name) {
  const slot = ir.slots.find((entry) => entry.name === name)
  assert.ok(slot, `no ir.slots entry named ${name} (have ${ir.slots.map((entry) => entry.name).join(', ')})`)
  return slot
}

const DOMAINS = ['main', 'rightbar', 'workspace', 'contextMenu', 'deliverables']

test('schema parity: the shared IR document validates', () => {  const file = path.join(fixturesDir, 'np-schema-parity', 'valid.json')
  const result = runCli(['validate', file])
  assert.equal(result.status, 0, `validate rejected the parity document:\n${result.stderr}`)
})

test('schema parity: an unknown child-slot kind is rejected with its path', () => {
  const file = path.join(fixturesDir, 'np-schema-parity', 'invalid-child-kind.json')
  const result = runCli(['validate', file])
  assert.equal(result.status, 1)
  assert.match(result.stderr, /slots\[0\]\.children\.rightbar\.session\.kind/)
  assert.match(result.stderr, /must be one of single\|list\|keyed\|chain\|hoc/)
})

test('schema: ui-brand-official-hoc carries plugin.inject and a hoc children node', () => {
  const { ir, coverage } = compileFixture('ui-brand-official-hoc')
  assert.deepEqual(ir.plugin.inject, ['slots'])
  const frame = slotNamed(ir, 'conversation.hero.frame')
  assert.equal(frame.id, 'pixel-whale')
  assert.ok(Object.values(ir.nodes).some((node) => node.kind === 'children'), 'no children node in the IR')
  const seats = coverage.deferred.slotSeats.map((seat) => seat.feature)
  assert.ok(seats.includes('children-node'), `slotSeats = ${seats.join(', ')}`)
})

test('schema: ui-jobs-store-locale carries store, locale, labelExpr and inject face', () => {
  const { ir, logic, coverage } = compileFixture('ui-jobs-store-locale')
  const section = slotNamed(ir, 'conversation.session.panel.section')
  assert.equal(section.store, 'createJobsSectionStore', 'the store seat names the declared store')
  assert.equal(section.locale, 'job')
  assert.match(section.labelExpr, /^e\d+$/, 'a thunked label must lower to an expression id')
  assert.deepEqual(section.inject, ['hooks', 'observe'])
  assert.equal(section.order, 300)
  assert.equal(section.id, 'background-jobs')
  assert.match(logic, new RegExp(`globalThis\\.__np\\["${section.labelExpr}"\\]`), 'the label expression is missing from logic.js')

  // Store seat: ctx.defineStore declaration + action logic function + selector.
  const store = coverage.compiled.stores.find((entry) => entry.name === 'createJobsSectionStore')
  assert.ok(store, `no store declaration in ${JSON.stringify(coverage.compiled.stores)}`)
  assert.deepEqual(store.init, { cleared: {}, settledOpen: null })
  assert.match(store.actions.settledOpened, /^a\d+$/)
  assert.match(logic, /ctx\.defineStore\(\{"name":"createJobsSectionStore","init":\{"cleared":\{\},"settledOpen":null\},"actions":\{"settledOpened":"a\d+"\}\}\)/)
  assert.match(logic, new RegExp(`globalThis\\.__np\\["${store.actions.settledOpened}"\\] = function \\(ctx\\)`))
  assert.match(logic, /ctx\.props\.draft\.settledOpen = ctx\.props\.params\[0\]/, 'the action must mutate the draft from ctx.props')
  assert.match(logic, /ctx\.props\.useStore\("e\d+"\)/, 'the component must read the store through a selector id')
  assert.deepEqual(coverage.deferred.localeNamespaces.map((entry) => entry.namespace), ['job'])

  // Locale dictionaries travel in ir.locale (the runtime loads them for `t`).
  assert.deepEqual(ir.locale.job, { zh: { 'list.aria': '后台任务' }, en: { 'list.aria': 'Background jobs' } })
  assert.deepEqual(coverage.compiled.locales.map((entry) => entry.namespace), ['job'])
  assert.deepEqual(coverage.compiled.locales[0].languages, ['zh', 'en'])
  assert.equal(coverage.compiled.locales[0].keys, 1)
})

test('schema: ui-settings-models-settings carries the keyed key and the children declaration', () => {
  const { ir } = compileFixture('ui-settings-models-settings')
  const section = slotNamed(ir, 'settings.section')
  assert.deepEqual(Object.keys(section.children).sort(), ['settings.models.footer', 'settings.models.provider-card'])
  assert.deepEqual(section.children['settings.models.provider-card'], { kind: 'keyed', scope: 'root' })
  const card = slotNamed(ir, 'settings.models.provider-card')
  assert.equal(card.key, 'deepseek')
  assert.equal(card.priority, 0)
  assert.equal(slotNamed(ir, 'settings.onboarding').order, 10)
  assert.equal(slotNamed(ir, 'settings.models.footer').order, 90)
})

test('schema: ui-action-cards-inject-hoc-remote keeps the remote inject list and the static hoc key', () => {
  const { ir } = compileFixture('ui-action-cards-inject-hoc-remote')
  assert.deepEqual(ir.plugin.inject, ['slots', 'locale', 'remote', 'remote.actionCards', 'configForms'])
  const tail = slotNamed(ir, 'conversation.chat.turnTail')
  assert.equal(tail.locale, 'actionCards')
  assert.deepEqual(tail.inject, ['sessionId', 'act'])
  const fence = slotNamed(ir, 'conversation.chat.markdown.fence')
  assert.equal(fence.key, 'action-card')
  assert.equal(fence.id, '@deepseek-ai/dsh-client-ui-action-cards/block')
})

test('schema: ui-sidebar-right-rightbar (the previously failing package) compiles', () => {
  const { ir } = compileFixture('ui-sidebar-right-rightbar')
  const root = slotNamed(ir, 'rightbar')
  assert.deepEqual(Object.keys(root.children), ['rightbar.session'])
  const session = slotNamed(ir, 'rightbar.session')
  assert.equal(session.locale, 'sidebarRight')
  assert.equal(session.store, 'store', 'the local store handle declares a named store')
  assert.deepEqual(Object.keys(session.children).sort(), ['sidebar.right.pane.tab', 'sidebar.right.pane.tab.title'])
  assert.deepEqual(session.children['sidebar.right.pane.tab'].inject, ['hooks'])
  assert.equal(slotNamed(ir, 'contextMenu.icon').key, 'sidebar.close')
  assert.equal(slotNamed(ir, 'contextMenu.content').key, 'tab')
  assert.equal(slotNamed(ir, 'sidebar.right.pane.tab').key, 'file')
})

test('schema: every previously missing slot domain compiles', () => {
  const workspace = compileFixture('ui-workspace-domains')
  const names = workspace.ir.slots.map((slot) => slot.name)
  for (const domain of ['main', 'workspace', 'deliverables']) {
    assert.ok(names.some((name) => name === domain || name.startsWith(`${domain}.`)), `${domain} has no registration in ${names.join(', ')}`)
  }
  assert.equal(slotNamed(workspace.ir, 'main').key, 'conversation')
  assert.equal(slotNamed(workspace.ir, 'deliverables.file.actions').order, 10)

  // rightbar + contextMenu are the other two of the five: the sidebar-right
  // fixture is the acceptance sample that used to fail the whole package load.
  const sidebar = compileFixture('ui-sidebar-right-rightbar')
  const sidebarNames = sidebar.ir.slots.map((slot) => slot.name)
  for (const domain of ['rightbar', 'contextMenu']) {
    assert.ok(sidebarNames.some((name) => name === domain || name.startsWith(`${domain}.`)), `${domain} has no registration in ${sidebarNames.join(', ')}`)
  }
  assert.ok(DOMAINS.every((domain) => [...names, ...sidebarNames].some((name) => name === domain || name.startsWith(`${domain}.`))),
    'the five previously missing domains are not all covered')
})

test('schema: ui-approval-chain lowers the chain select to a logic selector', () => {
  const { ir, logic } = compileFixture('ui-approval-chain')
  const composer = slotNamed(ir, 'conversation.composer')
  assert.match(composer.select, /^s\d+$/)
  assert.equal(composer.priority, 10)
  assert.match(logic, new RegExp(`globalThis\\.__np\\["${composer.select}"\\] = function \\(owner\\)`), 'the selector function is missing from logic.js')
})

test('schema: renderSlotChain / renderFactorySlot / useFactorySlot lower to slot nodes', () => {
  const { ir, logic, coverage } = compileFixture('ui-conversation-chain-factory')
  const slotNodes = Object.entries(ir.nodes).filter(([, node]) => node.kind === 'slot').map(([, node]) => node)

  // Chain: owner props as spreads, the all-decline fallback as children.
  const chain = slotNodes.find((node) => node.name === 'conversation.composer')
  assert.ok(chain, `no chain slot node in ${JSON.stringify(slotNodes)}`)
  assert.equal(chain.spreads.length, 1)
  assert.equal(chain.children.length, 1)

  // Factory occurrence: props.factory names it, props.slots carries the caller's
  // local components, children is the fallback body.
  const factory = slotNodes.find((node) => node.name === 'conversation.content')
  assert.ok(factory, 'no factory render slot node')
  assert.equal(factory.props.factory, 'conversation.content')
  assert.match(factory.props.slots.accessory, /^comp\d+$/)
  assert.equal(factory.children.length, 1)

  // Factory definition body: `useFactorySlot('accessory')` is a local position.
  assert.ok(slotNodes.some((node) => node.name === 'factory:accessory'), 'no factory-local slot node')

  // The definition is replayed by apply, not seated in ir.slots.
  assert.deepEqual(coverage.compiled.factories.map((factoryEntry) => factoryEntry.name), ['conversation.content'])
  assert.equal(coverage.compiled.factories[0].scope, 'session')
  assert.equal(coverage.compiled.factories[0].locale, 'conversation')
  assert.match(coverage.compiled.factories[0].slots.accessory, /^comp\d+$/, 'the useFactorySlot default component is missing')
  assert.match(logic, /ctx\.slots\.registerFactory\(\{"name":"conversation\.content","scope":"session","locale":"conversation","slots":\{"accessory":"comp\d+"\}\}, "comp\d+"\)/)

  const seats = coverage.deferred.slotSeats.map((seat) => seat.feature)
  assert.ok(seats.includes('factory-local'), `slotSeats = ${seats.join(', ')}`)
  assert.ok(seats.includes('chain-render-option:overlay'), `slotSeats = ${seats.join(', ')}`)
})
