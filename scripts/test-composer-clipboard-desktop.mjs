import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { seedProfile } from './fixtures/fake-profile.mjs'

// Run only while holding the desktop GUI lock. Host/storage/upload services are
// the installed SDK. No replacement upload server or application probe is used.
const root = fileURLToPath(new URL('..', import.meta.url))
assert.equal(process.platform, 'win32')
if (!process.argv[2]) throw new Error('Usage: node scripts/test-composer-clipboard-desktop.mjs <runtime> [driver] [app]')
const runtime = path.resolve(process.argv[2])
const driver = path.resolve(process.argv[3] ?? path.join(root, '.research/windows-probe/mygo-automation.exe'))
const executable = path.resolve(process.argv[4] ?? path.join(root, '.research/builds/parity-clipboard-automation.exe'))
for (const file of [path.join(runtime, 'package.json'), driver, executable]) assert.ok(existsSync(file), file)
const parent = path.join(root, '.cache/clipboard-parity')
mkdirSync(parent, { recursive: true })
const evidence = mkdtempSync(path.join(parent, 'desktop-'))
const state = path.join(evidence, 'state')
const project = path.join(evidence, 'clipboard-workspace')
const profile = path.join(evidence, 'profile')
const socket = path.join(evidence, 'app.sock')
const fixture = path.join(project, 'clipboard-source.png')
const textFile = path.join(project, 'clipboard-file.txt')
const allowed = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = {
 ...Object.fromEntries(Object.entries(process.env).filter(([key]) => allowed.has(key.toUpperCase()))),
 TEMP: path.join(evidence, 'tmp'), TMP: path.join(evidence, 'tmp'),
 USERPROFILE: profile, HOME: profile, APPDATA: path.join(profile, 'AppData/Roaming'), LOCALAPPDATA: path.join(profile, 'AppData/Local'),
 MYGO_AUTOMATION: socket, MYGO_AUTOMATION_SESSION: path.basename(evidence),
 DEEPSEEK_API_KEY: 'clipboard-test-not-a-provider-key', DEEPSEEK_BASE_URL: 'http://127.0.0.1:9',
 DSH_CLIPBOARD_IMAGE: fixture, DSH_CLIPBOARD_FILE: textFile,
}
for (const dir of [state, project, env.TEMP, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(profile)
writeFileSync(textFile, 'actual clipboard file reference')
const report = { evidence, runtime, executable, targetService: 'installed fileUploads/uploadImageStream', steps: [] }
let desktop, attached = false, failure, stage = 'launch'
function run(file, args, extra = {}, timeout = 10000) {
 const out = openSync(path.join(evidence, 'driver.stdout'), 'w'), err = openSync(path.join(evidence, 'driver.stderr'), 'w')
 try {
  const result = spawnSync(file, args, { env: { ...env, ...extra }, cwd: root, windowsHide: true, timeout, stdio: ['ignore', out, err] })
  if (result.error) throw result.error
  return { status: result.status, stdout: readFileSync(path.join(evidence, 'driver.stdout'), 'utf8'), stderr: readFileSync(path.join(evidence, 'driver.stderr'), 'utf8') }
 } finally { closeSync(out); closeSync(err) }
}
function drive(...args) { const result = run(driver, args); assert.equal(result.status, 0, result.stdout + result.stderr); return result.stdout }
const snapshot = () => JSON.parse(drive('snapshot', '--json'))
const nodes = () => snapshot().nodes
function powershell(source) {
 const result = run('powershell.exe', ['-NoProfile', '-STA', '-ExecutionPolicy', 'Bypass', '-EncodedCommand', Buffer.from(source, 'utf16le').toString('base64')], {}, 20000)
 assert.equal(result.status, 0, result.stdout + result.stderr)
 return result.stdout
}
async function until(check, description, timeout = 45000) {
 const deadline = Date.now() + timeout
 for (;;) {
  if (desktop?.startError) throw desktop.startError
  assert.ok(desktop?.exitCode === null && desktop?.signalCode === null, description + ': app exited')
  const result = check(); if (result) return result
  assert.ok(Date.now() < deadline, 'Timed out: ' + description)
  await delay(100)
 }
}
async function click(label, role) {
 const node = await until(() => nodes().find(n => n.label === label && (!role || n.role === role) && n.actions?.includes('press') && !n.states?.includes('disabled')), 'control ' + label)
 drive('click', 'id=' + node.id, '--settle', '--timeout', '3s')
}
const imageCards = () => nodes().filter(n => n.label === 'image.png' && n.role === 'text')
const composer = () => nodes().find(n => n.label === '消息' && n.role === 'textField')
function capture(name) {
 const tree = snapshot()
 drive('screenshot', path.join(evidence, name + '.png'))
 writeFileSync(path.join(evidence, name + '.snapshot.json'), JSON.stringify(tree, null, 2) + '\n')
 report.steps.push({ stage, screenshot: name + '.png', images: imageCards().length, composer: composer() })
}
async function settledImages(count) {
 await until(() => imageCards().length === count && !nodes().some(n => n.label === '上传中…'), count + ' real Host image uploads settle')
 assert.ok(!nodes().some(n => n.label?.startsWith('重试上传 image.png')), 'real upload failed')
}
function setClipboard(mode) {
 const common = '$ErrorActionPreference="Stop"; Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; '
 if (mode === 'png') {
  powershell(common + '$bytes=[System.IO.File]::ReadAllBytes($env:DSH_CLIPBOARD_IMAGE); $stream=New-Object System.IO.MemoryStream(,$bytes); $data=New-Object System.Windows.Forms.DataObject; $data.SetData("PNG",$false,$stream); [System.Windows.Forms.Clipboard]::SetDataObject($data,$true); $stream.Dispose()')
 } else if (mode === 'dib') {
  powershell(common + '$bitmap=New-Object System.Drawing.Bitmap($env:DSH_CLIPBOARD_IMAGE); [System.Windows.Forms.Clipboard]::SetImage($bitmap); $bitmap.Dispose()')
 } else if (mode === 'file') {
  powershell(common + '$files=New-Object System.Collections.Specialized.StringCollection; [void]$files.Add($env:DSH_CLIPBOARD_FILE); [System.Windows.Forms.Clipboard]::SetFileDropList($files)')
 } else if (mode === 'empty') powershell(common + '[System.Windows.Forms.Clipboard]::Clear()')
 else powershell(common + '[System.Windows.Forms.Clipboard]::SetText("ordinary editor paste")')
}
async function quit() {
 drive('key', 'Esc', '--settle', '--timeout', '2s')
 await click('应用', 'button')
 const node = await until(() => nodes().find(n => n.role === 'button' && n.label === '退出'), 'quit item')
 const result = run(driver, ['click', 'id=' + node.id])
 assert.ok(result.status === 0 || result.stderr.includes('no_window') && result.stderr.includes('closed'), result.stdout + result.stderr)
 const deadline = Date.now() + 15000
 while (desktop.exitCode === null && desktop.signalCode === null && Date.now() < deadline) await delay(100)
 assert.equal(desktop.exitCode, 0)
 attached = false
}
try {
 console.log('evidence: ' + evidence)
 powershell('$ErrorActionPreference="Stop"; Add-Type -AssemblyName System.Drawing; $bitmap=New-Object System.Drawing.Bitmap(56,40); for($y=0;$y -lt 40;$y++){ for($x=0;$x -lt 56;$x++){ $bitmap.SetPixel($x,$y,[System.Drawing.Color]::FromArgb(255,($x*4),($y*6),113)) } }; $bitmap.Save($env:DSH_CLIPBOARD_IMAGE,[System.Drawing.Imaging.ImageFormat]::Png); $bitmap.Dispose()')
 const log = openSync(path.join(evidence, 'desktop.log'), 'w')
 try { desktop = spawn(executable, ['-runtime', runtime, '-state', state, '-project', project, '-node', process.execPath, '-use-provider-env'], { cwd: root, env, windowsHide: false, stdio: ['ignore', log, log] }) }
 finally { closeSync(log) }
 desktop.on('error', error => { desktop.startError = error })
 await until(() => run(driver, ['open', '--socket', socket], {}, 2000).status === 0, 'automation socket')
 attached = true
 const field = await until(composer, 'Host-connected composer')
 drive('fill', 'id=' + field.id, 'keep clipboard draft', '--settle', '--timeout', '3s')
 stage = 'PNG screenshot paste into composer'
 setClipboard('png'); drive('key', 'Ctrl+V', '--settle', '--timeout', '3s'); await settledImages(1); capture('01-png')
 stage = 'repeat paste keeps independent occurrences'
 drive('key', 'Ctrl+V', '--settle', '--timeout', '3s'); await settledImages(2); capture('02-repeated-png')
 stage = 'empty clipboard keeps draft'
 setClipboard('empty'); drive('key', 'Ctrl+V', '--settle', '--timeout', '3s'); await settledImages(2)
 assert.equal(composer().value, 'keep clipboard draft'); capture('03-empty-clipboard')
 stage = 'DIB screenshot clipboard'
 setClipboard('dib'); drive('key', 'Ctrl+V', '--settle', '--timeout', '3s'); await settledImages(3); capture('04-dib')
 stage = 'outside composer Ctrl+V file intake'
 await click(nodes().some(n => n.label === '收起侧边栏') ? '收起侧边栏' : '展开侧边栏', 'button')
 setClipboard('file'); drive('key', 'Ctrl+V', '--settle', '--timeout', '3s')
 await until(() => composer()?.value?.includes('clipboard-file.txt'), 'outside file paste reference')
 capture('05-outside-file')
 stage = 'ordinary editor retains text paste'
 const input = composer(); drive('fill', 'id=' + input.id, 'text:', '--settle', '--timeout', '3s')
 setClipboard('text'); drive('key', 'Ctrl+V', '--settle', '--timeout', '3s')
 assert.equal(composer().value, 'text:ordinary editor paste'); await settledImages(3); capture('06-text-paste')
 stage = 'remove image preserves remaining draft'
 const remove = nodes().find(n => n.label === '移除附件' && n.actions?.includes('press'))
 assert.ok(remove, 'remove attachment control'); drive('click', 'id=' + remove.id, '--settle', '--timeout', '3s'); await settledImages(2)
 assert.equal(composer().value, 'text:ordinary editor paste'); capture('07-remove')
 stage = 'submit real image receipts'
 await click('发送', 'button')
 await until(() => !nodes().some(n => n.label === '待发送附件'), 'accepted send clears rail')
 await until(() => nodes().some(n => n.role === 'image'), 'durable sent image rendered')
 capture('08-sent-images')
 report.ok = true
 await quit()
} catch (error) {
 failure = error; report.ok = false; report.failure = { stage, message: String(error.stack ?? error) }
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
