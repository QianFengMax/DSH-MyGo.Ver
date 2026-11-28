/**
 * Strictness gate: unsupported tags / CSS properties / hooks / ReactNode props
 * fail the compile with `file:line:column` and write no output. No fallback.
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { NEGATIVE_FIXTURES, fixturesDir, listOutputs, makeTempDir, runCli } from './helpers.mjs'

for (const fixture of NEGATIVE_FIXTURES) {
  test(`negative: ${fixture.name}`, () => {
    const pkgDir = path.join(fixturesDir, fixture.name)
    const outDir = makeTempDir(`neg-${fixture.name}`)
    const result = runCli(['compile', pkgDir, '-o', outDir])

    assert.equal(result.status, 1, `expected exit 1, got ${result.status}\nstdout:\n${result.stdout}\nstderr:\n${result.stderr}`)
    const line = result.stderr
      .split(/\r?\n/)
      .find((candidate) => candidate.includes(': error:') && candidate.includes(fixture.file))
    assert.ok(line, `no diagnostic naming ${fixture.file} in:\n${result.stderr}`)
    assert.match(line, new RegExp(`${fixture.file.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}:\\d+:\\d+: error:`), `diagnostic lacks file:line:column: ${line}`)
    assert.match(line, fixture.message)
    assert.deepEqual(listOutputs(outDir), [], 'a failed compile must not write partial artifacts')
  })
}

test('negative: package without slot registrations is rejected', () => {
  const pkgDir = makeTempDir('neg-no-slots')
  fs.mkdirSync(path.join(pkgDir, 'src', 'client'), { recursive: true })
  fs.writeFileSync(path.join(pkgDir, 'package.json'), JSON.stringify({ name: '@mygo-fixture/no-slots' }), 'utf8')
  fs.writeFileSync(path.join(pkgDir, 'src', 'client', 'index.ts'), 'export function apply(ctx: unknown): void { void ctx }\n', 'utf8')
  const result = runCli(['compile', pkgDir, '-o', path.join(pkgDir, 'out')])
  assert.equal(result.status, 1)
  assert.match(result.stderr, /no ctx\.slots\.register/)
})
