import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, realpathSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { nativeAdminFlows, startNativeModelDirectory } from './fixtures/admin-native-flows.mjs'
import { patchNativeAccountFixture, nativeAccountFixtureStatus } from './fixtures/account-platform.mjs'
import { checkNativeAccountUI } from './fixtures/account-ui-flow.mjs'
import { checkNativePlatformPages, assertNativePlatformAfterSignOut } from './fixtures/native-platform-ui-flow.mjs'
import { checkNativePreferences } from './fixtures/admin-native-preferences.mjs'
import { createDurableReader } from './fixtures/durable-session-events.mjs'
import { scheduleFixture, scheduleCreateInput } from './fixtures/native-schedule-model.mjs'
import { checkNativeCommands } from './fixtures/admin-native-commands.mjs'
import { checkNativeRoundTwo, checkNativeSettingsPages } from './fixtures/admin-native-round-two.mjs'
import { seedProfile } from './fixtures/fake-profile.mjs'
import { assertSignedOutAccountUI, scheduleDeliveryEvidence } from './fixtures/admin-acceptance-evidence.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const runtimeArg = process.argv[2] ?? process.env.DSH_MYGO_RUNTIME_ROOT
if (!runtimeArg) throw new Error('Usage: node scripts/test-admin-desktop.mjs <installed DSH runtime> [mygo-automation.exe] [app.exe] [all|account|platform|commands|commands-capture] [evidence-dir] [capture-root]')
const runtime = path.resolve(runtimeArg)
const driver = path.resolve(process.argv[3] ?? path.join(root, '.research', 'windows-probe', 'mygo-automation.exe'))
const app = path.resolve(process.argv[4] ?? path.join(root, 'dist', 'DSH-MyGo-automation.exe'))
const flow = process.argv[5] ?? 'all'
assert.ok(['all', 'account', 'platform', 'commands', 'commands-capture'].includes(flow), 'Invalid native flow')
const platformMode = flow === 'platform'
const commandMode = flow === 'commands' || flow === 'commands-capture'
const commandEvidenceBase = path.join(root, '.research', 'command-migration-evidence')
const commandEvidenceDir = path.resolve(process.argv[6] ?? path.join(commandEvidenceBase, 'flows'))
const captureRoot = flow === 'commands-capture' && process.argv[7] ? path.resolve(process.argv[7]) : undefined
if (commandMode) {
  const relative = path.relative(commandEvidenceBase, commandEvidenceDir)
  assert.ok(!path.isAbsolute(relative) && !relative.startsWith('..') && ['baseline', 'after', 'flows'].includes(relative.split(path.sep)[0]), 'Command evidence must stay in baseline/after/flows')
  if (captureRoot) {
    const relativeState = path.relative(path.join(commandEvidenceBase, 'flows'), captureRoot)
    assert.ok(!path.isAbsolute(relativeState) && !relativeState.startsWith('..'), 'Capture state must stay inside command evidence flows')
  }
}
for (const exe of [driver, app]) assert.ok(existsSync(exe), `Missing executable: ${exe}`)
const packageDir = path.join(runtime, 'node_modules', '@deepseek-ai')
assert.ok(existsSync(path.join(packageDir, 'dsh', 'lib', 'profile-boot.js')), `Missing installed DSH runtime: ${runtime}`)
const { parse: parseYAML } = createRequire(path.join(packageDir, 'dsh-settings', 'package.json'))('yaml')
const scratch = path.join(root, '.research')
mkdirSync(scratch, { recursive: true })
const testRoot = mkdtempSync(path.join(scratch, 'admin-e2e-'))
const dist = path.join(root, 'dist')
const state = path.join(captureRoot ?? testRoot, 'state')
const project = path.join(captureRoot ?? testRoot, '原生管理验收')
const otherProject = path.join(captureRoot ?? testRoot, '命令面板第二项目')
const socket = path.join(testRoot, 'app.sock')
const portFile = path.join(testRoot, 'model-port.txt')
const teamPortFile = path.join(testRoot, 'team-port.txt')
const accountPortFile = path.join(testRoot, 'account-port.txt')
const accountStatusFile = path.join(testRoot, 'account-fixture-status.json')
const accountSignOutFile = path.join(testRoot, 'account-signout-result.json')
const accountSignOutUIFile = path.join(testRoot, 'account-signout-ui.json')
const driverOut = path.join(testRoot, 'driver.stdout')
const driverErr = path.join(testRoot, 'driver.stderr')
const desktopLog = path.join(testRoot, 'desktop.log')
const modelLog = path.join(testRoot, 'model.log')
const note = path.join(project, 'release-note.md')
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = {
  ...Object.fromEntries(Object.entries(process.env).filter(([key]) => systemKeys.has(key.toUpperCase()))),
  TEMP: path.join(testRoot, 'tmp'), TMP: path.join(testRoot, 'tmp'),
  HOME: path.join(testRoot, 'home'), USERPROFILE: path.join(testRoot, 'home'),
  APPDATA: path.join(testRoot, 'appdata'), LOCALAPPDATA: path.join(testRoot, 'cache'),
  MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: `mygo-${path.basename(testRoot)}`,
  DEEPSEEK_API_KEY: 'mygo-launch-fixture-not-a-real-key',
}
const accountTraceDir = process.env.DSH_MYGO_ACCOUNT_TRACE_DIR
if (accountTraceDir) {
  assert.ok(path.isAbsolute(accountTraceDir), 'Account trace directory must be absolute')
  const evidenceRoot = realpathSync(commandEvidenceBase)
  const traceRoot = realpathSync(accountTraceDir)
  const contained = candidate => {
    const relative = path.relative(evidenceRoot, candidate)
    return relative !== '..' && !relative.startsWith('..' + path.sep) && !path.isAbsolute(relative)
  }
  assert.ok(contained(path.resolve(accountTraceDir)) && contained(traceRoot), 'Account trace must stay inside native command evidence')
  env.DSH_MYGO_ACCOUNT_TRACE_DIR = traceRoot
}
for (const dir of [dist, state, project, env.TEMP, env.HOME, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(env.HOME)
if (commandMode) {
  mkdirSync(commandEvidenceDir, { recursive: true })
  mkdirSync(otherProject, { recursive: true })
  writeFileSync(path.join(state, 'workspace.json'), JSON.stringify({ projects: [
    { path: project, name: path.basename(project), sessionId: '', draft: '' },
    { path: otherProject, name: path.basename(otherProject), sessionId: '', draft: '' },
  ] }, null, 2) + '\n')
}
writeFileSync(path.join(project, 'README.md'), '# 发布检查\n\n核对 release-note.md 的状态与实际文件改动。\n')
writeFileSync(note, '# 发布记录\n\n版本状态：草稿\n- 等待核对\n')
writeFileSync(path.join(project, 'release-status.svg'), '<svg xmlns="http://www.w3.org/2000/svg" width="112" height="28"><rect width="112" height="28" fill="#1c3930"/></svg>\n')
const managementHome = path.join(state, 'admin')
const profilePatch = path.join(managementHome, 'profiles', 'native-desktop', 'cordis.patch.yml')
const credentialsFile = path.join(managementHome, '.credentials.yaml')
const preferencesFile = path.join(state, 'client-preferences.json')
const projectDigest = createHash('sha256').update(path.normalize(project).toLowerCase()).digest('hex').slice(0, 32)
const scheduleFile = path.join(state, 'runtimes', projectDigest, 'storages', 'schedule.json')
let model, teamModel, accountPlatform, modelDirectory, desktop, attached = false, loopback, accountOrigin, flows, wakeTimer
let stage = 'startup'
function start(file, args, log, windowsHide = true) {
  const output = openSync(log, 'a')
  try {
    const child = spawn(file, args, { env, cwd: root, stdio: ['ignore', output, output], windowsHide })
    child.on('error', error => { child.startError = error })
    return child
  } finally { closeSync(output) }
}
const exited = child => child.exitCode !== null || child.signalCode !== null
async function eventually(check, description, child, timeout = 20_000) {
  const deadline = Date.now() + timeout
  for (;;) {
    if (child?.startError) throw child.startError
    if (child && exited(child)) throw new Error(`${description}: child exited with ${child.exitCode ?? child.signalCode}`)
    const value = check()
    if (value) return value
    if (Date.now() >= deadline) throw new Error(`Timed out waiting for ${description}`)
    await delay(100)
  }
}
function runDriver(args, timeout = 53_000) {
  const stdout = openSync(driverOut, 'w')
  try {
    const stderr = openSync(driverErr, 'w')
    try {
      const result = spawnSync(driver, args, { env, cwd: root, windowsHide: true, timeout, stdio: ['ignore', stdout, stderr] })
      if (result.error) throw result.error
      return { status: result.status, stdout: readFileSync(driverOut, 'utf8'), stderr: readFileSync(driverErr, 'utf8') }
    } finally { closeSync(stderr) }
  } finally { closeSync(stdout) }
}
function drive(...args) {
  const result = runDriver(args)
  if (result.status !== 0) throw new Error(`${args[0]} failed (${result.status})\n${result.stderr}${result.stdout}`)
  return result.stdout
}
const waitText = (text, timeout = '10s') => drive('wait', '--text', text, '--timeout', timeout)
const key = (...keys) => drive('key', ...keys, '--settle', '--timeout', '3s')
const type = text => drive('type', text, '--settle', '--timeout', '3s')
const nodes = () => JSON.parse(drive('snapshot', '--json')).nodes
const signOutEvidenceLabels = new Set(['账号菜单', '账号选项', '退出登录', '登录', 'DSH 正在工作', '中断当前会话'])
const signOutUIEvidence = () => nodes()
  .filter(node => signOutEvidenceLabels.has(node.label))
  .map(({ role, label, states = [], actions = [] }) => ({ role, label, states, actions }))
async function recordSignOutUI(value) {
  const status = await nativeAccountFixtureStatus(accountOrigin)
  writeFileSync(accountSignOutUIFile, `${JSON.stringify({ ...value, capturedAt: new Date().toISOString(), status, nodes: signOutUIEvidence() }, null, 2)}\n`)
}
const label = (name, role) => node => node.label === name && (!role || node.role === role)
const actionable = node => !node.states?.includes('disabled') && node.actions?.some(action => action === 'press' || action === 'expand')
const isField = name => label(name, 'textField')
function within(tree, scope) {
  if (!scope) return tree
  const parents = new Map(tree.map(node => [node.id, node]))
  return tree.filter(node => {
    for (let parent = parents.get(node.parent); parent; parent = parents.get(parent.parent)) if (scope(parent)) return true
    return false
  })
}
function waitFor(predicate, description, scope, timeout) {
  return eventually(() => within(nodes(), scope).find(predicate), description, desktop, timeout)
}
// A control can disappear between the snapshot that produced its id and the
// action (the window re-lays out while a dialog opens or a page loads). The id
// is only a handle, never the assertion: re-resolve the same semantic control
// and retry once, then let a real failure surface.
const staleElement = error => /no_element|stale/i.test(String(error?.message ?? error))
async function actOnControl(predicate, description, scope, act) {
  for (let attempt = 0; attempt < 2; attempt++) {
    let node = await waitFor(predicate, description, scope)
    if (node.states?.includes('offscreen')) {
      wakeDesktopWindow()
      await delay(400)
      node = await waitFor(predicate, description, scope)
    }
    const role = node.role
    try {
      if (node.actions?.includes('scrollIntoView')) {
        drive('act', `id=${node.id}`, 'scrollIntoView', '--settle', '--timeout', '3s')
        node = await waitFor(candidate => predicate(candidate) && candidate.role === role, `${description} after scrolling`, scope)
      }
      act(node)
      return
    } catch (error) {
      if (attempt > 0 || !staleElement(error)) throw error
      await delay(150)
    }
  }
}
async function click(name, scope) {
  const predicate = node => label(name)(node) && actionable(node) && node.role !== 'text' && node.role !== 'group'
  await actOnControl(predicate, `enabled ${name} control`, scope, node => drive('click', `id=${node.id}`, '--settle', '--timeout', '3s'))
}
async function press(name, scope) {
  const predicate = node => label(name)(node) && actionable(node) && node.role !== 'text' && node.role !== 'group'
  await actOnControl(predicate, `enabled ${name} control`, scope, node => drive('press', `id=${node.id}`, '--settle', '--timeout', '3s'))
}
async function fill(name, value, scope) {
  await actOnControl(isField(name), `${name} field`, scope, node => drive('fill', `id=${node.id}`, value, '--settle', '--timeout', '3s'))
}
const readJSON = file => JSON.parse(readFileSync(file, 'utf8'))
const readYAML = file => parseYAML(readFileSync(file, 'utf8'), { customTags: [{ tag: 'tag:yaml.org,2002:js', resolve: source => source }] })
function savedProject() {
  const file = path.join(state, 'workspace.json')
  return existsSync(file) ? readJSON(file).projects.find(item => item.path === project) : undefined
}
// The window can be minimized by the desktop (idle display handling, another
// app's "show desktop"). A minimized MyGo window reports a zero-sized client
// area, so screenshots and bounds collapse. Restore it before evidence work.
function wakeDesktopWindow() {
  if (!desktop?.pid || exited(desktop)) return
  const script = `Add-Type -TypeDefinition 'using System;using System.Runtime.InteropServices;public static class W{[DllImport("user32.dll")]public static extern bool ShowWindowAsync(IntPtr h,int n);[DllImport("user32.dll")]public static extern bool SetForegroundWindow(IntPtr h);}';`
    + ` $p=Get-Process -Id ${desktop.pid} -ErrorAction SilentlyContinue; if ($p) { [W]::ShowWindowAsync($p.MainWindowHandle,9) | Out-Null; [W]::SetForegroundWindow($p.MainWindowHandle) | Out-Null }`
  const out = openSync(path.join(testRoot, 'wake.log'), 'a')
  try {
    spawnSync('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command', script], { stdio: ['ignore', out, out], windowsHide: true, env })
  } finally { closeSync(out) }
}
function screenshot(name) {
  const file = path.join(commandMode ? commandEvidenceDir : platformMode ? testRoot : dist, `Go官方页面-${name}.png`)
  const capture = () => {
    console.log(drive('screenshot', file).trim())
    if (commandMode || platformMode) writeFileSync(file.replace(/\.png$/, '.snapshot.json'), drive('snapshot', '--json'))
  }
  try {
    capture()
  } catch (error) {
    if (!/no size/.test(String(error.message))) throw error
    wakeDesktopWindow()
    capture()
  }
}
async function showDesktop(args = []) {
  attached = false
  desktop = start(app, ['-runtime', runtime, '-state', state, '-node', process.execPath, '-use-provider-env', ...args], desktopLog, false)
  await eventually(() => runDriver(['open', '--socket', socket], 3_000).status === 0, 'native automation socket', desktop)
  attached = true
  await eventually(() => drive('windows').includes('[content] "DSH-MyGo"'), 'native DSH-MyGo content window', desktop)
  wakeDesktopWindow()
  if (wakeTimer) clearInterval(wakeTimer)
  wakeTimer = setInterval(wakeDesktopWindow, 45_000)
}
async function closeDesktop() {
  assert.ok(desktop && attached, 'desktop must be attached to close it')
  if (wakeTimer) { clearInterval(wakeTimer); wakeTimer = undefined }
  let shutdownKeyError
  if (!exited(desktop)) {
    const isSettingsDialog = node => node.role === 'dialog' && ['设置', 'Settings'].includes(node.label) && !node.states?.includes('hidden')
    const settings = nodes().find(isSettingsDialog)
    if (settings) {
      const scope = node => node.id === settings.id
      const close = await waitFor(node => node.role === 'button' && ['关闭', 'Close'].includes(node.label) && actionable(node) && !node.states?.includes('hidden'), 'enabled Close button inside the active settings modal before shutdown', scope)
      await click(close.label, scope)
      await eventually(() => !nodes().some(isSettingsDialog), 'settings modal is dismissed before Ctrl+W', desktop)
    }
    try { runDriver(['key', 'Ctrl+W'], 5_000) } catch (error) { shutdownKeyError = error }
  }
  try {
    await eventually(() => exited(desktop), 'desktop shutdown after Ctrl+W')
  } catch (error) {
    throw new Error(`${error.message}; Ctrl+W ${shutdownKeyError ? 'failed: ' + shutdownKeyError.message : 'was accepted'}; exitCode=${desktop.exitCode}`)
  }
  attached = false
  assert.equal(desktop.exitCode, 0, 'desktop exits normally')
}

async function checkPlugins() {
  stage = 'plugin list'
  await click('插件')
  const bundle = '@deepseek-ai/dsh-experimental-agent-team-profile'
  const control = '查看 智能体团队'
  const cards = () => nodes().filter(node => node.role === 'button' && node.label?.startsWith('查看 '))
  await waitFor(node => label(control, 'button')(node) && actionable(node), 'official Agent Teams bundle in inventory', undefined, 60_000)
  assert.ok(cards().length > 1, 'official inventory contains multiple expandable bundles')
  screenshot('插件-列表')
  // The official PluginManagerPage has no page-level plugin search: its only
  // filter is the `partsFilter` input inside a bundle's detail rows, shown when
  // a pack carries more rows than ROW_FILTER_THRESHOLD
  // (packages/client/ui-plugin-manager/src/client/PluginManagerPage.tsx:288-323).
  // The collapsed 「搜索插件 / 搜索已安装插件 / 关闭搜索」 control was our own
  // addition and has been removed to match the official page.
  stage = 'plugin inventory searchless'
  assert.ok(!nodes().some(node => node.role === 'field' && ['搜索已安装插件', 'Search installed plugins'].includes(node.label ?? '')), 'official plugin page has no collapsed page search')
  stage = 'plugin detail'
  await click(control)
  await waitFor(label(bundle), 'official Agent Teams bundle identity')
  await waitFor(label('包含的组件'), 'bundle component list')
  await waitFor(label('@deepseek-ai/dsh-experimental-agent-team'), 'official Agent Teams host component')
  screenshot('插件-详情')
  await click('返回插件')
  await waitFor(label('查看 智能体团队', 'button'), 'installed plugin list restored after the detail view')
  stage = 'plugin discovery'
  await click('发现')
  await waitFor(label('还没有插件市场'), 'SDK returns an empty index list in the isolated profile', undefined, 60_000)
  screenshot('插件-发现')
  await click('添加索引源')
  const sources = label('索引源', 'dialog')
  await waitFor(isField('索引 URL'), 'market index URL field', sources)
  screenshot('插件-索引源')
  await click('关闭', sources)
  await eventually(() => !nodes().some(sources), 'plugin index sources dialog is closed', desktop)
  stage = 'return from plugins to the conversation'
  const previousSessionID = savedProject()?.sessionId
  key('Ctrl+L')
  await waitFor(node => node.key === 'conversation-model-selector', 'conversation composer after leaving plugins')
  await waitFor(isField('消息'), 'message input after leaving plugins')
  await waitFor(label('探索未至之境'), 'return to the existing empty conversation')
  assert.equal(savedProject()?.sessionId, previousSessionID, 'returning from plugins preserves the current SDK session')
}
// The sidebar account launcher toggles its popover; a click that lands while the
// window is still re-laying out can land as a close. Open it, confirm the popup,
// and only retry when it is genuinely absent.
async function openAccountMenu(language = 'zh') {
  const account = label('账号选项', 'popup')
  for (let attempt = 0; attempt < 3; attempt++) {
    await click(language === 'en' ? 'Account menu' : '账号菜单')
    try {
      await waitFor(account, 'account menu popup', undefined, 8_000)
      return account
    } catch (error) {
      if (attempt === 2) throw error
    }
  }
}
async function openAccountSettings(capture = false, language = 'zh') {
  stage = capture ? 'account menu' : 'reopen settings'
  const account = await openAccountMenu(language)
  for (const name of ['设置', '意见反馈', '登录']) await waitFor(node => label(name, 'button')(node) && actionable(node), `account menu ${name}`, account)
  if (capture) screenshot('账号菜单')
  await click('设置', account)
  const settings = label(language === 'en' ? 'Settings' : '设置', 'dialog')
  await waitFor(settings, 'settings modal is open')
  await waitFor(node => label(language === 'en' ? 'Close' : '关闭', 'button')(node) && actionable(node), 'enabled Close button inside the settings modal', settings)
  return settings
}
async function checkTheme(expected, language = 'zh', verifyCurrent = false) {
  const copy = language === 'en'
    ? { general: 'General', appearance: 'Appearance', dark: 'Dark', light: 'Light' }
    : { general: '通用设置', appearance: '外观', dark: '深色', light: '浅色' }
  await click(copy.general)
  await waitFor(label(copy.appearance), 'general appearance settings')
  if (verifyCurrent) {
    assert.equal(readJSON(preferencesFile).theme, expected, `${expected} client theme persisted across restart`)
    assert.equal(readYAML(profilePatch).find(entry => entry.id === 'ui-theme')?.config?.preference, expected, `${expected} SDK theme persisted across restart`)
  }
  if (expected === 'light') {
    assert.equal(readJSON(preferencesFile).theme, 'light', 'persisted local theme after restart')
    screenshot('设置-通用-重开')
  }
  const next = expected === 'light' ? 'dark' : 'light'
  await click(copy[next])
  await eventually(() => existsSync(preferencesFile) && readJSON(preferencesFile).theme === next, `${next} client theme written to disk`, desktop)
  await eventually(() => readYAML(profilePatch).find(entry => entry.id === 'ui-theme')?.config?.preference === next, 'official SDK theme setting persisted', desktop)
  await waitFor(node => label(copy[next], 'toggleButton')(node) && node.states?.includes('checked'), 'selected theme control state')
  screenshot(next === 'light' ? '设置-通用-浅色' : '设置-通用-恢复')
}
async function checkLocale(from, to) {
  const english = from === 'en'
  await click(english ? 'General' : '通用设置')
  await waitFor(label(english ? 'Appearance' : '外观'), 'general page before locale mutation')
  await click(`${english ? 'Language' : '语言'}: ${english ? 'English' : '中文'}`)
  await click(to === 'en' ? 'English' : '中文')
  await eventually(() => readYAML(profilePatch).find(entry => entry.id === 'locale')?.config?.preference === to, `locale preference persisted as ${to}`, desktop)
  await eventually(() => existsSync(preferencesFile) && readJSON(preferencesFile).locale === to, `client locale written to disk as ${to}`, desktop)
  await waitFor(label(to === 'en' ? 'General' : '通用设置'), 'locale UI navigation readback')
  await waitFor(label(to === 'en' ? 'Language' : '语言'), 'locale settings row readback')
}
function scheduleTasks() {
  if (!existsSync(scheduleFile)) return {}
  const document = readJSON(scheduleFile)
  assert.equal(document.unit?.name, 'schedule', 'official SDK schedule storage unit')
  assert.ok(document.tables?.tasks && !Array.isArray(document.tables.tasks))
  return document.tables.tasks
}
// official_schedule.go scheduleDate: a local "YYYY/MM/DD HH:MM:SS" stamp, the
// text the delivery history row renders for both the due and delivered times.
function scheduleStamp(value) {
  const date = new Date(value)
  if (!Number.isFinite(date.getTime())) throw new Error('Invalid schedule timestamp: ' + JSON.stringify(value))
  const pad = number => String(number).padStart(2, '0')
  return `${date.getFullYear()}/${pad(date.getMonth() + 1)}/${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}
function fieldValue(name, expected, scope) { return waitFor(node => isField(name)(node) && node.value === expected, `${name} field reads back as ${expected}`, scope) }
async function checkSchedules() {
  stage = 'new SDK session by Ctrl+N'
  await waitFor(node => label('新会话', 'button')(node) && actionable(node), 'new session control', undefined, 45_000)
  const previousID = savedProject()?.sessionId
  key('Ctrl+N')
  let sessionID = await eventually(() => { const id = savedProject()?.sessionId; return typeof id === 'string' && id && id !== previousID ? id : false }, 'a new SDK session ID written to workspace.json', desktop)
  waitText('消息')
  await flows.checkSessionSelections(sessionID)
  screenshot('定时任务-会话')

  stage = 'empty schedule catalog'
  await click('自动化任务')
  const noTasks = '没有已开启的自动化任务'
  await waitFor(label(noTasks), 'empty SDK schedule catalog')
  assert.deepEqual(Object.keys(scheduleTasks()), [], 'isolated schedule catalog starts empty')
  screenshot('定时任务-列表')

  stage = 'schedule header New starts a fresh session'
  const beforeHeaderNew = sessionID
  await click('新建')
  sessionID = await eventually(() => { const id = savedProject()?.sessionId; return typeof id === 'string' && id && id !== beforeHeaderNew ? id : false }, 'header New opens and persists a fresh SDK session', desktop)
  await waitText('消息')
  await waitFor(node => node.key === 'conversation-model-selector', 'header New returns to the official conversation composer')
  screenshot('定时任务-顶部新建会话')

  stage = 'schedule empty-state New starts a fresh session'
  await click('自动化任务')
  await waitFor(label(noTasks), 'empty catalog after returning from the new conversation')
  const beforeEmptyNew = sessionID
  await click('新建自动化任务')
  sessionID = await eventually(() => { const id = savedProject()?.sessionId; return typeof id === 'string' && id && id !== beforeEmptyNew ? id : false }, 'empty-state New opens and persists a fresh SDK session', desktop)
  await waitText('消息')
  assert.ok(nodes().some(node => node.key === 'conversation-model-selector'), 'empty-state New returns to the official conversation composer')
  screenshot('定时任务-空态新建会话')

  stage = 'conversation invokes the real SDK schedule_create tool'
  await flows.selectModel('deepseek-official', 'deepseek-flash')
  key('Ctrl+L')
  type(`${scheduleFixture.trigger}。请创建“${scheduleFixture.title}”任务，每 ${scheduleFixture.everySeconds} 秒提醒：${scheduleFixture.prompt}`)
  key('Ctrl+Enter')
  await eventually(() => {
    const texts = nodes().map(node => node.label ?? node.value ?? '')
    const failure = texts.find(text => text.includes(scheduleFixture.failure))
    if (failure) throw new Error(failure)
    return texts.some(text => text.includes(scheduleFixture.complete))
  }, 'schedule fixture confirmation after the installed SDK executes schedule_create', desktop, 45_000)
  waitText('DSH 已连接')
  const [taskID, created] = await eventually(() => Object.entries(scheduleTasks()).find(([, task]) =>
    task.sessionId === sessionID && task.record?.title === scheduleFixture.title &&
    task.record.prompt === scheduleFixture.prompt && task.record.kind === 'every' &&
    task.record.everySeconds === scheduleFixture.everySeconds), 'SDK-created reminder persisted under its original conversation', desktop)
  assert.equal(created.status, 'active')
  assert.equal(created.record.id, taskID)
  assert.equal(Object.keys(scheduleTasks()).length, 1, 'one conversation creates exactly one task')
  const reader = createDurableReader(runtime, path.join(state, 'runtimes', projectDigest, 'sessions'))
  const creation = await eventually(() => {
    try {
      const events = reader.readEvents(sessionID)
      const calls = events.filter(event => event.type === 'tool/call' && event.data.callId === scheduleFixture.callID)
      const result = events.find(event => event.type === 'tool/result' && event.data.message?.source?.callId === scheduleFixture.callID)
      return calls.length && result ? { calls, result } : false
    } catch (error) {
      if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
      throw error
    }
  }, 'schedule_create call and result recorded in the SDK session journal', desktop)
  assert.equal(creation.calls.length, 1, 'schedule_create was dispatched once')
  assert.equal(creation.calls[0].data.name, 'schedule_create')
  assert.deepEqual(JSON.parse(creation.calls[0].data.arguments), scheduleCreateInput)
  assert.equal(creation.result.data.message.isError, false, 'SDK schedule_create completed successfully')
  const resultRecord = JSON.parse(creation.result.data.message.content.filter(block => block.type === 'text').map(block => block.text).join('\n'))
  assert.equal(resultRecord.id, taskID, 'tool result and SDK storage contain the same generated task id')
  screenshot('定时任务-会话工具创建')

  stage = 'SDK-created schedule catalog search and detail'
  await click('自动化任务')
  await waitFor(label(`打开任务详情：${scheduleFixture.title}`, 'button'), 'conversation-created task in the SDK catalog')
  await fill('搜索任务', `no-match-${path.basename(testRoot)}`)
  await waitFor(label('没有匹配的自动化任务'), 'schedule search excludes a nonmatching title')
  await fill('搜索任务', scheduleFixture.title)
  await click(`打开任务详情：${scheduleFixture.title}`)
  await fieldValue('自动化任务名称', scheduleFixture.title)
  await fieldValue('自动化任务内容', scheduleFixture.prompt)
  await fieldValue('重复间隔', String(scheduleFixture.everySeconds))
  screenshot('定时任务-规则详情')
  await fill('搜索任务', '')

  stage = 'schedule content edit preserves its timing and session binding'
  const updatedTitle = '复核发布记录'
  const updatedPrompt = '重新核对 release-note.md，列出发布前需要确认的项目。'
  await fill('自动化任务名称', updatedTitle)
  await fill('自动化任务内容', updatedPrompt)
  await fieldValue('自动化任务名称', updatedTitle)
  await fieldValue('自动化任务内容', updatedPrompt)
  await fieldValue('重复间隔', String(scheduleFixture.everySeconds))
  await press('保存修改')
  await waitFor(node => label('保存修改', 'button')(node) && node.states?.includes('disabled'), 'SDK-backed content save finishes successfully')
  const contentSaved = scheduleTasks()[taskID]
  assert.equal(contentSaved?.record?.title, updatedTitle, 'edited schedule title persisted by the SDK')
  assert.equal(contentSaved?.record?.prompt, updatedPrompt, 'edited schedule prompt persisted by the SDK')
  assert.equal(contentSaved.sessionId, sessionID, 'editing preserves the creating conversation')
  assert.equal(contentSaved.record.scheduledAt, created.record.scheduledAt, 'content-only editing preserves the committed target')
  await click('关闭详情')
  await click(`打开任务详情：${updatedTitle}`)
  await fieldValue('自动化任务名称', updatedTitle)
  await fieldValue('自动化任务内容', updatedPrompt)

  stage = 'schedule rule edit is persisted and reread'
  const deliveryAfterSeq = reader.readSession(sessionID).lastSeq
  await fill('重复间隔', '60')
  await press('保存修改')
  await waitFor(node => label('保存修改', 'button')(node) && node.states?.includes('disabled'), 'SDK-backed repetition rule save finishes successfully')
  const ruleSaved = scheduleTasks()[taskID]
  assert.equal(ruleSaved?.record?.everySeconds, 60, 'edited repetition interval persisted by the SDK')
  assert.ok(Number.isFinite(Date.parse(ruleSaved.record.scheduledAt)) && Date.parse(ruleSaved.record.scheduledAt) <= Date.now() + 65_000, 'edited rule has a near due occurrence that the acceptance run can actually observe')
  assert.equal(ruleSaved.sessionId, sessionID, 'rule editing retains the original conversation')
  await click('关闭详情')
  await click(`打开任务详情：${updatedTitle}`)
  await fieldValue('重复间隔', '60')
  await fieldValue('自动化任务名称', updatedTitle)
  await fieldValue('自动化任务内容', updatedPrompt)
  screenshot('定时任务-保存回读')

  stage = 'real SDK scheduled task is actually delivered'
  const delivery = await eventually(() => {
    try {
      return scheduleDeliveryEvidence(scheduleTasks()[taskID], reader.readEvents(sessionID), {
        taskID, sessionID, afterSeq: deliveryAfterSeq, prompt: updatedPrompt, scheduledAt: ruleSaved.record.scheduledAt,
      })
    } catch (error) {
      if (error?.code === 'ENOENT' || error?.code === 'DURABLE_SESSION_INCOMPLETE') return false
      throw error
    }
  }, 'real due-time delivery receipt and the same persisted schedule-source message', desktop,
  Math.max(20_000, Date.parse(ruleSaved.record.scheduledAt) - Date.now() + 45_000)).catch(error => {
    // An empty or receipt-only history is the failure this stage exists to
    // catch, so the timeout must state what the Host actually stored.
    const stored = scheduleTasks()[taskID]
    let scheduleMessages
    try {
      scheduleMessages = reader.readEvents(sessionID)
        .filter(event => event.type === 'user/message' && event.data?.source?.kind === 'schedule')
        .map(event => ({ seq: event.seq, id: event.data.id }))
    } catch (readError) { scheduleMessages = 'journal unreadable: ' + readError.message }
    throw new Error(`${error.message}; expected: a due occurrence receipt, its retained history entry and the same persisted schedule-source reminder; actual receipt=${JSON.stringify(stored?.lastDelivery ?? null)} history=${JSON.stringify(stored?.deliveryHistory?.records ?? null)} scheduleMessages=${JSON.stringify(scheduleMessages)}`)
  })
  writeFileSync(path.join(state, 'schedule-delivery-stage.json'), JSON.stringify({ taskID, sessionID, ...delivery }, null, 2) + '\n', 'utf8')
  await click('任务运行记录')
  // An empty history is not evidence of delivery: the records tab must render
  // the delivered occurrence, the actual delivery time and the delivered
  // prompt from the Host's schedule/history result (official_schedule.go
  // scheduleHistoryRow), and must not be showing an empty/error/loading state.
  await waitFor(node => node.role === 'text' && (node.label ?? '').includes(updatedPrompt), 'SDK history displays the delivered prompt')
  const historyLabels = () => nodes().filter(node => node.role === 'text').map(node => node.label ?? '')
  const historyProblems = ['暂无任务运行记录', '无法加载任务运行记录', '任务运行记录格式错误', '正在加载任务运行记录…']
  await waitFor(() => historyLabels().includes(scheduleStamp(delivery.scheduledAt)),
    `history row shows the delivered due occurrence ${scheduleStamp(delivery.scheduledAt)}`, undefined, 20_000)
  await waitFor(() => historyLabels().includes('已投递：' + scheduleStamp(delivery.deliveredAt)),
    `history row shows the actual delivery time 已投递：${scheduleStamp(delivery.deliveredAt)}`, undefined, 20_000)
  const shownProblems = historyProblems.filter(text => historyLabels().includes(text))
  assert.deepEqual(shownProblems, [], 'delivered task history must not show an empty, error or loading state; expected none, actual ' + JSON.stringify(shownProblems))
  assert.ok(historyLabels().some(text => text.includes(updatedPrompt)),
    'history row retains the delivered prompt; actual labels ' + JSON.stringify(historyLabels().filter(text => text.includes('核对') || text.includes('重新核对'))))
  screenshot('定时任务-运行记录')

  stage = 'schedule deletion requires confirmation'
  const confirmation = label('删除此任务？', 'dialog')
  const requestDelete = async () => {
    await press('自动化任务操作')
    await press('删除任务', node => node.role === 'menu')
  }
  await requestDelete()
  await waitFor(confirmation, 'schedule delete confirmation')
  await click('取消', confirmation)
  assert.ok(scheduleTasks()[taskID], 'cancelling deletion retains the official SDK task')
  await requestDelete()
  await waitFor(confirmation, 'schedule delete confirmation reopened')
  await click('确认删除', confirmation)
  await waitFor(label(noTasks), 'schedule catalog reports the confirmed SDK deletion')
  assert.ok(!Object.hasOwn(scheduleTasks(), taskID), 'confirmed deletion removes the SDK task and its delivery receipts')
  assert.deepEqual(Object.keys(scheduleTasks()), [], 'deletion leaves no task in the official store')
  assert.equal(savedProject()?.sessionId, sessionID, 'deleting a schedule preserves its original conversation')
  screenshot('定时任务-删除回读')
  key('Ctrl+L')
  waitText('消息')
  return sessionID
}
async function checkTeam(sessionID) {
  stage = 'real SDK turn for team header'
  assert.equal(savedProject()?.sessionId, sessionID)
  key('Ctrl+L')
  type('官方前端复刻验收。请读取项目说明和已有发布记录，更新文件并记录任务进度。')
  key('Ctrl+Enter')
  await eventually(() => {
    const texts = nodes().map(node => node.label ?? node.value ?? '')
    const failure = texts.find(text => text.includes('验收 fixture 失败'))
    if (failure) throw new Error(failure)
    return texts.some(text => text.includes('发布记录已更新'))
  }, 'rich fixture response after the installed DSH SDK executes its tools', desktop, 45_000)
  waitText('DSH 已连接')
  assert.equal(readFileSync(note, 'utf8'), '# 发布记录\n\n版本状态：可发布\n- 核对会话输出\n- 保留真实文件差异\n')
  screenshot('团队-真实会话')
  stage = 'SDK TeamAction roster and task board'
  await click('智能体团队')
  const team = label('智能体团队', 'popup')
  await waitFor(label('暂无共享任务，可以通过对话创建'), 'empty shared Team task board from SDK', team)
  const roster = within(nodes(), team)
  assert.ok(roster.some(label('成员')))
  assert.deepEqual(roster.filter(node => node.role === 'button').map(node => node.label), ['lead'], 'one SDK team member')
  assert.ok(roster.find(label('lead', 'button'))?.states?.includes('disabled'), 'current session is the lead')
  assert.equal(roster.some(label('共享任务')), false, 'conversation todos do not appear as team tasks')
  screenshot('团队-成员和空任务')
  key('Escape')
}
try {
  if (commandMode) {
    stage = 'isolated native commands startup'
    await showDesktop(['-project', project])
    const evidence = await checkNativeCommands({
      state, project, otherProject, readJSON, nodes, within, label, actionable,
      waitFor, waitText, click, fill, key, drive, screenshot, eventually,
      desktop: () => desktop, setStage: value => { stage = value },
      captureOnly: flow === 'commands-capture',
    })
    writeFileSync(path.join(commandEvidenceDir, 'command-result.json'), JSON.stringify({
      flow, capturedAt: new Date().toISOString(), testRoot, state, ...evidence,
    }, null, 2) + '\n')
    stage = 'native commands graceful shutdown'
    await closeDesktop()
    console.log(`PASS native ${flow} (${testRoot})`)
  } else {
  model = start(process.execPath, [path.join(root, 'scripts', 'fixtures', 'test-model.mjs'), portFile], modelLog)
  const port = await eventually(() => {
    if (!existsSync(portFile)) return false
    const value = Number(readFileSync(portFile, 'utf8'))
    return Number.isInteger(value) && value > 0 && value <= 65535 ? value : false
  }, 'local model port', model)
  loopback = `http://127.0.0.1:${port}`
  teamModel = start(process.execPath, [path.join(root, 'scripts', 'fixtures', 'native-team-model.mjs'), teamPortFile, loopback], path.join(testRoot, 'team-model.log'))
  const teamPort = await eventually(() => existsSync(teamPortFile) && Number(readFileSync(teamPortFile, 'utf8')), 'Team fixture port', teamModel)
  env.DEEPSEEK_BASE_URL = `http://127.0.0.1:${teamPort}`
  accountPlatform = start(process.execPath, [path.join(root, 'scripts', 'fixtures', 'account-platform.mjs'), accountPortFile, testRoot, ...(platformMode ? ['--platform'] : [])], path.join(testRoot, 'account-platform.log'))
  const accountPort = await eventually(() => existsSync(accountPortFile) && Number(readFileSync(accountPortFile, 'utf8')), 'Platform fixture port', accountPlatform)
  accountOrigin = `http://127.0.0.1:${accountPort}`
  modelDirectory = await startNativeModelDirectory()
  flows = nativeAdminFlows({ state, projectDigest, profilePatch, credentialsFile, readJSON, readYAML, nodes, within, label, actionable, waitFor, waitText, click, fill, key, type, drive, screenshot, savedProject, eventually, runtime, durableSessionRoot: path.join(state, 'runtimes', projectDigest, 'sessions'), desktop: () => desktop, setStage: value => { stage = value }, modelDirectory })
  if (flow === 'account' || platformMode) {
    stage = 'initialize isolated official account profile'
    await showDesktop(['-project', project])
    await waitText('探索未至之境', '47s')
    await waitText('消息')
    await closeDesktop()
    patchNativeAccountFixture(testRoot, accountOrigin, { platform: platformMode })
    stage = 'restart isolated profile for native account flow'
    await showDesktop(['-project', project])
    await waitText('探索未至之境', '47s')
    await waitText('消息')
    let platformPages
    await checkNativeAccountUI({
      origin: accountOrigin, click, waitFor, waitText, key, screenshot, nodes, within, eventually,
      setStage: value => { stage = value }, recordSignOutUI,
      startAccountRequest: flows.startAccountRequest,
      checkPlatformPages: platformMode ? async () => {
        platformPages = await checkNativePlatformPages({ origin: accountOrigin, click, waitFor, nodes, within, key, screenshot, eventually, setStage: value => { stage = value } })
      } : undefined,
    })
    if (platformMode) {
      const signOut = await assertNativePlatformAfterSignOut({ origin: accountOrigin, nodes })
      writeFileSync(path.join(testRoot, 'platform-result.json'), JSON.stringify({ capturedAt: new Date().toISOString(), ...platformPages, ...signOut }, null, 2) + '\n')
    }
    // A logout count is not a state transition: the recorded window must be the
    // signed-out menu (登录 present, 退出登录 gone) captured after the confirmation.
    assertSignedOutAccountUI(readJSON(accountSignOutUIFile))
    assert.equal(readJSON(accountStatusFile).logouts, 1, 'one SDK sign-out reaches the isolated Platform')
    assert.equal(readJSON(accountSignOutFile).platformRevocation.grantRevoked, true, 'Platform revoked the local fixture grant')
    assert.equal(readJSON(accountStatusFile).running, 0, 'native sign-out closed the held account request')
    assert.equal(readJSON(accountStatusFile).interrupted, 1, 'Platform observed the request interruption before normal completion')
    stage = 'graceful shutdown'
    await closeDesktop()
    console.log(`PASS native official ${platformMode ? 'Platform embedding and ' : ''}account login, cancellation and sign-out (${testRoot})`)
  } else {
  await showDesktop(['-project', project])
  waitText('探索未至之境', '47s')
  waitText('消息')
  await checkPlugins()
  await checkNativeSettingsPages({
    nodes, within, label, actionable, waitFor, click, fill, drive, key, eventually,
    readYAML, profilePatch, desktop: () => desktop, setStage: value => { stage = value },
  })
  await openAccountSettings(true)
  stage = 'write general settings'
  await checkTheme('dark')
  await closeDesktop()
  patchNativeAccountFixture(testRoot, accountOrigin)
  stage = 'restart and read back settings'
  await showDesktop()
  waitText('探索未至之境', '47s')
  await openAccountSettings()
  await checkTheme('light')
  await checkNativePreferences({ click, waitFor, waitText, key, drive, nodes, label, actionable, readYAML, profilePatch, eventually, desktop: () => desktop, screenshot, setStage: value => { stage = value } })
  await checkLocale('zh', 'en')
  screenshot('设置-General-English')
  await closeDesktop()
  stage = 'restart and read back English locale'
  await showDesktop()
  waitText('Into the Unknown', '47s')
  const englishSettings = await openAccountSettings(false, 'en')
  assert.equal(readJSON(preferencesFile).locale, 'en', 'English client locale persisted across restart')
  assert.equal(readYAML(profilePatch).find(entry => entry.id === 'locale')?.config?.preference, 'en', 'English SDK locale persisted across restart')
  await waitFor(label('General', 'button'), 'English settings navigation inside the modal after restart', englishSettings)
  await checkTheme('dark', 'en', true)
  await checkLocale('en', 'zh')
  await checkTheme('light', 'zh')
  assert.equal(readJSON(preferencesFile).locale, 'zh', 'Chinese client locale restored')
  assert.equal(readYAML(profilePatch).find(entry => entry.id === 'locale')?.config?.preference, 'zh', 'Chinese SDK locale restored')
  screenshot('设置-通用-中文恢复')
  await click('关闭', label('设置', 'dialog'))
  await flows.checkModelsWrite()
  await closeDesktop()
  await showDesktop()
  await flows.checkModelsReadAndRemove()
  const sessionID = await checkSchedules()
  await checkTeam(sessionID)
  await flows.checkPopulatedTeam(sessionID)
  // Review and Session-panel stages keep the Team turn intact. Plan on/off
  // then commit actual Host state through fresh model turns, followed by a
  // clipboard roundtrip and persisted feedback. The account flow uses its own
  // Session.
  await checkNativeRoundTwo({
    runtime, project, state, projectDigest, savedProject,
    nodes, within, label, actionable, waitFor, click, fill, press, drive, key,
    eventually, desktop: () => desktop, setStage: value => { stage = value },
  })
  await checkNativeAccountUI({
    origin: accountOrigin, click, waitFor, waitText, key, screenshot, nodes, within, eventually,
    setStage: value => { stage = value }, recordSignOutUI,
    startAccountRequest: flows.startAccountRequest,
  })
  assertSignedOutAccountUI(readJSON(accountSignOutUIFile))
  stage = 'graceful shutdown'
  await closeDesktop()
  console.log(`PASS native official plugin, settings, account, schedule and team flows (${testRoot})`)
  }
  }
} catch (error) {
  if (attached && desktop && !exited(desktop)) {
    try {
      const snapshot = path.join(testRoot, 'failure.snapshot.txt')
      writeFileSync(snapshot, drive('snapshot', '--full'))
      console.error(`Window snapshot: ${snapshot}`)
      screenshot('失败现场')
    } catch (snapshotError) { console.error(`Could not capture the window on failure: ${snapshotError.message}`) }
  }
  console.error(`Failed during ${stage}. Isolated state and logs: ${testRoot}`)
  throw error
} finally {
  if (wakeTimer) { clearInterval(wakeTimer); wakeTimer = undefined }
  if (attached && desktop && !exited(desktop)) {
    try {
      await closeDesktop()
    } catch (error) {
      console.error(`Cleanup could not close the desktop cleanly: ${error.message}`)
      process.exitCode = 1
    }
  }
  if (modelDirectory) await modelDirectory.close()
  for (const child of [desktop, teamModel, accountPlatform, model]) if (child?.pid && !exited(child)) child.kill()
}
