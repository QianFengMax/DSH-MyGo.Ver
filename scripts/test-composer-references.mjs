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
if (!process.argv[2]) throw new Error('Usage: node scripts/test-composer-references.mjs <DSH runtime> [driver] [app]')
for (const file of [path.join(runtime, 'package.json'), driver, executable]) assert.ok(existsSync(file), 'Missing ' + file)
const evidence = mkdtempSync(path.join(root, '.research/composer-reference-window-'))
const state = path.join(evidence, 'state')
const project = path.join(evidence, '引用工作区 空格')
const profileRoot = path.join(evidence, 'profile')
const socket = path.join(evidence, 'app.sock')
const referencedFile = path.join(project, '带 空格.md')
const env = { ...process.env,
  TEMP: path.join(evidence, 'tmp'), TMP: path.join(evidence, 'tmp'),
  USERPROFILE: profileRoot, APPDATA: path.join(profileRoot, 'AppData/Roaming'),
  LOCALAPPDATA: path.join(profileRoot, 'AppData/Local'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: path.basename(evidence),
}
for (const name of ['DSH_HOME', 'DSH_MYGO_NODE', 'DSH_MYGO_DATA', 'DSH_MYGO_ONBOARDING', 'ELECTRON_RUN_AS_NODE']) delete env[name]
for (const dir of [state, project, env.TEMP, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(profileRoot)
writeFileSync(referencedFile, '# 重启后仍可预览\n\n这里显示原文件内容，引用身份和草稿保持不变。\n')
const report = { evidence, steps: [] }
const driverOut = path.join(evidence, 'driver.stdout')
const driverErr = path.join(evidence, 'driver.stderr')
let desktop, attached = false, stage = 'launch', failure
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
  assert.equal(result.status, 0, 'Driver ' + args[0] + ': ' + result.stdout + result.stderr)
  return result.stdout
}
const snapshot = () => JSON.parse(drive('snapshot', '--json'))
const nodes = () => snapshot().nodes
const savedProject = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'), 'utf8')).projects[0]
const savedDraft = () => {
  const project = savedProject()
  return project.drafts?.[project.sessionId]
}
async function until(check, what, timeout = 45000) {
  const deadline = Date.now() + timeout
  for (;;) {
    if (desktop?.startError) throw desktop.startError
    assert.ok(desktop?.exitCode === null && desktop?.signalCode === null, what + ': native process exited')
    const value = check()
    if (value) return value
    assert.ok(Date.now() < deadline, 'Timed out: ' + what)
    await delay(150)
  }
}
async function click(label, role) {
  const node = await until(() => nodes().find(n => n.label === label && (!role || n.role === role) && n.actions?.includes('press') && !n.states?.includes('disabled')), 'control ' + label)
  drive('click', 'id=' + node.id, '--settle', '--timeout', '2s')
}
function capture(name) {
  drive('screenshot', path.join(evidence, name + '.png'))
  writeFileSync(path.join(evidence, name + '.snapshot.json'), JSON.stringify(snapshot(), null, 2) + '\n')
}
async function launch() {
  const log = openSync(path.join(evidence, 'desktop-' + (report.steps.length + 1) + '.log'), 'w')
  try {
    desktop = spawn(executable, ['-runtime', runtime, '-state', state, '-project', project, '-node', process.execPath, '-read-only'], { env, cwd: root, windowsHide: false, stdio: ['ignore', log, log] })
  } finally { closeSync(log) }
  desktop.on('error', error => { desktop.startError = error })
  await until(() => runDriver(['open', '--socket', socket], 2000).status === 0, 'native automation socket', 20000)
  attached = true
  await until(() => {
    const tree = nodes()
    const error = tree.find(n => /DSH 启动失败|打开会话失败/.test(n.label ?? ''))
    if (error) throw new Error(error.label)
    return tree.find(n => n.role === 'textField' && n.label === '消息')
  }, 'composer connected to Host')
}
async function quit() {
  // Quit flushes the real store; closing the window would only hide it to tray.
  drive('key', 'Esc', '--settle', '--timeout', '2s')
  await click('应用', 'button')
  const exit = await until(() => nodes().find(n => n.role === 'button' && n.label === '退出'), 'quit menu item')
  const clicked = runDriver(['click', 'id=' + exit.id])
  assert.ok(clicked.status === 0 || clicked.stderr.includes('no_window: window') && clicked.stderr.includes('closed'), 'Quit click failed: ' + clicked.stdout + clicked.stderr)
  const deadline = Date.now() + 15000
  while (desktop.exitCode === null && desktop.signalCode === null && Date.now() < deadline) await delay(100)
  assert.equal(desktop.exitCode, 0, 'native app must shut down gracefully')
  attached = false
}
async function previewReference(name, expectedDraft) {
  const input = await until(() => nodes().find(n => n.role === 'textField' && n.label === '消息'), 'composer')
  drive('click', String(input.bounds.x + 12), String(input.bounds.y + 12), '--settle', '--timeout', '2s')
  await until(() => nodes().some(n => n.label === '重启后仍可预览'), 'actual Markdown file contents')
  assert.deepEqual(savedDraft(), expectedDraft, 'preview click must preserve the semantic draft')
  capture(name)
  report.steps.push({ stage, pass: true })
}
try {
  console.log('evidence: ' + evidence)
  await launch()
  stage = 'insert reference from native inline menu'
  await click('新会话', 'button')
  const owner = await until(() => savedProject()?.sessionId, 'real Session')
  const input = nodes().find(n => n.role === 'textField' && n.label === '消息')
  drive('fill', 'id=' + input.id, '@带', '--settle', '--timeout', '2s')
  const candidate = await until(() => nodes().find(n => n.role === 'button' && n.label === '带 空格.md'), 'file candidate')
  const viewport = nodes().find(n => n.role === 'list' && candidate.bounds.y >= n.bounds.y && candidate.bounds.y < n.bounds.y + n.bounds.height)
  assert.ok(viewport && candidate.bounds.y + candidate.bounds.height <= viewport.bounds.y + viewport.bounds.height + 1, 'the complete file candidate must fit inside its menu viewport')
  capture('00-candidate-menu')
  await click('带 空格.md', 'button')
  const expectedDraft = await until(() => {
    const draft = savedDraft()
    return draft?.references?.some(ref => ref.kind === 'file' && ref.id === referencedFile) && draft
  }, 'persisted absolute file reference')
  capture('01-inserted')
  report.steps.push({ stage, pass: true })
  stage = 'preview referenced file'
  await previewReference('02-preview', expectedDraft)
  await quit()
  stage = 'restore reference after native app restart'
  await launch()
  assert.equal(savedProject().sessionId, owner, 'restart must retain the owning Session')
  assert.deepEqual(savedDraft(), expectedDraft, 'restart must retain reference identity and text')
  capture('03-restored')
  await previewReference('04-restored-preview', expectedDraft)
  stage = 'settings shortcut opens the settings surface'
  drive('key', 'Ctrl+,', '--settle', '--timeout', '2s')
  await until(() => {
    const tree = nodes()
    return tree.some(n => n.role === 'dialog' && n.label === '设置') && tree.some(n => n.role === 'button' && n.label === '通用设置')
  }, 'settings dialog and general section')
  capture('05-settings')
  report.steps.push({ stage, pass: true })
  await quit()
  report.pass = true
  console.log('PASS: native inline reference, real file preview, restart restore, settings shortcut')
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
