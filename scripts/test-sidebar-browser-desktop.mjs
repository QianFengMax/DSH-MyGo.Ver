#!/usr/bin/env node
// Browser-only continuation. The .ps1 entry owns the GUI lock; --self-check
// exercises only the loopback HTTP fixture and never starts the application.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { seedProfile } from './fixtures/fake-profile.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const args = process.argv.slice(2)
const option = name => { const i = args.indexOf(name); return i < 0 ? undefined : args[i + 1] }
const selfCheck = args.includes('--self-check')
const runtime = option('--runtime') ?? process.env.DSH_MYGO_RUNTIME_ROOT
const driver = path.resolve(option('--driver') ?? path.join(root, '.research/windows-probe/mygo-automation.exe'))
const app = path.resolve(option('--app') ?? path.join(root, 'dist/DSH-MyGo-automation.exe'))
if (!selfCheck) {
  assert.ok(runtime && existsSync(runtime), 'Pass --runtime <installed DSH runtime>')
  for (const file of [driver, app]) assert.ok(existsSync(file), 'Missing executable: ' + file)
}
const evidenceRoot = path.resolve(option('--evidence') ?? path.join(root, '.research/sidebar-browser-evidence'))
mkdirSync(evidenceRoot, { recursive: true })
const evidence = mkdtempSync(path.join(evidenceRoot, selfCheck ? 'self-check-' : 'run-'))
const scratch = mkdtempSync(path.join(root, '.research/sidebar-browser-'))
const state = path.join(scratch, 'state')
const projectA = path.join(scratch, 'browser-workspace-a'), projectB = path.join(scratch, 'browser-workspace-b')
const socket = path.join(scratch, 'app.sock'), desktopLog = path.join(evidence, 'desktop.log')
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = {
  ...Object.fromEntries(Object.entries(process.env).filter(([key]) => systemKeys.has(key.toUpperCase()))),
  TEMP: path.join(scratch, 'tmp'), TMP: path.join(scratch, 'tmp'),
  HOME: path.join(scratch, 'home'), USERPROFILE: path.join(scratch, 'home'),
  APPDATA: path.join(scratch, 'appdata'), LOCALAPPDATA: path.join(scratch, 'cache'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: 'sidebar-browser-' + path.basename(scratch),
  DEEPSEEK_API_KEY: 'sidebar-browser-fixture-not-a-real-key',
}
for (const dir of [state, projectA, projectB, env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(env.HOME)
const cookieValues = { sidebarSession: randomUUID(), sidebarPersistent: randomUUID() }
const cookieHeader = Object.entries(cookieValues).map(([key, value]) => key + '=' + value).join('; ')
const checks = [], requests = [], observations = [], actions = [], normalExits = [], cleanup = []
const gates = new Map(), reports = new Map()
let child, childError, exitOutcome, generation = 0, failure, quitInProgress = false
const title = tab => 'Sidebar browser ' + tab
const cookies = header => Object.fromEntries(header.split(';').filter(Boolean).map(item => {
  const [key, ...value] = item.trim().split('=')
  return [key, value.join('=')]
}))
function assertCookies(header, present, label) {
  const actual = cookies(header)
  for (const [key, value] of Object.entries(cookieValues)) assert.equal(actual[key], present ? value : undefined, label + ': ' + key)
}
function documentHTML(tab) {
  return '<!doctype html><html><head><meta charset="utf-8"><title>' + title(tab) + '</title>' +
    '<style>body{margin:24px;background:#202124;color:#eee;font:16px Segoe UI}input{max-width:100%;box-sizing:border-box;font:inherit}p{overflow-wrap:anywhere}</style></head>' +
    '<body><h1>' + title(tab) + '</h1><input id="draft" aria-label="Retained DOM value"><p id="instance"></p><script>' +
    'const tab=' + JSON.stringify(tab) + ';const nonce=crypto.randomUUID();const errors=[];' +
    'const draft=document.getElementById("draft");draft.value="edited:"+nonce;' +
    'document.getElementById("instance").textContent=nonce;' +
    'addEventListener("error",e=>errors.push(String(e.message)));' +
    'addEventListener("unhandledrejection",e=>errors.push(String(e.reason)));' +
    'let sequence=0;async function report(){try{' +
    'const gate=await fetch("/challenge?tab="+encodeURIComponent(tab),{cache:"no-store"}).then(r=>r.json());' +
    'await fetch("/report",{method:"POST",headers:{"content-type":"application/json"},body:JSON.stringify({' +
    'tab,token:gate.token,nonce,value:draft.value,instance:document.getElementById("instance").textContent,' +
    'sequence:++sequence,title:document.title,url:location.href,ready:document.readyState,errors})});' +
    '}catch{}finally{setTimeout(report,100)}}report();</script></body></html>'
}
const fixture = createServer((request, response) => {
  response.setHeader('cache-control', 'no-store')
  const target = new URL(request.url ?? '/', 'http://127.0.0.1')
  const tab = target.searchParams.get('tab') ?? ''
  if (request.method === 'GET' && ['/set', '/check'].includes(target.pathname) && /^[a-z0-9-]+$/.test(tab)) {
    requests.push({ number: requests.length + 1, generation, pid: child?.pid, tab, route: target.pathname, cookie: request.headers.cookie ?? '' })
    if (target.pathname === '/set') response.setHeader('set-cookie', [
      'sidebarSession=' + cookieValues.sidebarSession + '; Path=/; HttpOnly; SameSite=Lax',
      'sidebarPersistent=' + cookieValues.sidebarPersistent + '; Path=/; Max-Age=3600; HttpOnly; SameSite=Lax',
    ])
    response.setHeader('content-type', 'text/html; charset=utf-8')
    response.end(documentHTML(tab))
    return
  }
  if (request.method === 'GET' && target.pathname === '/challenge') {
    response.setHeader('content-type', 'application/json')
    response.end(JSON.stringify({ token: gates.get(tab) ?? '' }))
    return
  }
  if (request.method === 'POST' && target.pathname === '/report') {
    let body = ''
    request.setEncoding('utf8')
    request.on('data', chunk => { body += chunk; if (body.length > 64 * 1024) request.destroy() })
    request.on('end', () => {
      let report
      try { report = JSON.parse(body) } catch { response.writeHead(400); response.end(); return }
      if (!report.tab || !report.token || report.token !== gates.get(report.tab)) {
        response.writeHead(409); response.end(); return // An older in-flight report retries at the next challenge.
      }
      reports.set(report.tab, { ...report, cookie: request.headers.cookie ?? '' })
      response.writeHead(204); response.end()
    })
    return
  }
  response.writeHead(target.pathname === '/favicon.ico' ? 204 : 404)
  response.end()
})
await new Promise((resolve, reject) => { fixture.once('error', reject); fixture.listen(0, '127.0.0.1', resolve) })
const origin = 'http://127.0.0.1:' + fixture.address().port
function save(name, value) { writeFileSync(path.join(evidence, name), JSON.stringify(value, null, 2) + '\n', 'utf8') }
function command(executable, commandArgs, extraEnv = {}) {
  const stdoutPath = path.join(scratch, 'command.stdout'), stderrPath = path.join(scratch, 'command.stderr')
  const stdout = openSync(stdoutPath, 'w'), stderr = openSync(stderrPath, 'w')
  let result
  try { result = spawnSync(executable, commandArgs, { cwd: root, env: { ...env, ...extraEnv }, windowsHide: true, timeout: 55_000, stdio: ['ignore', stdout, stderr] }) }
  finally { closeSync(stdout); closeSync(stderr) }
  const output = readFileSync(stdoutPath, 'utf8'), error = readFileSync(stderrPath, 'utf8')
  actions.push({ executable, args: commandArgs, exitCode: result.status, error: result.error?.message, stderr: error || undefined })
  if (result.error) throw result.error
  assert.equal(result.status, 0, executable + ' ' + commandArgs.join(' ') + '\n' + error + output)
  return output
}
const drive = (...commandArgs) => command(driver, commandArgs)
const nodes = () => JSON.parse(drive('snapshot', '--json')).nodes
const enabled = n => !n.states?.includes('disabled') && !n.states?.includes('offscreen')
const actionable = n => enabled(n) && n.actions?.some(action => ['press', 'focus', 'expand'].includes(action))
const panes = (tree = nodes()) => tree.filter(n => n.label?.startsWith('dock-pane-')).sort((a, b) => a.bounds.x - b.bounds.x)
const floats = (tree = nodes()) => tree.filter(n => n.label?.startsWith('dock-float-') && !n.label.startsWith('dock-float-grip-'))
function assertAlive(label) {
  if (childError) throw childError
  if (child && exitOutcome) throw new Error(label + ': desktop exited ' + JSON.stringify(exitOutcome))
  if (!quitInProgress && existsSync(desktopLog)) {
    const problem = readFileSync(desktopLog, 'utf8').split(/\r?\n/).find(line => /creating the WebView2 controller failed/.test(line) && !/trying again/.test(line))
    if (problem) throw new Error('Native browser controller failed: ' + problem + '; evidence: ' + desktopLog)
  }
}
const nativeError = n => n.label?.startsWith('页面加载失败') || n.label?.startsWith('浏览器尚未连接')
function assertNativeHealthy(tree) {
  const problem = tree.find(nativeError)
  if (problem) throw new Error('Native browser error: ' + problem.label + '; evidence: ' + desktopLog)
}
async function until(check, label, { native = true, allowExit = false } = {}) {
  const deadline = Date.now() + 45_000
  for (;;) {
    if (!allowExit) assertAlive(label)
    try {
      const found = check()
      if (found) return found
    } catch (error) {
      // Retry the Windows reader/writer collision only for this snapshot.
      // Every other error remains a test failure; the existing deadline applies.
      if (error.code !== 'EBUSY' || !samePath(error.path, path.join(state, 'workspace.json'))) throw error
    }
    if (native && child && !quitInProgress) assertNativeHealthy(nodes())
    if (Date.now() >= deadline) throw new Error('Timed out: ' + label)
    await delay(100)
  }
}
const untilNative = (check, label) => until(() => { const tree = nodes(); if (!quitInProgress) assertNativeHealthy(tree); return check(tree) }, label, { native: false })
const control = (label, predicate = () => true) => untilNative(tree => tree.find(n => n.label === label && actionable(n) && predicate(n)), label)
async function click(label, predicate) {
  const n = await control(label, predicate)
  drive('click', 'id=' + n.id, '--settle', '--timeout', '5s')
  return n
}
function capture(name) {
  const tree = nodes()
  save(name + '.snapshot.json', { nodes: tree })
  drive('screenshot', path.join(evidence, name + '.png'))
  return tree
}
function captureFailure() {
  try { drive('wait', '--settle', '--timeout', '2s') } catch { /* Preserve a still-readable failure snapshot. */ }
  const tree = capture('failure')
  const problem = tree.find(nativeError) ?? tree.find(n => n.label?.startsWith('dock-pane-'))
  if (!problem?.bounds) return
  const image = readFileSync(path.join(evidence, 'failure.png'))
  const width = image.readUInt32BE(16), height = image.readUInt32BE(20)
  const contentWidth = Math.max(...tree.map(n => n.bounds.x + n.bounds.width))
  const contentHeight = Math.max(...tree.map(n => n.bounds.y + n.bounds.height))
  const scaleX = width / contentWidth, scaleY = height / contentHeight
  const x = Math.max(0, Math.floor((problem.bounds.x - 16) * scaleX))
  const y = Math.max(0, Math.floor((problem.bounds.y - 32) * scaleY))
  const cropWidth = Math.min(width - x, Math.ceil((problem.bounds.width + 32) * scaleX))
  const cropHeight = Math.min(height - y, Math.ceil((problem.bounds.height + 64) * scaleY))
  save('failure-error-node.json', { id: problem.id, label: problem.label, bounds: problem.bounds, crop: { x, y, width: cropWidth, height: cropHeight } })
  command('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command',
    '$ErrorActionPreference = "Stop"; Add-Type -AssemblyName System.Drawing; ' +
    '$browserImage = [Drawing.Bitmap]::new($env:DSH_BROWSER_CROP_SOURCE); ' +
    'try { $browserRect = [Drawing.Rectangle]::new([int]$env:DSH_BROWSER_CROP_X,[int]$env:DSH_BROWSER_CROP_Y,[int]$env:DSH_BROWSER_CROP_WIDTH,[int]$env:DSH_BROWSER_CROP_HEIGHT); ' +
    '$browserCrop = $browserImage.Clone($browserRect,$browserImage.PixelFormat); ' +
    'try { $browserCrop.Save($env:DSH_BROWSER_CROP_TARGET,[Drawing.Imaging.ImageFormat]::Png) } finally { $browserCrop.Dispose() } ' +
    '} finally { $browserImage.Dispose() }'], {
    DSH_BROWSER_CROP_SOURCE: path.join(evidence, 'failure.png'), DSH_BROWSER_CROP_TARGET: path.join(evidence, 'failure-browser-error.png'),
    DSH_BROWSER_CROP_X: String(x), DSH_BROWSER_CROP_Y: String(y), DSH_BROWSER_CROP_WIDTH: String(cropWidth), DSH_BROWSER_CROP_HEIGHT: String(cropHeight),
  })
}
function drag(n, x, y) {
  const start = { x: n.bounds.x + Math.min(32, n.bounds.width / 2), y: n.bounds.y + n.bounds.height / 2 }
  for (const [kind, point] of [['down', start], ['move', { x: start.x + 10, y: start.y }], ['move', { x, y }], ['up', { x, y }]]) {
    drive('pointer', kind, String(point.x), String(point.y), '--settle', '--timeout', '3s')
  }
}
const workspace = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'), 'utf8'))
const samePath = (one, two) => path.resolve(one).toLowerCase() === path.resolve(two).toLowerCase()
const selectedWorkspace = () => {
  const snapshot = workspace()
  return snapshot.projects.find(project => samePath(project.path, snapshot.selectedPath)) ?? { path: '', sessionId: '' }
}
const launchArgs = project => ['-runtime', path.resolve(runtime), '-state', state, '-node', process.execPath, '-use-provider-env', '-project', project]
async function launch() {
  generation++
  childError = undefined; exitOutcome = undefined
  const fd = openSync(desktopLog, 'a')
  child = spawn(app, launchArgs(projectA), { cwd: root, env, windowsHide: false, stdio: ['ignore', fd, fd] })
  closeSync(fd)
  const launched = child, launchedGeneration = generation
  launched.once('error', error => { childError = error; exitOutcome = { pid: launched.pid, generation: launchedGeneration, code: null, signal: null, error: error.message } })
  launched.once('exit', (code, signal) => { exitOutcome = { pid: launched.pid, generation: launchedGeneration, code, signal } })
  await until(() => { try { drive('open', '--socket', socket); return true } catch { return false } }, 'automation socket', { native: false })
  await control('消息', n => n.role === 'textField')
}
async function focusComposer() {
  const field = await control('消息', n => n.role === 'textField')
  drive('focus', 'id=' + field.id, '--settle', '--timeout', '3s')
}
async function newSession() {
  await click('新会话')
  return until(() => {
    const project = selectedWorkspace()
    // The native new-session action may reuse an existing blank Session.
    return samePath(project.path, projectA) && project.sessionId
  }, 'actual Session identity after the new-session action in workspace A')
}
async function ensureDock() {
  if (panes().length) return
  await focusComposer()
  drive('key', 'Ctrl+Alt+B', '--settle', '--timeout', '5s')
  await untilNative(tree => panes(tree).length, 'browser dock available')
}
const pageRequests = tab => requests.filter(request => request.tab === tab)
async function observe(tab, stage, present, expected) {
  const token = randomUUID()
  gates.set(tab, token)
  const report = await until(() => { const found = reports.get(tab); return found?.token === token && found }, stage + ': fresh DOM report')
  assert.deepEqual(report.errors, [], stage + ': page script errors')
  assert.equal(report.title, title(tab), stage + ': document title')
  assert.ok(report.nonce && report.value === 'edited:' + report.nonce && report.instance === report.nonce, stage + ': mutated DOM value and instance nonce')
  if (expected) {
    assert.equal(report.nonce, expected.nonce, stage + ': same live document instance')
    assert.equal(report.value, expected.value, stage + ': DOM value preserved')
    assert.equal(pageRequests(tab).length, expected.requestCount, stage + ': no new page navigation')
  }
  assertCookies(report.cookie, present, stage + ': report request cookies')
  const observation = { stage, ...report, requestCount: pageRequests(tab).length }
  observations.push(observation)
  return observation
}
async function openBrowser(tab, route, present) {
  await ensureDock()
  await click('新标签页', n => n.key === 'add')
  await click('浏览器', n => n.key === 'browser')
  const field = await control('输入 HTTP(S) 地址', n => n.role === 'textField')
  drive('fill', 'id=' + field.id, origin + route + '?tab=' + tab, '--settle')
  await click('前往')
  await untilNative(tree => pageRequests(tab).length === 1 && tree.some(n => n.role === 'button' && n.label === title(tab)), tab + ': real navigation and title')
  assertCookies(pageRequests(tab)[0].cookie, present, tab + ': navigation request cookies')
  return observe(tab, tab + '-loaded', route === '/set' || present)
}
async function closeBrowser(tab) {
  const chip = await control(title(tab), n => n.role === 'button')
  // The native accessibility tree flattens the nested 20px close button.
  drive('click', String(Math.round(chip.bounds.x + chip.bounds.width - 12)), String(Math.round(chip.bounds.y + chip.bounds.height / 2)), '--settle', '--timeout', '3s')
  const closeDeadline = Date.now() + 4_000
  while (Date.now() < closeDeadline) {
    if (!nodes().some(n => n.role === 'button' && n.label === title(tab))) return
    await delay(100)
  }
  // The close icon can be clipped by the pane's scrolling tab strip.
  // Focus the same tab and invoke the native close shortcut in that case.
  drive('focus', 'id=' + chip.id, '--settle', '--timeout', '3s')
  drive('key', 'Ctrl+W', '--settle', '--timeout', '3s')
  await untilNative(tree => !tree.some(n => n.role === 'button' && n.label === title(tab)), tab + ': browser closed after Ctrl+W')
}
async function switchProject(project, expectedSession) {
  const pid = child.pid
  // internal/app/app.go forwards -project through the single-instance lock. It
  // activates/selects on the existing main window; no picker or guessed API.
  command(app, launchArgs(project))
  assertAlive('project switch')
  assert.equal(child.pid, pid, 'project switch retains the running application process')
  await until(() => samePath(selectedWorkspace().path, project) && (!expectedSession || selectedWorkspace().sessionId === expectedSession), 'selected project ' + path.basename(project))
  await control('消息', n => n.role === 'textField')
}
async function quitNormally() {
  quitInProgress = true
  try {
    // internal/app/official_titlestrip.go:123/139 -> quitApplication -> App.Quit. The e2e
    // build bypasses the native confirmation (internal/app/official_window.go:205-209).
    await click('应用')
    const quit = await control('退出')
    try { drive('click', 'id=' + quit.id, '--timeout', '3s') } catch (error) {
      // A successful quit may close the automation socket before its reply.
      cleanup.push({ quitReply: error.message })
    }
    const outcome = await until(() => exitOutcome, 'normal application exit', { native: false, allowExit: true })
    assert.equal(outcome.code, 0, 'normal application exit code')
    assert.equal(outcome.signal, null, 'normal application exit has no kill signal')
    normalExits.push(outcome)
    try { drive('close') } catch (error) { cleanup.push({ automationClose: error.message }) }
    child = undefined
  } finally { quitInProgress = false }
}
async function fixtureSelfCheck() {
  const set = await fetch(origin + '/set?tab=self-check')
  const headers = set.headers.getSetCookie()
  assert.equal(headers.length, 2, 'fixture sets two independent cookies')
  assert.ok(headers.some(value => value.startsWith('sidebarSession=') && !/Max-Age|Expires/i.test(value)), 'Session cookie has no persistence attribute')
  assert.ok(headers.some(value => value.startsWith('sidebarPersistent=') && value.includes('Max-Age=3600')), 'persistent cookie carries Max-Age')
  assert.ok(headers.every(value => value.includes('HttpOnly') && value.includes('Path=/')), 'cookies cover the fixture origin without DOM access')
  const html = await set.text()
  const embeddedScript = html.match(/<script>([\s\S]*)<\/script>/)?.[1]
  assert.ok(embeddedScript, 'fixture page contains its DOM reporting script')
  new Function(embeddedScript) // Parse only; no fake DOM and no page execution.
  const check = await fetch(origin + '/check?tab=self-check-read', { headers: { cookie: cookieHeader } })
  assert.equal(check.headers.getSetCookie().length, 0, 'check route never sets cookies')
  await check.text()
  assertCookies(pageRequests('self-check-read')[0].cookie, true, 'server observes both cookie headers')
  gates.set('self-check-read', 'fresh-token')
  const challenge = await fetch(origin + '/challenge?tab=self-check-read').then(response => response.json())
  assert.equal(challenge.token, 'fresh-token', 'challenge exposes the current stage')
  const send = token => fetch(origin + '/report', { method: 'POST', headers: { 'content-type': 'application/json', cookie: cookieHeader }, body: JSON.stringify({ tab: 'self-check-read', token, nonce: 'protocol-only', value: 'edited:protocol-only', errors: [] }) })
  const stale = await send('stale-token')
  assert.equal(stale.status, 409, 'stale reports cannot satisfy a new observation')
  assert.equal(reports.size, 0, 'stale report is discarded')
  const fresh = await send(challenge.token)
  assert.equal(fresh.status, 204, 'current report accepted')
  assert.equal(reports.get('self-check-read').nonce, 'protocol-only')
  assertCookies(reports.get('self-check-read').cookie, true, 'report records actual request Cookie header')
  checks.push('HTTP fixture Session/Max-Age cookie headers and read-only check route', 'challenge/report rejects stale tokens and records request cookies')
}
try {
  if (selfCheck) {
    await fixtureSelfCheck()
  } else {
    await launch()
    const firstSession = await newSession()
    const original = await openBrowser('a-original', '/set', false)
    capture('01-real-page-dom')
    await click('全屏')
    await untilNative(tree => tree.some(n => n.label === '右侧边栏全屏'), 'fullscreen surface')
    await observe('a-original', 'fullscreen', true, original)
    await click('分割面板')
    const targetPane = await untilNative(tree => panes(tree).length === 2 && panes(tree)[1], 'second pane available for content move')
    const body = await untilNative(tree => tree.find(n => n.label === 'dock-body-' + targetPane.label.slice('dock-pane-'.length)), 'second pane drop target')
    drag(await control(title('a-original'), n => n.role === 'button'), body.bounds.x + body.bounds.width / 2, body.bounds.y + body.bounds.height / 2)
    await untilNative(tree => tree.some(n => n.label === '输入 HTTP(S) 地址' && n.bounds.x > panes(tree)[1]?.bounds.x), 'browser in second pane')
    await observe('a-original', 'cross-pane', true, original)
    capture('02-cross-pane-dom')
    drag(await control(title('a-original'), n => n.role === 'button'), 140, 260)
    await untilNative(tree => floats(tree).length === 1, 'browser floated')
    await observe('a-original', 'floating', true, original)
    await click('收起右侧边栏')
    await untilNative(tree => !panes(tree).length && floats(tree).length === 1, 'dock collapsed with browser floating')
    await observe('a-original', 'collapsed-with-float', true, original)
    capture('03-collapsed-live-dom')
    await click('停靠面板')
    await untilNative(tree => !floats(tree).length && panes(tree).length, 'browser docked again')
    await observe('a-original', 'redocked', true, original)
    if (nodes().some(n => n.label === '退出全屏' && actionable(n))) await click('退出全屏')
    await observe('a-original', 'returned-from-fullscreen', true, original)
    checks.push('real document nonce and mutated DOM value survive fullscreen, cross-pane, floating, collapse and redock without navigation')
    await openBrowser('a-parallel', '/check', true)
    assert.ok(nodes().some(n => n.role === 'button' && n.label === title('a-original')), 'two Browser tabs coexist')
    await observe('a-original', 'parallel-tabs-original', true, original)
    capture('04-parallel-cookie-tabs')
    checks.push('coexisting tabs of one workspace share Session and Max-Age cookies')
    await closeBrowser('a-parallel')
    await closeBrowser('a-original')
    assert.ok(!nodes().some(n => n.webView), 'no visible Browser WebView remains')
    await openBrowser('a-reopened', '/check', true)
    capture('05-last-tab-cookie-retained')
    await closeBrowser('a-reopened')
    checks.push('both cookies survive closing the last visible Browser tab')
    await focusComposer()
    const secondSession = await newSession()
    save('new-session-ui-identity.json', { previous: firstSession, actual: secondSession, reusedBlank: firstSession === secondSession, snapshot: nodes() })
    assert.ok(!nodes().some(n => n.label === '恢复页面'), 'new Session has no inherited browser checkpoint')
    const beforeQuit = await openBrowser('a-session', '/check', true)
    capture('06-same-workspace-new-session')
    checks.push('new-session UI action uses its actual workspace Session identity and retains both cookies; blank Session reuse is allowed')
    const originalPid = child.pid
    await switchProject(projectB)
    await click('新会话')
    await until(() => samePath(selectedWorkspace().path, projectB) && selectedWorkspace().sessionId, 'workspace B Session ready')
    await openBrowser('b-isolated', '/check', false)
    capture('07-other-workspace-empty-cookies')
    await switchProject(projectA, secondSession)
    assert.equal(child.pid, originalPid, 'A/B/A uses the same application process')
    await untilNative(tree => tree.some(n => n.role === 'button' && n.label === title('a-session')), 'A browser returns')
    await observe('a-session', 'returned-to-workspace-a', true, beforeQuit)
    capture('08-workspace-a-cookie-retained')
    checks.push('same-process workspace B sees neither cookie at the same origin; returning to A retains both')
    const beforeRestartRequests = requests.length
    await quitNormally()
    await launch()
    await untilNative(tree => tree.some(n => n.label === '恢复页面'), 'checkpoint offers explicit restore after normal restart')
    drive('wait', '--settle', '--timeout', '5s')
    assert.equal(requests.length, beforeRestartRequests, 'checkpoints do not navigate before the restore action')
    capture('09-checkpoint-without-navigation')
    await click('恢复页面')
    await untilNative(tree => pageRequests('a-session').length === 2 && tree.some(n => n.role === 'button' && n.label === title('a-session')), 'explicit restore loads the checkpoint')
    assertCookies(pageRequests('a-session')[1].cookie, false, 'same-state restart navigation')
    const afterQuit = await observe('a-session', 'restored-after-normal-exit', false)
    assert.notEqual(afterQuit.nonce, beforeQuit.nonce, 'restart creates a new document instance')
    capture('10-restored-without-cookies')
    checks.push('normal process exit clears Session and Max-Age cookies with the same state/profile and fixture origin', 'checkpoint starts no navigation until the user restores it')
    await quitNormally()
    assert.ok(!/panic:|fatal error:|DATA RACE/.test(readFileSync(desktopLog, 'utf8')), 'no native crash or race')
  }
} catch (error) {
  failure = error
  console.error('Browser continuation stopped: ' + error.message + '; evidence: ' + evidence)
  if (child && !exitOutcome) { try { captureFailure() } catch (captureError) { cleanup.push({ captureError: captureError.message }) } }
} finally {
  if (child && !exitOutcome) {
    try { await quitNormally() } catch (error) {
      failure ??= error
      cleanup.push({ forcedTerminationAfterFailure: error.message })
      child.kill() // Failure cleanup only: never satisfies the normal-exit assertion.
      try { await until(() => exitOutcome, 'failed application cleanup', { native: false, allowExit: true }) } catch (cleanupError) { cleanup.push({ error: cleanupError.message }) }
    }
  }
  fixture.closeAllConnections()
  await new Promise(resolve => fixture.close(resolve))
}
const result = {
  ok: !failure, mode: selfCheck ? 'fixture-self-check' : 'browser-only', nativeBrowserVerified: !selfCheck && !failure,
  checks, origin, scratch, evidence, state, projects: [projectA, projectB], runtime, app, driver,
  normalExits, requests, observations, actions, cleanup, error: failure?.stack ?? failure?.message,
}
save(failure ? 'failure.json' : 'result.json', result)
if (failure) {
  console.error(failure.stack ?? failure.message)
  console.error('FAIL browser continuation; evidence: ' + evidence)
  process.exitCode = 1
} else {
  console.log((selfCheck ? 'PASS fixture self-check (native browser NOT run)' : 'PASS native browser continuation') + ': ' + checks.length + ' checks; evidence: ' + evidence)
}
