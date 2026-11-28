/** Public compilation regressions for wrapper resolution and diagnostics. */
import test from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import os from 'node:os'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const adjacentDist = path.join(here, '..', 'dist', 'cli.js')
const fixedCli = path.resolve(process.env.COMPILER_FIXED_CLI ?? adjacentDist)
const baselineCli = process.env.COMPILER_BASELINE_CLI ? path.resolve(process.env.COMPILER_BASELINE_CLI) : undefined
const tmpRoot = path.resolve(process.env.COMPILER_TEST_TMP ?? path.join(os.tmpdir(), 'np-runtime-guards'))
const keep = process.env.COMPILER_TEST_KEEP === '1'
fs.mkdirSync(tmpRoot, { recursive: true })

function write(file, text) {
  fs.mkdirSync(path.dirname(file), { recursive: true })
  fs.writeFileSync(file, text, 'utf8')
}

function makePackage(label, files) {
  const dir = fs.mkdtempSync(path.join(tmpRoot, label + '-'))
  write(path.join(dir, 'package.json'), JSON.stringify({
    name: '@mygo-fixture/' + label,
    version: '0.0.0',
    private: true,
    type: 'module',
    dsh: { client: { platform: 'web', inject: [] } },
  }, null, 2) + '\n')
  for (const [rel, text] of Object.entries(files)) write(path.join(dir, rel), text)
  return dir
}

function run(cli, pkgDir, outDir) {
  const result = spawnSync(process.execPath, [cli, 'compile', pkgDir, '-o', outDir], {
    encoding: 'utf8',
    timeout: 120_000,
  })
  return { status: result.status, stdout: result.stdout ?? '', stderr: result.stderr ?? '' }
}

function cleanup(t, dir) {
  t.after(() => { if (!keep) fs.rmSync(dir, { recursive: true, force: true }) })
}

function assertBaselineCrashes(label, result, frame) {
  assert.equal(result.status, 1, label + ' baseline should fail\n' + result.stderr)
  assert.ok(result.stderr.includes("TypeError: Cannot read properties of undefined (reading 'type')"), result.stderr)
  assert.ok(result.stderr.includes('unwrapComponentFunction'), result.stderr)
  assert.ok(result.stderr.includes(frame), result.stderr)
  assert.ok(!result.stderr.includes('is not a function component'), result.stderr)
}

function maybeBaseline(t, label, pkgDir, frame) {
  if (!baselineCli) return
  assert.ok(fs.existsSync(baselineCli), 'explicit baseline CLI must exist')
  const result = run(baselineCli, pkgDir, path.join(pkgDir, 'out-baseline'))
  assertBaselineCrashes(label, result, frame)
  t.diagnostic(label + ' baseline RED: TypeError in ' + frame + ' -> fixed path continues')
}

// ---------------------------------------------------------------- case 1
// An imported helper is exported as `memo(Inner)`; calling it in render goes
// through functionOfExport -> unwrapComponentFunction. Pre-patch the call lost
// the module argument and crashed; the fix inlines Inner and compiles.
test('memo(identifier) exported var is inlined through functionOfExport', (t) => {
  assert.ok(fs.existsSync(fixedCli), 'fixed CLI not found: ' + fixedCli)
  const pkg = makePackage('memo-exported-var', {
    'src/client/index.ts': `import { Card } from './Card.tsx'

export const inject = ['slots']

export function apply(ctx: { slots: { register(options: { name: string, id?: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item', id: 'memo-exported-var' }, Card)
}`,
    'src/client/Card.tsx': `import { helper } from './helper.ts'

export interface CardProps {
  readonly t: (key: 'title') => string
}

export function Card({ t }: CardProps) {
  return <div>{helper(t('title'))}</div>
}`,
    'src/client/helper.ts': `import { memo } from 'react'

const Inner = (label: string) => label

export const helper = memo(Inner)`,
  })
  cleanup(t, pkg)

  const fixed = run(fixedCli, pkg, path.join(pkg, 'out-fixed'))
  assert.equal(fixed.status, 0, 'fixed should compile\n' + fixed.stderr)
  const out = path.join(pkg, 'out-fixed')
  for (const artifact of ['plugin.ir.json', 'logic.js', 'coverage.json']) {
    assert.ok(fs.existsSync(path.join(out, artifact)), 'missing ' + artifact)
  }
  const ir = JSON.parse(fs.readFileSync(path.join(out, 'plugin.ir.json'), 'utf8'))
  assert.equal(Object.keys(ir.components).length, 1)
  assert.ok(!fixed.stderr.includes('TypeError'), fixed.stderr)
  assert.ok(!fixed.stderr.includes('is not a function component'), fixed.stderr)

  maybeBaseline(t, 'memo-exported-var', pkg, 'functionOfExport')
})

// ---------------------------------------------------------------- case 2
// `memo(ReExported)` where ReExported is an `export { Inner as ReExported }
// from ...` entry. Pre-patch unwrapComponentFunction read `.node` on the
// re-export and crashed; the guard now lets the compiler report the supported
// contract: a memo-wrapped re-export is not a resolvable function component.
test('memo(re-exported identifier) yields a compiler diagnostic, not a TypeError', (t) => {
  assert.ok(fs.existsSync(fixedCli), 'fixed CLI not found: ' + fixedCli)
  const pkg = makePackage('memo-rerexport', {
    'src/client/index.ts': `import { memo } from 'react'
export { Inner as ReExported } from './Inner.tsx'
import { Inner as ReExported } from './Inner.tsx'

export const inject = ['slots']

const Outer = memo(ReExported)

export function apply(ctx: { slots: { register(options: { name: string, id?: string }, component: unknown): void } }): void {
  ctx.slots.register({ name: 'settings.general.item', id: 'memo-rerexport' }, Outer)
}`,
    'src/client/Inner.tsx': `export interface InnerProps {
  readonly t: (key: 'title') => string
}

export function Inner({ t }: InnerProps) {
  return <span>{t('title')}</span>
}`,
  })
  cleanup(t, pkg)

  const fixed = run(fixedCli, pkg, path.join(pkg, 'out-fixed'))
  assert.equal(fixed.status, 1, 'fixed should reject deterministically\n' + fixed.stderr)
  assert.equal(
    fixed.stderr.trim(),
    "error: src/client/index.ts: 'Outer' is not a function component (React.memo(...) is supported)",
  )
  assert.ok(!fixed.stderr.includes('TypeError'), fixed.stderr)
  assert.ok(!fixed.stderr.includes('unwrapComponentFunction'), fixed.stderr)
  assert.ok(!fixed.stderr.includes('    at '), fixed.stderr)
  assert.ok(!fs.existsSync(path.join(pkg, 'out-fixed', 'plugin.ir.json')), 'failed compile must not write output')

  maybeBaseline(t, 'memo-rerexport', pkg, 'compileComponentFromDeclaration')
})