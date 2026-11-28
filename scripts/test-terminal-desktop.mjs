#!/usr/bin/env node
// Native rightbar terminal acceptance: opens the native view, executes a focused
// shell command, closes it, and opens a new shell. Run this isolated desktop under the gui lock.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { seedProfile } from './fixtures/fake-profile.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const args = process.argv.slice(2)
const value = name => { const i = args.indexOf(name); return i >= 0 ? args[i + 1] : undefined }
const runtime = path.resolve(value('--runtime') ?? process.env.DSH_MYGO_RUNTIME_ROOT ?? '')
const driver = path.resolve(value('--driver') ?? path.join(root, '.research', 'windows-probe', 'mygo-automation.exe'))
const app = path.resolve(value('--app') ?? path.join(root, 'dist', 'DSH-MyGo-automation.exe'))
const evidence = path.resolve(value('--evidence') ?? path.join(root, '.research', 'terminal-evidence'))
if (!runtime || !existsSync(runtime)) throw new Error('Pass --runtime <installed DSH runtime>')
for (const file of [driver, app]) assert.ok(existsSync(file), 'Missing executable: ' + file)
mkdirSync(evidence, { recursive: true })
const scratch = mkdtempSync(path.join(root, '.research', 'terminal-desktop-'))
const state = path.join(scratch, 'state')
const project = path.join(scratch, 'project')
const socket = path.join(scratch, 'app.sock')
mkdirSync(state, { recursive: true })
mkdirSync(project, { recursive: true })
writeFileSync(path.join(project, 'README.md'), '# terminal acceptance\n')
const proofMarker = ['terminal', 'gui', 'executed'].join('-')
const proofScript = path.join(project, 'terminal-proof.js')
const proofFile = path.join(project, 'terminal-command-proof.txt')
writeFileSync(proofScript, [
  "const fs = require('node:fs')",
  "const marker = ['terminal', 'gui', 'executed'].join('-')",
  'fs.writeFileSync(' + JSON.stringify(proofFile) + ", marker, 'utf8')",
  'console.log(marker)',
].join('\n') + '\n', 'utf8')
assert.ok(!existsSync(proofFile), 'terminal command proof starts absent')
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = {
  ...Object.fromEntries(Object.entries(process.env).filter(([key]) => systemKeys.has(key.toUpperCase()))),
  TEMP: path.join(scratch, 'tmp'), TMP: path.join(scratch, 'tmp'),
  HOME: path.join(scratch, 'home'), USERPROFILE: path.join(scratch, 'home'),
  APPDATA: path.join(scratch, 'appdata'), LOCALAPPDATA: path.join(scratch, 'cache'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: 'terminal-desktop',
  DEEPSEEK_API_KEY: 'mygo-terminal-fixture-not-a-real-key',
}
for (const dir of [env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(env.HOME)
const desktopLog = path.join(scratch, 'desktop.log')
const out = path.join(scratch, 'driver.out')
const err = path.join(scratch, 'driver.err')
const launchArgs = ['-runtime', runtime, '-state', state, '-node', process.execPath, '-use-provider-env', '-project', project]
const logFd = openSync(desktopLog, 'a')
const child = spawn(app, launchArgs, { cwd: root, env, stdio: ['ignore', logFd, logFd], windowsHide: false })
closeSync(logFd)
let attached = false
const exited = () => child.exitCode !== null || child.signalCode !== null
const run = (...command) => {
  const o = openSync(out, 'w'), e = openSync(err, 'w')
  try {
    const result = spawnSync(driver, command, { cwd: root, env, windowsHide: true, timeout: 60_000, stdio: ['ignore', o, e] })
    if (result.error) throw result.error
    const stdout = readFileSync(out, 'utf8'), stderr = readFileSync(err, 'utf8')
    if (result.status !== 0) throw new Error(command.join(' ') + ' failed (' + result.status + ')\n' + stderr + stdout)
    return stdout
  } finally { closeSync(o); closeSync(e) }
}
const snapshot = () => JSON.parse(run('snapshot', '--json')).nodes
const wait = async (predicate, description, timeout = 30_000) => {
  const until = Date.now() + timeout
  while (Date.now() < until) {
    if (exited()) throw new Error(description + ': desktop exited ' + child.exitCode)
    const result = predicate(snapshot())
    if (result) return result
    await delay(120)
  }
  throw new Error('Timed out waiting for ' + description)
}
const enabled = node => !node.states?.includes('disabled') && node.actions?.some(action => action === 'press' || action === 'expand')
const click = async (text, role) => {
  const node = await wait(nodes => nodes.find(node => node.label === text && (!role || node.role === role) && node.id !== undefined && enabled(node)), text + ' control')
  run('click', 'id=' + node.id, '--settle', '--timeout', '5s')
  return node
}
const key = (...keys) => run('key', ...keys, '--settle', '--timeout', '5s')
const screenshot = name => {
  const file = path.join(evidence, name + '.png')
  run('screenshot', file)
  writeFileSync(file.replace(/\.png$/, '.snapshot.json'), JSON.stringify({ nodes: snapshot() }, null, 2) + '\n')
  return file
}
async function start() {
  const until = Date.now() + 60_000
  for (;;) {
    if (exited()) throw new Error('desktop exited before the automation socket opened: ' + child.exitCode)
    try {
      run('open', '--socket', socket)
      attached = true
      break
    } catch (error) {
      if (Date.now() >= until) throw error
      await delay(200)
    }
  }
  await wait(() => run('windows').includes('[content] "DSH-MyGo"'), 'native DSH-MyGo content window')
  await wait(nodes => nodes.find(node => node.label === '消息' && node.role === 'textField'), 'conversation composer', 60_000)
  await delay(500)
}
async function close() {
  if (exited()) return
  try { run('close') } catch { /* The automation socket may already be gone. */ }
  child.kill()
  const until = Date.now() + 10_000
  while (!exited() && Date.now() < until) await delay(100)
  if (!exited()) child.kill()
}
try {
  await start()
  screenshot('00-conversation')
  // The docked panel is Session-scoped; the launch project opens with no
  // Session until New creates one, so create it before opening the panel.
  await click('新会话')
  await delay(1200)
  // Ctrl+Alt+B opens the docked right panel on its default files tab. The add
  // control opens the guide; choosing its terminal entry allocates the shell.
  key('Ctrl+Alt+B')
  await wait(nodes => nodes.some(node => node.label === '新标签页'), 'rightbar tab strip')
  screenshot('01-rightbar-files')
  await click('新标签页')
  await wait(nodes => nodes.some(node => node.label === '新建终端'), 'rightbar guide')
  screenshot('02-terminal-guide')
  await click('新建终端')
  // The native terminal view is focusable and auto-focused; its label is the
  // same as the tab, so require a focusable node rather than the chip.
  const terminal = await wait(nodes => nodes.find(node => node.key === 'terminal-view' && (node.actions?.includes('focus') || node.role === 'group' || node.role === 'terminal')), 'native terminal view', 45_000)
  await delay(1800)
  screenshot('02-terminal-prompt')
  // AutoFocus gives the terminal focus in its first frame; ask the focused
  // window for it explicitly too, so the keyboard text below lands in the
  // terminal rather than nowhere.
  // Opening the tab must put the keyboard in the terminal, as the official
  // view does; otherwise the first typed command goes nowhere.
  const focused = run('snapshot', '-i').split('\n').some(line => line.includes('key=terminal-view') && line.includes('focused'))
  assert.ok(focused, 'the terminal view takes keyboard focus when it opens')
  await delay(300)
  // InputText sends the command without embedding its expected output marker.
  // Only the running Node process can create this fresh proof file.
  run('type', 'node ' + proofScript)
  key('Enter')
  const proofDeadline = Date.now() + 15_000
  while (!existsSync(proofFile) && Date.now() < proofDeadline) await delay(100)
  assert.ok(existsSync(proofFile), 'typed terminal command did not create its proof file')
  assert.equal(readFileSync(proofFile, 'utf8'), proofMarker, 'terminal command wrote the wrong result')
  await delay(1200)
  screenshot('03-terminal-output')
  const before = readFileSync(path.join(evidence, '02-terminal-prompt.png'))
  const after = readFileSync(path.join(evidence, '03-terminal-output.png'))
  assert.ok(!before.equals(after), 'terminal command redraws the grid')
  // Close the current terminal through its tab control. Reopening allocates a
  // new terminal; this intentionally does not claim same-ID reattachment.
  // The terminal titles itself with the shell (cmd.exe, pwsh, ...). Its close
  // control is a nested button the window's accessibility tree folds into the
  // chip, so click the chip's trailing 20px control by the chip's own bounds.
  const terminalChip = nodes => nodes.find(node => node.key?.startsWith('tab')
    && node.label !== '文件' && enabled(node))
  const chip = await wait(terminalChip, 'terminal tab chip')
  run('click', String(chip.bounds.x + chip.bounds.width - 12), String(chip.bounds.y + chip.bounds.height / 2), '--settle')
  await wait(nodes => !terminalChip(nodes), 'terminal tab close')
  // The last tab's close collapses the docked column; move the focus off the
  // terminal (whose Alt+B is a shell key) before the window shortcut.
  const composer = await wait(nodes => nodes.find(node => node.label === '消息' && node.role === 'textField'), 'composer after terminal close')
  run('focus', 'id=' + composer.id, '--settle')
  if (!snapshot().some(node => node.label === '新标签页')) key('Ctrl+Alt+B')
  await wait(nodes => nodes.some(node => node.label === '新标签页'), 'rightbar after closing terminal')
  await click('新标签页')
  await wait(nodes => nodes.some(node => node.label === '新建终端'), 'terminal guide after close')
  await click('新建终端')
  await wait(nodes => nodes.find(node => node.key === 'terminal-view' && (node.actions?.includes('focus') || node.role === 'group' || node.role === 'terminal')), 'second native terminal view', 45_000)
  await delay(1500)
  screenshot('04-terminal-reopen')
  writeFileSync(path.join(evidence, 'result.json'), JSON.stringify({ ok: true, terminal: terminal.label, commandProof: proofMarker, reopened: true, sameTerminalIdRecovery: false }, null, 2) + '\n', 'utf8')
  console.log('PASS terminal GUI: guide, native shell view, executed command proof, output screenshot, Host close and new shell')
} catch (error) {
  try { screenshot('failure') } catch { /* The window may already be gone. */ }
  console.error(error.stack || error.message)
  process.exitCode = 1
} finally {
  await close()
}
