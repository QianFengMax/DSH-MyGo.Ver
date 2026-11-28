// These checks test fixture transport and acceptance failures, not the native host.
import assert from 'node:assert/strict'
import { createServer } from 'node:http'
import test from 'node:test'
import { setTimeout as delay } from 'node:timers/promises'
import { createNativePlatformProbe, assertNativePlatformDocument, nativePlatformConfiguration } from './native-platform-document.mjs'

const headers = { ...nativePlatformConfiguration.requestHeaders, ...nativePlatformConfiguration.accountRequestHeaders,
  'x-client-bundle-id': '', 'x-client-platform': 'desktop-win', 'x-client-version': '1.2.3', 'x-client-locale': 'zh_CN', 'x-client-timezone-offset': '28800' }
const goodReport = { protocolVersion: 1, displayMode: 'embedded', locale: 'zh_CN', localeSubscription: true, tokenType: 'string',
  mygoCall: 'rejected', goBridge: true, idbEmpty: true, cacheEmpty: true, scriptLoaded: true, errors: [] }
async function until(check) {
  const end = Date.now() + 3000
  do { if (check()) return; await delay(10) } while (Date.now() < end)
  assert.ok(check(), 'fixture transport did not settle')
}

async function setup(t) {
  let grant = 'synthetic-fixture-token-never-recorded'
  const probe = createNativePlatformProbe({ getGrant: () => grant })
  await probe.listen()
  const server = createServer((req, res) => void probe.handle(req, res, origin).then(handled => { if (!handled) res.writeHead(404).end() }).catch(() => res.writeHead(500).end()))
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve))
  const origin = 'http://127.0.0.1:' + server.address().port
  t.after(async () => { server.closeAllConnections(); await Promise.all([probe.close(), new Promise(resolve => server.close(resolve))]) })
  return { origin, probe, grant, revoke: () => { grant = null } }
}
async function document(f, page = '/usage') {
  const response = await fetch(f.origin + page + '?dist=' + nativePlatformConfiguration.embeddedPageDist, { headers })
  assert.equal(response.status, 200)
  const html = await response.text()
  assert.ok(!html.includes(f.grant), 'HTML must never embed the local grant; only native preload may supply it')
  const script = html.split('<script>')[1].split('</script>')[0]
  new Function(script) // Check the exact served browser script parses; do not emulate the native host.
  const config = JSON.parse(script.slice(script.lastIndexOf(')(') + 2, script.lastIndexOf(');')))
  return { id: config.doc, crossOrigin: config.crossOrigin, html }
}
async function completeEvidence(f, doc) {
  const route = '/fixture/platform/'
  const subresource = await fetch(f.origin + route + 'subresource.js?doc=' + doc.id, { headers })
  assert.equal(subresource.status, 200); await subresource.text()
  const redirect = await fetch(f.origin + route + 'redirect?doc=' + doc.id)
  assert.equal(new URL(redirect.url).origin, doc.crossOrigin); await redirect.text()
  assert.notEqual(doc.crossOrigin, f.origin, 'the redirect crosses an actual origin')
  for (const [kind, origin] of [['same', f.origin], ['cross', doc.crossOrigin]]) {
    const frame = await fetch(origin + route + 'frame?doc=' + doc.id + '&kind=' + kind)
    assert.equal(frame.status, 200); new Function((await frame.text()).split('<script>')[1].split('</script>')[0])
    const report = await fetch(f.origin + route + 'frame-report?doc=' + doc.id, { method: 'POST', headers: { 'content-type': 'text/plain', origin },
      body: JSON.stringify({ kind, bootstrap: false, mygoCall: false, goBridge: false }) })
    assert.equal(report.status, 200); await report.json()
  }
  const report = await fetch(f.origin + route + 'api?doc=' + doc.id, { method: 'POST', headers: { ...headers, 'content-type': 'application/json', 'x-dsh-auth-token': f.grant },
    body: JSON.stringify({ ...goodReport, token: f.grant }) })
  assert.equal(report.status, 200); await report.json()
  const controller = new AbortController()
  const lifetime = await fetch(f.origin + route + 'lifetime?doc=' + doc.id, { signal: controller.signal })
  const reader = lifetime.body.getReader(); await reader.read()
  await until(() => f.probe.snapshot().documents.find(item => item.id === doc.id).lifetime.active === 1)
  controller.abort(); await reader.cancel().catch(() => {})
  await until(() => f.probe.snapshot().documents.find(item => item.id === doc.id).lifetime.closed === 1)
  return f.probe.snapshot().documents.find(item => item.id === doc.id)
}

test('Platform fixture owns two dynamic origins, serves parseable probes, authenticates API reports and observes actual request closure', async t => {
  const f = await setup(t), doc = await document(f)
  const evidence = await completeEvidence(f, doc)
  assertNativePlatformDocument(evidence, '/usage')
  assert.ok(!JSON.stringify(f.probe.snapshot()).includes(f.grant), 'evidence never retains a token or an arbitrary report field')
  assert.equal(evidence.lifetime.active, 0)
  assert.equal(evidence.lifetime.closed, 1)
})

test('Platform acceptance rejects actual header leakage, missing frame reports, exposed RPC, script errors and uncleared authentication stores', async t => {
  const f = await setup(t), doc = await document(f, '/top_up')
  const evidence = await completeEvidence(f, doc)
  assertNativePlatformDocument(evidence, '/top_up')
  const rejectMutation = (change, pattern) => { const bad = structuredClone(evidence); change(bad); assert.throws(() => assertNativePlatformDocument(bad, '/top_up'), pattern) }
  const leak = await fetch(doc.crossOrigin + '/fixture/platform/redirect-target?doc=' + doc.id, { headers })
  await leak.text()
  assert.throws(() => assertNativePlatformDocument(f.probe.snapshot().documents[0], '/top_up'), /leaked across the origin/)
  rejectMutation(value => { value.subresources[0].accountRoute = false }, /managed header missing/)
  rejectMutation(value => { delete value.frames.cross }, /iframe gained bootstrap/)
  rejectMutation(value => { value.frames.same.bootstrap = true }, /iframe gained bootstrap/)
  rejectMutation(value => { value.reports[0].mygoCall = 'resolved' }, /ordinary mygo Go RPC/)
  // Without the bridge the probe cannot show that Go refused the call, so an
  // absent bridge is not evidence either: only an actual rejection is.
  rejectMutation(value => { value.reports[0].mygoCall = 'absent' }, /ordinary mygo Go RPC/)
  rejectMutation(value => { value.reports[0].errors = ['script-error'] }, /script errors/)
  rejectMutation(value => { value.reports[0].tokenType = 'object' }, /synchronous/)
  rejectMutation(value => { value.cookieEmpty = false }, /cookie survived/)
  rejectMutation(value => { value.reports[0].idbEmpty = false }, /IndexedDB survived/)
  rejectMutation(value => { value.reports[0].cacheEmpty = false }, /cache survived/)
  rejectMutation(value => { value.lifetime.opened = 0 }, /live HTTP request/)
})

test('Platform API rejects a missing, incorrect or revoked grant; rejected attempts cannot pass acceptance', async t => {
  const f = await setup(t), doc = await document(f)
  for (const token of ['', 'incorrect-token']) {
    const response = await fetch(f.origin + '/fixture/platform/api?doc=' + doc.id, { method: 'POST', headers: { 'content-type': 'application/json', 'x-dsh-auth-token': token }, body: JSON.stringify(goodReport) })
    assert.equal(response.status, 401); await response.body.cancel()
  }
  assert.equal(f.probe.snapshot().documents[0].reports.length, 0)
  assert.equal(f.probe.snapshot().documents[0].rejectedAPIs, 2)
  f.revoke()
  const revoked = await fetch(f.origin + '/fixture/platform/api?doc=' + doc.id, { method: 'POST', headers: { 'content-type': 'application/json', 'x-dsh-auth-token': f.grant }, body: JSON.stringify(goodReport) })
  assert.equal(revoked.status, 401); await revoked.body.cancel()
  const reopen = await fetch(f.origin + '/usage')
  assert.equal(reopen.status, 401); await reopen.body.cancel()
  assert.equal(f.probe.snapshot().documents.length, 1)
})
