import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { setTimeout as delay } from 'node:timers/promises'
import { seedProfile } from './fixtures/fake-profile.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const runtime = path.resolve(process.argv[2] ?? '')
const driver = path.resolve(process.argv[3] ?? path.join(root, '.research/windows-probe/mygo-automation.exe'))
const executable = path.resolve(process.argv[4] ?? path.join(root, 'dist/DSH-MyGo-automation.exe'))
const nodeMode = process.argv[5] ?? 'auto'
assert.ok(['auto', 'explicit'].includes(nodeMode), 'Node mode must be auto or explicit')
for (const file of [path.join(runtime, 'package.json'), driver, executable]) assert.ok(existsSync(file), `Missing ${file}`)
const evidence = mkdtempSync(path.join(root, '.research/workspace-click-'))
const state = path.join(evidence, 'state with spaces')
const projectA = path.join(evidence, '甲工作区 空格')
const projectB = path.join(evidence, '乙工作区 空格')
const socket = path.join(evidence, 'app.sock')
const env = { ...process.env,
  TEMP: path.join(evidence, 'tmp'), TMP: path.join(evidence, 'tmp'),
  HOME: path.join(evidence, 'home'), USERPROFILE: path.join(evidence, 'home'),
  APPDATA: path.join(evidence, 'appdata'), LOCALAPPDATA: path.join(evidence, 'cache'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: path.basename(evidence),
}
for (const name of ['DSH_MYGO_NODE', 'DSH_MYGO_DATA', 'DSH_MYGO_ONBOARDING', 'DSH_HOME', 'ELECTRON_RUN_AS_NODE']) delete env[name]
for (const dir of [state, projectA, projectB, env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(env.HOME)
writeFileSync(path.join(state, 'workspace.json'), JSON.stringify({ projects: [projectA, projectB].map(dir => ({ path: dir, name: path.basename(dir), sessionId: '', draft: '' })) }, null, 2) + '\n')
const report = { evidence, nodeMode, startedAt: new Date().toISOString(), steps: [] }
let desktop, attached = false, stage = 'start', failure
const driverOut = path.join(evidence, 'driver.stdout')
const driverErr = path.join(evidence, 'driver.stderr')
function runDriver(args, timeout = 5000) {
  const out = openSync(driverOut, 'w'), err = openSync(driverErr, 'w')
  try {
    const result = spawnSync(driver, args, { env, cwd: root, windowsHide: true, timeout, stdio: ['ignore', out, err] })
    if (result.error) throw result.error
    return { status: result.status, stdout: readFileSync(driverOut, 'utf8'), stderr: readFileSync(driverErr, 'utf8') }
  } finally { closeSync(out); closeSync(err) }
}
function drive(...args) {
  const result = runDriver(args)
  assert.equal(result.status, 0, `Driver ${args[0]}: ${result.stdout}${result.stderr}`)
  return result.stdout
}
const nodes = () => JSON.parse(drive('snapshot', '--json')).nodes
const saved = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'), 'utf8')).projects
async function until(check, description, timeout = 45000) {
  const deadline = Date.now() + timeout
  for (;;) {
    if (desktop?.startError) throw desktop.startError
    assert.ok(desktop?.exitCode === null && desktop?.signalCode === null, `${description}: app exited`)
    const result = check()
    if (result) return result
    assert.ok(Date.now() < deadline, `Timed out: ${description}`)
    await delay(150)
  }
}
function control(label, role) {
  return nodes().find(node => node.label === label && (!role || node.role === role) && !node.states?.includes('disabled') && node.actions?.includes('press'))
}
async function click(label, role) {
  const node = await until(() => control(label, role), `control ${label}`)
  drive('click', `id=${node.id}`, '--settle', '--timeout', '2s')
}
function nativeWindow() {
  const output = openSync(path.join(evidence, 'window.json'), 'w')
  const script = `$p=Get-Process -Id ${desktop.pid} -ErrorAction Stop; [pscustomobject]@{pid=$p.Id;handle=$p.MainWindowHandle.ToInt64();title=$p.MainWindowTitle}|ConvertTo-Json -Compress`
  try {
    const result = spawnSync('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command', script], { env, cwd: root, windowsHide: true, stdio: ['ignore', output, output] })
    assert.equal(result.status, 0, 'read native window identity')
  } finally { closeSync(output) }
  return JSON.parse(readFileSync(path.join(evidence, 'window.json'), 'utf8').replace(/^\uFEFF/, ''))
}
function capture(name) {
  drive('screenshot', path.join(evidence, name + '.png'))
  writeFileSync(path.join(evidence, name + '.snapshot.json'), JSON.stringify(JSON.parse(drive('snapshot', '--json')), null, 2) + '\n')
}
function verifyFolderClick(expectedProject, expectedSession, draft, identity) {
  const tree = nodes()
  assert.equal(saved()[0].path, expectedProject, 'Folder expansion must keep the current workspace')
  assert.equal(saved().find(p => p.path === expectedProject).sessionId, expectedSession, 'Folder expansion must keep the current Session')
  assert.ok(tree.some(n => n.role === 'textField' && n.label === '消息' && n.value === draft), 'Folder expansion must preserve the composer draft')
  assert.ok(!tree.some(n => /正在启动 DSH|正在连接 DSH|DSH 启动失败/.test(n.label ?? '')), 'Folder expansion must not start or reconnect a runtime')
  assert.deepEqual(nativeWindow(), identity, 'Folder expansion must keep the same process and native window')
}
async function chooseProject(dir) {
  const trigger = await until(() => control('选择工作区', 'menuButton'), 'workspace switcher')
  drive('press', `id=${trigger.id}`, '--settle', '--timeout', '2s')
  const menuSnapshot = nodes()
  writeFileSync(path.join(evidence, `menu-${path.basename(dir)}.snapshot.json`), JSON.stringify(menuSnapshot, null, 2) + '\n')
  const item = await until(() => menuSnapshot.find(node => node.label === path.basename(dir) && node.role.startsWith('menuItem') && node.actions?.includes('press')), `workspace menu item ${path.basename(dir)}`, 3000)
  drive('press', `id=${item.id}`, '--settle', '--timeout', '2s')
  await until(() => saved()[0].path === dir && nodes().some(n => n.role === 'textField' && n.label === '消息'), `workspace ${dir}`)
}
try {
  const args = ['-runtime', runtime, '-state', state, '-project', projectA]
  if (nodeMode === 'explicit') args.push('-node', process.execPath)
  const log = openSync(path.join(evidence, 'desktop.log'), 'w')
  try { desktop = spawn(executable, args, { env, cwd: root, windowsHide: false, stdio: ['ignore', log, log] }) } finally { closeSync(log) }
  desktop.on('error', error => { desktop.startError = error })
  report.pid = desktop.pid
  console.log(`evidence: ${evidence}`)
  await until(() => runDriver(['open', '--socket', socket], 2000).status === 0, 'native automation socket', 20000)
  attached = true
  stage = 'initial runtime connection'
  await until(() => {
    const tree = nodes()
    const error = tree.find(n => /DSH 启动失败/.test(n.label ?? ''))
    if (error) throw new Error(error.label)
    return tree.some(n => n.role === 'textField' && n.label === '消息')
  }, stage)
  const identity = nativeWindow()
  assert.ok(identity.handle > 0, 'App must own a visible native window')
  report.window = identity
  await click('新会话')
  const sessionA = await until(() => saved().find(p => p.path === projectA)?.sessionId, 'create real SDK Session A')
  const draft = '文件夹展开时保留这段草稿'
  const input = nodes().find(n => n.role === 'textField' && n.label === '消息')
  drive('fill', `id=${input.id}`, draft, '--settle', '--timeout', '2s')
  capture('01-before')
  stage = 'folder expansion and collapse'
  for (const [index, label] of [path.basename(projectB), path.basename(projectB), path.basename(projectB), path.basename(projectA), path.basename(projectA), path.basename(projectB)].entries()) {
    await click(label, 'button')
    verifyFolderClick(projectA, sessionA, draft, identity)
    capture(`02-folder-${index + 1}`)
    report.steps.push({ stage, label, pass: true })
  }
  stage = 'explicit workspace selection'
  await chooseProject(projectB)
  await click('新会话')
  const sessionB = await until(() => saved().find(p => p.path === projectB)?.sessionId, 'create real SDK Session B')
  assert.notEqual(sessionA, sessionB, 'Workspaces have separate real Sessions')
  capture('03-selected-b')
  await chooseProject(projectA)
  await until(() => nodes().some(n => n.role === 'textField' && n.label === '消息' && n.value === draft), 'restore draft in Session A')
  assert.deepEqual(nativeWindow(), identity, 'Explicit workspace selection keeps native process and window')
  capture('04-return-to-a')
  report.steps.push({ stage, pass: true })
  report.pass = true
  console.log('PASS: folder clicks preserve Session, draft, PID and HWND; explicit selection restores each workspace')
} catch (error) {
  failure = error
  report.pass = false
  report.failure = { stage, message: String(error.stack ?? error) }
  if (attached) { try { capture('failure') } catch (captureError) { report.captureError = String(captureError) } }
  console.error(report.failure.message)
} finally {
  if (desktop?.exitCode === null && desktop?.signalCode === null) {
    if (attached) { try { drive('key', 'Ctrl+Q', '--settle', '--timeout', '2s') } catch (error) { report.shutdownError = String(error) } }
    const deadline = Date.now() + 5000
    while (desktop.exitCode === null && desktop.signalCode === null && Date.now() < deadline) await delay(100)
    if (desktop.exitCode === null && desktop.signalCode === null) desktop.kill()
  }
  report.finishedAt = new Date().toISOString()
  writeFileSync(path.join(evidence, 'result.json'), JSON.stringify(report, null, 2) + '\n')
}
if (failure) process.exitCode = 1
