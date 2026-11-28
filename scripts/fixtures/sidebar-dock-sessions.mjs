// Durable, keyless SDK Sessions for the native sidebar test. No prompt is sent.
import assert from 'node:assert/strict'
import { createHash, randomUUID } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, realpathSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { officialModule, resolveNativeProfile } from '../../internal/host/dsh/native_profile.mjs'

const args = process.argv.slice(2)
const option = name => { const i = args.indexOf(name); assert.ok(i >= 0 && args[i + 1], name + ' is required'); return args[i + 1] }
const runtime = path.resolve(option('--runtime'))
const scratch = realpathSync(option('--scratch'))
const state = path.join(scratch, 'state')
const project = realpathSync(path.join(scratch, 'project'))
const mode = option('--mode')
assert.ok(['create', 'verify'].includes(mode), 'mode must be create or verify')
const home = path.join(state, 'runtimes', createHash('sha256').update(process.platform === 'win32' ? project.toLowerCase() : project).digest('hex').slice(0, 32))
const receipt = path.join(scratch, 'seeded-sessions.json')
const marker = path.join(home, '.dsh-mygo-owned')
if (mode === 'create') {
  assert.ok(!existsSync(home), 'seed only a fresh isolated runtime')
  mkdirSync(home, { recursive: true })
  writeFileSync(marker, 'dsh-mygo-isolated-state-v1\n')
} else {
  assert.equal(readFileSync(marker, 'utf8'), 'dsh-mygo-isolated-state-v1\n')
}
// Match the native adapter's per-project state. Never inherit the user's home,
// credentials, proxy, or default profile into the installed SDK.
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS', 'TEMP', 'TMP'])
for (const key of Object.keys(process.env)) if (!systemKeys.has(key.toUpperCase())) delete process.env[key]
Object.assign(process.env, {
  HOME: home, USERPROFILE: home, APPDATA: path.join(home, 'appdata'), LOCALAPPDATA: path.join(home, 'localappdata'),
  XDG_CONFIG_HOME: path.join(home, 'config'), XDG_DATA_HOME: path.join(home, 'data'), XDG_CACHE_HOME: path.join(home, 'cache'),
  DSH_HOME: home, DSH_AGENTS_HOME: path.join(home, 'agents'), DSH_TELEMETRY_DISABLED: '1', DSH_PERMISSION_MODE: 'workspace-write',
})
for (const key of ['APPDATA', 'LOCALAPPDATA', 'XDG_CONFIG_HOME', 'XDG_DATA_HOME', 'XDG_CACHE_HOME', 'DSH_AGENTS_HOME']) mkdirSync(process.env[key], { recursive: true })
const environment = {
  get(name) { const value = process.env[name]; return value === undefined ? undefined : { value, source: 'process' } },
  getFrom(name, sources) { return sources.includes('process') ? this.get(name) : undefined },
}
globalThis.__DSH_NATIVE_INTERACTIONS = { approval: (_request, next) => next(), question: (_request, next) => next() }
const { runProfile } = await import(officialModule(runtime, 'dsh', 'lib/profile-boot.js'))
const launch = await resolveNativeProfile(runtime, home)
const { ctx: root } = await runProfile({ ...launch, environment, args: [] })
let result
try {
  const sessions = mode === 'create'
    ? ['first', 'second', 'interactions'].map(name => ({ id: 'sidebar-' + name + '-' + randomUUID(), title: 'Sidebar dock ' + name }))
    : JSON.parse(readFileSync(receipt, 'utf8')).sessions
  assert.equal(new Set(sessions.map(s => s.id)).size, 3, 'three genuinely different Session IDs')
  if (mode === 'create') {
    for (const session of sessions) {
      const created = await root.sessionController.create({ cwd: project, sessionId: session.id })
      assert.equal(created.sessionId, session.id, 'SDK creates the exact requested identity')
      const renamed = await root.sessionController.rename({ sessionId: session.id, title: session.title })
      assert.equal(renamed.title, session.title)
    }
  }
  const { items } = await root.sessionController.list({})
  assert.deepEqual(items.map(s => s.sessionId).sort(), sessions.map(s => s.id).sort(), 'isolated SDK contains exactly the three fixture Sessions')
  const persisted = []
  for (const session of sessions) {
    const row = items.find(item => item.sessionId === session.id)
    assert.ok(row, 'the SDK lists the requested Session')
    const inspection = await root.sessionController.inspect(session.id)
    const title = inspection.events.findLast(event => event.type === 'session/title')?.data?.title
    assert.equal(title, session.title, 'stable SDK title is durable')
    assert.equal(inspection.meta.id, session.id)
    assert.equal(path.resolve(inspection.meta.cwd), project)
    assert.ok(!inspection.events.some(event => ['user/message', 'turn/start', 'request/header'].includes(event.type)), 'fixture never starts a model turn')
    persisted.push({ id: session.id, title, eventTypes: inspection.events.map(event => event.type) })
  }
  result = { runtime, home, project, sessions, persisted, coldReadVerified: mode === 'verify', promptsSent: 0 }
} finally {
  await root.fiber.dispose()
}
// The parent reads only after this process exits, proving journal flush/release.
writeFileSync(receipt, JSON.stringify(result, null, 2) + '\n', 'utf8')
console.log('SDK sidebar Session fixtures ' + mode + ': ' + result.sessions.length)
