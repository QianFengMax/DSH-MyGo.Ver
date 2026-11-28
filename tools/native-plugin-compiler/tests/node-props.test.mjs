/** Recursive node props (`--react-node-props`) and render-local `let` semantics. */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir, makeTempDir, readJson, runCli } from './helpers.mjs'

test('node props: recursive {node} inside a primitive prop object', () => {
  const outDir = makeTempDir('node-props')
  const result = runCli(['compile', path.join(fixturesDir, 'node-props'), '-o', outDir, '--react-node-props'])
  assert.equal(result.status, 0, result.stderr)
  const ir = readJson(path.join(outDir, 'plugin.ir.json'))
  const component = Object.values(ir.nodes).find((node) => node.kind === 'component')
  assert.ok(component, 'component node missing')
  const help = component.props.help
  assert.equal(typeof help.label.expr, 'string')
  assert.match(help.content.node, /^r\d+$/)
  assert.ok(ir.nodes[help.content.node], 'referenced node must exist')
  const coverage = readJson(path.join(outDir, 'coverage.json'))
  assert.ok(coverage.deferred.reactNodes.some((entry) => entry.kind === 'node'))
})

test('node props: flag off keeps JSX in object props a compile error', () => {
  const outDir = makeTempDir('node-props-off')
  const result = runCli(['compile', path.join(fixturesDir, 'node-props'), '-o', outDir])
  assert.equal(result.status, 1)
  assert.match(result.stderr, /JSX in object property 'content' has no IR representation/)
})

test('local: component let emits a render-local hook and ctx.local writes', () => {
  const outDir = makeTempDir('structure-local')
  const result = runCli(['compile', path.join(fixturesDir, 'structure'), '-o', outDir])
  assert.equal(result.status, 0, result.stderr)
  const ir = readJson(path.join(outDir, 'plugin.ir.json'))
  const locals = Object.values(ir.components).flatMap((component) => component.hooks.filter((hook) => hook.kind === 'local'))
  assert.equal(locals.length, 1)
  const local = locals[0]
  assert.equal(local.kind, 'local')
  assert.equal(local.init, 0)
  const slot = local.slot
  assert.ok(Number.isInteger(slot) && slot >= 0, 'local hook needs a non-negative slot')
  const logic = fs.readFileSync(path.join(outDir, 'logic.js'), 'utf8')
  assert.match(logic, new RegExp(`ctx\\.local\\(${slot}\\)`))
  assert.match(logic, new RegExp(`ctx\\.setLocal\\(${slot}, ctx\\.local\\(${slot}\\) \\+ 1\\)`))
  assert.doesNotMatch(logic, new RegExp(`ctx\\.state\\(${slot}\\)`))
  assert.match(logic, new RegExp(`globalThis\\.__np\\["e\\d+"\\] = function \\(ctx\\) \\{ return \\(ctx\\.setLocal\\(${slot}, ctx\\.local\\(${slot}\\) \\+ 1\\), true\\); \\};`))
})

test('schema: recursive node refs are validated and unknown nodes rejected', () => {
  const outDir = makeTempDir('node-props-schema')
  const compiled = runCli(['compile', path.join(fixturesDir, 'node-props'), '-o', outDir, '--react-node-props'])
  assert.equal(compiled.status, 0, compiled.stderr)
  const ir = readJson(path.join(outDir, 'plugin.ir.json'))
  const component = Object.values(ir.nodes).find((node) => node.kind === 'component')
  component.props.help.content.node = 'r999'
  const file = path.join(outDir, 'bad.ir.json')
  fs.writeFileSync(file, JSON.stringify(ir), 'utf8')
  const invalid = runCli(['validate', file])
  assert.equal(invalid.status, 1)
  assert.match(invalid.stderr, /unknown node 'r999'/)
})
