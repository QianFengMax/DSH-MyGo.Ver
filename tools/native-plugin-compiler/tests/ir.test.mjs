/**
 * IR v0 schema gate: goldens validate, corrupted documents are rejected by
 * `validate`, output is deterministic, and coverage records what was deferred.
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { GOLDEN_FIXTURES, fixturesDir, makeTempDir, readJson, runCli } from './helpers.mjs'

for (const fixture of GOLDEN_FIXTURES) {
  test(`ir: ${fixture.name} golden validates`, () => {
    const file = path.join(fixturesDir, fixture.name, 'expected', 'plugin.ir.json')
    const result = runCli(['validate', file])
    assert.equal(result.status, 0, result.stderr)
  })
}

function writeCorrupt(ir) {
  const dir = makeTempDir('corrupt-ir')
  const file = path.join(dir, 'plugin.ir.json')
  fs.writeFileSync(file, JSON.stringify(ir), 'utf8')
  return file
}

test('ir: version mismatch fails validation', () => {
  const ir = readJson(path.join(fixturesDir, 'ir-features', 'expected', 'plugin.ir.json'))
  ir.version = 1
  const result = runCli(['validate', writeCorrupt(ir)])
  assert.equal(result.status, 1)
  assert.match(result.stderr, /ir\.version: expected 0/)
})

test('ir: unknown style key fails validation', () => {
  const ir = readJson(path.join(fixturesDir, 'ir-features', 'expected', 'plugin.ir.json'))
  ir.styles.s0.shadow = '0 1px 2px #000'
  const result = runCli(['validate', writeCorrupt(ir)])
  assert.equal(result.status, 1)
  assert.match(result.stderr, /unknown style key 'shadow'/)
})

test('ir: dangling node reference fails validation', () => {
  const ir = readJson(path.join(fixturesDir, 'ir-features', 'expected', 'plugin.ir.json'))
  ir.nodes.r14.children.push('r999')
  const result = runCli(['validate', writeCorrupt(ir)])
  assert.equal(result.status, 1)
  assert.match(result.stderr, /unknown node 'r999'/)
})

test('ir: compile output is deterministic', () => {
  const pkgDir = path.join(fixturesDir, 'ui-settings-session-log')
  const first = makeTempDir('det-a')
  const second = makeTempDir('det-b')
  assert.equal(runCli(['compile', pkgDir, '-o', first, '--apply-effects', 'report']).status, 0)
  assert.equal(runCli(['compile', pkgDir, '-o', second, '--apply-effects', 'report']).status, 0)
  for (const artifact of ['plugin.ir.json', 'logic.js', 'coverage.json']) {
    assert.equal(
      fs.readFileSync(path.join(first, artifact), 'utf8'),
      fs.readFileSync(path.join(second, artifact), 'utf8'),
      `${artifact} is not deterministic`,
    )
  }
})

test('coverage: real package goldens record deferred inject hooks and callback props', () => {
  const shell = readJson(path.join(fixturesDir, 'ui-settings-shell', 'expected', 'coverage.json'))
  assert.equal(shell.plugin, '@deepseek-ai/dsh-client-ui-settings-shell')
  assert.deepEqual(shell.deferred.injectHooks.map((hook) => hook.name), ['shellCard'])
  assert.deepEqual(shell.compiled.slots.map((slot) => ({ name: slot.name, component: slot.component })), [{ name: 'plugins.item', component: 'comp1' }])
  assert.match(shell.compiled.slots[0].file, /src\/client\/index\.ts$/)
  assert.ok(shell.compiled.slots[0].line > 0)
  assert.ok(shell.deferred.callbackProps.some((entry) => entry.name === 'onReset'))
  assert.ok(shell.deferred.hostCalls.some((entry) => entry.method === 'props.save'))
  assert.ok(shell.compiled.components[0].file.endsWith('ShellCard.tsx'))

  const log = readJson(path.join(fixturesDir, 'ui-settings-session-log', 'expected', 'coverage.json'))
  assert.deepEqual(log.compiled.slots.map((slot) => slot.name).sort(), ['settings.general.item', 'shell.overlay'])
  assert.equal(log.compiled.stylesheets.length, 1)
  assert.equal(log.compiled.stylesheets[0].file, 'src/client/UploadRow.module.css')
  assert.ok(log.deferred.hostCalls.some((call) => call.method === 'props.setEnabled'))
})

test('coverage: the synthetic fixture exercises every IR node kind', () => {  const ir = readJson(path.join(fixturesDir, 'ir-features', 'expected', 'plugin.ir.json'))
  const kinds = new Set(Object.values(ir.nodes).map((node) => node.kind))
  for (const kind of ['element', 'text', 'component', 'svgUse', 'conditional', 'list']) assert.ok(kinds.has(kind), `missing node kind ${kind}`)
  const hooks = ir.components.comp1.hooks
  assert.ok(hooks.some((hook) => hook.kind === 'state'))
  assert.ok(hooks.some((hook) => hook.kind === 'effect' && typeof hook.run === 'string'))
  const styles = Object.values(ir.styles)
  assert.ok(styles.some((style) => style.states?.hover), 'no hover state lowered')
  assert.ok(styles.some((style) => style.borderLeft !== undefined), 'no per-side border lowered')
})

