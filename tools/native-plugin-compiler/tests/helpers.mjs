/** Test helpers: locate the built CLI, the fixture tree and the repo root. */
import { spawnSync } from 'node:child_process'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'

export const toolDir = path.resolve(import.meta.dirname, '..')
export const repoRoot = path.resolve(toolDir, '..', '..')
export const fixturesDir = path.join(repoRoot, 'tests', 'native-plugin', 'fixtures')
export const cliPath = path.join(toolDir, 'dist', 'cli.js')

/** Fixtures whose expected output is a golden, with the extra CLI arguments. */
export const GOLDEN_FIXTURES = [
  // `--apply-effects report`: these real packages wire official services in
  // apply() (configForms, reflect.provide). The fixture exists to prove the
  // render surface; the unbound side effects are recorded in
  // coverage.deferred.applySideEffects instead of failing the compile.
  { name: 'ui-settings-shell', args: ['--apply-effects', 'report'] },
  { name: 'ui-settings-agent-loop', args: ['--apply-effects', 'report'] },
  { name: 'ui-settings-session-log', args: ['--apply-effects', 'report'] },
  { name: 'ui-action-cards', args: ['--include-components', 'SettingsRow', '--apply-effects', 'report'] },
  // np-schema acceptance samples: the schema layer (slot domains + the new
  // registration options) must compile on its own, without an escape hatch.
  { name: 'ui-brand-official-hoc', args: [] },
  { name: 'ui-jobs-store-locale', args: [] },
  { name: 'ui-settings-models-settings', args: [] },
  { name: 'ui-action-cards-inject-hoc-remote', args: [] },
  { name: 'ui-sidebar-right-rightbar', args: [] },
  { name: 'ui-workspace-domains', args: [] },
  { name: 'ui-approval-chain', args: [] },
  { name: 'ui-conversation-chain-factory', args: [] },
  { name: 'ir-features', args: [] },
  { name: 'css-gaps', args: [] },
  { name: 'css-gap-row-column', args: [] },
  { name: 'css-gradient', args: [] },
  { name: 'css-shadow', args: [] },
  { name: 'structure', args: [] },
  { name: 'layout-fields', args: [] },
  { name: 'node-props', args: ['--react-node-props'] },
]

/** Fixtures that must fail compilation with `file:line` and an explanation. */
export const NEGATIVE_FIXTURES = [
  { name: 'negative-unknown-tag', file: 'Bad.tsx', message: /tag 'marquee' is not supported/ },
  { name: 'negative-unsupported-css', file: 'Bad.module.css', message: /position: sticky is not lowered/ },
  { name: 'negative-padding-vw', file: 'Bad.module.css', message: /unsupported length '2vw'/ },
  { name: 'negative-unsupported-hook', file: 'Bad.tsx', message: /React hook 'useTransition' is not supported/ },
  { name: 'negative-react-node', file: 'Bad.tsx', message: /props\.renderFactorySlot\(\) produces ReactNode content/ },
  { name: 'negative-slot-name', file: 'Bad.tsx', message: /renderSlot needs a static string slot name/ },
  { name: 'negative-current-color', file: 'Bad.module.css', message: /currentColor resolves to different inherited colors/ },
  { name: 'negative-shadow-layers', file: 'Bad.module.css', message: /has more than the four lengths x y blur spread/ },
  { name: 'negative-shadow-spread', file: 'Bad.module.css', message: /box-shadow spread 2000000px is outside the ±1000000 DIP range/ },
  { name: 'negative-gradient-radial', file: 'Bad.module.css', message: /radial gradient is not supported/ },
  { name: 'negative-gradient-positions', file: 'Bad.module.css', message: /gradient stop positions must be non-decreasing/ },
  { name: 'negative-gradient-angle', file: 'Bad.module.css', message: /linear-gradient direction 'to top right' is not supported/ },
  // np-schema loud-failure gates: these used to be recorded as notes / ignored.
  { name: 'negative-usestore', file: 'Bad.tsx', message: /props\.useStore\(selector\) needs the component's registration to declare a `store:` seat/ },
  { name: 'negative-registerfactory', file: 'index.ts', message: /slots\.registerFactory option 'bogus' is not an official factory option/ },
  { name: 'negative-configforms-apply', file: 'index.ts', message: /apply\(\) reads 'ctx\.configForms\.get'/ },
  { name: 'negative-contextmenus-apply', file: 'index.ts', message: /apply\(\) reads 'ctx\.contextMenus\.register'/ },
  { name: 'negative-renderslotchain', file: 'Bad.tsx', message: /props\.renderSlotChain\(\) produces ReactNode content; only a direct call in a render position is lowered/ },
  { name: 'negative-usefactoryslot', file: 'Bad.tsx', message: /useFactorySlot's default component is only lowered inside a registerFactory definition body/ },
]

export function runCli(args, options = {}) {
  const result = spawnSync(process.execPath, [cliPath, ...args], {
    encoding: 'utf8',
    cwd: options.cwd ?? repoRoot,
    timeout: 120_000,
  })
  return { status: result.status, stdout: result.stdout ?? '', stderr: result.stderr ?? '' }
}

export function makeTempDir(label) {
  return fs.mkdtempSync(path.join(os.tmpdir(), `np-${label}-`))
}

export function readJson(file) {
  return JSON.parse(fs.readFileSync(file, 'utf8'))
}

export function listOutputs(outDir) {
  if (!fs.existsSync(outDir)) return []
  return fs.readdirSync(outDir).sort()
}
