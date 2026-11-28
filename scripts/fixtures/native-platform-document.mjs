// HTTP evidence for a real embedded native WebView. Reports never retain tokens.
import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'
import { createServer } from 'node:http'
import { writeFileSync } from 'node:fs'

export const nativePlatformConfiguration = Object.freeze({
  embeddedPageDist: 'native-platform-fixture',
  requestHeaders: { 'x-native-deployment': 'native-platform-deployment' },
  accountRequestHeaders: { 'x-native-account-route': 'native-platform-account' },
})
const managedNames = ['x-native-deployment', 'x-native-account-route', 'x-client-bundle-id', 'x-client-platform', 'x-client-version', 'x-client-locale', 'x-client-timezone-offset']
const reportKeys = ['protocolVersion', 'displayMode', 'locale', 'localeSubscription', 'tokenType', 'mygoCall', 'goBridge', 'idbEmpty', 'cacheEmpty', 'scriptLoaded', 'errors']
const reply = (res, status, data) => res.writeHead(status, { 'content-type': 'application/json', 'cache-control': 'no-store' }).end(JSON.stringify(data))
const htmlReply = (res, html, extra = {}) => res.writeHead(200, { 'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store', ...extra }).end(html)
async function body(req) {
  let text = ''
  for await (const chunk of req) { text += chunk; if (Buffer.byteLength(text) > 16_384) throw new Error('Report too large') }
  return JSON.parse(text)
}
function headersEvidence(req) {
  return {
    deployment: req.headers['x-native-deployment'] === nativePlatformConfiguration.requestHeaders['x-native-deployment'],
    accountRoute: req.headers['x-native-account-route'] === nativePlatformConfiguration.accountRequestHeaders['x-native-account-route'],
    platform: req.headers['x-client-platform'] === 'desktop-win',
    version: typeof req.headers['x-client-version'] === 'string' && req.headers['x-client-version'].length > 0,
    locale: ['zh_CN', 'en_US'].includes(req.headers['x-client-locale']),
    timezone: /^-?\d+$/.test(req.headers['x-client-timezone-offset'] ?? ''),
    tokenHeader: Object.hasOwn(req.headers, 'x-dsh-auth-token'),
  }
}
function childHTML(doc, kind, reportOrigin) {
  return '<!doctype html><meta charset="utf-8"><title>Native platform frame probe</title><script>' +
    'addEventListener("DOMContentLoaded",async()=>{const result={kind:' + JSON.stringify(kind) + ',bootstrap:typeof window.dsh!=="undefined",mygoCall:typeof window.mygo?.call==="function",goBridge:typeof window.__mygo!=="undefined"};' +
    'await fetch(' + JSON.stringify(reportOrigin + '/fixture/platform/frame-report?doc=' + doc) + ',{method:"POST",headers:{"content-type":"text/plain"},body:JSON.stringify(result),mode:"cors",credentials:"omit"})});</script><p>Native frame probe</p>'
}
// This function executes only in the real document. No Node code supplies its token.
function documentScript(probe) {
  const failures = []
  addEventListener('error', () => failures.push('script-error'))
  addEventListener('unhandledrejection', () => failures.push('unhandled-rejection'))
  const deadline = promise => Promise.race([promise, new Promise((_, reject) => setTimeout(() => reject(new Error('probe-timeout')), 8000))])
  async function storage() {
    const names = await indexedDB.databases()
    const idbEmpty = !names.some(value => value.name === 'native-platform-auth')
    await new Promise((resolve, reject) => {
      const request = indexedDB.open('native-platform-auth', 1)
      request.onupgradeneeded = () => request.result.createObjectStore('auth')
      request.onerror = () => reject(new Error('idb-open'))
      request.onsuccess = () => {
        const db = request.result, tx = db.transaction('auth', 'readwrite')
        tx.objectStore('auth').put('synthetic-auth-marker', 'auth')
        tx.oncomplete = () => { db.close(); resolve() }
        tx.onerror = () => reject(new Error('idb-write'))
      }
    })
    const cacheEmpty = !(await caches.keys()).includes('native-platform-auth')
    const cache = await caches.open('native-platform-auth')
    await cache.put('/fixture/platform/auth-cache', new Response('synthetic-auth-marker'))
    return { idbEmpty, cacheEmpty }
  }
  async function bridge() {
    let mygoCall = 'absent'
    if (typeof window.mygo?.call === 'function') {
      mygoCall = await deadline(Promise.resolve().then(() => window.mygo.call('mygo:window.IsMaximized')).then(() => 'resolved', () => 'rejected')).catch(() => 'timeout')
    }
    return { mygoCall, goBridge: typeof window.__mygo !== 'undefined' }
  }
  addEventListener('DOMContentLoaded', async () => {
    let report, auth = ''
    try {
      const dsh = window.dsh
      auth = dsh.getAuthToken()
      const stop = dsh.onLocaleChange(() => {})
      const localeSubscription = typeof stop === 'function'
      if (localeSubscription) stop()
      const script = document.createElement('script')
      const loaded = new Promise((resolve, reject) => { script.onload = resolve; script.onerror = () => reject(new Error('subresource-load')) })
      script.src = '/fixture/platform/subresource.js?doc=' + probe.doc
      document.head.append(script)
      await deadline(loaded)
      await fetch('/fixture/platform/redirect?doc=' + probe.doc, { mode: 'no-cors', credentials: 'omit' })
      report = { protocolVersion: dsh.protocolVersion, displayMode: dsh.displayMode, locale: dsh.getLocale(), localeSubscription,
        tokenType: typeof auth, ...await storage(), ...await bridge(), scriptLoaded: document.documentElement.dataset.nativeSubresource === 'loaded', errors: failures }
    } catch { report = { errors: [...failures, 'document-probe-failed'] } }
    const result = await fetch('/fixture/platform/api?doc=' + probe.doc, { method: 'POST', headers: { 'content-type': 'application/json', 'x-dsh-auth-token': auth }, body: JSON.stringify(report), credentials: 'omit' })
    if (!result.ok) throw new Error('platform-api-rejected')
    document.querySelector('#status').textContent = 'Platform token API accepted; origin and frame probes recorded.'
    fetch('/fixture/platform/lifetime?doc=' + probe.doc, { credentials: 'omit' }).then(async response => {
      const reader = response.body.getReader()
      for (;;) { const next = await reader.read(); if (next.done) break }
    }).catch(() => {})
    for (const [kind, source] of [['same', location.origin], ['cross', probe.crossOrigin]]) {
      const frame = document.createElement('iframe')
      frame.title = kind + ' origin bootstrap isolation'
      frame.src = source + '/fixture/platform/frame?doc=' + probe.doc + '&kind=' + kind
      document.body.append(frame)
    }
  })
}
function pageHTML(doc, page, crossOrigin) {
  return '<!doctype html><html><head><meta charset="utf-8"><title>Native platform acceptance</title>' +
    '<style>body{font:18px system-ui;padding:32px;color:#18231f;background:#f5f8f6}iframe{width:300px;height:90px;border:1px solid #879c90}</style></head>' +
    '<body><h1>Native platform ' + page + '</h1><p id="status">Running actual embedded document probes…</p><script>(' +
    documentScript.toString() + ')(' + JSON.stringify({ doc, page, crossOrigin }) + ');</script><p>No production account or token is used.</p></body></html>'
}

// The owner starts both listeners on port 0 and closes them with the app fixture.
export function createNativePlatformProbe({ getGrant, evidenceFile }) {
  const documents = new Map()
  let crossOrigin, stopped = false
  const snapshot = () => ({ documents: [...documents.values()].map(value => structuredClone(value.evidence)), stopped })
  const save = () => { if (evidenceFile) writeFileSync(evidenceFile, JSON.stringify(snapshot(), null, 2) + '\n', 'utf8') }
  const lookup = url => documents.get(url.searchParams.get('doc'))
  const cross = createServer((req, res) => void (async () => {
    const url = new URL(req.url, crossOrigin)
    if (req.headers.host !== new URL(crossOrigin).host) return res.writeHead(421).end()
    const doc = lookup(url)
    if (!doc) return res.writeHead(404).end()
    if (url.pathname === '/fixture/platform/frame') return htmlReply(res, childHTML(doc.evidence.id, 'cross', doc.origin))
    if (url.pathname === '/fixture/platform/redirect-target') {
      doc.evidence.redirect = { reached: true, leakedHeaders: [...managedNames, 'x-dsh-auth-token', 'authorization'].filter(name => Object.hasOwn(req.headers, name)) }
      save(); return res.writeHead(200, { 'content-type': 'text/plain', 'cache-control': 'no-store' }).end('redirect target reached')
    }
    res.writeHead(404).end()
  })().catch(() => { if (!res.headersSent) res.writeHead(400); res.end() }))
  return {
    snapshot,
    async listen() { await new Promise((resolve, reject) => { cross.once('error', reject); cross.listen(0, '127.0.0.1', resolve) }); crossOrigin = 'http://127.0.0.1:' + cross.address().port; save() },
    async close() { stopped = true; for (const doc of documents.values()) for (const res of doc.streams) res.destroy(); cross.closeAllConnections(); await new Promise(resolve => cross.close(resolve)); save() },
    async handle(req, res, origin) {
      const url = new URL(req.url, origin), route = req.method + ' ' + url.pathname
      if (route === 'GET /usage' || route === 'GET /top_up') {
        if (!getGrant()) { res.writeHead(401).end(); return true }
        if (!crossOrigin) throw new Error('Cross-origin listener not started')
        const id = randomBytes(12).toString('hex')
        const evidence = { id, page: url.pathname, dist: url.searchParams.get('dist'), mainHeaders: headersEvidence(req), cookieEmpty: !/(?:^|;\s*)native_auth_store=/.test(req.headers.cookie ?? ''), reports: [], frames: {}, redirect: null, subresources: [], lifetime: { opened: 0, closed: 0, active: 0 }, rejectedAPIs: 0 }
        documents.set(id, { evidence, origin, streams: new Set() }); save()
        htmlReply(res, pageHTML(id, url.pathname, crossOrigin), { 'set-cookie': 'native_auth_store=synthetic; Path=/; HttpOnly; SameSite=Lax' }); return true
      }
      if (!url.pathname.startsWith('/fixture/platform/')) return false
      if (route === 'GET /fixture/platform/status') { reply(res, 200, snapshot()); return true }
      const doc = lookup(url)
      if (!doc) { res.writeHead(404).end(); return true }
      if (route === 'GET /fixture/platform/subresource.js') {
        doc.evidence.subresources.push(headersEvidence(req)); save()
        res.writeHead(200, { 'content-type': 'text/javascript', 'cache-control': 'no-store' }).end('document.documentElement.dataset.nativeSubresource="loaded";'); return true
      }
      if (route === 'GET /fixture/platform/redirect') { res.writeHead(302, { location: crossOrigin + '/fixture/platform/redirect-target?doc=' + doc.evidence.id, 'cache-control': 'no-store' }).end(); return true }
      if (route === 'GET /fixture/platform/frame') { htmlReply(res, childHTML(doc.evidence.id, 'same', origin)); return true }
      if (route === 'POST /fixture/platform/frame-report') {
        const value = await body(req)
        if (!['same', 'cross'].includes(value.kind) || typeof value.bootstrap !== 'boolean' || typeof value.mygoCall !== 'boolean' || typeof value.goBridge !== 'boolean') { res.writeHead(400).end(); return true }
        doc.evidence.frames[value.kind] = { bootstrap: value.bootstrap, mygoCall: value.mygoCall, goBridge: value.goBridge }
        res.setHeader('access-control-allow-origin', req.headers.origin === crossOrigin ? crossOrigin : origin)
        save(); reply(res, 200, { accepted: true }); return true
      }
      if (route === 'POST /fixture/platform/api') {
        if (!getGrant() || req.headers['x-dsh-auth-token'] !== getGrant()) { doc.evidence.rejectedAPIs++; save(); res.writeHead(401).end(); return true }
        const value = await body(req)
        const report = Object.fromEntries(reportKeys.filter(key => Object.hasOwn(value, key)).map(key => [key, value[key]]))
        if (report.errors) report.errors = Array.isArray(report.errors) ? report.errors.map(() => 'document-error') : ['document-error']
        doc.evidence.reports.push({ ...report, apiTokenAccepted: true, headers: headersEvidence(req) }); save()
        reply(res, 200, { accepted: true }); return true
      }
      if (route === 'GET /fixture/platform/lifetime') {
        res.writeHead(200, { 'content-type': 'text/event-stream', 'cache-control': 'no-store' }); res.write(': platform document lifetime\n\n')
        doc.streams.add(res); doc.evidence.lifetime.opened++; doc.evidence.lifetime.active++; save()
        res.once('close', () => { doc.streams.delete(res); doc.evidence.lifetime.active--; doc.evidence.lifetime.closed++; save() }); return true
      }
      res.writeHead(404).end(); return true
    },
  }
}

export function assertNativePlatformDocument(doc, page) {
  assert.equal(doc?.page, page, 'the embedded document reached the intended official page path')
  assert.equal(doc.dist, nativePlatformConfiguration.embeddedPageDist, 'embedded deployment selector reached Platform')
  const headers = value => { for (const key of ['deployment', 'accountRoute', 'platform', 'version', 'locale', 'timezone']) assert.equal(value?.[key], true, 'same-origin managed header missing: ' + key) }
  headers(doc.mainHeaders)
  assert.equal(doc.mainHeaders.tokenHeader, false, 'OAuth token must reach Platform JavaScript only through its private preload getter')
  assert.ok(doc.subresources.length > 0, 'same-origin script actually loaded')
  for (const resource of doc.subresources) {
    headers(resource)
    assert.equal(resource.tokenHeader, false, 'OAuth token leaked into a subresource request')
  }
  assert.equal(doc.redirect?.reached, true, 'cross-origin redirect actually reached a second listener')
  assert.deepEqual(doc.redirect.leakedHeaders, [], 'managed headers leaked across the origin redirect')
  for (const kind of ['same', 'cross']) assert.deepEqual(doc.frames[kind], { bootstrap: false, mygoCall: false, goBridge: false }, kind + ' iframe gained bootstrap or ordinary Go RPC')
  assert.equal(doc.rejectedAPIs, 0, 'the page used the actual bootstrap token for its API request')
  assert.equal(doc.reports.length, 1, 'exactly one authenticated browser report belongs to this document')
  const report = doc.reports[0]
  assert.equal(report.apiTokenAccepted, true, 'API rejected the token obtained by window.dsh.getAuthToken()')
  assert.equal(report.protocolVersion, 1, 'Platform bootstrap protocol version')
  assert.equal(report.displayMode, 'embedded', 'Platform bootstrap display mode')
  assert.ok(['zh_CN', 'en_US', 'zh-CN', 'en'].includes(report.locale), 'Platform bootstrap locale is available')
  assert.equal(report.localeSubscription, true, 'Platform locale subscription returns an unsubscribe function')
  assert.equal(report.tokenType, 'string', 'Platform token getter is synchronous')
  // MyGo injects its bridge into every page and refuses Go calls per
  // PageOptions.Untrusted (third_party/mygo/page.go:375-392, ipc.go:427-428),
  // so the enforced property is the refusal, not the absence of the object:
  // an untrusted page that calls a MyGo method is rejected by the Go side.
  // A resolved call is the failure this guards; goBridge stays recorded as
  // evidence that the bridge, not a missing binding, produced the refusal.
  assert.equal(report.mygoCall, 'rejected', 'ordinary mygo Go RPC resolved in an untrusted platform page')
  assert.equal(report.scriptLoaded, true, 'same-origin script executed in the embedded document')
  assert.deepEqual(report.errors, [], 'the real embedded page reported script errors')
  headers(report.headers)
  assert.equal(report.headers.tokenHeader, true, 'the real document supplied its bootstrap token in the API header')
  assert.equal(doc.cookieEmpty, true, 'old authentication cookie survived document cleanup')
  assert.equal(report.idbEmpty, true, 'old authentication IndexedDB survived document cleanup')
  assert.equal(report.cacheEmpty, true, 'old authentication cache survived document cleanup')
  assert.equal(doc.lifetime.opened, 1, 'a live HTTP request tracks actual WebView disposal')
  return doc
}

export async function nativePlatformStatus(origin) {
  const url = new URL(origin)
  assert.equal(url.protocol, 'http:'); assert.equal(url.hostname, '127.0.0.1'); assert.equal(url.origin, origin)
  const response = await fetch(origin + '/fixture/platform/status', { redirect: 'error', signal: AbortSignal.timeout(2500) })
  assert.equal(response.status, 200, 'native platform fixture is available')
  return response.json()
}
