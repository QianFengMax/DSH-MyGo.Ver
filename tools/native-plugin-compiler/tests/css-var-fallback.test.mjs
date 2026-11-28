/** CSS defaults keep their declared values before unknown-token approximation. */
import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { makeTempDir, readJson, runCli } from './helpers.mjs'

function compileCss(cssText) {
  const dir = makeTempDir('css-var-fallback')
  const source = path.join(dir, 'source')
  const out = path.join(dir, 'out')
  fs.mkdirSync(path.join(source, 'src/client'), { recursive: true })
  fs.writeFileSync(path.join(source, 'package.json'), JSON.stringify({ name: '@mygo-fixture/css-var-fallback' }))
  fs.writeFileSync(path.join(source, 'src/client/Test.module.css'), cssText)
  fs.writeFileSync(path.join(source, 'src/client/Test.tsx'), "import css from './Test.module.css'; export function View(){return <div className={css.x}>content</div>}")
  fs.writeFileSync(path.join(source, 'src/client/index.ts'), "import {View} from './Test.tsx'; export function apply(ctx){ctx.slots.register({name:'settings.general.item'},View)}")
  const result = runCli(['compile', source, '-o', out])
  assert.equal(result.status, 0, result.stderr)
  const ir = readJson(path.join(out, 'plugin.ir.json'))
  return {
    style: Object.values(ir.styles).find(style => style.maxWidth !== undefined),
    coverage: readJson(path.join(out, 'coverage.json')),
  }
}

test('unset runtime custom properties keep their explicit clamp fallback', () => {
  const { style } = compileCss(
    '@property --runtime-width { syntax: "*"; inherits: true; } .x { overflow: hidden; width: 100%; max-width: var(--runtime-width, clamp(680px, calc(0px * 0.64), 880px)); }',
  )
  assert.equal(style.maxWidth, 680)
})

test('nested CSS fallbacks resolve before undefined property approximations', () => {
  const { style } = compileCss('.x { max-width: var(--missing-width, var(--second-missing-width, 720px)); }')
  assert.equal(style.maxWidth, 720)
})

test('a declared zero width retains priority over a CSS fallback', () => {
  const { style } = compileCss('.x { --runtime-width: 0px; max-width: var(--runtime-width, 680px); }')
  assert.equal(style.maxWidth, 0)
})

test('an undefined property without a CSS fallback keeps its reported approximation', () => {
  const { style, coverage } = compileCss('.x { max-width: var(--runtime-width); }')
  assert.equal(style.maxWidth, 0)
  assert.ok(JSON.stringify(coverage).includes("custom property '--runtime-width' has no definition; approximated"))
})
