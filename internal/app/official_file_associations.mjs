/** Isolated MyGo carrier for the installed official Host file-association implementation. */
import { createRequire } from 'node:module'
import { isAbsolute, join, resolve } from 'node:path'
import { stat } from 'node:fs/promises'
import { pathToFileURL } from 'node:url'

// One newline-delimited request; the pipe stays open for the caller lifetime.
function requestLine(lifetime) {
  return new Promise((resolve, reject) => {
    let input = ''
    let bytes = 0
    let complete = false
    const fail = error => {
      complete = true
      lifetime.abort(error)
      reject(error)
    }
    process.stdin.setEncoding('utf8')
    process.stdin.on('data', chunk => {
      if (complete) return fail(new Error('Unexpected file action request data'))
      const newline = chunk.indexOf('\n')
      const part = newline === -1 ? chunk : chunk.slice(0, newline)
      bytes += Buffer.byteLength(part)
      if (bytes > 65536) return fail(new Error('File action request is too large'))
      if (newline !== -1 && newline !== chunk.length - 1) {
        return fail(new Error('Unexpected file action request data'))
      }
      input += part
      if (newline !== -1) {
        complete = true
        resolve(input)
        input = ''
      }
    })
    process.stdin.on('end', () => fail(new Error('File action caller disconnected')))
    process.stdin.on('error', fail)
  })
}

async function request(lifetime) {
  const value = JSON.parse(await requestLine(lifetime))
  if (value === null || typeof value !== 'object'
    || !['list-file-apps', 'open', 'open-with', 'reveal'].includes(value.operation)
    || typeof value.path !== 'string' || value.path.length === 0 || !isAbsolute(value.path)
    || (value.operation === 'open-with' && (typeof value.application !== 'string' || value.application.length === 0))) {
    throw new Error('Invalid file action request')
  }
  const path = resolve(value.path)
  if (!(await stat(path)).isFile()) throw new Error('File action requires an existing file')
  return { ...value, path }
}

const lifetime = new AbortController()

try {
  // Staged as a module, root is the first argument; --eval callers pass it as
  // process.argv[1].
  const root = process.argv[2] ?? process.argv[1]
  if (typeof root !== 'string' || !isAbsolute(root)) throw new Error('Installed DSH runtime is unavailable')
  const input = await request(lifetime)
  const require = createRequire(pathToFileURL(join(root, 'package.json')))
  const native = await import(pathToFileURL(require.resolve('@deepseek-ai/dsh-native-command')).href)
  const signal = AbortSignal.any([lifetime.signal, AbortSignal.timeout(25000)])
  signal.throwIfAborted()
  let applications
  switch (input.operation) {
    case 'list-file-apps':
      applications = await native.nativeFileApplications(input.path, signal)
      break
    case 'open':
      await native.openNativeAssociatedPath(input.path, signal)
      break
    case 'open-with':
      // The official implementation rechecks the current handlers before invoking one.
      await native.openNativeFileApplication(input.path, input.application, signal)
      break
    case 'reveal':
      await native.revealNativePath(input.path, signal)
      break
  }
  signal.throwIfAborted()
  process.stdout.write(JSON.stringify({ ok: true, ...(applications === undefined ? {} : { applications }) }))
} catch (error) {
  process.stdout.write(JSON.stringify({ ok: false, message: error instanceof Error ? error.message : String(error) }))
  process.exitCode = 1
} finally {
  // Successful requests must exit even while the caller keeps its pipe open.
  process.stdin.destroy()
}
