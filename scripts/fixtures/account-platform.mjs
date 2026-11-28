// Loopback Platform and model authority for an isolated native UI test only.
// The SDK owns authorization state, callback admission, persistence and logout.
// No request/header/credential bodies are printed or written by this fixture.
import { createHash, randomBytes } from 'node:crypto'
import { appendFileSync, existsSync, readFileSync, realpathSync, writeFileSync } from 'node:fs'
import { writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { basename, dirname, join, resolve } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { createNativePlatformProbe, nativePlatformConfiguration } from './native-platform-document.mjs'

export const nativeAccountFixture = Object.freeze({
  name: 'Local Fixture', contact: 'local@example.invalid', recharge: '4.20', bonus: '1.25',
  bonusTitle: '本机验收赠金已到账', bonusOrder: 'native-local-bonus-1',
  model: 'deepseek-flash', holdPrompt: '校验退出会中断账号任务', holdReply: '账号任务正在运行。',
})
const ttlSeconds = 120
function loopbackOrigin(input) {
  if (!/^http:\/\/127\.0\.0\.1:[1-9]\d{0,4}$/.test(input) || new URL(input).origin !== input) {
    throw new Error('Expected an explicit 127.0.0.1 HTTP fixture origin')
  }
  return input
}

// Call only after the first isolated app closes, so both Node runtimes pick up
// the changed origin on restart, before the UI initiates any authorization.
export function patchNativeAccountFixture(testRoot, origin, { platform = false } = {}) {
  origin = loopbackOrigin(origin)
  const root = realpathSync(testRoot)
  if (!/^(admin|account)-e2e-[a-z0-9]{6,}$/i.test(basename(root)) || basename(dirname(root)) !== '.research') {
    throw new Error('Only patch a disposable .research/admin-e2e-* or account-e2e-* directory')
  }
  const home = join(root, 'state', 'admin')
  const patch = join(home, 'profiles', 'native-desktop', 'cordis.patch.yml')
  if (realpathSync(patch) !== patch || existsSync(join(home, '.credentials.yaml'))) {
    throw new Error('Refusing a redirected or already-credentialed fixture profile')
  }
  const source = readFileSync(patch, 'utf8')
  if (!source.includes('id: bridge-interactions') || !source.includes('id: agent-preset-registry') || source.includes('# native-account-fixture')) {
    throw new Error('Expected a first-run native desktop SDK profile')
  }
  const extra = platform ? Object.entries(nativePlatformConfiguration).map(([key, value]) => '    ' + key + ': ' + JSON.stringify(value)).join('\n') + '\n' : ''
  appendFileSync(patch, `\n# native-account-fixture: disposable loopback identity and inference\n- id: deepseek-account\n  config:\n    platformOrigin: ${JSON.stringify(origin)}\n    inferenceOrigin: ${JSON.stringify(origin)}\n    allowLoopbackHttp: true\n    rewriteBrowserOrigin: true\n${extra}- id: llm-deepseek-account\n  config:\n    baseURL: ${JSON.stringify(origin)}\n`, 'utf8')
}

export async function nativeAccountFixtureStatus(origin) {
  const response = await fetch(`${loopbackOrigin(origin)}/fixture/status`, { redirect: 'error', signal: AbortSignal.timeout(2500) })
  if (!response.ok) throw new Error(`Platform fixture status returned ${response.status}`)
  return response.json()
}
export async function waitNativeAccountFixture(origin, predicate, timeout = 15_000) {
  const deadline = Date.now() + timeout
  let snapshot
  do {
    snapshot = await nativeAccountFixtureStatus(origin)
    if (predicate(snapshot)) return snapshot
    await delay(100)
  } while (Date.now() < deadline)
  throw new Error('Timed out waiting for Platform fixture state: ' + JSON.stringify(snapshot))
}
export async function completeNativeAccountFixture(origin, attempt, invalidState = false) {
  const response = await fetch(`${loopbackOrigin(origin)}/fixture/authorize`, {
    method: 'POST', headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ attempt, invalidState }), redirect: 'error', signal: AbortSignal.timeout(14_000),
  })
  if (!response.ok) throw new Error(`Platform fixture callback control returned ${response.status}`)
  return response.json() // { callbackStatus }; never state, code, verifier or grant.
}

async function jsonBody(req, limit = 128 * 1024) {
  const chunks = []
  let bytes = 0
  for await (const chunk of req) {
    bytes += chunk.length
    if (bytes > limit) throw new Error('Fixture body exceeds its limit')
    chunks.push(chunk)
  }
  return JSON.parse(Buffer.concat(chunks))
}
function reply(res, status, data) {
  return res.writeHead(status, { 'content-type': 'application/json', 'cache-control': 'no-store' }).end(JSON.stringify(data))
}
const platform = (res, biz_data) => reply(res, 200, { code: 0, data: { biz_code: 0, biz_data } })
const token = () => randomBytes(32).toString('base64url')
function evidencePaths(testRoot) {
  if (typeof testRoot !== 'string' || !testRoot) return { statusFile: null, signOutFile: null }
  const root = realpathSync(testRoot)
  if (!/^(admin|account)-e2e-[a-z0-9]{6,}$/i.test(basename(root)) || basename(dirname(root)) !== '.research') {
    throw new Error('Fixture evidence must stay inside a disposable .research/admin-e2e-* or account-e2e-* directory')
  }
  return {
    statusFile: join(root, 'account-fixture-status.json'),
    signOutFile: join(root, 'account-signout-result.json'),
  }
}
function writeEvidence(file, value) {
  if (!file) return
  try { writeFileSync(file, `${JSON.stringify(value, null, 2)}\n`, 'utf8') } catch {}
}
function validCallback(value) {
  if (typeof value !== 'string' || !/^http:\/\/127\.0\.0\.1:[1-9]\d{0,4}\/oauth\/callback$/.test(value)) return false
  try { return `${new URL(value).origin}/oauth/callback` === value } catch { return false }
}

export function createNativeAccountPlatform(options = {}) {
  const fixture = nativeAccountFixture
  const { statusFile, signOutFile } = evidencePaths(options.evidenceRoot)
  const attempts = new Map()
  let attemptNumber = 0
  let grant = null
  const platformProbe = options.platform ? createNativePlatformProbe({ getGrant: () => grant, evidenceFile: options.evidenceRoot ? join(realpathSync(options.evidenceRoot), 'platform-http-evidence.json') : undefined }) : null
  let exchanges = 0, profiles = 0, balances = 0, bonusReads = 0, bonusAcks = 0, logouts = 0
  let running = 0, interrupted = 0
  const status = () => {
    const attempt = attempts.get(attemptNumber)
    return { attempt: attemptNumber, phase: attempt?.phase ?? 'idle', exchanges, profiles, balances, bonusReads, bonusAcks, logouts, running, interrupted }
  }
  const asyncHandler = async (req, res) => {
    const origin = `http://127.0.0.1:${server.address().port}`
    if (req.headers.host !== new URL(origin).host) return res.writeHead(421).end()
    if (platformProbe && await platformProbe.handle(req, res, origin)) return
    const route = `${req.method} ${new URL(req.url, origin).pathname}`
    switch (route) {
      case 'GET /fixture/status': {
        const snapshot = status()
        writeEvidence(statusFile, snapshot)
        return reply(res, 200, snapshot)
      }
      case 'GET /dsh/authorize':
        // The native app may open a browser automatically. Leaving this page
        // passive lets the tester exercise Cancel before simulating consent.
        return res.writeHead(200, { 'content-type': 'text/plain; charset=utf-8', 'cache-control': 'no-store' }).end('Local native authorization fixture; no production account is connected.')
      case 'GET /dsh/authorized':
        return res.writeHead(200, { 'content-type': 'text/plain; charset=utf-8', 'cache-control': 'no-store' }).end('Local fixture authorization complete.')
      case 'POST /auth-api/v0/dsh/auth_init': {
        const request = await jsonBody(req)
        if (!validCallback(request.redirect_uri) || request.login_source !== 'desktop' || request.code_challenge_method !== 'S256' ||
            !/^[A-Za-z0-9_-]{43}$/.test(request.code_challenge) || typeof request.state !== 'string' || !request.state || request.state.length > 512 ||
            Object.hasOwn(request, 'code_verifier')) return res.writeHead(400).end()
        const id = ++attemptNumber
        attempts.set(id, { phase: 'waiting-browser', code: token(), callback: request.redirect_uri, state: request.state, challenge: request.code_challenge, deadline: Date.now() + ttlSeconds * 1000 })
        if (attempts.size > 16) attempts.delete(attempts.keys().next().value)
        return platform(res, { authorize_url: `${origin}/dsh/authorize`, authorize_id: `local-test-${id}`, expires_in: ttlSeconds })
      }
      case 'POST /fixture/authorize': {
        if (!req.headers['content-type']?.startsWith('application/json') || req.headers.origin && req.headers.origin !== origin) return res.writeHead(403).end()
        const { attempt: id, invalidState = false } = await jsonBody(req)
        const attempt = attempts.get(id)
        if (!attempt || id !== attemptNumber || attempt.phase !== 'waiting-browser' || attempt.pending || attempt.deadline <= Date.now()) return res.writeHead(409).end()
        attempt.pending = true
        try {
          const callback = new URL(attempt.callback)
          callback.searchParams.set('state', invalidState ? `invalid-${token()}` : attempt.state)
          callback.searchParams.set('code', attempt.code)
          const response = await fetch(callback, { redirect: 'manual', signal: AbortSignal.timeout(12_000) })
          await response.body?.cancel()
          if (response.status === 302) {
            const location = new URL(response.headers.get('location') ?? '', attempt.callback)
            if (location.origin !== origin || location.pathname !== '/dsh/authorized') return res.writeHead(502).end()
          }
          return reply(res, 200, { callbackStatus: response.status })
        } catch {
          return res.writeHead(502).end()
        } finally { attempt.pending = false }
      }
      case 'POST /auth-api/v0/dsh/auth_exchange': {
        const request = await jsonBody(req)
        const attempt = attempts.get(attemptNumber)
        if (!attempt?.pending || attempt.phase !== 'waiting-browser' || attempt.deadline <= Date.now() || request.code !== attempt.code ||
            request.redirect_uri !== attempt.callback || typeof request.code_verifier !== 'string' ||
            createHash('sha256').update(request.code_verifier).digest('base64url') !== attempt.challenge) return res.writeHead(400).end()
        attempt.phase = 'exchanged'
        exchanges++
        grant = token()
        return platform(res, { token: grant, authorized_url: `${origin}/dsh/authorized` })
      }
    }
    if (!grant || req.headers['x-dsh-auth-token'] !== grant) return res.writeHead(401).end()
    switch (route) {
      case 'GET /auth-api/v0/users/current':
        profiles++
        return platform(res, { id: 'native-fixture-user', email: fixture.contact, id_profile: { name: fixture.name } })
      case 'GET /api/v0/users/get_user_summary':
        balances++
        return platform(res, { normal_wallets: [{ currency: 'CNY', balance: fixture.recharge }], bonus_wallets: [{ currency: 'CNY', balance: fixture.bonus }] })
      case 'GET /api/v0/users/get_unnotified_bonuses':
        bonusReads++
        return platform(res, bonusAcks ? [] : [{ order_id: fixture.bonusOrder, title: fixture.bonusTitle, expires_at: null, msg: '这是一笔本机测试赠金。' }])
      case 'POST /api/v0/users/ack_bonus_notified': {
        const { order_id } = await jsonBody(req)
        if (order_id !== fixture.bonusOrder) return res.writeHead(400).end()
        bonusAcks++
        return platform(res, null)
      }
      case 'POST /auth-api/v0/users/logout': {
        logouts++
        grant = null
        const snapshot = status()
        writeEvidence(statusFile, snapshot)
        writeEvidence(signOutFile, {
          platformRevocation: { path: '/auth-api/v0/users/logout', httpStatus: 200, code: 0, bizCode: 0, grantRevoked: true },
          status: snapshot,
        })
        return platform(res, null)
      }
      case 'GET /models':
        return reply(res, 200, { data: [{ id: fixture.model, api_capabilities: { anthropic_messages: {} }, input_modalities: ['text'], output_modalities: ['text'] }] })
      case 'POST /v1/messages': {
        const payload = await jsonBody(req, 4 * 1024 * 1024)
        const last = JSON.stringify(payload.messages?.at(-1) ?? {})
        const hold = !last.includes('Generate the session title') && last.includes(fixture.holdPrompt)
        res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-store' })
        const emit = (type, fields = {}) => res.write(`event: ${type}\ndata: ${JSON.stringify({ type, ...fields })}\n\n`)
        emit('message_start', { message: { id: 'msg_native_account_fixture', type: 'message', role: 'assistant', model: payload.model, content: [], stop_reason: null, stop_sequence: null, usage: { input_tokens: 20, output_tokens: 0 } } })
        emit('content_block_start', { index: 0, content_block: { type: 'text', text: '' } })
        emit('content_block_delta', { index: 0, delta: { type: 'text_delta', text: hold ? fixture.holdReply : '本机账号模型验收' } })
        const finish = () => {
          emit('content_block_stop', { index: 0 })
          emit('message_delta', { delta: { stop_reason: 'end_turn', stop_sequence: null }, usage: { output_tokens: 8 } })
          emit('message_stop')
          res.end()
        }
        if (!hold) return finish()
        running++
        let finished = false
        const timer = setTimeout(() => { finished = true; finish() }, 90_000)
        res.once('close', () => {
          clearTimeout(timer)
          running--
          if (!finished) interrupted++
          writeEvidence(statusFile, status())
        })
        return
      }
      default:
        return res.writeHead(404).end()
    }
  }
  const server = createServer((req, res) => void asyncHandler(req, res).catch(() => {
    if (!res.headersSent) res.writeHead(400)
    res.end()
  }))
  server.platformProbe = platformProbe
  writeEvidence(statusFile, status())
  return server
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const portFile = process.argv[2]
  const evidenceRoot = process.argv[3]
  if (!portFile) throw new Error('Usage: node account-platform.mjs <fresh port file> [evidence root]')
  const server = createNativeAccountPlatform({ evidenceRoot, platform: process.argv[4] === '--platform' })
  if (server.platformProbe) await server.platformProbe.listen()
  const stop = async () => {
    server.closeAllConnections()
    await Promise.all([new Promise(resolve => server.close(resolve)), server.platformProbe?.close()])
  }
  process.once('SIGTERM', () => void stop())
  process.once('SIGINT', () => void stop())
  server.listen(0, '127.0.0.1', () => writeFile(portFile, String(server.address().port), { flag: 'wx' }).catch(() => {
    console.error('Account fixture could not write its fresh port file')
    void stop().finally(() => { process.exitCode = 1 })
  }))
}
