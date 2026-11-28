import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const runtime = process.argv[2]
const driver = process.argv[3]
const app = process.argv[4] ?? path.join(root, 'dist', 'DSH-MyGo-automation.exe')
if (!runtime || !driver) throw new Error('Usage: node scripts/test-desktop.mjs <DSH runtime> <mygo-automation.exe> [app.exe]')

const scratch = path.join(root, '.research')
mkdirSync(scratch, { recursive: true })
const testRoot = mkdtempSync(path.join(scratch, 'native-e2e-'))
const state = path.join(testRoot, 'state')
const project = path.join(testRoot, '我的项目')
const otherProject = path.join(testRoot, '第二个项目')
const socket = path.join(testRoot, 'app.sock')
const portFile = path.join(testRoot, 'model-port.txt')
const env = {
  ...process.env,
  TEMP: path.join(testRoot, 'tmp'),
  TMP: path.join(testRoot, 'tmp'),
  LOCALAPPDATA: path.join(testRoot, 'cache'),
  MYGO_AUTOMATION: socket,
  MYGO_AUTOMATION_SESSION: 'dsh-mygo-native-e2e',
  DEEPSEEK_API_KEY: 'mygo-fixture-not-a-real-key',
}
for (const dir of [state, project, otherProject, env.TEMP, env.LOCALAPPDATA, path.join(root, 'dist')]) mkdirSync(dir, { recursive: true })
for (const name of ['DEEPSEEK_AUTH_TOKEN', 'OPENAI_API_KEY', 'ANTHROPIC_API_KEY', 'GOOGLE_API_KEY', 'GEMINI_API_KEY', 'AWS_ACCESS_KEY_ID', 'AWS_SECRET_ACCESS_KEY', 'AWS_SESSION_TOKEN', 'GOOGLE_APPLICATION_CREDENTIALS']) delete env[name]

function start(file, args, hidden = true) {
  const process = spawn(file, args, { env, cwd: root, stdio: 'inherit', windowsHide: hidden })
  process.on('error', error => { process.startError = error })
  return process
}

async function eventually(check, what, child) {
  const deadline = Date.now() + 20_000
  do {
    if (child?.startError) throw child.startError
    if (child?.exitCode != null) throw new Error(`${what}: ${child.exitCode}`)
    if (check()) return
    await delay(100)
  } while (Date.now() < deadline)
  throw new Error(`Timed out: ${what}`)
}

function drive(...args) {
  const result = spawnSync(path.resolve(driver), args, { env, encoding: 'utf8', cwd: root, windowsHide: true, timeout: 51_000 })
  if (result.error) throw result.error
  if (result.status) {
    const snapshot = spawnSync(path.resolve(driver), ['snapshot'], { env, encoding: 'utf8', cwd: root, windowsHide: true, timeout: 3000 })
    throw new Error(`${args.join(' ')}: ${result.stderr}\n${snapshot.stdout ?? ''}`)
  }
  return result.stdout
}
const waitText = (text, timeout = '12s') => drive('wait', '--text', text, '--timeout', timeout)
const key = (...key) => drive('key', ...key, '--settle', '--timeout', '3s')
const type = text => drive('type', text, '--settle', '--timeout', '3s')
const waitProjectState=async (label,status)=>eventually(()=>JSON.parse(drive('snapshot','--json')).nodes.some(node=>node.role==='button'&&node.label===label&&node.description?.includes(status)),`${label} ${status}`,desktop)
const savedProject = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'), 'utf8')).projects[0]

async function show(args = []) {
  const desktop = start(path.resolve(app), [
    '-runtime', path.resolve(runtime), '-state', state, '-node', process.execPath,
    '-use-provider-env', '-read-only', ...args,
  ], false)
  try {
    await eventually(() => {
      // On Windows an AF_UNIX socket is a reparse point which Node's stat
      // may report absent. The Go driver can dial it directly.
      const attempt = spawnSync(path.resolve(driver), ['open', '--socket', socket], { env, encoding: 'utf8', cwd: root, windowsHide: true, timeout: 3000 })
      return attempt.status === 0
    }, 'native automation socket', desktop)
    await eventually(() => drive('windows').includes('[content] "DSH-MyGo"'), 'native content window', desktop)
    console.log(drive('windows').trim())
    return desktop
  } catch (error) {
    desktop.kill()
    throw error
  }
}

async function close(desktop) {
  // Ctrl+W closes the native window, flushing the draft; the automation
  // socket may disappear before it can answer the key reply.
  const result = spawnSync(path.resolve(driver), ['key', 'Ctrl+W'], { env, encoding: 'utf8', cwd: root, windowsHide: true, timeout: 5000 })
  try {
    await eventually(() => desktop.exitCode != null, 'graceful desktop shutdown')
  } catch (error) {
    throw new Error(`${error.message}\n${result.stderr ?? ''}`)
  }
  assert.equal(desktop.exitCode, 0)
}

const question = '请读一下此项目的工作目标。'
const draft = '明天继续：检查项目目录和交付件。'
let model, desktop
try {
  model = start(process.execPath, [path.join(root, 'scripts', 'fixtures', 'test-model.mjs'), portFile])
  await eventually(() => existsSync(portFile), 'local model socket', model)
  env.DEEPSEEK_BASE_URL = `http://127.0.0.1:${Number(readFileSync(portFile, 'utf8'))}`
  assert.match(env.DEEPSEEK_BASE_URL, /^http:\/\/127\.0\.0\.1:[1-9]\d*$/)
  desktop = await show(['-project', project])
  waitText('探索未至之境', '47s')
  key('Ctrl+N')
  waitText('消息')
  const first = savedProject().sessionId
  assert.ok(first)
  type(question)
  key('Ctrl+Enter')
  waitText('我看到了这个项目。')
  waitText('这段回复来自本机测试模型。')
  waitText('DSH 已连接')
  console.log(drive('screenshot', path.join(root, 'dist', '窗口预览.png')).trim())
  key('Ctrl+N')
  waitText('探索未至之境')
  assert.ok(savedProject().sessionId)
  assert.notEqual(savedProject().sessionId, first)
  key('Ctrl+K')
  waitText('查找命令')
  console.log(drive('screenshot', path.join(root, 'dist', '命令面板.png')).trim())
  type('会话 · ')
  console.log(drive('snapshot', '-i').trim())
  key('Down')
  key('Enter')
  waitText(question)
  assert.equal(savedProject().sessionId, first)
  type('请问我选择，然后继续。')
  key('Ctrl+Enter')
  waitText('等待你处理')
  waitText('接下来先做哪项？')
  await waitProjectState('我的项目','待处理')
  console.log(drive('screenshot', path.join(root, 'dist', '等待回应.png')).trim())
  const controls = drive('snapshot', '-i')
  const choice = controls.match(/(@e\d+) \[\w+\] "核对目标"/)?.[1]
  const submit = controls.match(/(@e\d+) \[button\] "提交回答"/)?.[1]
  assert.ok(choice && submit, controls)
  drive('press', choice, '--settle')
  drive('press', submit, '--settle')
  waitText('已收到选择：核对目标。')
  waitText('DSH 已连接')
  type('请保持运行，测试中断。')
  key('Ctrl+Enter')
  waitText('DSH 正在工作')
  waitText('项目尚未完成，测试正在运行。')
  // Forward a second launch to the same app while the first project runs.
  const result = spawnSync(path.resolve(app), ['-state', state, '-project', otherProject], {
    env: { ...env, MYGO_AUTOMATION: '' }, cwd: root, stdio: 'inherit', timeout: 10_000,
  })
  if (result.error) throw result.error
  assert.equal(result.status, 0, 'second launch forwarded')
  waitText('第二个项目')
  await waitProjectState('我的项目','运行中')
  waitText('探索未至之境')
  assert.equal(savedProject().path, otherProject)
  key('Ctrl+K')
  waitText('查找命令')
  type('项目 · 我的项目')
  key('Enter')
  waitText('DSH 正在工作')
  assert.equal(savedProject().path, project)
  key('Escape')
  waitText('DSH 已连接')
  key('Ctrl+L')
  type(draft)
  assert.ok(drive('snapshot', '-i').includes(`value="${draft}"`), 'composer contains the typed draft')
  await close(desktop)
  assert.equal(savedProject().draft, draft)
  desktop = await show()
  waitText(question)
  waitText(draft)
  assert.equal(savedProject().sessionId, first)
  await close(desktop)
  console.log(`PASS native window, DSH stream, keyboard switch and cancellation, restart restore: ${testRoot}`)
} finally {
  for (const child of [desktop, model]) if (child && child.exitCode == null) child.kill()
}
