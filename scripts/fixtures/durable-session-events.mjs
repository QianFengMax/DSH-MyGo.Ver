// Read-only evidence for native fixture tests. Session contents are JSON data;
// only named functions from the fixed installed SDK modules are evaluated.
import { readFileSync, readdirSync, lstatSync, realpathSync } from 'node:fs'
import path from 'node:path'
import { Script, createContext } from 'node:vm'
import { zstdDecompressSync } from 'node:zlib'

export const durableEventTypes = Object.freeze({
  modelSelection: 'model/selection',
  agentPreset: 'agent-preset/selected',
  permissions: 'permission/preset',
  sandboxMode: 'sandbox/mode',
  approvalPolicy: 'approval/policy',
})

function fail(message, code = 'DURABLE_SESSION_INVALID') {
  throw Object.assign(new Error(message), { code })
}
function record(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
}
function installedFunction(source, name) {
  const marker = `function ${name}(`
  const start = source.indexOf(marker)
  const end = source.indexOf('\n}', start) + 2
  if (start < 0 || end <= start || (start > 0 && source[start - 1] !== '\n')) {
    fail(`Installed SDK has no supported top-level ${name} implementation`, 'SDK_READER_UNSUPPORTED')
  }
  return source.slice(start, end)
}
function sdkFunctions(runtime) {
  const packageRoot = path.join(path.resolve(runtime), 'node_modules', '@deepseek-ai')
  const persistence = path.join(packageRoot, 'dsh-session-persistence-jsonl', 'lib', 'index.js')
  const controller = path.join(packageRoot, 'dsh-api-session-controller', 'lib', 'index.js')
  const source = readFileSync(persistence, 'utf8')
  const magic = source.match(/^const ZSTD_MAGIC = (\d+);$/m)
  if (!magic) fail('Installed SDK Zstandard signature is unavailable', 'SDK_READER_UNSUPPORTED')
  const modelSource = readFileSync(controller, 'utf8')
  const code = [
    '"use strict";',
    `const ZSTD_MAGIC = ${magic[1]};`,
    installedFunction(source, 'scanZstdFrames'),
    installedFunction(modelSource, 'sameSelection'),
    installedFunction(modelSource, 'applyModelSelectionProjection'),
    '({ scanZstdFrames, applyModelSelectionProjection })',
  ].join('\n')
  // No session path, id, JSON text or event data is interpolated into this code.
  return new Script(code, { filename: 'installed-sdk-durable-reader' }).runInContext(createContext(), { timeout: 1000 })
}
function contained(root, target) {
  const relative = path.relative(root, target)
  return relative !== '..' && !relative.startsWith('..' + path.sep) && !path.isAbsolute(relative)
}
function validateHeader(header, id, file) {
  if (!record(header) || header.type !== 'session' || header.version !== 4 || header.id !== id) {
    fail(`Invalid v4 session identity in ${file}`)
  }
  if (!Number.isSafeInteger(header.createdAt) || header.createdAt < 0 || typeof header.isSeeded !== 'boolean' || Object.hasOwn(header, 'seedLength')) {
    fail(`Invalid v4 session header in ${file}`)
  }
  if (header.cwd !== undefined && (typeof header.cwd !== 'string' || !path.isAbsolute(header.cwd))) fail(`Invalid session cwd in ${file}`)
  if (header.parentSession !== undefined && typeof header.parentSession !== 'string') fail(`Invalid parent session in ${file}`)
  if (header.origin !== undefined && header.origin !== 'subagent') fail(`Invalid session origin in ${file}`)
  if (header.delegationDepth !== undefined && (!Number.isSafeInteger(header.delegationDepth) || header.delegationDepth < 0)) fail(`Invalid delegation depth in ${file}`)
  if (header.agentPreset !== undefined && typeof header.agentPreset !== 'string') fail(`Invalid header agent preset in ${file}`)
}
function validateEvent(event, seq, file) {
  const keys = new Set(['type', 'seq', 'time', 'data', 'surfaceOp', 'sourceEventSeqs', 'ignorable'])
  if (!record(event) || Object.keys(event).some(key => !keys.has(key)) || event.seq !== seq || !Number.isSafeInteger(event.seq) || Object.is(event.seq, -0) || typeof event.type !== 'string' || !event.type || event.type === 'session' || !Number.isSafeInteger(event.time) || !Object.hasOwn(event, 'data') || (event.ignorable !== undefined && event.ignorable !== true)) {
    fail(`Invalid or noncontiguous session event ${seq} in ${file}`)
  }
  if (event.type === durableEventTypes.modelSelection && (!record(event.data) || typeof event.data.provider !== 'string' || !event.data.provider || typeof event.data.model !== 'string' || !event.data.model || (event.data.reasoningEffort !== undefined && (typeof event.data.reasoningEffort !== 'string' || !event.data.reasoningEffort)))) {
    fail(`Invalid model selection event ${seq} in ${file}`)
  }
  if (event.type === durableEventTypes.agentPreset && (!record(event.data) || typeof event.data.agentPreset !== 'string' || !event.data.agentPreset)) fail(`Invalid agent preset event ${seq} in ${file}`)
}

// runtime: installed DSH project containing node_modules/@deepseek-ai.
// sessionRoot: the owning project runtime's sessions directory, not its cache.
// All methods are synchronous so fixture eventually() callbacks can use them.
// Missing, ambiguous, corrupt, torn or wrong-session journals throw; none pass.
export function createDurableReader(runtime, sessionRoot) {
  const root = realpathSync(path.resolve(sessionRoot))
  if (!lstatSync(root).isDirectory()) fail('sessionRoot must be a directory')
  const { scanZstdFrames, applyModelSelectionProjection } = sdkFunctions(runtime)
  function locate(id) {
    if (typeof id !== 'string' || !/^[A-Za-z0-9][A-Za-z0-9._-]{0,199}$/.test(id)) fail('Invalid session id')
    const matches = []
    // The official store layout is sessions/<encoded project>/<session id>/.
    // Directory names are enumerated as data; never glob or execute the id.
    for (const project of readdirSync(root, { withFileTypes: true })) {
      if (!project.isDirectory() || project.isSymbolicLink()) continue
      const directory = path.join(root, project.name, id)
      const file = path.join(directory, 'session.v4.jsonl.zstd')
      try {
        const dirStat = lstatSync(directory), fileStat = lstatSync(file)
        if (!dirStat.isDirectory() || dirStat.isSymbolicLink() || !fileStat.isFile() || fileStat.isSymbolicLink()) fail(`Unsupported session artifact ${file}`)
        const resolved = realpathSync(file)
        if (!contained(root, resolved)) fail('Session artifact escaped sessionRoot')
        matches.push(resolved)
      } catch (error) {
        if (error.code !== 'ENOENT') throw error
      }
    }
    if (matches.length !== 1) fail(`Expected one durable journal for ${id}; found ${matches.length}`, matches.length ? 'DURABLE_SESSION_AMBIGUOUS' : 'ENOENT')
    return matches[0]
  }
  function readSession(id) {
    const file = locate(id)
    const bytes = readFileSync(file)
    const { frames, tornStart } = scanZstdFrames(bytes)
    if (tornStart !== undefined) fail(`Incomplete final session frame at byte ${tornStart}`, 'DURABLE_SESSION_INCOMPLETE')
    if (!frames.length) fail(`Empty durable session ${id}`)
    const chunks = frames.map(({ start, end }) => zstdDecompressSync(bytes.subarray(start, end)))
    const text = new TextDecoder('utf-8', { fatal: true }).decode(Buffer.concat(chunks))
    if (!text.endsWith('\n')) fail(`Incomplete session JSONL record in ${file}`, 'DURABLE_SESSION_INCOMPLETE')
    const lines = text.slice(0, -1).split('\n')
    const [header, ...events] = lines.map((line, index) => {
      try { return JSON.parse(line) } catch { fail(`Invalid JSON record ${index} in ${file}`) }
    })
    validateHeader(header, id, file)
    const latest = Object.fromEntries(Object.keys(durableEventTypes).map(key => [key, null]))
    const byType = new Map(Object.entries(durableEventTypes).map(([key, type]) => [type, key]))
    let modelSelection = { lastUsed: null, pending: null }
    events.forEach((event, seq) => {
      validateEvent(event, seq, file)
      modelSelection = applyModelSelectionProjection(modelSelection, event)
      const key = byType.get(event.type)
      if (key) latest[key] = { file, type: event.type, seq: event.seq, time: event.time, data: event.data, event }
    })
    return { file, header, events, lastSeq: events.length - 1, frameCount: frames.length, latest, modelSelection: structuredClone(modelSelection) }
  }
  return Object.freeze({
    types: durableEventTypes,
    readSession,
    readEvents: id => readSession(id).events,
    readLatest: id => readSession(id).latest,
  })
}
