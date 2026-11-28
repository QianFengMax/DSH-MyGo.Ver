import assert from 'node:assert/strict'
import { createHash, randomBytes } from 'node:crypto'
import { createServer } from 'node:http'
import test from 'node:test'
import { createNativeAccountPlatform, completeNativeAccountFixture, nativeAccountFixture, nativeAccountFixtureStatus, waitNativeAccountFixture } from './account-platform.mjs'
import { assertAccountInterrupted } from './admin-acceptance-evidence.mjs'

// Test the real loopback fixture's transport instrumentation. This deliberately
// does not claim the application or SDK sign-out hook cancels a request.
test('held account response distinguishes grant revocation from an actual transport interruption', { timeout: 15_000 }, async t => {
  const platform = createNativeAccountPlatform()
  await new Promise(resolve => platform.listen(0, '127.0.0.1', resolve))
  const origin = 'http://127.0.0.1:' + platform.address().port
  const verifier = randomBytes(32).toString('base64url')
  const state = randomBytes(24).toString('base64url')
  let grant
  const post = (route, data, headers = {}) => fetch(origin + route, {
    method: 'POST', headers: { 'content-type': 'application/json', ...headers }, body: JSON.stringify(data),
  })
  const callback = createServer((req, res) => void (async () => {
    const url = new URL(req.url, 'http://127.0.0.1')
    assert.equal(url.searchParams.get('state'), state)
    const exchange = await post('/auth-api/v0/dsh/auth_exchange', {
      code: url.searchParams.get('code'), redirect_uri: redirect, code_verifier: verifier,
    })
    assert.equal(exchange.status, 200)
    grant = (await exchange.json()).data.biz_data.token
    res.writeHead(302, { location: origin + '/dsh/authorized' }).end()
  })().catch(error => { res.writeHead(500).end(); throw error }))
  await new Promise(resolve => callback.listen(0, '127.0.0.1', resolve))
  const redirect = 'http://127.0.0.1:' + callback.address().port + '/oauth/callback'
  const lifetime = new AbortController()
  try {
    const initialized = await post('/auth-api/v0/dsh/auth_init', {
      redirect_uri: redirect, state, login_source: 'desktop', code_challenge_method: 'S256',
      code_challenge: createHash('sha256').update(verifier).digest('base64url'),
    })
    assert.equal(initialized.status, 200)
    await initialized.body.cancel()
    assert.equal((await completeNativeAccountFixture(origin, 1)).callbackStatus, 302)
    assert.equal(typeof grant, 'string')
    const response = await fetch(origin + '/v1/messages', {
      method: 'POST', headers: { 'content-type': 'application/json', 'x-dsh-auth-token': grant },
      body: JSON.stringify({ model: nativeAccountFixture.model, messages: [{ role: 'user', content: nativeAccountFixture.holdPrompt }] }),
      signal: AbortSignal.any([lifetime.signal, t.signal]),
    })
    assert.equal(response.status, 200)
    const reader = response.body.getReader()
    let received = ''
    while (!received.includes(nativeAccountFixture.holdReply)) {
      const chunk = await reader.read()
      assert.equal(chunk.done, false, 'fixture hold response must remain in flight')
      received += new TextDecoder().decode(chunk.value)
    }
    const before = await waitNativeAccountFixture(origin, value => value.running === 1)
    const logout = await post('/auth-api/v0/users/logout', {}, { 'x-dsh-auth-token': grant })
    assert.equal(logout.status, 200)
    await logout.body.cancel()
    const revoked = await nativeAccountFixtureStatus(origin)
    assert.equal(revoked.logouts, 1)
    assert.equal(revoked.running, 1)
    assert.equal(revoked.interrupted, 0)
    assert.throws(() => assertAccountInterrupted(before, revoked), /closed the in-flight account request/)
    lifetime.abort()
    await reader.cancel().catch(() => {})
    const interrupted = await waitNativeAccountFixture(origin, value => value.running === 0 && value.interrupted === 1)
    assertAccountInterrupted(before, interrupted)
  } finally {
    lifetime.abort()
    platform.closeAllConnections(); callback.closeAllConnections()
    await Promise.all([new Promise(resolve => platform.close(resolve)), new Promise(resolve => callback.close(resolve))])
  }
})
