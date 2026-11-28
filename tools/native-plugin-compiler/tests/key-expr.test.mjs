/** Explicit dynamic JSX keys: compile to Node.keyExpr, validate, and consume per list item. */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import vm from 'node:vm'
import { makeTempDir, readJson, runCli } from './helpers.mjs'

function compileConsumer(t) {
  const dir = makeTempDir('key-expr')
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }))
  const source = path.join(dir, 'source')
  const out = path.join(dir, 'out')
  fs.mkdirSync(path.join(source, 'src/client'), { recursive: true })
  fs.writeFileSync(path.join(source, 'package.json'), JSON.stringify({
    name: '@mygo-fixture/key-expr',
    type: 'module',
    dsh: { client: { platform: 'web', inject: [] } },
  }))
  fs.writeFileSync(path.join(source, 'src/client/index.ts'), [
    "import {View} from './View.tsx';",
    "export function apply(ctx){ctx.slots.register({name:'keyed.items'},View)}",
  ].join('\n'))
  fs.writeFileSync(path.join(source, 'src/client/View.tsx'), [
    'export interface Item { id: string; label: string }',
    'function Row(props: { item: Item }) {',
    '  return <li data-id={props.item.id}>{props.item.label}</li>',
    '}',
    'export function View(props: { items: Item[] }) {',
    '  return (',
    '    <ul>',
    '      {props.items.map((item) => <Row key={item.id} item={item} />)}',
    '      <li key="fixed">fixed</li>',
    '    </ul>',
    '  )',
    '}',
  ].join('\n'))
  const compiled = runCli(['compile', source, '-o', out])
  assert.equal(compiled.status, 0, compiled.stderr)
  const irFile = path.join(out, 'plugin.ir.json')
  const ir = readJson(irFile)
  const logic = fs.readFileSync(path.join(out, 'logic.js'), 'utf8')
  return { dir, ir, irFile, logic }
}

function listTemplate(ir) {
  const list = Object.values(ir.nodes).find((node) => node.kind === 'list')
  assert.ok(list, 'list node missing')
  assert.equal(list.children.length, 1)
  return ir.nodes[list.children[0]]
}

test('key expr: an explicit dynamic key becomes an eN on the keyed component node', (t) => {
  const { ir, irFile, logic } = compileConsumer(t)
  const row = listTemplate(ir)
  assert.equal(row.kind, 'component')
  assert.match(row.keyExpr, /^e[0-9]+$/)
  assert.equal(row.key, undefined, 'a dynamic key must not also emit a literal key')
  assert.equal(row.props?.key, undefined, 'key must not leak into component props')

  const fixed = Object.values(ir.nodes).find((node) => node.kind === 'element' && node.key === 'fixed')
  assert.ok(fixed, 'literal key string missing')
  assert.equal(fixed.keyExpr, undefined)

  const ul = Object.values(ir.nodes).find((node) => node.kind === 'element' && node.tag === 'ul')
  assert.equal(ul.key, undefined)
  assert.equal(ul.keyExpr, undefined, 'identity must not be inferred for an unkeyed element')

  const validated = runCli(['validate', irFile])
  assert.equal(validated.status, 0, validated.stderr)

  const sandbox = vm.createContext({})
  vm.runInContext(logic, sandbox)
  const np = sandbox.__np
  assert.equal(typeof np[row.keyExpr], 'function', 'keyExpr must resolve in logic.js')
  const items = [{ id: 'alpha', label: 'A' }, { id: 'beta', label: 'B' }]
  const keys = items.map((item, index) => {
    const ctx = { item, index }
    if (row.keyExpr !== undefined) return String(np[row.keyExpr](ctx))
    return row.key !== undefined ? row.key : String(index)
  })
  assert.deepEqual(keys, ['alpha', 'beta'], 'the runtime consumer must use keyExpr before the list index prefix')
})

test('key expr: strict IR validation rejects bad shapes, coexistence and placement', (t) => {
  const { dir, ir, irFile } = compileConsumer(t)
  const row = listTemplate(ir)
  const write = (document, name) => {
    const file = path.join(dir, name)
    fs.writeFileSync(file, JSON.stringify(document), 'utf8')
    return runCli(['validate', file])
  }

  const badId = structuredClone(ir)
  listTemplate(badId).keyExpr = 'h0'
  const idResult = write(badId, 'bad-id.json')
  assert.equal(idResult.status, 1)
  assert.match(idResult.stderr, /keyExpr: expression id must be e<number>/)

  const notString = structuredClone(ir)
  listTemplate(notString).keyExpr = 7
  const typeResult = write(notString, 'bad-type.json')
  assert.equal(typeResult.status, 1)
  assert.match(typeResult.stderr, /keyExpr: expression id must be e<number>/)

  const both = structuredClone(ir)
  listTemplate(both).key = 'also-literal'
  const bothResult = write(both, 'both.json')
  assert.equal(bothResult.status, 1)
  assert.match(bothResult.stderr, /key and keyExpr are mutually exclusive/)

  const misplaced = structuredClone(ir)
  const text = Object.values(misplaced.nodes).find((node) => node.kind === 'text')
  assert.ok(text, 'text node missing')
  text.keyExpr = row.keyExpr
  const placeResult = write(misplaced, 'misplaced.json')
  assert.equal(placeResult.status, 1)
  assert.match(placeResult.stderr, /keyExpr: only element\/component\/svgUse\/slot nodes carry a dynamic key/)

  assert.equal(runCli(['validate', irFile]).status, 0)
})
