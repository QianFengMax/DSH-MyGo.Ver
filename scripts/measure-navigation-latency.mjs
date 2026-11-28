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
const evidenceBase = path.join(root, '.research', 'navigation-latency-evidence')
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
writeFileSync(path.join(guiLock, 'owner.json'), JSON.stringify({ Owner: 'navigation-latency', Pid: process.pid, Started: new Date().toISOString() }))
// The bundled native driver serializes TreeItem selection using its checked state bit.
const selectedSessions = () => nodes().filter(node => node.role === 'treeItem' && node.states?.includes('checked'))
const pressID = id => drive('click', 'id=' + id, '--settle', '--timeout', '2s')
let watchers=[]
function logText(){return readFileSync(path.join(evidence,'desktop.log'),'utf8')}
async function pickerProbe(name){
 const dir=path.join(evidence,name);mkdirSync(dir)
 const watcherLog=openSync(path.join(dir,'watcher.log'),'w')
 let watcher
 try{watcher=spawn('powershell.exe',['-NoProfile','-Command',readFileSync(path.join(root,'.research/navigation-latency/watch-dialog.ps1'),'utf8')],{cwd:root,env:{...env,DSH_DIAG_PID:String(desktop.pid),DSH_DIAG_DIR:dir},windowsHide:true,stdio:['ignore',watcherLog,watcherLog]})}finally{closeSync(watcherLog)}
 watchers.push(watcher)
 await until(()=>existsSync(path.join(dir,'ready')),'picker watcher ready',15000)
 const button=control('打开项目文件夹 · Ctrl+O')
 const start=Date.now();const result=runDriver(['click','id='+button.id,'--timeout','8s'])
 await until(()=>existsSync(path.join(dir,'visible.json')),'owned native picker',35000)
 const observed=JSON.parse(readFileSync(path.join(dir,'visible.json'),'utf8').replace(String.fromCharCode(65279),''))
 report.checks.push({name,inputCommandMs:Date.now()-start,visibleAfterMs:observed.visibleAtMs-start,observed,driverStatus:result.status})
 console.log(JSON.stringify(report.checks.at(-1)))
 await until(()=>!nodes().some(n=>n.states?.includes('disabled')&&n.label==='插件'),'picker cancellation completed',10000)
}
async function pluginProbe(name){
 const button=control('插件');const start=Date.now();drive('click','id='+button.id,'--timeout','4s');const commandMs=Date.now()-start
 let last=[]
 await until(()=>{last=nodes();return last.some(n=>['内置插件配置','命令面板','本部署没有可管理的 profile，无法安装或启停插件。','可能由于网络问题，无法读取全部插件'].includes(n.label))||/LATENCY plugins.load.(ready|unavailable)/.test(logText())},'plugin data settles',75000)
 const elapsedMs=Date.now()-start
 report.checks.push({name,inputCommandMs:commandMs,contentObservedMs:elapsedMs,nativeNodes:last.length})
 console.log(JSON.stringify(report.checks.at(-1)));shot(name)
}
try{
 const log=openSync(path.join(evidence,'desktop.log'),'a')
 try{desktop=spawn(app,['-runtime',runtime,'-state',state,'-project',projects[0],'-node',process.execPath],{env,cwd:root,windowsHide:false,stdio:['ignore',log,log]})}finally{closeSync(log)}
 desktop.on('error',error=>{desktop.startError=error});report.pid=desktop.pid
 await until(()=>runDriver(['open','--socket',socket],3000).status===0,'native automation socket',25000);attached=true
 await until(()=>nodes().some(n=>n.role==='textField'&&n.label==='消息'),'initial runtime ready',60000)
 await pickerProbe('picker-first');await pickerProbe('picker-second')
 await pluginProbe('plugins-first');click('自动化任务');await pluginProbe('plugins-second')
 report.status='passed'
}catch(error){failure=error;report.status='failed';report.error=error.stack??String(error);if(attached){try{shot('failure')}catch{}}}
finally{
 for(const w of watchers)if(w.exitCode===null)w.kill()
 if(attached&&desktop?.exitCode===null){try{drive('key','Ctrl+W')}catch{}}
 if(desktop&&desktop.exitCode===null){await Promise.race([new Promise(resolve=>desktop.once('exit',resolve)),delay(2500)]);if(desktop.exitCode===null)desktop.kill()}
 report.trace=existsSync(path.join(evidence,'desktop.log'))?logText().split(/\r?\n/).filter(l=>l.includes('LATENCY')):[]
 const owner=JSON.parse(readFileSync(path.join(guiLock,'owner.json'),'utf8'));assert.equal(owner.Pid,process.pid);assert.equal(guiLock,path.resolve(root,'.research/locks/gui.lock'));rmSync(guiLock,{recursive:true})
 writeFileSync(path.join(evidence,'result.json'),JSON.stringify(report,null,2)+'\n');console.log(JSON.stringify(report,null,2))
}
if(failure)throw failure

