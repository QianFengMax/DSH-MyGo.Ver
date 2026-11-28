import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { closeSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'

// Run only under lead's GUI lock against a ready session in the existing app.
// This script attaches to automation; it starts neither the app nor a server.
// The supplied HTTP fixture must serve /one and /two with Cache-Control:no-store
// and an unload listener to disable the back/forward cache, and expose /status
// JSON { one: <request count>, two: <request count> }.
const [driver, socket, fixture, evidenceArg] = process.argv.slice(2)
assert.ok(driver && socket && fixture && evidenceArg,
  'Usage: node scripts/test-rightbar-desktop.mjs <automation.exe> <socket> <fixture-origin> <evidence-dir>')
const origin = new URL(fixture)
assert.ok(['127.0.0.1', 'localhost', '[::1]'].includes(origin.hostname), 'Fixture must use loopback')
const evidence = path.resolve(evidenceArg)
mkdirSync(evidence, { recursive: true })
const scratch = mkdtempSync(path.join(evidence, 'driver-'))
function drive(...args) {
  const stdout = openSync(path.join(scratch, 'stdout'), 'w')
  const stderr = openSync(path.join(scratch, 'stderr'), 'w')
  let result
  try { result = spawnSync(driver, args, { timeout: 55000, windowsHide: true, stdio: ['ignore', stdout, stderr] }) }
  finally { closeSync(stdout); closeSync(stderr) }
  if (result.error) throw result.error
  assert.equal(result.status, 0, readFileSync(path.join(scratch, 'stderr'), 'utf8'))
  return readFileSync(path.join(scratch, 'stdout'), 'utf8')
}
const nodes = () => JSON.parse(drive('snapshot', '--json')).nodes
const enabled = node => node.role !== 'text' && node.role !== 'group' && !node.states?.includes('disabled')
async function eventually(check, label) {
  const deadline = Date.now() + 30000
  for (;;) {
    const result = await check()
    if (result) return result
    if (Date.now() > deadline) throw new Error('Timed out: ' + label)
    await delay(100)
  }
}
async function control(label, role) {
  return eventually(() => nodes().find(node => node.label === label && enabled(node) && (!role || node.role === role)), label)
}
async function click(label) {
  const node = await control(label)
  if (node.actions?.includes('scrollIntoView')) drive('act', 'id=' + node.id, 'scrollIntoView', '--settle')
  drive('click', 'id=' + (await control(label)).id, '--settle')
}
async function fill(label, value) { drive('fill', 'id=' + (await control(label, 'textField')).id, value, '--settle') }
function capture(name) {
  drive('screenshot', path.join(evidence, name + '.png'))
  writeFileSync(path.join(evidence, name + '.snapshot.json'), drive('snapshot', '--json'), 'utf8')
}
async function status() {
  const response = await fetch(new URL('/status', origin))
  assert.equal(response.status, 200)
  return response.json()
}
drive('open', '--socket', socket)
if (!nodes().some(node => node.label === '新标签页')) drive('key', 'Ctrl+Alt+B', '--settle')
await control('浏览器')
capture('01-guide')
await click('浏览器')
await fill('输入 HTTP(S) 地址', new URL('/one', origin).href)
await click('前往')
await eventually(async () => (await status()).one >= 1, 'browser loaded first real page')
capture('02-browser-one')
await fill('输入 HTTP(S) 地址', new URL('/two', origin).href)
await click('前往')
await eventually(async () => (await status()).two >= 1, 'browser loaded second real page')
await click('后退')
await eventually(async () => (await status()).one >= 2, 'back requested first real page')
await click('前进')
await eventually(async () => (await status()).two >= 2, 'forward requested second real page')
await click('刷新')
await eventually(async () => (await status()).two >= 3, 'reload requested second page again')
capture('03-browser-navigation')
await click('新标签页')
await click('新建终端')
await control('终端输入', 'textField')
const firstMarker = 'RIGHTBAR_FIRST_' + Date.now()
await fill('终端输入', 'echo ' + firstMarker)
await click('发送')
await eventually(() => nodes().some(node => node.label?.includes(firstMarker)), 'first terminal real screen output')
capture('04-terminal-one')
await click('新标签页')
await click('新建终端')
await control('终端输入', 'textField')
const secondMarker = 'RIGHTBAR_SECOND_' + Date.now()
await fill('终端输入', 'echo ' + secondMarker)
await click('发送')
await eventually(() => nodes().some(node => node.label?.includes(secondMarker)), 'second terminal real screen output')
assert.ok(!nodes().some(node => node.label?.includes(firstMarker)), 'second terminal must not inherit the first terminal screen')
capture('05-terminal-two')
// Close the selected terminal by its own chip, then check the first screen survived.
const closes = nodes().filter(node => node.label?.startsWith('关闭标签页 · ') && enabled(node))
assert.ok(closes.length >= 3, 'browser and two terminal chips must remain open')
drive('click', 'id=' + closes.at(-1).id, '--settle')
await eventually(() => nodes().some(node => node.label?.includes(firstMarker)), 'closing second terminal reveals first')
capture('06-terminal-close')
writeFileSync(path.join(evidence, 'result.json'), JSON.stringify({ ok: true, fixture: await status(), firstMarker, secondMarker }, null, 2) + '\n', 'utf8')
console.log('PASS rightbar native flow: guide/add, real browser back/forward/reload, two terminal screens, close isolation')
