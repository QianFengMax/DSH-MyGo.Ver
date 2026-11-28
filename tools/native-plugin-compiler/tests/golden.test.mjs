/**
 * Golden tests: the three real official package fixtures plus the synthetic
 * IR-feature fixture compile to stable artifacts.
 *
 * Regenerate after an intentional compiler change:
 *   UPDATE_GOLDEN=1 node --test tests/golden.test.mjs
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { GOLDEN_FIXTURES, fixturesDir, makeTempDir, runCli } from './helpers.mjs'

const UPDATE = process.env.UPDATE_GOLDEN === '1'
const ARTIFACTS = ['plugin.ir.json', 'logic.js', 'coverage.json']

for (const fixture of GOLDEN_FIXTURES) {
  const name = fixture.name
  test(`golden: ${name}`, () => {
    const pkgDir = path.join(fixturesDir, name)
    const expectedDir = path.join(pkgDir, 'expected')
    const outDir = makeTempDir(`golden-${name}`)
    const result = runCli(['compile', pkgDir, '-o', outDir, ...fixture.args])
    assert.equal(result.status, 0, `compile failed:\n${result.stderr}`)

    for (const artifact of ARTIFACTS) {
      const actual = fs.readFileSync(path.join(outDir, artifact), 'utf8')
      const expectedPath = path.join(expectedDir, artifact)
      if (UPDATE) {
        fs.mkdirSync(expectedDir, { recursive: true })
        fs.writeFileSync(expectedPath, actual, 'utf8')
        continue
      }
      assert.ok(fs.existsSync(expectedPath), `missing golden ${expectedPath} (run UPDATE_GOLDEN=1)`)
      const expected = fs.readFileSync(expectedPath, 'utf8')
      assert.equal(actual, expected, `${name}/${artifact} differs from golden`)
    }
  })
}
