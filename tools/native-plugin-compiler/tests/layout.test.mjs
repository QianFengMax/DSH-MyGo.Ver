/** Layout fields added for the native renderer: position, breakpoints, viewport lengths, contents and fragments. */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir, makeTempDir, readJson, runCli } from './helpers.mjs'

const outDir = makeTempDir('layout-fields')
const compiledOnce = (() => {
  const result = runCli(['compile', path.join(fixturesDir, 'layout-fields'), '-o', outDir])
  assert.equal(result.status, 0, `compile failed:\n${result.stderr}`)
  return {
    ir: readJson(path.join(outDir, 'plugin.ir.json')),
    coverage: readJson(path.join(outDir, 'coverage.json')),
  }
})()

function validateCorrupt(mutate) {
  const ir = structuredClone(compiledOnce.ir)
  mutate(ir)
  const dir = makeTempDir('layout-corrupt')
  const file = path.join(dir, 'plugin.ir.json')
  fs.writeFileSync(file, JSON.stringify(ir), 'utf8')
  return runCli(['validate', file])
}

const styleWith = (predicate) => Object.entries(compiledOnce.ir.styles).find(([, style]) => predicate(style))

test('layout: position/inset/zIndex are emitted as one object on the element style', () => {
  const found = styleWith((style) => style.position?.kind === 'absolute')
  assert.ok(found, 'absolute style missing')
  const [, style] = found
  assert.deepEqual(style.position, { kind: 'absolute', inset: { top: 4, right: 8 }, zIndex: 2 })
  const parent = styleWith((entry) => entry.position?.kind === 'relative')
  assert.ok(parent, 'relative parent style missing (absolute target needs a positioned direct parent)')
})

test('layout: breakpoints are a name -> max-width object and style.media keys name a breakpoint', () => {
  assert.deepEqual(compiledOnce.ir.breakpoints, { w767: 767 })
  const found = styleWith((style) => style.media?.w767 !== undefined)
  assert.ok(found, 'media patch missing')
  assert.deepEqual(found[1].media.w767.padding, { top: 8, right: 8, bottom: 8, left: 8 })
})

test('layout: viewport lengths become structured calc/min/clamp expressions', () => {
  const found = styleWith((style) => style.width?.kind === 'vw')
  assert.ok(found, 'vw width missing')
  const [, style] = found
  assert.deepEqual(style.width, { kind: 'vw', value: 50 })
  assert.deepEqual(style.height, { kind: 'calc', op: 'add', terms: [{ kind: 'vh', value: 10 }, 4] })
  assert.deepEqual(style.maxWidth, { kind: 'min', terms: [{ kind: 'vw', value: 90 }, 800] })
  assert.deepEqual(style.flexBasis, { kind: 'clamp', min: 40, value: { kind: 'vw', value: 20 }, max: 120 })
})

test('layout: display:contents keeps only display and moves real styles to the single child', () => {
  const contents = Object.values(compiledOnce.ir.nodes).find((node) => node.kind === 'element'
    && compiledOnce.ir.styles[node.style]?.display === 'contents')
  assert.ok(contents, 'contents node missing')
  assert.deepEqual(Object.keys(compiledOnce.ir.styles[contents.style]), ['display'])
  const child = compiledOnce.ir.nodes[contents.children[0]]
  assert.equal(compiledOnce.ir.styles[child.style].color, '#aabbcc', 'child color must win over the moved wrapper color')
})

test('layout: a fragment node holds several children without style/events/props', () => {
  const fragments = Object.values(compiledOnce.ir.nodes).filter((node) => node.kind === 'fragment')
  assert.ok(fragments.length > 0, 'fragment node missing')
  for (const fragment of fragments) {
    assert.ok(fragment.children.length >= 2)
    assert.equal(fragment.style, undefined)
    assert.equal(fragment.events, undefined)
  }
})

test('schema: layout fields reject sticky, unknown breakpoints, fragment styles, percentages and viewport padding', () => {
  const sticky = validateCorrupt((ir) => {
    const style = Object.values(ir.styles).find((entry) => entry.position?.kind === 'absolute')
    style.position.kind = 'sticky'
  })
  assert.equal(sticky.status, 1)
  assert.match(sticky.stderr, /sticky is not lowered/)

  const unknownBreakpoint = validateCorrupt((ir) => {
    const style = Object.values(ir.styles).find((entry) => entry.media !== undefined)
    style.media.w999 = { padding: { top: 1 } }
  })
  assert.equal(unknownBreakpoint.status, 1)
  assert.match(unknownBreakpoint.stderr, /unknown breakpoint/)

  const fragmentStyle = validateCorrupt((ir) => {
    const fragment = Object.values(ir.nodes).find((node) => node.kind === 'fragment')
    fragment.style = 's0'
  })
  assert.equal(fragmentStyle.status, 1)
  assert.match(fragmentStyle.stderr, /fragment carries only children/)

  const calcPercent = validateCorrupt((ir) => {
    const style = Object.values(ir.styles).find((entry) => entry.width?.kind === 'vw')
    style.width = { kind: 'calc', op: 'add', terms: ['50%', 4] }
  })
  assert.equal(calcPercent.status, 1)
  assert.match(calcPercent.stderr, /percentages are not allowed inside calc/)

  const viewportPadding = validateCorrupt((ir) => {
    const style = Object.values(ir.styles).find((entry) => entry.padding !== undefined)
    style.padding.top = '12vw'
  })
  assert.equal(viewportPadding.status, 1)
  assert.match(viewportPadding.stderr, /viewport units are only allowed/)

  const negativeBreakpoint = validateCorrupt((ir) => {
    ir.breakpoints.w767 = -1
  })
  assert.equal(negativeBreakpoint.status, 1)
  assert.match(negativeBreakpoint.stderr, /positive max-width/)
})
