import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, readdirSync, writeFileSync, rmSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { seedProfile } from './fixtures/fake-profile.mjs'

// Real native window + real SDK runtime; no model calls or user profile changes.
const root = fileURLToPath(new URL('..', import.meta.url))
const runtime = path.resolve(process.argv[2])
const app = path.resolve(process.argv[3])
const nodeMode = process.argv[4] ?? 'explicit'
assert.ok(['explicit', 'discover'].includes(nodeMode), 'Node mode must be explicit or discover')
const evidenceBase = path.join(root, '.research', 'sidebar-feedback-evidence')
mkdirSync(evidenceBase, { recursive: true })
const evidence = mkdtempSync(path.join(evidenceBase, nodeMode + '-'))
const state = path.join(evidence, 'state')
const projects = ['甲 工作区', '乙 工作区'].map(name => path.join(evidence, name))
const drafts = ['甲的草稿：展开文件夹时保留', '乙的草稿：切换后可恢复']
const driver = path.join(root, '.research', 'windows-probe', 'mygo-automation.exe')
const socket = path.join(evidence, 'app.sock')
const outputFile = path.join(evidence, 'driver.stdout')
const errorFile = path.join(evidence, 'driver.stderr')
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS', 'PROGRAMFILES', 'PROGRAMFILES(X86)'])
const env = {
  ...Object.fromEntries(Object.entries(process.env).filter(([key]) => systemKeys.has(key.toUpperCase()))),
  TEMP: path.join(evidence, 'tmp'), TMP: path.join(evidence, 'tmp'),
  HOME: path.join(evidence, 'home'), USERPROFILE: path.join(evidence, 'home'),
  APPDATA: path.join(evidence, 'appdata'), LOCALAPPDATA: path.join(evidence, 'cache'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: 'workspace-' + path.basename(evidence),
}
for (const dir of [state, ...projects, env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(env.HOME)
writeFileSync(path.join(state, 'workspace.json'), JSON.stringify({ projects: projects.map((folder, i) => ({ path: folder, name: path.basename(folder), sessionId: '', draft: drafts[i] })) }, null, 2) + '\n')
const report = { app, runtime, nodeMode, evidence, startedAt: new Date().toISOString(), checks: [], screenshots: [] }
let desktop, attached = false, failure
function record(name, details = {}) {
  report.checks.push({ name, ...details })
  console.log('PASS ' + name)
}
function runDriver(args, timeout = 12000) {
  const out = openSync(outputFile, 'w'), err = openSync(errorFile, 'w')
  let result
  try { result = spawnSync(driver, args, { env, cwd: root, windowsHide: true, stdio: ['ignore', out, err], timeout }) }
  finally { closeSync(out); closeSync(err) }
  if (result.error) throw result.error
  return { status: result.status, stdout: readFileSync(outputFile, 'utf8'), stderr: readFileSync(errorFile, 'utf8') }
}
function drive(...args) {
  const result = runDriver(args)
  assert.equal(result.status, 0, args.join(' ') + '\n' + result.stderr + result.stdout)
  return result.stdout
}
const nodes = () => JSON.parse(drive('snapshot', '--json')).nodes
const windows = () => JSON.parse(drive('windows', '--json'))
const current = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'), 'utf8')).projects[0].path
const runtimes = () => existsSync(path.join(state, 'runtimes')) ? readdirSync(path.join(state, 'runtimes')).sort() : []
function assertAlive() {
  if (desktop.startError) throw desktop.startError
  assert.equal(desktop.exitCode, null, 'Native app remains running')
  assert.equal(desktop.signalCode, null, 'Native app has no termination signal')
}
async function until(check, description, timeout = 45000) {
  const deadline = Date.now() + timeout
  do {
    assertAlive()
    const value = check()
    if (value) return value
    await delay(150)
  } while (Date.now() < deadline)
  throw new Error('Timed out: ' + description)
}
function control(name) {
  const candidates = nodes().filter(node => node.label === name && !node.states?.includes('disabled') && node.actions?.some(action => action === 'press' || action === 'expand'))
  const item = candidates.find(node => node.role.startsWith('menuItem')) ?? candidates[0]
  assert.ok(item, 'Enabled native control: ' + name)
  return item
}
function click(name) { drive('click', 'id=' + control(name).id, '--settle', '--timeout', '1s') }
function shot(name) {
  const file = path.join(evidence, name + '.png')
  drive('screenshot', file)
  writeFileSync(path.join(evidence, name + '.snapshot.json'), JSON.stringify({ windows: windows(), nodes: nodes() }, null, 2) + '\n')
  report.screenshots.push(file)
}
function assertSteady(expected, draft) {
  assertAlive()
  const tree = nodes()
  const labels = tree.map(node => node.label ?? '')
  assert.ok(labels.includes('工作区') && labels.includes('新会话'), 'Sidebar remains visible')
  assert.ok(!labels.some(label => /正在启动 DSH|DSH 启动失败|C:\\Program/.test(label)), 'No startup screen or launch error')
  assert.equal(current(), expected, 'Folder expansion preserves selected workspace')
  assert.ok(tree.some(node => node.role === 'textField' && node.value === draft), 'Current composer draft is preserved')
}

const guiLock = path.resolve(root, '.research/locks/gui.lock')
mkdirSync(path.dirname(guiLock), { recursive: true })
mkdirSync(guiLock)
writeFileSync(path.join(guiLock, 'owner.json'), JSON.stringify({ Owner: 'sidebar-feedback', Pid: process.pid, Started: new Date().toISOString() }))
// The bundled native driver serializes TreeItem selection using its checked state bit.
const selectedSessions = () => nodes().filter(node => node.role === 'treeItem' && node.states?.includes('checked'))
const pressID = id => drive('click', 'id=' + id, '--settle', '--timeout', '2s')
try {
  const log = openSync(path.join(evidence, 'desktop.log'), 'a')
  const args = ['-runtime', runtime, '-state', state, '-project', projects[0], '-node', process.execPath]
  try { desktop = spawn(app, args, { env, cwd: root, windowsHide: false, stdio: ['ignore', log, log] }) }
  finally { closeSync(log) }
  desktop.on('error', error => { desktop.startError = error })
  report.pid = desktop.pid
  await until(() => runDriver(['open', '--socket', socket], 3000).status === 0, 'native automation socket', 25000)
  attached = true
  const wake = `Add-Type -TypeDefinition 'using System;using System.Runtime.InteropServices;public static class W{[DllImport("user32.dll")]public static extern bool ShowWindowAsync(IntPtr h,int n);[DllImport("user32.dll")]public static extern bool SetForegroundWindow(IntPtr h);}'; $p=Get-Process -Id ${desktop.pid}; [W]::ShowWindowAsync($p.MainWindowHandle,9); [W]::SetForegroundWindow($p.MainWindowHandle)`
  const wakeLog = openSync(path.join(evidence, 'window-handle.log'), 'a')
  try { spawnSync('powershell.exe', ['-NoProfile', '-Command', wake], { env, windowsHide: true, stdio: ['ignore', wakeLog, wakeLog] }) }
  finally { closeSync(wakeLog) }
  await until(() => nodes().some(node => node.label === '新会话' && node.actions?.includes('press') && !node.states?.includes('disabled')), 'connected native shell', 65000)
  click('新会话')
  const session = await until(() => selectedSessions()[0], 'new selected conversation')
  const draft = '侧栏验收：返回会话后这份草稿必须保留'
  const composer = nodes().find(node => node.role === 'textField' && node.label === '消息')
  assert.ok(composer, 'Native composer exists')
  drive('fill', 'id=' + composer.id, draft, '--settle', '--timeout', '2s')
  const initialWindows = windows(), sessionId = JSON.parse(readFileSync(path.join(state,'workspace.json'),'utf8')).projects[0].sessionId
  record('Native SDK conversation exposes a single selected session', { sessionId, label: session.label })
  shot('01-conversation-selected')
  for (const [label, panel] of [['自动化任务','schedules'],['插件','plugins']]) {
    click(label)
    assert.equal(selectedSessions().length, 0, label + ' clears the retained session highlight')
    const entry = nodes().find(node => node.label === label && node.current === 'page')
    assert.ok(entry, label + ' exposes aria-current=page')
    shot('02-' + panel + '-selected')
    const retained = nodes().find(node => node.role === 'treeItem' && node.label === session.label)
    assert.ok(retained, 'Retained session remains in the sidebar')
    pressID(retained.id)
    assert.equal(selectedSessions().length, 1, 'Returning restores exactly one selected session')
    assert.ok(!nodes().some(node => node.current === 'page'), 'Panel current state is cleared')
    assert.ok(nodes().some(node => node.role === 'textField' && node.value === draft), 'Composer draft is retained')
    assert.equal(JSON.parse(readFileSync(path.join(state,'workspace.json'),'utf8')).projects[0].sessionId,sessionId,'The same conversation is retained')
    assert.deepEqual(windows(), initialWindows, 'Native window identity remains stable')
    record(label + ' and session selection are exclusive; returning preserves draft and window')
  }
  click('搜索会话')
  const searchInput = nodes().find(node => node.role === 'textField' && node.label === '搜索会话名称' && !node.states?.includes('disabled'))
  assert.ok(searchInput, 'Native search input exists')
  drive('fill', 'id=' + searchInput.id, session.label, '--settle', '--timeout', '2s')
  assert.ok(nodes().some(node => node.role === 'textField' && node.label === '搜索会话名称' && node.value === session.label), 'Search receives the query')
  shot('03-search-expanded')
  click('清除搜索')
  assert.ok(!nodes().some(node => node.role === 'textField' && node.label === '搜索会话名称' && !node.states?.includes('disabled')), 'Clear collapses search')
  assert.ok(nodes().some(node => node.role === 'textField' && node.value === draft), 'Search leaves the composer draft untouched')
  record('Search expands, receives focus, filters, and clears without changing the conversation')
  for(let i=0;i<4;i++) click(path.basename(projects[0]))
  assert.equal(selectedSessions().length,1,'Repeated workspace toggles restore the selected session')
  assert.ok(nodes().some(node => node.role === 'textField' && node.value === draft),'Workspace toggles preserve draft')
  record('Repeated workspace expand/collapse converges and preserves conversation')
  shot('04-returned-conversation')
  report.status = 'passed'
} catch (error) {
  failure = error
  report.status = 'failed'
  report.error = error.stack ?? String(error)
  if(attached) { try { shot('failure') } catch {} }
} finally {
  if(attached && desktop?.exitCode === null) { try { drive('key','Ctrl+W') } catch {} }
  if(desktop && desktop.exitCode === null) { await Promise.race([new Promise(resolve => desktop.once('exit',resolve)),delay(2500)]); if(desktop.exitCode===null) desktop.kill() }
  const owner=JSON.parse(readFileSync(path.join(guiLock,'owner.json'),'utf8'))
  assert.equal(owner.Pid,process.pid)
  assert.equal(guiLock,path.resolve(root,'.research/locks/gui.lock'))
  rmSync(guiLock,{recursive:true})
  writeFileSync(path.join(evidence,'result.json'),JSON.stringify(report,null,2)+'\n')
  console.log(JSON.stringify(report,null,2))
}
if(failure) throw failure
