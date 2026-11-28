import assert from 'node:assert/strict'
import { createServer } from 'node:http'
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
if (!process.argv[2]) throw new Error('Usage: node scripts/test-skill-secret-desktop.mjs <DSH runtime> [driver] [app]')
for (const file of [path.join(runtime, 'package.json'), driver, executable]) assert.ok(existsSync(file), 'Missing ' + file)
const evidence = mkdtempSync(path.join(root, '.research/skill-secret-window-'))
const state = path.join(evidence, 'state')
const project = path.join(evidence, '技能验收工作区')
const profileRoot = path.join(evidence, 'profile')
const socket = path.join(evidence, 'app.sock')
const env = { ...process.env,
  TEMP: path.join(evidence, 'tmp'), TMP: path.join(evidence, 'tmp'),
  USERPROFILE: profileRoot, APPDATA: path.join(profileRoot, 'AppData/Roaming'),
  LOCALAPPDATA: path.join(profileRoot, 'AppData/Local'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: path.basename(evidence),
}
for (const name of ['DSH_HOME', 'DSH_MYGO_NODE', 'DSH_MYGO_DATA', 'DSH_MYGO_ONBOARDING', 'ELECTRON_RUN_AS_NODE']) delete env[name]
for (const dir of [state, project, env.TEMP, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(profileRoot)
const skillDir = path.join(project, '.dsh/skills/hover-check')
mkdirSync(skillDir, { recursive: true })
writeFileSync(path.join(skillDir, 'SKILL.md'), '---\nname: hover-check\ndescription: Native disclosure acceptance\n---\n\n技能内容已从项目文件读取。\n')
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
    desktop = spawn(executable, ['-runtime', runtime, '-state', state, '-project', project, '-node', process.execPath, '-use-provider-env'], { env, cwd: root, windowsHide: false, stdio: ['ignore', log, log] })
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

const raw = 'URL https://alice:secret@example.test/path | JWT eyJabcdefgh.eyJijklmnop.qrstuvwx'
const masked = 'URL https://alice:******@example.test/path | JWT eyJabcde************************'
const urlRevealed = 'URL https://alice:secret@example.test/path | JWT eyJabcde************************'
const jwtRevealed = 'URL https://alice:******@example.test/path | JWT eyJabcdefgh.eyJijklmnop.qrstuvwx'
let callSeen = false, toolSucceeded = false, rawInputSeen = false
const server = createServer(async (req, res) => {
  const chunks = []
  for await (const chunk of req) chunks.push(chunk)
  const payload = JSON.parse(Buffer.concat(chunks))
  res.writeHead(200, { 'Content-Type': 'text/event-stream' })
  const emit = (type, fields) => res.write('event: ' + type + '\ndata: ' + JSON.stringify({ type, ...fields }) + '\n\n')
  emit('message_start', { message: { id: 'native-skill-secret', type: 'message', role: 'assistant', model: payload.model, content: [], stop_reason: null, stop_sequence: null, usage: { input_tokens: 25, output_tokens: 0 } } })
  const content = payload.messages?.at(-1)?.content
  const result = Array.isArray(content) && content.find(b => b.type === 'tool_result' && b.tool_use_id === 'native_skill')
  let reason = 'end_turn'
  if (!payload.tools?.length) {
    emit('content_block_start', { index: 0, content_block: { type: 'text', text: '技能与凭据验收' } })
  } else if (result) {
    const resultText = typeof result.content === 'string' ? result.content : JSON.stringify(result.content)
    toolSucceeded = !result.is_error && resultText.includes('技能内容已从项目文件读取')
    emit('content_block_start', { index: 0, content_block: { type: 'text', text: toolSucceeded ? '技能验收完成。' : '技能执行失败：' + resultText } })
  } else {
    callSeen = true
    rawInputSeen = JSON.stringify(payload.messages).includes(raw)
    assert.ok(payload.tools.some(t => t.name === 'skill'), 'real runtime must advertise skill')
    emit('content_block_start', { index: 0, content_block: { type: 'tool_use', id: 'native_skill', name: 'skill', input: {} } })
    emit('content_block_delta', { index: 0, delta: { type: 'input_json_delta', partial_json: JSON.stringify({ name: 'hover-check' }) } })
    reason = 'tool_use'
  }
  emit('content_block_stop', { index: 0 })
  emit('message_delta', { delta: { stop_reason: reason, stop_sequence: null }, usage: { output_tokens: 40 } })
  emit('message_stop', {})
  res.end()
})
function visible(text) { return nodes().some(n => n.role === 'text' && n.label === text) }
function secretControls(bubbleLabel) {
  const tree = nodes(), bubble = tree.find(n => n.role === 'text' && n.label === bubbleLabel)
  if (!bubble) return []
  return tree.filter(n => n.role === 'button' && ['显示凭据', '隐藏凭据'].includes(n.label) && n.actions?.includes('press') &&
    n.bounds.x >= bubble.bounds.x - 1 && n.bounds.y >= bubble.bounds.y - 1 &&
    n.bounds.x + n.bounds.width <= bubble.bounds.x + bubble.bounds.width + 1 &&
    n.bounds.y + n.bounds.height <= bubble.bounds.y + bubble.bounds.height + 1)
}
function secretEyes(label, bubbleLabel) { return secretControls(bubbleLabel).filter(n => n.label === label) }
function assertSameEyeGeometry(before, after, phase) {
  assert.equal(after.length, before.length, phase + ': one eye per credential')
  for (let i = 0; i < before.length; i++) {
    for (const key of ['x', 'y', 'width', 'height']) {
      assert.ok(Math.abs(before[i].bounds[key] - after[i].bounds[key]) <= 0.5, phase + ': eye ' + i + ' moved in ' + key)
    }
  }
}
async function secretEye(label, index, bubbleLabel) {
  const node = await until(() => secretEyes(label, bubbleLabel)[index], `credential eye ${label} ${index}`)
  drive('click', 'id=' + node.id, '--settle', '--timeout', '3s')
}
function sidebarSessionRow(label) {
  return nodes().find(n => n.role === 'button' && n.label === label && n.actions?.includes('press') && n.bounds.x < 400 && n.bounds.y > 100 && n.bounds.height >= 28 && n.bounds.height <= 42)
}
async function renameVisibleSession(from, to) {
  const row = await until(() => sidebarSessionRow(from), 'session row ' + from)
  drive('pointer', 'move', 'id=' + row.id, '--settle', '--timeout', '3s')
  const menu = await until(() => nodes().find(n => n.role === 'button' && n.label === '会话选项' && n.bounds.y >= row.bounds.y - 2 && n.bounds.y < row.bounds.y + row.bounds.height + 2), 'session menu button')
  drive('click', 'id=' + menu.id, '--settle', '--timeout', '3s')
  await click('重命名', 'button')
  const field = await until(() => nodes().find(n => n.role === 'textField' && n.label === '会话名称'), 'rename field')
  drive('fill', 'id=' + field.id, to, '--settle', '--timeout', '3s')
  await click('保存', 'button')
  await until(() => sidebarSessionRow(to), 'renamed session row')
}
async function revealControl(label) {
  for (let i = 0; i < 8; i++) {
    const tree = nodes(), timeline = tree.find(n => n.label === '会话内容')
    const node = tree.find(n => n.label === label && n.actions?.includes('press'))
    if (node && (!timeline || node.bounds.y >= timeline.bounds.y && node.bounds.y + node.bounds.height <= timeline.bounds.y + timeline.bounds.height)) return node
    assert.ok(timeline, 'conversation viewport')
    drive('wheel', 'id=' + timeline.id, '0', '-240', '--precise', '--settle', '--timeout', '3s')
  }
  throw new Error('Missing visible control ' + label)
}
try {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve))
  env.DEEPSEEK_BASE_URL = 'http://127.0.0.1:' + server.address().port
  env.DEEPSEEK_API_KEY = 'native-fixture-not-a-real-key'
  console.log('evidence: ' + evidence)
  await launch()
  stage = 'real skill tool invocation and masked user text'
  await click('新会话', 'button')
  const input = nodes().find(n => n.role === 'textField' && n.label === '消息')
  drive('fill', 'id=' + input.id, raw, '--settle', '--timeout', '3s')
  drive('key', 'Ctrl+Enter', '--settle', '--timeout', '3s')
  await until(() => visible('技能验收完成。'), 'real skill response')
  assert.ok(callSeen && toolSucceeded, 'installed runtime must execute the project skill successfully')
  assert.ok(rawInputSeen, 'masking must preserve the original model input')
  await until(() => visible(masked), 'masked URL and JWT in sent user bubble')
  await renameVisibleSession('新会话', 'secret-first-session')
  assert.equal(visible(raw), false, 'sent user bubble starts masked')
  capture('00-masked')
  report.steps.push({ stage, pass: true })
  stage = 'independent credential reveal and constant-width monospace layout'
  const user = nodes().find(n => n.role === 'text' && n.label === masked)
  assert.ok(user, 'masked user bubble')
  drive('pointer', 'move', 'id=' + user.id, '--settle', '--timeout', '3s')
  assert.equal(secretEyes('显示凭据', masked).length, 2, 'each secret value has its own inline eye')
  const eyeGeometry = secretControls(masked).map(n => n.bounds)
  await secretEye('显示凭据', 0, masked)
  await until(() => visible(urlRevealed), 'only the URL value revealed')
  assert.equal(visible(raw), false, 'the JWT remains masked after revealing the URL')
  assert.equal(secretEyes('隐藏凭据', urlRevealed).length, 1, 'only the first eye reports revealed')
  assertSameEyeGeometry(eyeGeometry, secretControls(urlRevealed), 'revealing the URL')
  capture('01-url-only-revealed')
  await secretEye('显示凭据', 0, urlRevealed)
  await until(() => visible(raw), 'second value revealed independently')
  assert.equal(secretEyes('隐藏凭据', raw).length, 2, 'both values reveal independently')
  assertSameEyeGeometry(eyeGeometry, secretControls(raw), 'revealing the JWT')
  capture('02-both-revealed')
  await secretEye('隐藏凭据', 0, raw)
  await until(() => visible(jwtRevealed), 'first value hides without affecting the second')
  await secretEye('隐藏凭据', 0, jwtRevealed)
  await until(() => visible(masked), 'both values masked again')
  assertSameEyeGeometry(eyeGeometry, secretControls(masked), 'masking the values again')
  capture('03-both-masked')
  report.steps.push({ stage, pass: true })
  stage = 'open process group'
  drive('pointer', 'move', '10', '45', '--settle', '--timeout', '3s')
  const process = nodes().find(n => n.actions?.includes('press') && /加载.*技能|已完成.*用时/.test(n.label ?? '') && n.label !== 'hover-check')
  if (process) drive('click', 'id=' + process.id, '--settle', '--timeout', '3s')
  const row = await revealControl('hover-check')
  drive('pointer', 'move', '10', '45', '--settle', '--timeout', '3s')
  capture('02-skill-idle')
  drive('pointer', 'move', 'id=' + row.id, '--settle', '--timeout', '3s')
  capture('03-skill-hover')
  stage = 'expand and collapse skill instructions'
  drive('click', 'id=' + row.id, '--settle', '--timeout', '3s')
  await until(() => nodes().some(n => n.label?.includes('技能内容已从项目文件读取')), 'expanded instructions')
  drive('pointer', 'move', '10', '45', '--settle', '--timeout', '3s')
  capture('04-skill-open')
  const openRow = await revealControl('hover-check')
  drive('pointer', 'move', 'id=' + openRow.id, '--settle', '--timeout', '3s')
  const inspect = await until(() => nodes().find(n => n.role === 'button' && n.label === '查看' && n.actions?.includes('press')), 'skill call inspect button')
  drive('click', 'id=' + inspect.id, '--settle', '--timeout', '3s')
  await until(() => nodes().some(n => n.label === '内容预览'), 'recorded skill call preview')
  const preview = nodes().map(n => n.label ?? '').join('\n')
  for (const field of ['"callId"', 'native_skill', '"tool"', '"arguments"', 'hover-check', '"content"', '技能内容已从项目文件读取']) {
    assert.ok(preview.includes(field), 'skill preview must show ' + field)
  }
  capture('05-skill-inspection')
  await click('关闭预览', 'button')
  assert.equal(nodes().some(n => n.label === '内容预览'), false, 'preview closes')
  assert.ok(nodes().some(n => n.label?.includes('技能内容已从项目文件读取')), 'closing preview keeps the expanded skill row')
  capture('06-skill-preview-closed-row-open')
  const openRowAgain = await revealControl('hover-check')
  drive('click', 'id=' + openRowAgain.id, '--settle', '--timeout', '3s')
  assert.equal(nodes().some(n => n.role === 'text' && n.label?.includes('技能内容已从项目文件读取')), false, 'instructions disappear after the second disclosure click')
  capture('07-skill-closed')
  report.steps.push({ stage, pass: true })
  stage = 'switch away from a revealed session and remask on return'
  await secretEye('显示凭据', 0, masked)
  await until(() => visible(urlRevealed), 'original session has one revealed value')
  const previousSession = sidebarSessionRow('secret-first-session')
  assert.ok(previousSession, 'named original session row')
  await click('新会话', 'button')
  await until(() => !visible(masked) && !visible(urlRevealed), 'new session has no previous message')
  const oldSession = await until(() => sidebarSessionRow('secret-first-session'), 'original session after switching')
  drive('click', 'id=' + oldSession.id, '--settle', '--timeout', '3s')
  await until(() => visible(masked), 'original message remasked when its session is reopened')
  assert.equal(visible(urlRevealed), false, 'revealed value does not survive switching sessions')
  assert.equal(visible(raw), false, 'returning session still masks both credentials')
  assert.ok(rawInputSeen, 'masking preserves the original model input')
  capture('08-session-return-remasked')
  report.steps.push({ stage, pass: true })
  await quit()
  report.pass = true
  console.log('PASS native independent URL/JWT reveal, skill inspection, preview close, and new-session remasking')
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
  server.closeAllConnections()
  await new Promise(resolve => server.close(resolve))
  report.finishedAt = new Date().toISOString()
  writeFileSync(path.join(evidence, 'result.json'), JSON.stringify(report, null, 2) + '\n')
}
if (failure) process.exitCode = 1

