/**
 * IR v0 style fields added by runtime §13: `rowGap`/`columnGap`, `boxShadow`
 * and `backgroundImage`. Goldens cover the whole documents; this file asserts
 * the exact value each CSS form maps to and that the schema gate mirrors the
 * runtime decoder.
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { fixturesDir, makeTempDir, readJson, runCli } from './helpers.mjs'

const cache = new Map()

function compiled(name) {
  if (cache.has(name)) return cache.get(name)
  const outDir = makeTempDir(`style-${name}`)
  const result = runCli(['compile', path.join(fixturesDir, name), '-o', outDir])
  assert.equal(result.status, 0, `compile failed:\n${result.stderr}`)
  const artifacts = {
    ir: readJson(path.join(outDir, 'plugin.ir.json')),
    coverage: readJson(path.join(outDir, 'coverage.json')),
  }
  cache.set(name, artifacts)
  return artifacts
}

const styles = (name) => Object.values(compiled(name).ir.styles)
const styleWhere = (name, predicate) => styles(name).find(predicate)

// ---------------------------------------------------------------- row/column gap

test('gap: "4px 8px" emits rowGap and columnGap, not gap', () => {
  const wrap = styleWhere('css-gap-row-column', (style) => style.flexWrap === 'wrap')
  assert.ok(wrap, 'no wrap style')
  assert.equal(wrap.rowGap, 4)
  assert.equal(wrap.columnGap, 8)
  assert.equal(wrap.gap, undefined)
})

test('gap: 8px + row-gap: 12px keeps gap and overrides the row', () => {
  const override = styleWhere('css-gap-row-column', (style) => style.flexDirection === 'column')
  assert.equal(override.gap, 8)
  assert.equal(override.rowGap, 12)
  assert.equal(override.columnGap, undefined)
})

test('column-gap alone emits only columnGap', () => {
  const single = styleWhere('css-gap-row-column', (style) => style.columnGap === 7)
  assert.ok(single, 'no single-axis gap style')
  assert.equal(single.gap, undefined)
  assert.equal(single.rowGap, undefined)
})

// -------------------------------------------------------------------- box-shadow

test('box-shadow: outer layer maps every CSS component', () => {
  const card = styleWhere('css-shadow', (style) => style.boxShadow?.blur === 3)
  assert.deepEqual(card.boxShadow, { x: 0, y: 1, blur: 3, spread: 0.5, color: '#0000001f' })
})

test('box-shadow: inset is kept and the color is normalised to #rrggbbaa', () => {
  const inset = styleWhere('css-shadow', (style) => style.boxShadow?.inset === true)
  assert.deepEqual(inset.boxShadow, { x: 0, y: 0, blur: 0, spread: 1, color: '#00000033', inset: true })
})

test('box-shadow: none emits no boxShadow key', () => {
  const none = styleWhere('css-shadow', (style) => style.background === '#2c2c2e')
  assert.ok(none, 'no background-only style')
  assert.equal(none.boxShadow, undefined)
})

test('box-shadow without a color uses currentColor (the block color)', () => {
  const colored = styleWhere('css-shadow', (style) => style.boxShadow?.blur === 2)
  assert.equal(colored.color, '#cfd3d6')
  assert.equal(colored.boxShadow.color, '#cfd3d6')
})

test('box-shadow with several layers keeps a layer array', () => {
  const layered = styleWhere('css-shadow', (style) => Array.isArray(style.boxShadow))
  assert.ok(layered, 'no multi-layer shadow')
  assert.equal(layered.boxShadow.length, 2)
  assert.deepEqual(layered.boxShadow[0], { x: 0, y: 1, blur: 2, spread: 0, color: '#00000040' })
  assert.deepEqual(layered.boxShadow[1], { x: 0, y: 0, blur: 0, spread: 1, color: '#ffffff1f', inset: true })
})

// ------------------------------------------------------------------ gradient

test('linear-gradient(90deg, …) keeps the CSS angle', () => {
  const horizontal = styleWhere('css-gradient', (style) => style.backgroundImage?.angle === 90)
  assert.deepEqual(horizontal.backgroundImage, {
    kind: 'linear',
    angle: 90,
    stops: [{ color: '#ff0000', pos: 0 }, { color: '#0000ff', pos: 1 }],
  })
})

test('a keyword direction becomes degrees: "to bottom" is 180', () => {
  const vertical = styleWhere('css-gradient', (style) => style.backgroundImage?.angle === 180 && style.background === undefined)
  assert.ok(vertical, 'no to-bottom gradient')
})

test('three stops keep their explicit positions', () => {
  const stops = styleWhere('css-gradient', (style) => (style.backgroundImage?.stops?.length ?? 0) === 3)
  assert.deepEqual(stops.backgroundImage.stops.map((stop) => stop.pos), [0, 0.5, 1])
  assert.deepEqual(stops.backgroundImage.stops.map((stop) => stop.color), ['#ff0000', '#00ff00', '#0000ff'])
})

test('a gradient over a background color emits background + backgroundImage', () => {
  const overlay = styleWhere('css-gradient', (style) => style.background !== undefined && style.backgroundImage !== undefined)
  assert.ok(overlay, 'no gradient-over-color style')
  assert.equal(overlay.background, '#2c2c2e')
  assert.deepEqual(overlay.backgroundImage.stops.map((stop) => stop.pos), [0, 1])
})

// ----------------------------------------------------------- schema gate (runtime §13)

function validateCorrupt(mutate) {
  const ir = readJson(path.join(fixturesDir, 'css-shadow', 'expected', 'plugin.ir.json'))
  const styleId = Object.keys(ir.styles).find((id) => ir.styles[id].boxShadow !== undefined)
  mutate(ir, ir.styles[styleId])
  const dir = makeTempDir('style-corrupt')
  const file = path.join(dir, 'plugin.ir.json')
  fs.writeFileSync(file, JSON.stringify(ir), 'utf8')
  return runCli(['validate', file])
}

test('schema: boxShadow rejects unknown keys and negative blur', () => {
  const unknown = validateCorrupt((ir, style) => { style.boxShadow.tint = '#fff' })
  assert.equal(unknown.status, 1)
  assert.match(unknown.stderr, /unknown boxShadow key 'tint'/)

  const negative = validateCorrupt((ir, style) => { style.boxShadow.blur = -1 })
  assert.equal(negative.status, 1)
  assert.match(negative.stderr, /blur must not be negative/)
})

test('schema: boxShadow accepts a layer array and rejects empty/unknown/out-of-range/illegal-color layers', () => {
  const layered = validateCorrupt((ir, style) => {
    style.boxShadow = [style.boxShadow, { ...style.boxShadow, inset: true }]
  })
  assert.equal(layered.status, 0, layered.stderr)

  const empty = validateCorrupt((ir, style) => { style.boxShadow = [] })
  assert.equal(empty.status, 1)
  assert.match(empty.stderr, /at least one layer/)

  const unknownInArray = validateCorrupt((ir, style) => { style.boxShadow = [{ ...style.boxShadow, tint: '#fff' }] })
  assert.equal(unknownInArray.status, 1)
  assert.match(unknownInArray.stderr, /unknown boxShadow key 'tint'/)

  const spread = validateCorrupt((ir, style) => { style.boxShadow = [{ ...style.boxShadow, spread: 2000000 }] })
  assert.equal(spread.status, 1)
  assert.match(spread.stderr, /outside the ±1000000 DIP range/)

  const color = validateCorrupt((ir, style) => { style.boxShadow = [{ ...style.boxShadow, color: 'red' }] })
  assert.equal(color.status, 1)
  assert.match(color.stderr, /#rgb/)
})

test('schema: backgroundImage rejects radial kind and unordered stops', () => {
  const radial = validateCorrupt((ir, style) => {
    style.backgroundImage = { kind: 'radial', stops: [{ pos: 0, color: '#ff0000' }, { pos: 1, color: '#0000ff' }] }
  })
  assert.equal(radial.status, 1)
  assert.match(radial.stderr, /kind: 'linear' is required/)

  const unordered = validateCorrupt((ir, style) => {
    style.backgroundImage = {
      kind: 'linear',
      stops: [{ pos: 0.8, color: '#ff0000' }, { pos: 0.2, color: '#0000ff' }],
    }
  })
  assert.equal(unordered.status, 1)
  assert.match(unordered.stderr, /stops must be non-decreasing/)
})

test('coverage records the new style support', () => {
  const { coverage } = compiled('css-shadow')
  assert.ok(coverage.supported.cssProperties.some((entry) => entry.startsWith('box-shadow')))
  assert.ok(coverage.supported.cssProperties.some((entry) => entry.includes('linear-gradient')))
  assert.ok(coverage.supported.cssProperties.some((entry) => entry.includes('rowGap')))
})
