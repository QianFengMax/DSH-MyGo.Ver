// Runs inside the existing real-account acceptance after its OAuth/profile checks.
import assert from 'node:assert/strict'
import { setTimeout as delay } from 'node:timers/promises'
import { assertNativePlatformDocument, nativePlatformStatus } from './native-platform-document.mjs'

async function waitPlatform(origin, predicate, description, timeout = 20_000) {
  const deadline = Date.now() + timeout
  let snapshot
  do {
    snapshot = await nativePlatformStatus(origin)
    if (predicate(snapshot)) return snapshot
    await delay(100)
  } while (Date.now() < deadline)
  throw new Error(description + '; actual platform evidence: ' + JSON.stringify(snapshot))
}

export async function checkNativePlatformPages({ origin, click, waitFor, nodes, within, key, screenshot, eventually, setStage = () => {} }) {
  const label = (name, role) => node => node.label === name && (!role || node.role === role)
  const menu = label('账号选项', 'popup'), settings = label('设置', 'dialog')
  const platform = node => node.key === 'platform-page-close'
  assert.equal((await nativePlatformStatus(origin)).documents.length, 0, 'no Platform document was opened before the native action')
  const evidence = []
  for (const [name, page, capture] of [['查询用量', '/usage', '用量'], ['查询用量', '/usage', '用量-关闭重开'], ['充值', '/top_up', '充值']]) {
    setStage('native embedded Platform ' + capture)
    for (let attempt = 0; attempt < 3; attempt++) {
      await click('账号菜单')
      try { await waitFor(menu, 'signed-in account menu', undefined, 8_000); break }
      catch (error) { if (attempt === 2) throw error }
    }
    await click('设置', menu)
    await waitFor(settings, 'native settings dialog')
    await click('账号与余额', settings)
    await click(name, settings)
    await waitFor(platform, 'native platform-page close control')
    assert.ok(!nodes().some(settings), 'Settings modal closes when the Platform destination opens')
    const snapshot = await waitPlatform(origin, value => value.documents.length === evidence.length + 1 && value.documents.at(-1).reports.length > 0 &&
      value.documents.at(-1).frames.same && value.documents.at(-1).frames.cross && value.documents.at(-1).redirect && value.documents.at(-1).lifetime.active === 1,
    'real embedded document did not finish its token/API, subresource, redirect, frame and lifetime probes')
    const doc = assertNativePlatformDocument(snapshot.documents.at(-1), page)
    const tree = nodes()
    assert.ok(tree.some(node => node.webView === true), 'the native view contains an actual WebView')
    await screenshot('平台-' + capture)
    const close = await waitFor(platform, 'stable native Platform close control')
    assert.equal(close.label, '关闭平台页面', 'native close control is unambiguous')
    await click(close.label)
    await eventually(() => !nodes().some(platform), 'platform root and native WebView are removed after Close')
    const closed = await waitPlatform(origin, value => value.documents.find(item => item.id === doc.id)?.lifetime.active === 0, 'closing the native WebView did not close its actual HTTP request')
    const final = closed.documents.find(item => item.id === doc.id)
    assert.equal(final.lifetime.closed, 1, 'the actual browser request closed exactly once')
    evidence.push({ id: doc.id, page, closed: true, storageCleared: true, bootstrapAndAPI: true, headers: true, framesIsolated: true, rpcIsolated: true })
    assert.ok(!nodes().some(settings), 'Platform close does not restore a stale Settings modal')
    await key('Escape')
  }
  return { documents: evidence, closeReopen: true }
}

export async function assertNativePlatformAfterSignOut({ origin, nodes }) {
  assert.ok(!nodes().some(node => node.key === 'platform-page-close'), 'no Platform view survives native account sign-out')
  const snapshot = await nativePlatformStatus(origin)
  assert.equal(snapshot.documents.length, 3, 'the native UI opened both official page paths and reopened Usage')
  for (const doc of snapshot.documents) {
    assertNativePlatformDocument(doc, doc.page)
    assert.equal(doc.lifetime.active, 0, 'no platform browser request survives account sign-out')
    assert.equal(doc.lifetime.closed, 1, 'the destroyed WebView request stayed closed')
  }
  const response = await fetch(origin + '/usage', { redirect: 'error', signal: AbortSignal.timeout(2500) })
  assert.equal(response.status, 401, 'revoked local OAuth grant cannot open another Platform document')
  await response.body?.cancel()
  return { viewAbsentAfterSignOut: true, allDocumentRequestsClosed: true, grantRevoked: true,
    unverified: ['sign-out while a Platform view is active; native overlay covers account controls', 'onboarding recharge entry; separate lead-owned native flow'] }
}
