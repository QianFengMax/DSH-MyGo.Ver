// Stability check for the shell: repeated cold starts plus sidebar/rightbar
// interactions, asserting the app stays responsive and writes no startup error.
import { spawn, spawnSync } from 'node:child_process'
import path from 'node:path'
import fs from 'node:fs'

const base = 'E:\\mygo-desktop-dsh'
const root = path.join(base, '.research', 'live-compare')
const state = path.join(root, 'state')
const runtime = 'E:\\DSH-Tauri-data\\dependencies\\dsh-0.2.1-rc.5-41234040595'
const app = path.join(base, 'dist', 'DSH-MyGo-automation.exe')
const driver = path.join(base, '.research', 'windows-probe', 'mygo-automation.exe')
const socket = path.join(root, 'stable.sock')
const outDir = path.join(base, '.research', 'stability')
fs.mkdirSync(outDir, { recursive: true })

const env = { ...process.env }
env.LOCALAPPDATA = path.join(root, 'cache')
env.APPDATA = path.join(root, 'appdata')
env.TEMP = path.join(root, 'tmp'); env.TMP = env.TEMP
env.MYGO_AUTOMATION = socket
env.MYGO_AUTOMATION_SESSION = 'mygo-stability'
const run = (args, timeout = 90_000) => spawnSync(driver, args, { env, cwd: base, windowsHide: true, encoding: 'utf8', timeout })
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const failures = []

function killApps() {
  for (const name of ['DSH-MyGo-automation.exe', 'DSH-MyGo.exe']) {
    try { spawnSync('taskkill', ['/F', '/IM', name], { windowsHide: true }) } catch {}
  }
}
async function waitSocket() {
  for (let i = 0; i < 240; i += 1) {
    if (run(['open', '--socket', socket]).status === 0) return true
    await sleep(500)
  }
  return false
}
const snapshot = () => (run(['snapshot', '-i']).stdout || '').split('\n')
function ref(pattern) {
  const line = snapshot().find((l) => pattern.test(l))
  if (!line) return null
  const match = line.match(/@(e\d+)/)
  return match ? `@${match[1]}` : null
}
async function waitFor(pattern, timeoutMs = 60_000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    if (ref(pattern) !== null) return true
    await sleep(500)
  }
  return false
}

let failed = 0
for (let cycle = 1; cycle <= 3; cycle += 1) {
  const started = Date.now()
  killApps()
  await sleep(1500)
  try { fs.unlinkSync(socket) } catch {}
  const child = spawn(app, ['-runtime', runtime, '-state', state, '-node', process.execPath], {
    env, cwd: base, detached: true, stdio: 'ignore', windowsHide: true,
  })
  child.unref()
  const opened = await waitSocket()
  if (!opened) { failures.push(`cycle ${cycle}: socket never opened`); failed += 1; break }
  const ready = await waitFor(/\[button\] "新会话"/, 90_000)
  const readyMs = Date.now() - started
  if (!ready) {
    failures.push(`cycle ${cycle}: sidebar never rendered within 90s`)
    run(['screenshot', path.join(outDir, `cycle-${cycle}-notready.png`)])
    failed += 1
    break
  }
  fs.writeFileSync(path.join(outDir, `cycle-${cycle}-snapshot.txt`), snapshot().join('\n'))

  const collapse = ref(/\[button\] "收起侧边栏"/)
  if (collapse) run(['press', collapse, '--settle']); else failures.push(`cycle ${cycle}: no collapse control`)
  await sleep(1200)
  run(['screenshot', path.join(outDir, `cycle-${cycle}-collapsed.png`)])
  const expand = ref(/\[button\] "展开侧边栏"/)
  if (expand) run(['press', expand, '--settle']); else if (collapse) failures.push(`cycle ${cycle}: no expand control`)
  await sleep(1200)
  run(['screenshot', path.join(outDir, `cycle-${cycle}-expanded.png`)])

  run(['key', 'ctrl+alt+b']); await sleep(1200)
  run(['key', 'ctrl+alt+b']); await sleep(1200)
  const plugins = ref(/\[button\] "插件"/)
  if (plugins) { run(['press', plugins, '--settle']); await sleep(1500) }
  const fresh = ref(/\[button\] "新会话"/)
  if (fresh) { run(['press', fresh, '--settle']); await sleep(1500) }

  const alive = run(['snapshot', '-i']).status === 0
  if (!alive) { failures.push(`cycle ${cycle}: app stopped responding`); failed += 1 }
  const log = path.join(state, 'logs', 'startup-error.log')
  if (fs.existsSync(log)) failures.push(`cycle ${cycle}: startup-error.log exists`)
  run(['screenshot', path.join(outDir, `cycle-${cycle}-final.png`)])
  console.log(`cycle ${cycle}: ready ${readyMs}ms, alive=${alive}`)
  if (!alive) break
}

killApps()
console.log(failures.length === 0 ? 'STABLE: 3 cycles passed' : `UNSTABLE: ${failures.length} problems\n${failures.join('\n')}`)
process.exit(failures.length === 0 ? 0 : 1)
