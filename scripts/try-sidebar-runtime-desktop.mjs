#!/usr/bin/env node
// A focused, repeatable native demo. Run while holding ops/build-lock.ps1's gui lock.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { randomUUID, createHash } from 'node:crypto'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { seedProfile } from './fixtures/fake-profile.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const args = process.argv.slice(2)
const option = name => { const at = args.indexOf(name); return at < 0 ? undefined : args[at + 1] }
const runtime = option('--runtime') ?? process.env.DSH_MYGO_RUNTIME_ROOT
assert.ok(runtime && existsSync(runtime), 'Pass --runtime <installed DSH runtime>')
const app = path.join(root, 'dist/DSH-MyGo-automation.exe')
const driver = path.join(root, '.research/windows-probe/mygo-automation.exe')
for (const file of [app, driver]) assert.ok(existsSync(file), 'Missing executable: ' + file)
const evidenceRoot = path.resolve(option('--evidence') ?? path.join(root, '.research/sidebar-live-demo'))
mkdirSync(evidenceRoot, { recursive: true })
const evidence = mkdtempSync(path.join(evidenceRoot, 'run-'))
const scratch = path.join(evidence, 'scratch')
const state = path.join(scratch, 'state'), project = path.join(scratch, 'project')
const socket = path.join(scratch, 'app.sock'), logPath = path.join(evidence, 'desktop.log')
const allowedSystemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = {
  ...Object.fromEntries(Object.entries(process.env).filter(([key]) => allowedSystemKeys.has(key.toUpperCase()))),
  TEMP: path.join(scratch, 'tmp'), TMP: path.join(scratch, 'tmp'),
  HOME: path.join(scratch, 'home'), USERPROFILE: path.join(scratch, 'home'),
  APPDATA: path.join(scratch, 'appdata'), LOCALAPPDATA: path.join(scratch, 'cache'),
  MYGO_GHOSTTY_VT: path.join(root, 'dist/ghostty-vt.dll'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: 'sidebar-demo-' + path.basename(evidence),
  DEEPSEEK_API_KEY: 'sidebar-demo-not-a-real-key',
}
for (const directory of [state, project, env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(directory, { recursive: true })
seedProfile(env.HOME)
const cookieValues = { demoSession: randomUUID(), demoPersistent: randomUUID() }
const requests = [], checks = [], captures = [], exits = [], actions = [], cleanup = [], navigationNotices = []
let child, outcome, generation = 0, failure
const save = (name, value) => writeFileSync(path.join(evidence, name), JSON.stringify(value, null, 2) + '\n', 'utf8')
function checkpoint(label, details) {
  checks.push({ label, ...details })
  save('progress.json', { checks, requests, captures, exits, scratch })
  console.log('PASS ' + label)
}
const parseCookies = header => Object.fromEntries(header.split(';').filter(Boolean).map(pair => { const at = pair.indexOf('='); return [pair.slice(0, at).trim(), pair.slice(at + 1)] }))
function assertCookies(header, present, label) {
  const actual = parseCookies(header)
  for (const [key, value] of Object.entries(cookieValues)) assert.equal(actual[key], present ? value : undefined, label + ': ' + key)
}
const fixture = createServer((request, response) => {
  const target = new URL(request.url, 'http://127.0.0.1')
  response.setHeader('cache-control', 'no-store')
  if (!['/set', '/check'].includes(target.pathname)) { response.writeHead(target.pathname === '/favicon.ico' ? 204 : 404); response.end(); return }
  const received = request.headers.cookie ?? ''
  requests.push({ generation, pid: child?.pid, route: target.pathname, stage: target.searchParams.get('stage'), cookie: received })
  if (target.pathname === '/set') response.setHeader('set-cookie', [
    'demoSession=' + cookieValues.demoSession + '; Path=/; HttpOnly; SameSite=Lax',
    'demoPersistent=' + cookieValues.demoPersistent + '; Path=/; HttpOnly; SameSite=Lax; Max-Age=3600',
  ])
  const actual = parseCookies(received)
  const present = key => actual[key] === cookieValues[key] ? 'present' : 'empty'
  response.writeHead(200, { 'content-type': 'text/html; charset=utf-8' })
  response.end('<!doctype html><html><head><meta charset="utf-8"><title>Cookie runtime demo</title></head>' +
    '<body style="margin:28px;background:#202124;color:#eee;font:18px/1.6 Segoe UI"><h1 style="font-size:26px">Cookie runtime demo</h1>' +
    '<p>Stage: ' + target.searchParams.get('stage') + '</p>' +
    (target.pathname === '/set' ? '<p>Session and persistent cookies initialized.</p>' : '<p>Session Cookie: <b>' + present('demoSession') + '</b></p><p>Persistent Cookie: <b>' + present('demoPersistent') + '</b></p>') +
    '<p style="font-size:14px;color:#bbb">Values above come from the Cookie header received by this server.</p></body></html>')
})
await new Promise((resolve, reject) => { fixture.once('error', reject); fixture.listen(0, '127.0.0.1', resolve) })
const origin = 'http://127.0.0.1:' + fixture.address().port
function command(executable, commandArgs, extraEnv = {}) {
  const outputPath = path.join(scratch, 'command.stdout'), errorPath = path.join(scratch, 'command.stderr')
  const output = openSync(outputPath, 'w'), error = openSync(errorPath, 'w')
  let result
  try { result = spawnSync(executable, commandArgs, { cwd: root, env: { ...env, ...extraEnv }, windowsHide: true, timeout: 30_000, stdio: ['ignore', output, error] }) }
  finally { closeSync(output); closeSync(error) }
  const stdout = readFileSync(outputPath, 'utf8'), stderr = readFileSync(errorPath, 'utf8')
  actions.push({ executable, args: commandArgs, exitCode: result.status, error: result.error?.message, stderr: stderr || undefined })
  if (result.error) throw result.error
  assert.equal(result.status, 0, executable + ' ' + commandArgs.join(' ') + '\n' + stderr + stdout)
  return stdout
}
const drive = (...commandArgs) => command(driver, commandArgs)
const snapshot = () => JSON.parse(drive('snapshot', '--json'))
const nodes = () => snapshot().nodes
const actionable = node => !node.states?.some(state => ['disabled', 'offscreen'].includes(state)) && node.actions?.some(action => ['press', 'focus', 'expand'].includes(action))
function healthy() {
  if (outcome) throw new Error('Desktop exited: ' + JSON.stringify(outcome))
  const log = readFileSync(logPath, 'utf8')
  assert.ok(!/panic:|fatal error:|DATA RACE/.test(log), 'native application remains healthy')
  const error = log.split(/\r?\n/).find(line => /creating the WebView2 controller failed/.test(line) && !/trying again/.test(line))
  if (error) throw new Error(error)
}
async function until(predicate, label, { timeout = 45_000, allowExit = false } = {}) {
  const deadline = Date.now() + timeout
  for (;;) {
    if (!allowExit) healthy()
    const result = predicate()
    if (result) return result
    if (Date.now() >= deadline) throw new Error('Timed out: ' + label)
    await delay(100)
  }
}
const control = (label, filter = () => true) => until(() => nodes().find(n => n.label === label && actionable(n) && filter(n)), label)
async function click(label, filter) { const node = await control(label, filter); drive('click', 'id=' + node.id, '--settle', '--timeout', '3s'); return node }
async function activate() {
  const activated = JSON.parse(command('powershell.exe', ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-File', path.join(root, 'scripts/activate-sidebar-acceptance-window.ps1'), '-TargetProcessId', String(child.pid)]))
  assert.equal(activated.activated, true, 'target native window activated')
  return activated
}
async function capture(name) {
  save(name + '.snapshot.json', snapshot())
  drive('screenshot', path.join(evidence, name + '.native.png'))
  const activation = await activate()
  try {
    const captureOutput = command('powershell.exe', ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-File', path.join(root, 'scripts/capture-sidebar-window.ps1'), '-TargetProcessId', String(child.pid), '-Output', path.join(evidence, name + '.png')])
    const metadata = JSON.parse(captureOutput.trim().split(/\r?\n/).at(-1))
    captures.push({ name, activation, ...metadata })
  } finally {
    if (activation.previousForegroundHwnd && activation.previousForegroundHwnd !== activation.targetHwnd) {
      command('powershell.exe', ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-File', path.join(root, 'scripts/activate-sidebar-acceptance-window.ps1'), '-TargetWindowHandle', String(activation.previousForegroundHwnd)])
    }
  }
}
async function launch() {
  outcome = undefined; generation++
  const fd = openSync(logPath, 'a')
  child = spawn(app, ['-runtime', path.resolve(runtime), '-state', state, '-node', process.execPath, '-use-provider-env', '-project', project], { cwd: root, env, windowsHide: false, stdio: ['ignore', fd, fd] })
  closeSync(fd)
  const current = child, currentGeneration = generation
  current.once('error', error => { outcome = { pid: current.pid, generation: currentGeneration, error: error.message } })
  current.once('exit', (code, signal) => { outcome = { pid: current.pid, generation: currentGeneration, code, signal } })
  await until(() => { try { drive('open', '--socket', socket); return true } catch { return false } }, 'automation socket', { timeout: 60_000 })
  command('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command',
    '$ErrorActionPreference="Stop"; Add-Type -TypeDefinition $env:DSH_DEMO_WINDOW_TYPE; $demoProcess=Get-Process -Id $env:DSH_DEMO_PID; if (-not [RuntimeDemoWindow]::MoveWindow($demoProcess.MainWindowHandle,20,20,1280,820,$true)) { throw "MoveWindow failed" }'],
    { DSH_DEMO_PID: String(child.pid), DSH_DEMO_WINDOW_TYPE: 'using System; using System.Runtime.InteropServices; public static class RuntimeDemoWindow { [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int ht,bool repaint); }' })
  await control('消息', n => n.role === 'textField')
  await activate()
}
async function focusComposer() { const field = await control('消息', n => n.role === 'textField'); drive('focus', 'id=' + field.id, '--settle') }
const workspace = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'), 'utf8'))
async function newSession(previous) {
  await focusComposer(); await click('新会话')
  return until(() => { const id = workspace().projects[0].sessionId; return id && id !== previous && id }, 'new Session saved')
}
async function ensureDock() {
  if (nodes().some(n => n.label?.startsWith('dock-pane-'))) return
  await focusComposer(); drive('key', 'Ctrl+Alt+B', '--settle')
  await until(() => nodes().some(n => n.label?.startsWith('dock-pane-')), 'right sidebar opened')
}
async function openBrowser(url, title) {
  await ensureDock(); await click('新标签页', n => n.key === 'add'); await click('浏览器', n => n.key === 'browser')
  const field = await control('输入 HTTP(S) 地址', n => n.role === 'textField')
  drive('fill', 'id=' + field.id, url, '--settle'); await click('前往')
  await until(() => {
    const tree = nodes(), problem = tree.find(n => n.label?.startsWith('页面加载失败') || n.label?.startsWith('浏览器尚未连接'))
    if (problem && navigationNotices.at(-1)?.message !== problem.label) navigationNotices.push({ url, message: problem.label })
    return !problem && tree.some(n => n.webView) && tree.some(n => n.role === 'button' && n.label === title && n.key?.startsWith('tab'))
  }, 'loaded browser title: ' + title)
}
async function closeBrowser(title) {
  const chip = await control(title, n => n.role === 'button' && n.key?.startsWith('tab'))
  const address = await control('输入 HTTP(S) 地址', n => n.role === 'textField')
  drive('focus', 'id=' + address.id, '--settle')
  drive('key', 'Ctrl+W', '--settle')
  await until(() => {
    const tree = nodes()
    return !tree.some(n => n.key === chip.key || n.webView || n.label?.startsWith('dock-float-'))
  }, 'last visible browser tab and WebView closed')
}
async function quitNormally() {
    await click('应用'); const quit = await control('退出')
    try { drive('click', 'id=' + quit.id, '--timeout', '3s') } catch (error) { cleanup.push({ quitReply: error.message }) }
    await until(() => outcome, 'normal application exit', { allowExit: true, timeout: 20_000 })
    assert.equal(outcome.code, 0, 'application exited normally'); assert.equal(outcome.signal, null, 'no forced kill')
    exits.push(outcome); try { drive('close') } catch {}
    child = undefined
}
const cookieTitle = 'Cookie runtime demo'
async function checkCookieStage(stage, present, screenshotName) {
  await openBrowser(origin + '/check?stage=' + stage, cookieTitle)
  const request = await until(() => requests.find(request => request.stage === stage), stage + ' request')
  assertCookies(request.cookie, present, stage)
  await capture(screenshotName)
  checkpoint(stage, { cookie: request.cookie, present })
}
try {
  console.log('Demo evidence: ' + evidence)
  await launch()
  const session = await newSession()
  await openBrowser('https://example.com/', 'Example Domain')
  await capture('01-public-webpage')
  checkpoint('public HTTPS page opened in the native rightbar', { url: 'https://example.com/', title: 'Example Domain' })
  await closeBrowser('Example Domain')
  await openBrowser(origin + '/set?stage=initialize', cookieTitle)
  assertCookies(requests.find(request => request.stage === 'initialize').cookie, false, 'initial request')
  await closeBrowser(cookieTitle)
  await checkCookieStage('after-last-tab-close', true, '02-cookie-retained')
  await closeBrowser(cookieTitle)
  await newSession(session)
  await checkCookieStage('same-workspace-new-session', true, '03-cookie-new-session')
  const beforeRestartRequests = requests.length
  await quitNormally()
  await launch()
  await control('恢复页面')
  assert.equal(requests.length, beforeRestartRequests, 'restart checkpoint does not navigate automatically')
  const beforeRestore = requests.length
  await click('恢复页面')
  const restored = await until(() => requests.length > beforeRestore && requests.at(-1), 'first request after application restart')
  assert.equal(restored.route, '/check'); assert.equal(restored.stage, 'same-workspace-new-session'); assert.equal(restored.generation, 2)
  assertCookies(restored.cookie, false, 'same profile and origin after normal restart')
  await control(cookieTitle, n => n.role === 'button' && n.key?.startsWith('tab'))
  await until(() => { const tree = nodes(); return tree.some(n => n.webView) && !tree.some(n => n.label === '恢复页面' || n.label?.startsWith('页面加载失败')) }, 'restored Cookie page is visibly mounted')
  await capture('04-cookie-cleared-after-restart')
  checkpoint('session and persistent cookies clear after normal application restart', { cookie: restored.cookie, normalExit: exits[0] })
  await closeBrowser(cookieTitle)
  const proofPath = path.join(project, 'terminal-result.json'), nonce = randomUUID()
  writeFileSync(path.join(project, 'terminal-demo.cjs'), [
    "const fs = require('node:fs')",
    'const result = { product: 6 * 7, cwd: process.cwd(), pid: process.pid, nonce: ' + JSON.stringify(nonce) + ', time: new Date().toISOString() }',
    "console.log('6 * 7 = ' + result.product)",
    "console.log('CWD = ' + result.cwd)",
    "console.log('terminal input and output OK')",
    "fs.writeFileSync('terminal-result.json', JSON.stringify(result, null, 2))",
  ].join('\n') + '\n', 'utf8')
  assert.ok(!existsSync(proofPath), 'terminal proof does not exist before command')
  await ensureDock(); await click('新标签页', n => n.key === 'add'); await click('新建终端')
  const terminal = await until(() => {
    const tree = nodes()
    const error = tree.find(n => n.label?.startsWith('终端启动失败') || n.label === '连接已断开。' || n.label === '不可用' || n.label === '此页面当前只读。')
    if (error) throw new Error(error.label)
    if (tree.some(n => ['正在启动…', '正在连接…'].includes(n.label))) return false
    return tree.find(n => n.key === 'terminal-view')
  }, 'native terminal connected and writable')
  await capture('05a-terminal-prompt')
  await activate()
  drive('focus', 'id=' + terminal.id, '--settle')
  assert.equal(snapshot().focus, terminal.id, 'native terminal owns keyboard focus')
  const typedCommand = 'node terminal-demo.cjs'
  drive('type', typedCommand); drive('key', 'Enter', '--settle')
  await until(() => existsSync(proofPath), 'typed terminal command creates fresh computed result', { timeout: 20_000 })
  const terminalResult = JSON.parse(readFileSync(proofPath, 'utf8'))
  assert.equal(terminalResult.product, 42); assert.equal(terminalResult.nonce, nonce)
  assert.equal(path.resolve(terminalResult.cwd).toLowerCase(), path.resolve(project).toLowerCase())
  await capture('05-terminal-real-output')
  checkpoint('command executed through native terminal input', { command: typedCommand, terminalResult, screenshot: '05-terminal-real-output.png' })
  await quitNormally()
} catch (error) {
  failure = error
  console.error(error.stack ?? error.message)
  if (child && !outcome) { try { await capture('failure') } catch (captureError) { cleanup.push({ captureError: captureError.message }) } }
} finally {
  if (child && !outcome) {
    try { await quitNormally() } catch (error) {
      cleanup.push({ forcedTerminationAfterFailure: error.message })
      child.kill(); await until(() => outcome, 'failed application cleanup', { allowExit: true, timeout: 10_000 }).catch(error => cleanup.push({ error: error.message }))
    }
  }
  fixture.closeAllConnections(); await new Promise(resolve => fixture.close(resolve))
}
const result = { ok: !failure, startedFrom: 'previous acceptance retained; focused live demonstration only', checks, requests, captures, exits, actions, cleanup, navigationNotices, evidence, scratch, app, runtime, appSHA256: createHash('sha256').update(readFileSync(app)).digest('hex'), error: failure?.stack ?? failure?.message }
save(failure ? 'failure.json' : 'result.json', result)
console.log((failure ? 'FAIL' : 'PASS') + ' native live demonstration: ' + checks.length + ' checks; evidence: ' + evidence)
if (failure) process.exitCode = 1
