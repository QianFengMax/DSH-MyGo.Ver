// Plug into test-admin-desktop.mjs after its isolated profile was patched and
// restarted. This module never launches the GUI or reads a user's profile.
import assert from 'node:assert/strict'
import { assertAccountInterrupted } from './admin-acceptance-evidence.mjs'
import {
  completeNativeAccountFixture,
  nativeAccountFixture,
  nativeAccountFixtureStatus,
  waitNativeAccountFixture,
} from './account-platform.mjs'

// Pass the existing native automation helpers. startAccountRequest, when
// supplied, must select the DeepSeek Account route through the UI, then submit
// the provided prompt; it must not call an SDK RPC or edit persistence.
export async function checkNativeAccountUI({
  origin, click, waitFor, waitText, key, screenshot, nodes, within, eventually,
  setStage = () => {}, recordSignOutUI = () => {}, startAccountRequest, checkPlatformPages,
}) {
  for (const fn of [click, waitFor, waitText, key, screenshot, nodes, within, eventually, setStage, recordSignOutUI]) assert.equal(typeof fn, 'function')
  const label = (name, role) => node => node.label === name && (!role || node.role === role)
  const menu = label('账号选项', 'popup')
  // The launcher toggles its popover; a click during a re-layout can land as a
  // close. Confirm the popup and retry only when it is genuinely absent.
  const openAccountMenu = async () => {
    for (let attempt = 0; attempt < 3; attempt++) {
      await click('账号菜单')
      try {
        await waitFor(menu, 'native account menu popup', undefined, 8_000)
        return
      } catch (error) {
        if (attempt === 2) throw error
      }
    }
  }
  const login = label('登录 DeepSeek', 'dialog')
  const confirm = label('退出登录', 'dialog')
  const fixture = nativeAccountFixture
  const initial = await nativeAccountFixtureStatus(origin)
  assert.equal(initial.attempt, 0, 'login must start through a native UI click')
  assert.equal(initial.exchanges, 0, 'fixture has no pre-authorized grant')
  assert.equal(initial.logouts, 0, 'fixture begins unused')
  const startLogin = async number => {
    await openAccountMenu()
    await click('登录', menu)
    await waitFor(label('等待登录'), 'official SDK browser-login phase in native dialog', login)
    await waitNativeAccountFixture(origin, value => value.attempt === number && value.phase === 'waiting-browser')
  }

  setStage('account login cancellation')
  await startLogin(1)
  await screenshot('账号-等待登录')
  await click('取消', login)
  assert.equal((await nativeAccountFixtureStatus(origin)).exchanges, 0, 'Cancel did not exchange a code')

  setStage('account retry and real SDK OAuth callback')
  await startLogin(2)
  assert.equal((await completeNativeAccountFixture(origin, 2, true)).callbackStatus, 400, 'official callback rejects a wrong state')
  assert.equal((await nativeAccountFixtureStatus(origin)).exchanges, 0, 'wrong state did not reach auth_exchange')
  assert.equal((await completeNativeAccountFixture(origin, 2)).callbackStatus, 302, 'official callback accepted state and PKCE')

  setStage('account bonus notice painted and acknowledged')
  await waitFor(label(fixture.bonusTitle), 'Platform bonus notice in the native window')
  await waitNativeAccountFixture(origin, value => value.bonusAcks === 1)
  await screenshot('账号-赠金通知')
  await click('关闭赠金通知')

  setStage('signed-in account profile and both wallet balances')
  await openAccountMenu()
  await click('设置', menu)
  await click('账号与余额')
  for (const text of [fixture.name, fixture.contact, `¥${fixture.recharge}`, `¥${fixture.bonus}`]) await waitText(text)
  await waitNativeAccountFixture(origin, value => value.profiles > 0 && value.balances > 0)
  await screenshot('账号-资料余额')
  await click('关闭')
  await eventually(
    () => !nodes().some(node => node.role === 'dialog' && node.label === '设置'),
    'account settings modal closes before opening embedded Platform pages',
  )
  if (checkPlatformPages) await checkPlatformPages()

  assert.equal(typeof startAccountRequest, 'function', 'account interruption acceptance requires a real native account request')
  setStage('running request on the actual account provider')
  await startAccountRequest({ provider: 'deepseek-account', model: fixture.model, prompt: fixture.holdPrompt })
  await waitNativeAccountFixture(origin, value => value.running === 1)
  await waitText(fixture.holdReply)
  const running = true
  const warning = '当前有进程正在执行中，点击“退出登录”，将会打断进程，是否即刻退出登录？'
  const openSignOut = async () => {
    await openAccountMenu()
    await click('退出登录', menu)
    await waitFor(label(warning), 'accurate native sign-out impact', confirm)
  }
  setStage('cancel sign-out confirmation')
  await openSignOut()
  await screenshot(running ? '账号-退出运行警告' : '账号-退出确认')
  await click('取消', confirm)
  const cancelled = await nativeAccountFixtureStatus(origin)
  assert.equal(cancelled.logouts, 0, 'canceling sign-out kept the account grant')
  if (running) assert.equal(cancelled.running, 1, 'canceling sign-out kept account inference running')

  setStage('confirm sign-out and verify native signed-out menu')
  await openSignOut()
  await click('退出登录', confirm)
  await recordSignOutUI({ phase: 'confirmed', expectedRunning: running })
  // Revocation alone cannot prove cancellation. The held SSE response must
  // close before its normal 90-second finish and record the interruption.
  const signedOut = await waitNativeAccountFixture(origin, value => value.logouts === cancelled.logouts + 1 &&
    value.running === 0 && value.interrupted === cancelled.interrupted + 1)
  const accountRequestInterrupted = assertAccountInterrupted(cancelled, signedOut)
  await recordSignOutUI({ phase: 'fixture-interrupted', expectedRunning: running, accountRequestInterrupted, status: signedOut })
  await openAccountMenu()
  await waitFor(label('登录', 'button'), 'native account menu returns to signed-out state', menu)
  // A revoked grant alone never proves the window moved: the open menu must now
  // be the signed-out variant (登录 instead of 退出登录), and the Platform must
  // not see another authenticated call after the revocation.
  const signedOutMenu = within(nodes(), menu)
  const signedOutLabels = signedOutMenu.map(node => node.label)
  const loginVisible = signedOutMenu.some(label('登录', 'button'))
  const logoutVisible = signedOutMenu.some(label('退出登录'))
  assert.equal(loginVisible, true, 'signed-out account menu exposes 登录; actual labels: ' + JSON.stringify(signedOutLabels))
  assert.equal(logoutVisible, false, 'signed-out account menu still offers 退出登录; actual labels: ' + JSON.stringify(signedOutLabels))
  const settled = await nativeAccountFixtureStatus(origin)
  assert.equal(settled.logouts, signedOut.logouts, 'sign-out settled at exactly one revocation; actual ' + JSON.stringify(settled))
  assert.equal(settled.running, 0, 'no account request runs after the sign-out; actual ' + JSON.stringify(settled))
  assert.equal(settled.interrupted, signedOut.interrupted, 'no second interruption follows the confirmed sign-out; actual ' + JSON.stringify(settled))
  await recordSignOutUI({
    phase: 'signed-out-menu', expectedRunning: running, accountRequestInterrupted,
    signedOutUi: { labels: signedOutLabels, loginVisible, logoutVisible },
  })
  await screenshot('账号-退出完成')
  await key('Escape')
  return { profile: true, wallets: true, bonus: true, loginCancellation: true, signOutCancellation: true, accountRequestInterrupted }
}
