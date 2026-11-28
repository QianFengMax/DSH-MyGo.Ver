import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { seedProfile } from './fixtures/fake-profile.mjs'

// Lead runs this under the GUI lock. No provider request is needed: uploads
// exercise the installed Host and the native clipboard, without sending a turn.
const root = fileURLToPath(new URL('..', import.meta.url))
if (!process.argv[2]) throw new Error('Usage: node scripts/test-attachment-rail-desktop.mjs <DSH runtime> [driver] [app]')
assert.equal(process.platform, 'win32', 'Native file-list clipboard acceptance requires Windows')
const runtime = path.resolve(process.argv[2])
const driver = path.resolve(process.argv[3] ?? path.join(root, '.research/windows-probe/mygo-automation.exe'))
const executable = path.resolve(process.argv[4] ?? path.join(root, 'dist/DSH-MyGo-automation.exe'))
for (const file of [path.join(runtime, 'package.json'), driver, executable]) assert.ok(existsSync(file), 'Missing ' + file)
const evidence = mkdtempSync(path.join(root, '.research/attachment-rail-window-'))
const state = path.join(evidence, 'state')
const project = path.join(evidence, '附件栏验收工作区')
const profileRoot = path.join(evidence, 'profile')
const socket = path.join(evidence, 'app.sock')
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = {
  ...Object.fromEntries(Object.entries(process.env).filter(([key]) => systemKeys.has(key.toUpperCase()))),
  TEMP: path.join(evidence, 'tmp'), TMP: path.join(evidence, 'tmp'),
  USERPROFILE: profileRoot, HOME: profileRoot, APPDATA: path.join(profileRoot, 'AppData/Roaming'),
  LOCALAPPDATA: path.join(profileRoot, 'AppData/Local'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: path.basename(evidence),
  DEEPSEEK_API_KEY: 'attachment-rail-fixture-not-a-real-key',
  DEEPSEEK_BASE_URL: 'http://127.0.0.1:9',
}
for (const dir of [state, project, env.TEMP, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(profileRoot)
const files = Array.from({ length: 8 }, (_, index) => path.join(project, 'rail-' + String(index + 1).padStart(2, '0') + '.png'))
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+ip1sAAAAASUVORK5CYII=', 'base64')
for (const file of files) writeFileSync(file, png)
const names = files.map(file => path.basename(file))
const groupLabel = '待发送附件'
const leftLabel = '向左滚动附件'
const rightLabel = '向右滚动附件'
const report = { evidence, steps: [] }
let desktop, attached = false, stage = 'launch', failure, textInset

// File-backed stdio follows the existing native scripts and works inside the
// Windows workspace sandbox, where child-process pipes are unavailable.
function run(file, args, extraEnv = {}, timeout = 8000) {
  const out = openSync(path.join(evidence, 'driver.stdout'), 'w')
  const err = openSync(path.join(evidence, 'driver.stderr'), 'w')
  try {
    const result = spawnSync(file, args, { env: { ...env, ...extraEnv }, cwd: root, windowsHide: true, timeout, stdio: ['ignore', out, err] })
    if (result.error) throw result.error
    return { status: result.status, stdout: readFileSync(path.join(evidence, 'driver.stdout'), 'utf8'), stderr: readFileSync(path.join(evidence, 'driver.stderr'), 'utf8') }
  } finally { closeSync(out); closeSync(err) }
}
function drive(...args) {
  const result = run(driver, args)
  assert.equal(result.status, 0, 'Driver ' + args[0] + ': ' + result.stdout + result.stderr)
  return result.stdout
}
const snapshot = () => JSON.parse(drive('snapshot', '--json'))
const nodes = () => snapshot().nodes
async function until(check, description, timeout = 30000) {
  const deadline = Date.now() + timeout
  for (;;) {
    if (desktop?.startError) throw desktop.startError
    assert.ok(desktop?.exitCode === null && desktop?.signalCode === null, description + ': native app exited')
    const result = check()
    if (result) return result
    assert.ok(Date.now() < deadline, 'Timed out: ' + description)
    await delay(100)
  }
}
async function click(label, role) {
  const node = await until(() => nodes().find(node => node.label === label && (!role || node.role === role) && node.actions?.includes('press') && !node.states?.includes('disabled')), 'control ' + label)
  drive('click', 'id=' + node.id, '--settle', '--timeout', '3s')
}
function powershell(source, extraEnv) {
  const result = run('powershell.exe', ['-NoProfile', '-STA', '-ExecutionPolicy', 'Bypass', '-EncodedCommand', Buffer.from(source, 'utf16le').toString('base64')], extraEnv, 15000)
  assert.equal(result.status, 0, 'Windows fixture: ' + result.stdout + result.stderr)
}
async function pasteFiles(batch) {
  powershell(
    '$ErrorActionPreference = "Stop"; Add-Type -AssemblyName System.Windows.Forms; ' +
    '$attachmentList = New-Object System.Collections.Specialized.StringCollection; ' +
    'foreach ($attachmentPath in (ConvertFrom-Json $env:DSH_ATTACHMENT_FILES_JSON)) { [void]$attachmentList.Add($attachmentPath) }; ' +
    '[System.Windows.Forms.Clipboard]::SetFileDropList($attachmentList)',
    { DSH_ATTACHMENT_FILES_JSON: JSON.stringify(batch) })
  const field = await until(() => nodes().find(node => node.role === 'textField' && node.label === '消息'), 'composer field')
  drive('fill', 'id=' + field.id, '', '--settle', '--timeout', '3s')
  drive('key', 'Ctrl+V', '--settle', '--timeout', '3s')
  await until(() => {
    const tree = nodes()
    return batch.every(file => tree.some(node => node.label === path.basename(file)))
  }, 'all pasted file cards')
  await until(() => !nodes().some(node => node.label === '上传中…'), 'real Host uploads settle')
}
async function resize(width) {
  const previousWidth = nodes().find(node => node.label === groupLabel)?.bounds.width
  powershell(
    '$ErrorActionPreference = "Stop"; ' +
    `Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public static class AttachmentRailWindow { [DllImport("user32.dll", SetLastError=true)] public static extern bool MoveWindow(IntPtr window, int x, int y, int width, int height, bool repaint); }'; ` +
    '$attachmentProcess = Get-Process -Id $env:DSH_ATTACHMENT_PID; ' +
    'if (-not [AttachmentRailWindow]::MoveWindow($attachmentProcess.MainWindowHandle, 20, 20, [int]$env:DSH_ATTACHMENT_WIDTH, 820, $true)) { throw "MoveWindow failed" }',
    { DSH_ATTACHMENT_PID: String(desktop.pid), DSH_ATTACHMENT_WIDTH: String(width) })
  if (previousWidth !== undefined) await until(() => nodes().find(node => node.label === groupLabel)?.bounds.width !== previousWidth, 'rail width responds to native resize')
  drive('wait', '--settle', '--timeout', '3s')
}
function geometry(tree = nodes()) {
  const group = tree.find(node => node.label === groupLabel)
  assert.ok(group, 'native rail group')
  const cards = tree.filter(node => names.includes(node.label)).map(node => ({ name: node.label, bounds: node.bounds }))
  assert.ok(cards.length, 'native attachment card text geometry')
  if (textInset === undefined) textInset = cards.find(card => card.name === names[0]).bounds.x - group.bounds.x
  const anchor = cards[0]
  const offset = group.bounds.x + textInset + names.indexOf(anchor.name) * 250 - anchor.bounds.x
  return { rail: group.bounds, cards, offset, left: tree.some(node => node.label === leftLabel), right: tree.some(node => node.label === rightLabel) }
}
function assertEdges(left, right) {
  const value = geometry()
  assert.equal(value.left, left, 'left paging arrow')
  assert.equal(value.right, right, 'right paging arrow')
  return value
}
function near(actual, expected, description) {
  assert.ok(Math.abs(actual - expected) <= 1, description + ': got ' + actual + ', want ' + expected)
}
function capture(name) {
  const tree = snapshot()
  const value = geometry(tree.nodes)
  drive('screenshot', path.join(evidence, name + '.png'))
  writeFileSync(path.join(evidence, name + '.snapshot.json'), JSON.stringify(tree, null, 2) + '\n')
  writeFileSync(path.join(evidence, name + '.geometry.json'), JSON.stringify(value, null, 2) + '\n')
  report.steps.push({ stage, screenshot: name + '.png', ...value })
  return value
}
function pan(dx, dy = 0) {
  const { rail } = geometry()
  drive('wheel', String(rail.x + rail.width / 2), String(rail.y + rail.height / 2), String(dx), String(dy), '--precise', '--settle', '--timeout', '3s')
}
async function quit() {
  drive('key', 'Esc', '--settle', '--timeout', '2s')
  await click('应用', 'button')
  const exit = await until(() => nodes().find(node => node.role === 'button' && node.label === '退出'), 'quit menu item')
  const result = run(driver, ['click', 'id=' + exit.id])
  assert.ok(result.status === 0 || result.stderr.includes('no_window') && result.stderr.includes('closed'), 'Quit: ' + result.stdout + result.stderr)
  const deadline = Date.now() + 15000
  while (desktop.exitCode === null && desktop.signalCode === null && Date.now() < deadline) await delay(100)
  assert.equal(desktop.exitCode, 0, 'native app graceful exit')
  attached = false
}

try {
  console.log('evidence: ' + evidence)
  const log = openSync(path.join(evidence, 'desktop.log'), 'w')
  try {
    desktop = spawn(executable, ['-runtime', runtime, '-state', state, '-project', project, '-node', process.execPath, '-use-provider-env'], { env, cwd: root, windowsHide: false, stdio: ['ignore', log, log] })
  } finally { closeSync(log) }
  desktop.on('error', error => { desktop.startError = error })
  await until(() => run(driver, ['open', '--socket', socket], {}, 2000).status === 0, 'native automation socket')
  attached = true
  await until(() => nodes().find(node => node.role === 'textField' && node.label === '消息'), 'Host-connected composer')
  await pasteFiles(files.slice(0, 3))
  stage = 'three cards fit wide rail'
  near(assertEdges(false, false).offset, 0, 'initial mounting keeps rail start')
  const wide = capture('00-wide-three-cards')

  stage = 'same three cards overflow after narrowing'
  await resize(720)
  const narrow = assertEdges(false, true)
  assert.ok(narrow.rail.width < wide.rail.width, 'actual rail available width shrank')
  capture('01-narrow-overflow')
  await click(rightLabel, 'button')
  assertEdges(true, false)
  capture('02-narrow-right-end')

  stage = 'widening same draft clears overflow and clamps offset'
  await resize(1280)
  near(assertEdges(false, false).offset, 0, 'wide rail offset')
  capture('03-wide-no-overflow')

  stage = 'new attachments reveal new end'
  await pasteFiles(files.slice(3))
  const added = assertEdges(true, false)
  near(added.offset, 2006 - added.rail.width, 'eight 240px cards plus 10px gaps and 16px padding')
  capture('04-added-reveal-end')

  stage = 'page from start through real viewport distances'
  pan(-10000)
  near(assertEdges(false, true).offset, 0, 'wheel reaches rail start')
  capture('05-page-start')
  let previous = geometry(), pages = 0
  while (previous.right && pages < 12) {
    await click(rightLabel, 'button')
    const current = geometry()
    const extent = 2006 - current.rail.width
    near(current.offset - previous.offset, Math.min(Math.max(previous.rail.width - 64, 200), extent - previous.offset), 'viewport page distance')
    capture('06-page-' + String(++pages).padStart(2, '0'))
    previous = current
  }
  assert.ok(pages >= 2, 'multiple real viewport pages')
  assertEdges(true, false)
  stage = 'right boundary stays stable and reverse page works'
  const end = geometry()
  pan(0, 120)
  near(assertEdges(true, false).offset, end.offset, 'wheel at end does not overflow')
  await click(leftLabel, 'button')
  near(geometry().offset, end.offset - Math.max(end.rail.width - 64, 200), 'reverse page distance')
  capture('07-reverse-page')
  await quit()
  report.pass = true
  console.log('PASS native attachment rail fit-resize-page-boundary-grow')
} catch (error) {
  failure = error
  report.pass = false
  report.failure = { stage, message: String(error.stack ?? error) }
  if (attached) { try { capture('failure') } catch (captureError) { report.captureError = String(captureError) } }
  console.error(report.failure.message)
} finally {
  if (desktop?.exitCode === null && desktop?.signalCode === null) {
    if (attached) { try { await quit() } catch (error) { report.shutdownError = String(error) } }
    if (desktop.exitCode === null && desktop.signalCode === null) desktop.kill()
  }
  report.finishedAt = new Date().toISOString()
  writeFileSync(path.join(evidence, 'result.json'), JSON.stringify(report, null, 2) + '\n')
}
if (failure) process.exitCode = 1
