#!/usr/bin/env node
// Mainline alone runs this under ops/build-lock.ps1 -Resource gui.
// Caption drag uses real Win32 SendInput and temporarily owns the physical pointer.
// Page clicks use targeted native messages; minimize/restore use real HWND state.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { createHash } from 'node:crypto'
import { fileURLToPath } from 'node:url'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { seedProfile } from './fixtures/fake-profile.mjs'

const root = fileURLToPath(new URL('..', import.meta.url)), args = process.argv.slice(2)
const usage = 'node scripts/test-detached-sidebar-desktop.mjs --app <automation.exe> --driver <mygo-automation.exe> --runtime <DSH runtime> --evidence <directory>'
if (args.includes('--help')) { console.log(usage); process.exit(0) }
assert.equal(process.platform, 'win32', 'This acceptance uses Win32 HWNDs and native composition mouse input')
const option = (name, fallback) => { const i = args.indexOf(name); assert.ok(i < 0 || args[i + 1] && !args[i + 1].startsWith('--'), 'Missing value: ' + name); return i < 0 ? fallback : args[i + 1] }
const app = path.resolve(option('--app', path.join(root, 'dist/DSH-MyGo-automation.exe')))
const driver = path.resolve(option('--driver', path.join(root, '.research/windows-probe/mygo-automation.exe')))
const runtime = option('--runtime', process.env.DSH_MYGO_RUNTIME_ROOT)
assert.ok(runtime && existsSync(runtime), usage)
for (const executable of [app, driver]) assert.ok(existsSync(executable), 'Missing executable: ' + executable)
const evidence = path.resolve(option('--evidence', path.join(root, '.research/detached-sidebar-evidence')))
mkdirSync(evidence, { recursive: true })
const scratch = mkdtempSync(path.join(root, '.research/detached-sidebar-')), state = path.join(scratch, 'state'), project = path.join(scratch, 'project')
const systemKeys = new Set(['PATH', 'PATHEXT', 'SYSTEMROOT', 'WINDIR', 'COMSPEC', 'SYSTEMDRIVE', 'NUMBER_OF_PROCESSORS'])
const env = { ...Object.fromEntries(Object.entries(process.env).filter(([key]) => systemKeys.has(key.toUpperCase()))), HOME: path.join(scratch, 'home'), USERPROFILE: path.join(scratch, 'home'), TEMP: path.join(scratch, 'tmp'), TMP: path.join(scratch, 'tmp'), APPDATA: path.join(scratch, 'appdata'), LOCALAPPDATA: path.join(scratch, 'cache'), MYGO_AUTOMATION: path.join(scratch, 'app.sock'), MYGO_AUTOMATION_SESSION: path.basename(scratch) }
for (const dir of [state, project, env.HOME, env.TEMP, env.APPDATA, env.LOCALAPPDATA]) mkdirSync(dir, { recursive: true })
seedProfile(env.HOME)
writeFileSync(path.join(project, 'owner-only.txt'), 'Detached sidebar owner fixture\n')
const names = ['isolated SDK Sessions', 'live Browser DOM and history baseline', 'context menu creates an independent native window', 'native HWND bounds, resize and composited screenshot', 'floating Browser receives a real page click', 'owner survives main Session changes and shares workspace cookies', 'dock restores the same document, history and DOM', 'no model turns, browser script errors or native crashes', 'real HWND minimize and restore retains native window and Browser DOM', 'real caption drag cancels safely and docks only to the owning Session']
const report = { ok: false, scratch, app, driver, runtime: path.resolve(runtime), checks: names.map(name => ({ name, status: 'not_run' })), windows: [], native: [], live: [], sessionTransitions: [], pageErrors: [], skipped: [{ name: 'tab DragMissed detach gesture', reason: 'Detach uses the context menu; native title-bar SendInput drag back is covered separately.' }, { name: 'close notice', reason: 'automationClose bypasses the notice; no production-driver dependency or test-only close command is assumed.' }, { name: 'detached file and terminal variants', reason: 'This focused script covers Browser owner isolation; it does not start a terminal or detach file controls.' }] }
let child, mainID, floatID, mainHandle, floatHandle, instance, challenge = 0, domState = 0, sequence = 0
const save = (name, value) => writeFileSync(path.join(evidence, name), JSON.stringify(value, null, 2) + '\n')
const selectedSession = () => JSON.parse(readFileSync(path.join(state, 'workspace.json'))).projects[0].sessionId
function panel(session) {
  const key = createHash('sha256').update(path.normalize(project) + '\0' + session.id).digest('hex')
  const file = path.join(state, 'sidebar-right', 'v1', key + '.json')
  return existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : undefined
}
const containingPane = (saved, tabID) => Object.values(saved?.layout?.nodes ?? {}).find(n => n.tabs?.includes(tabID))
function assertOwnerPanel(saved, host, label) {
  assert.ok(saved, label + ': owner panel persisted')
  assert.equal(saved.project, project, label + ': original project')
  assert.equal(saved.session, sessions[0].id, label + ': original Session')
  assert.ok(saved.browser?.[report.owner.tabID], label + ': original Browser tab ID')
  const pane = containingPane(saved, report.owner.tabID); assert.ok(pane, label + ': original tab has a pane'); assert.equal(pane.host, host, label + ': pane host')
  if (host === 'dock' && saved.layout.nodes[report.owner.paneID]?.host === 'dock') assert.equal(pane.id, report.owner.paneID, label + ': surviving original pane receives its tab')
  return pane
}
function command(executable, argv, extra = {}) {
  const base = path.join(evidence, 'command-' + String(++sequence).padStart(4, '0')), out = openSync(base + '.stdout', 'w'), err = openSync(base + '.stderr', 'w')
  let result
  try { result = spawnSync(executable, argv, { cwd: root, env: { ...env, ...extra }, windowsHide: true, timeout: 55_000, stdio: ['ignore', out, err] }) } finally { closeSync(out); closeSync(err) }
  if (result.error) throw result.error
  assert.equal(result.status, 0, executable + ' ' + argv.join(' ') + '\n' + readFileSync(base + '.stderr', 'utf8'))
  return readFileSync(base + '.stdout', 'utf8')
}
const drive = (...argv) => command(driver, argv), windows = () => JSON.parse(drive('windows', '--json')).windows
const snapshot = id => JSON.parse(drive('snapshot', '--json', '--window', String(id)))
const enabled = n => !n.states?.some(s => ['disabled', 'offscreen'].includes(s))
async function until(test, label) {
  const end = Date.now() + 45_000
  for (;;) {
    assert.deepEqual(report.pageErrors, [], 'Browser fixture must not emit script errors')
    if (child && child.exitCode !== null) throw new Error('App exited: ' + child.exitCode)
    const value = test(); if (value) return value
    if (Date.now() >= end) throw new Error('Timed out: ' + label)
    await delay(120)
  }
}
const node = (id, label, predicate = () => true) => until(() => snapshot(id).nodes.find(n => n.label === label && enabled(n) && predicate(n)), label + ' in window ' + id)
async function press(id, label, predicate) { const n = await node(id, label, predicate); drive('press', 'id=' + n.id, '--window', String(id), '--settle'); return n }
async function fill(id, label, text) { const n = await node(id, label, n => n.role === 'textField'); drive('fill', 'id=' + n.id, text, '--window', String(id), '--settle') }
async function check(name, fn) { const row = report.checks.find(c => c.name === name); row.status = 'running'; save('report.json', report); try { await fn(); row.status = 'passed' } catch (error) { row.status = 'failed'; row.error = error.stack; throw error } finally { save('report.json', report) } }
async function capture(name, id) { const tree=await until(()=>{const w=windows().find(w=>w.id===id);if(!w?.visible||!w.contentBounds?.width||!w.contentBounds?.height)return false;const s=snapshot(id);return s.nodes.some(n=>enabled(n)&&n.role==='button'&&n.bounds?.height>0)&&s},'visible rendered window '+id);save(name+'.snapshot.json',tree);drive('screenshot',path.join(evidence,name+'.png'),'--window',String(id)) }
const nativeSource = path.join(scratch, 'native-window.cs'), nativeExe = path.join(scratch, 'native-window.exe'), nativeCompiler = path.join(scratch, 'compile-native-window.ps1')
writeFileSync(nativeSource, String.raw`using System; using System.Text; using System.Collections.Generic; using System.Runtime.InteropServices;
using System.Globalization; using System.Web.Script.Serialization;
public static class DetachedWindows {
 public delegate bool EnumProc(IntPtr h,IntPtr p);
 [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left,Top,Right,Bottom; }
 [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
 [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc f,IntPtr p);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h,StringBuilder s,int n);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] public static extern IntPtr GetAncestor(IntPtr h,uint f);
 [DllImport("user32.dll")] public static extern int GetWindowLong(IntPtr h,int n);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetClassName(IntPtr h,StringBuilder s,int n);
 [DllImport("user32.dll")] public static extern bool EnumChildWindows(IntPtr h,EnumProc f,IntPtr p);
 [DllImport("user32.dll")] public static extern uint GetDpiForWindow(IntPtr h);
 [DllImport("user32.dll",SetLastError=true)] public static extern IntPtr SendMessageTimeout(IntPtr h,uint m,UIntPtr wp,IntPtr lp,uint flags,uint timeout,out UIntPtr result);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out Rect r);
 [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h,IntPtr z,int x,int y,int w,int hgt,uint f);
 [DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(System.Drawing.Point p);
 [DllImport("dwmapi.dll")] public static extern int DwmFlush();
 [DllImport("user32.dll")] public static extern bool IsWindow(IntPtr h);
 [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
 [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int command);
 [DllImport("user32.dll")] public static extern IntPtr GetWindow(IntPtr h,uint command);
 [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h,out Rect r);
 [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h,ref System.Drawing.Point p);
 [DllImport("user32.dll")] public static extern bool GetCursorPos(out System.Drawing.Point p);
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern int GetSystemMetrics(int n);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
 [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr h);
 [DllImport("user32.dll")] public static extern bool AttachThreadInput(uint from,uint to,bool attach);
 [DllImport("kernel32.dll")] public static extern uint GetCurrentThreadId();
 [StructLayout(LayoutKind.Sequential)] public struct MouseInput {public int dx,dy;public uint mouseData,dwFlags,time;public UIntPtr extra;}
 [StructLayout(LayoutKind.Sequential)] public struct KeyInput {public ushort vk,scan;public uint flags,time;public UIntPtr extra;}
 [StructLayout(LayoutKind.Explicit)] public struct InputUnion {[FieldOffset(0)] public MouseInput mouse;[FieldOffset(0)] public KeyInput key;}
 [StructLayout(LayoutKind.Sequential)] public struct Input {public uint type;public InputUnion data;}
 [DllImport("user32.dll",SetLastError=true)] public static extern uint SendInput(uint count,Input[] input,int size);
 public static void Pause(int ms){System.Threading.Thread.Sleep(ms);}
 public static void WaitFor(Func<bool> test,string label){var end=DateTime.UtcNow.AddSeconds(5);while(!test()){if(DateTime.UtcNow>end)throw new Exception("Timed out: "+label);Pause(30);}}
 public static void Activate(IntPtr h){if(IsIconic(h))ShowWindow(h,9);if(!SetWindowPos(h,new IntPtr(-1),0,0,0,0,0x53))throw new Exception("Raise native caption failed");BringWindowToTop(h);SetForegroundWindow(h);/* The real caption press below activates the window. OS focus stealing restrictions are not an app failure; actual HWND movement is asserted. */}
 public static void Inject(Input value){if(SendInput(1,new[]{value},Marshal.SizeOf(typeof(Input)))!=1)throw new Exception("SendInput failed: "+Marshal.GetLastWin32Error());}
 public static void Pointer(int x,int y,uint flags){int left=GetSystemMetrics(76),top=GetSystemMetrics(77),width=GetSystemMetrics(78),height=GetSystemMetrics(79);if(width<2||height<2)throw new Exception("Virtual desktop is unavailable");var i=new Input();i.type=0;i.data.mouse=new MouseInput{dx=(int)Math.Round((x-left)*65535.0/(width-1)),dy=(int)Math.Round((y-top)*65535.0/(height-1)),dwFlags=flags|0xC001};Inject(i);}
 public static void Escape(){foreach(uint flags in new uint[]{0,2}){var i=new Input();i.type=1;i.data.key=new KeyInput{vk=0x1B,flags=flags};Inject(i);}}
 public static Rect ClientBounds(IntPtr h){Rect r;if(!GetClientRect(h,out r))throw new Exception("GetClientRect failed");var p=new System.Drawing.Point(0,0);if(!ClientToScreen(h,ref p))throw new Exception("ClientToScreen failed");return new Rect{Left=p.X,Top=p.Y,Right=p.X+r.Right,Bottom=p.Y+r.Bottom};}
 public static System.Drawing.Point Caption(IntPtr h){var w=Info(h);int bottom=w.y+Math.Min(w.height-1,(int)(52*GetDpiForWindow(h)/96.0));for(int y=w.y+6;y<bottom;y+=3)for(int x=w.x+Math.Min(90,w.width/4);x<w.x+w.width-140;x+=32){UIntPtr hit;var p=new IntPtr(unchecked((y<<16)|(x&65535)));if(SendMessageTimeout(h,0x84,UIntPtr.Zero,p,2,2000,out hit)!=IntPtr.Zero&&hit.ToUInt64()==2)return new System.Drawing.Point(x,y);}throw new Exception("No native HTCAPTION point found; refusing a client-area fake drag");}
 // This uses actual OS mouse and keyboard input. It does not send WM_MOVING or call app docking code.
 public static object Drag(IntPtr main,IntPtr tool,bool cancel,string output){
  System.Drawing.Point original;GetCursorPos(out original);Activate(tool);var before=Info(tool);var area=ClientBounds(main);var start=Caption(tool);var target=new System.Drawing.Point(area.Left+(area.Right-area.Left)/2,area.Top+(area.Bottom-area.Top)*3/5);bool pressed=false;WindowInfo moved=null;
  try{
   Pointer(start.X,start.Y,0);Pause(120);pressed=true;Pointer(start.X,start.Y,2);Pause(180);
   for(int step=1;step<=24;step++){Pointer(start.X+(target.X-start.X)*step/24,start.Y+(target.Y-start.Y)*step/24,0);Pause(25);}
   Pause(150);moved=Info(tool);if(moved.x==before.x&&moved.y==before.y)throw new Exception("SendInput title-bar drag did not move the native HWND");
   if(String.IsNullOrEmpty(output))throw new Exception("Caption drag requires a hover screenshot path");Capture(main,tool,Info(main),moved,output,false);
   if(cancel){Escape();Pause(180);}Pointer(target.X,target.Y,4);pressed=false;Pause(250);
   return new {input="Win32 SendInput (real OS title-bar gesture)",hoverScreenshot=output,cancelled=cancel,start=new{x=start.X,y=start.Y},target=new{x=target.X,y=target.Y},mainClient=new{x=area.Left,y=area.Top,width=area.Right-area.Left,height=area.Bottom-area.Top},before=before,moved=moved,after=IsWindow(tool)?Info(tool):null};
  }finally{if(pressed){try{Escape();}finally{Pointer(target.X,target.Y,4);}}if(IsWindow(tool))SetWindowPos(tool,new IntPtr(-2),0,0,0,0,0x53);System.Drawing.Point current;if(GetCursorPos(out current)&&Math.Abs(current.X-target.X)<=3&&Math.Abs(current.Y-target.Y)<=3)SetCursorPos(original.X,original.Y);}
 }
 public static IntPtr[] ForPid(uint pid) { var a=new List<IntPtr>(); EnumWindows((h,p)=>{uint owner;GetWindowThreadProcessId(h,out owner);if(owner==pid&&IsWindowVisible(h))a.Add(h);return true;},IntPtr.Zero);return a.ToArray(); }
 public static string Title(IntPtr h){var b=new StringBuilder(4096);GetWindowText(h,b,b.Capacity);return b.ToString();}
 public static IntPtr Surface(IntPtr root) {var a=new List<IntPtr>();EnumChildWindows(root,(h,p)=>{var b=new StringBuilder(256);GetClassName(h,b,b.Capacity);if(b.ToString()=="MyGoSurface")a.Add(h);return true;},IntPtr.Zero);if(a.Count!=1)throw new Exception("Expected exactly one native MyGoSurface");return a[0];}
 public static void Mouse(IntPtr h,uint m,uint keys,IntPtr xy){UIntPtr result;if(SendMessageTimeout(h,m,new UIntPtr(keys),xy,2,5000,out result)==IntPtr.Zero)throw new Exception("Native page input timed out");}
 public static object Click(IntPtr root,double x,double y){var h=Surface(root);double scale=GetDpiForWindow(root)/96.0;int px=(int)Math.Round(x*scale),py=(int)Math.Round(y*scale);var xy=new IntPtr((py<<16)|(px&65535));Mouse(h,0x200,0,xy);Mouse(h,0x201,1,xy);Mouse(h,0x202,0,xy);return new {surface=h.ToInt64().ToString(),x=px,y=py,scale=scale};}

 public sealed class WindowInfo {
  public string hwnd,title,root,owner; public uint pid; public bool childStyle,visible,iconic,toolWindow,appWindow,taskbarEligible; public int x,y,width,height;
 }
 public static WindowInfo Info(IntPtr h) {
  Rect r; if(!GetWindowRect(h,out r))throw new Exception("GetWindowRect failed"); uint pid;GetWindowThreadProcessId(h,out pid);
  int style=GetWindowLong(h,-16),exStyle=GetWindowLong(h,-20);var owner=GetWindow(h,4);bool child=(style&0x40000000)!=0,tool=(exStyle&0x80)!=0,app=(exStyle&0x40000)!=0,visible=IsWindowVisible(h);
  return new WindowInfo{hwnd=h.ToInt64().ToString(),pid=pid,title=Title(h),root=GetAncestor(h,2).ToInt64().ToString(),owner=owner.ToInt64().ToString(),childStyle=child,visible=visible,iconic=IsIconic(h),toolWindow=tool,appWindow=app,taskbarEligible=visible&&!child&&!tool&&(owner==IntPtr.Zero||app),x=r.Left,y=r.Top,width=r.Right-r.Left,height=r.Bottom-r.Top};
 }
 public static void Place(IntPtr h,int x,int y,int w,int height) {if(!SetWindowPos(h,IntPtr.Zero,x,y,w,height,0x50))throw new Exception("SetWindowPos failed");}
 public static void RequireOwner(IntPtr h,uint pid) {var i=Info(h);if(i.pid!=pid||i.childStyle||i.root!=i.hwnd)throw new Exception("Expected an exact independent top-level HWND owned by the app");}
 public static void Capture(IntPtr main,IntPtr tool,WindowInfo m,WindowInfo t,string output,bool raise=true) {
  if(raise)foreach(var i in new[]{m,t})if(!SetWindowPos(new IntPtr(long.Parse(i.hwnd)),new IntPtr(-1),0,0,0,0,0x53))throw new Exception("Capture SetWindowPos failed");
   try {
  DwmFlush();
  foreach(var i in new[]{m,t}) {var p=new System.Drawing.Point(i.x+i.width/2,i.y+i.height/2);var actual=GetAncestor(WindowFromPoint(p),2);if(actual.ToInt64().ToString()!=i.hwnd)throw new Exception("Capture expected "+i.hwnd+" at "+p+" but found "+new JavaScriptSerializer().Serialize(Info(actual)));}
  int x=Math.Min(m.x,t.x),y=Math.Min(m.y,t.y),w=Math.Max(m.x+m.width,t.x+t.width)-x,h=Math.Max(m.y+m.height,t.y+t.height)-y;
  using(var bitmap=new System.Drawing.Bitmap(w,h))using(var graphics=System.Drawing.Graphics.FromImage(bitmap)) {graphics.CopyFromScreen(x,y,0,0,bitmap.Size);bitmap.Save(output,System.Drawing.Imaging.ImageFormat.Png);}
  } finally { if(raise)foreach(var i in new[]{m,t})SetWindowPos(new IntPtr(long.Parse(i.hwnd)),new IntPtr(-2),0,0,0,0,0x53); }
 }
 public static int Main(string[] args) {
  Console.OutputEncoding=new UTF8Encoding(false);
  if(args.Length==1&&args[0]=="--help") {Console.WriteLine("native-window.exe action pid mainHandle toolHandle output pointx pointy");return 0;}
  try {
   if(args.Length!=7)throw new ArgumentException("Expected action pid mainHandle toolHandle output pointx pointy");
   string action=args[0],output=args[4];uint pid=uint.Parse(args[1],CultureInfo.InvariantCulture);
   var main=new IntPtr(long.Parse(args[2],CultureInfo.InvariantCulture));var tool=new IntPtr(long.Parse(args[3],CultureInfo.InvariantCulture));
   Console.Error.WriteLine("native:"+action+":start");SetProcessDPIAware();var json=new JavaScriptSerializer();
   if(action=="list") {var rows=new List<WindowInfo>();foreach(var h in ForPid(pid))rows.Add(Info(h));Console.WriteLine(json.Serialize(rows));return 0;}
   RequireOwner(main,pid);RequireOwner(tool,pid);object click=null,gesture=null;
   if(action=="place") {
    var area=System.Windows.Forms.Screen.FromHandle(main).WorkingArea;Place(main,area.Left+12,area.Top+12,Math.Min(820,(int)Math.Round(area.Width*.48)),Math.Min(720,area.Height-32));
    var m=Info(main);int x=Math.Min(m.x+m.width+18,area.Right-500);Place(tool,x,area.Top+36,Math.Min(740,area.Right-x-12),Math.Min(640,area.Height-72));
   } else if(action=="resize") {var t=Info(tool);Place(tool,t.x,t.y,t.width>650?t.width-110:t.width+100,t.height-70);}
   else if(action=="click") {click=Click(tool,double.Parse(args[5],CultureInfo.InvariantCulture),double.Parse(args[6],CultureInfo.InvariantCulture));}
   else if(action=="minimize"||action=="restore") {bool minimized=action=="minimize";ShowWindow(tool,minimized?6:9);WaitFor(()=>IsIconic(tool)==minimized,"native "+action);DwmFlush();}
   else if(action=="drag-cancel"||action=="drag-dock") {gesture=Drag(main,tool,action=="drag-cancel",output);}
   else if(action!="capture"&&action!="info")throw new ArgumentException("Unknown native action: "+action);
   var mainInfo=Info(main);var toolInfo=IsWindow(tool)?Info(tool):null;if(action=="capture")Capture(main,tool,mainInfo,toolInfo,output);
   Console.WriteLine(json.Serialize(new {main=mainInfo,tool=toolInfo,action=action,output=output,click=click,gesture=gesture}));return 0;
  } catch(Exception error) {Console.Error.WriteLine(error);return 1;}
 }
}
`)
writeFileSync(nativeCompiler, String.raw`param([string]$Source,[string]$Output)
$ErrorActionPreference='Stop'
[Console]::Error.WriteLine('native:compile:start')
Add-Type -Path $Source -OutputAssembly $Output -OutputType ConsoleApplication -ReferencedAssemblies System.dll,System.Core.dll,System.Drawing.dll,System.Windows.Forms.dll,System.Web.Extensions.dll
[Console]::Error.WriteLine('native:compile:ready')
`)
function compileNativeHelper() {
  command('powershell.exe', ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-File', nativeCompiler, '-Source', nativeSource, '-Output', nativeExe])
  assert.ok(existsSync(nativeExe), 'One native helper is compiled before the desktop starts')
}
const native = (action, name, output, point) => JSON.parse(command(nativeExe, [action, String(child.pid), mainHandle ?? '0', floatHandle ?? '0', output ?? '', String(point?.x ?? 0), String(point?.y ?? 0)]))
const nativePair = (action, main, tool) => JSON.parse(command(nativeExe, [action, String(child.pid), main, tool, '', '0', '0']))
const reports = new Map(), requests = { one: 0, two: 0 }, cookieRequests = [], cookieValue = 'detached-cookie-' + path.basename(scratch)
function browserFixture() {
  const instance = crypto.randomUUID(); let challenge = 0, trusted = false; const state = document.querySelector('output'), clicks = document.querySelector('#clicks')
  const error = e => fetch('/error?message=' + encodeURIComponent(String(e)))
  addEventListener('error', e => error(e.message)); addEventListener('unhandledrejection', e => error(e.reason))
  document.querySelector('#mutate').onclick = event => { trusted = event.isTrusted; clicks.textContent = String(Number(clicks.textContent) + 1) }
  document.querySelector('#history').onclick = () => { history.pushState({ fixture: true }, '', '#step-1') }
  async function poll() { try { const rects = Object.fromEntries(['mutate','history'].map(id => {const r=document.getElementById(id).getBoundingClientRect();return [id,{x:r.x+r.width/2,y:r.y+r.height/2}]})); const q = new URLSearchParams({ instance, challenge, state: state.textContent, clicks: clicks.textContent, hash: location.hash, cookie: document.cookie, page: location.pathname, trusted, width:innerWidth, height:innerHeight, rects:JSON.stringify(rects) }); const r = await (await fetch('/live?' + q, { cache: 'no-store' })).json(); if (r.challenge > challenge) { challenge = r.challenge; state.textContent = String(Number(state.textContent) + 1) }; setTimeout(poll, 100) } catch (e) { error(e) } }; poll()
}
const fixture = createServer((req, res) => {
  const u = new URL(req.url, 'http://fixture.invalid')
  if (u.pathname === '/live') { const value = Object.fromEntries(u.searchParams); for (const k of ['challenge', 'state', 'clicks']) value[k] = Number(value[k]); reports.set(value.instance, value); res.writeHead(200, { 'content-type': 'application/json', 'cache-control': 'no-store' }); res.end(JSON.stringify({ challenge: value.instance === instance ? challenge : value.challenge })); return }
  if (u.pathname === '/error') { report.pageErrors.push(u.searchParams.get('message')); res.writeHead(204); res.end(); return }
  const name = u.pathname.slice(1); if (!['one', 'two'].includes(name)) { res.writeHead(404); res.end(); return }
  requests[name]++; cookieRequests.push({ page: name, cookie: req.headers.cookie ?? '' })
  res.writeHead(200, { 'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store', ...(name === 'one' ? { 'set-cookie': ['sidebarNative=' + cookieValue + '; Path=/; HttpOnly; SameSite=Lax', 'sidebarPersistent=' + cookieValue + '; Path=/; HttpOnly; Max-Age=3600; SameSite=Lax'] } : {}) })
  res.end('<!doctype html><title>' + (name === 'one' ? 'Detached sidebar owner' : 'Detached sidebar second') + '</title><body style="background:#202124;color:#fff;padding:24px;font:18px Segoe UI"><h1>Native separate Browser ' + name + '</h1><button id="mutate">Fixture mutate DOM</button><button id="history">Fixture advance history</button><p>Mutable challenge: <output>0</output>; page clicks: <span id="clicks">0</span></p><script>document.cookie="sidebarDOM=' + cookieValue + '; Path=/";(' + browserFixture.toString() + ')()</script>')
})
function pageClick(id, button) {
 const views=snapshot(id).nodes.filter(n=>n.webView && enabled(n));assert.equal(views.length,1,'One visible native browser viewport');
 const r=reports.get(instance);assert.ok(r,'Live DOM geometry');const p=JSON.parse(r.rects)[button],b=views[0].bounds;
 assert.ok(p.x>0&&p.x<Number(r.width)&&p.y>0&&p.y<Number(r.height),'Page button is visible');
 const point={x:b.x+p.x*b.width/Number(r.width),y:b.y+p.y*b.height/Number(r.height)};
 const result=native('click',undefined,undefined,point);report.native.push({label:'real page mouse click',button,window:id,...result});
}
async function live(label, clicks, hash = '#step-1') { challenge++; const value = await until(() => { const r = reports.get(instance); return r?.challenge === challenge && r.clicks === clicks && r.hash === hash && r }, label); assert.equal(value.state, ++domState, label + ': same mutable DOM'); assert.equal(value.clicks, clicks, label + ': real button clicks'); assert.equal(value.trusted,'true',label + ': browser received a trusted native mouse event'); assert.equal(value.hash, hash, label + ': history entry'); assert.ok(value.cookie.includes('sidebarDOM=' + cookieValue)); assert.equal(requests.one, 1, 'Owner document never reloads'); report.live.push({ label, ...value }) }
async function selectSession(session) {
 const before = JSON.parse(readFileSync(path.join(state, 'workspace.json'))).projects[0].sessionId;assert.notEqual(before, session.id);
 const expand=snapshot(mainID).nodes.find(n=>n.key==='sidebar-toggle'&&n.label==='展开侧边栏');if(expand)drive('press','id='+expand.id,'--window',String(mainID),'--settle');
 const target = await until(() => snapshot(mainID).nodes.find(n => enabled(n) && n.role === 'treeItem' && n.key === 'session:' + session.id), 'exact Session tree item');
 drive('press', 'id=' + target.id, '--window', String(mainID), '--settle');
 await until(() => JSON.parse(readFileSync(path.join(state, 'workspace.json'))).projects[0].sessionId === session.id, 'Session persisted');
 report.sessionTransitions.push({ before, selected: session.id });
}
async function detachOwner(label) {
  const before = windows().map(w => w.id), tab = await node(mainID, 'Detached sidebar owner', n => n.role === 'button')
  drive('click', 'id=' + tab.id, '--button', 'right', '--window', String(mainID), '--settle'); await press(mainID, '在独立窗口打开')
  const w = await until(() => windows().find(w => !before.includes(w.id) && w.title === 'Detached sidebar owner · DSH-MyGo'), label + ': new exact native window')
  floatID = w.id; report.floatID = floatID; (report.detachedIDs ??= []).push(floatID); assert.notEqual(floatID, mainID)
  const tree = snapshot(floatID); assert.ok(tree.nodes.some(n => /^dock-float-/.test(n.label) && !/^dock-float-grip-/.test(n.label)), 'Detached inspector has dock-float root'); await node(floatID, '停靠面板')
  const matches = native('list').filter(n => n.title === w.title); assert.equal(matches.length, 1); floatHandle = matches[0].hwnd; assert.notEqual(floatHandle, mainHandle)
  const info = native('info'); assert.equal(info.tool.owner, '0', 'Detached HWND has no Win32 owner'); assert.equal(info.tool.toolWindow, false, 'Detached HWND is not WS_EX_TOOLWINDOW'); assert.equal(info.tool.taskbarEligible, true, 'Detached HWND is eligible for the taskbar'); report.native.push({label,...info})
  assertOwnerPanel(await until(() => {const p=panel(sessions[0]);return containingPane(p,report.owner.tabID)?.host==='float'&&p}, label + ': persisted float'), 'float', label)
  report.windows = windows()
}
let sessions, origin
try {
  save('report.json', report)
  await check(names[0], async () => {
    compileNativeHelper()
    for (const mode of ['create', 'verify']) command(process.execPath, [path.join(root, 'scripts/fixtures/sidebar-dock-sessions.mjs'), '--runtime', path.resolve(runtime), '--scratch', scratch, '--mode', mode])
    const seeded = JSON.parse(readFileSync(path.join(scratch, 'seeded-sessions.json'))); assert.equal(seeded.coldReadVerified, true); assert.equal(seeded.promptsSent, 0); sessions = seeded.sessions; save('session-fixture.json', seeded)
    writeFileSync(path.join(state, 'workspace.json'), JSON.stringify({ selectedPath: project, projects: [{ path: project, name: 'detached project', sessionId: sessions[0].id, draft: '' }] }))
    await new Promise((resolve, reject) => { fixture.once('error', reject); fixture.listen(0, '127.0.0.1', resolve) }); origin = 'http://127.0.0.1:' + fixture.address().port
    const log = openSync(path.join(evidence, 'desktop.log'), 'a'); child = spawn(app, ['-runtime', path.resolve(runtime), '-state', state, '-node', process.execPath, '-use-provider-env', '-project', project], { cwd: root, env, stdio: ['ignore', log, log] }); closeSync(log)
    await until(() => { try { drive('open', '--socket', env.MYGO_AUTOMATION); return true } catch { return false } }, 'isolated automation socket')
    mainID = JSON.parse(drive('snapshot', '--json')).window; assert.ok(mainID); report.mainID = mainID; await node(mainID, '消息')
  })
  await check(names[1], async () => {
    const composer = await node(mainID, '消息'); drive('focus', 'id=' + composer.id, '--window', String(mainID)); drive('key', 'Ctrl+Alt+B', '--window', String(mainID), '--settle')
    await press(mainID, '浏览器', n => n.key === 'browser'); await fill(mainID, '输入 HTTP(S) 地址', origin + '/one'); await press(mainID, '前往')
    const baseline = await until(() => [...reports.values()].find(r => r.page === '/one' && r.challenge === 0), 'owner Browser live baseline'); instance = baseline.instance
    await node(mainID, 'Detached sidebar owner', n => n.role === 'button'); const all = native('list'), title = windows().find(w => w.id === mainID)?.title; const matches = all.filter(w => w.title === title); assert.equal(matches.length, 1, 'Map the exact driver title to one HWND'); mainHandle = matches[0].hwnd; floatHandle = mainHandle
    pageClick(mainID,'mutate'); pageClick(mainID,'history'); await live('main baseline', 1); await capture('01-live-owner', mainID)
    const saved = await until(() => {const p=panel(sessions[0]);return Object.values(p?.browser??{}).some(b=>b.url?.startsWith(origin+'/one'))&&p}, 'owner tab persisted before detach')
    const [tabID] = Object.entries(saved.browser).find(([,b])=>b.url?.startsWith(origin+'/one')); const ownerPane=containingPane(saved,tabID); assert.ok(ownerPane); report.owner={project,sessionID:sessions[0].id,tabID,paneID:ownerPane.id}; save('owner-before-detach.json',saved)
  })
  await check(names[2], async () => {
    await detachOwner('context menu detach'); await capture('02-independent-native', floatID); await live('after detach', 1)
  })
  await check(names[3], async () => {
    const placed = native('place'); for (const w of [placed.main, placed.tool]) { assert.equal(w.childStyle, false); assert.equal(w.root, w.hwnd); assert.equal(w.pid, child.pid) }
    assert.ok(placed.tool.x + placed.tool.width > placed.main.x + placed.main.width + 40, 'A visible part of the tool extends outside main OS bounds'); assert.ok(placed.tool.x > placed.main.x + placed.main.width / 2, 'Tool placed to the right of the reduced main window'); report.native.push(placed)
    const resized = native('resize'); assert.ok(Math.abs(resized.tool.width - placed.tool.width) >= 40 && Math.abs(resized.tool.height - placed.tool.height) >= 40, 'Native tool resizes independently'); assert.deepEqual(resized.main, placed.main, 'Resizing tool leaves main HWND bounds unchanged'); report.native.push(resized)
    report.native.push(native('capture', undefined, path.join(evidence, '03-outside-main.desktop.png'))); await capture('03-resized-native', floatID); await live('after native move and resize', 1)
  })
  await check(names[8], async () => {
    const before = native('info'), hwnd = floatHandle, id = floatID
    const minimized = native('minimize'); report.native.push(minimized); assert.equal(minimized.tool.hwnd, hwnd); assert.equal(minimized.tool.iconic, true, 'Real HWND is iconic after SW_MINIMIZE'); assert.equal(minimized.main.iconic, false, 'Independent window minimize leaves main restored')
    const restored = native('restore'); report.native.push(restored); assert.equal(restored.tool.hwnd, hwnd); assert.equal(restored.tool.iconic, false, 'Real HWND restored after SW_RESTORE'); assert.equal(restored.tool.visible, true); assert.equal(floatID, id); assert.ok(windows().some(w => w.id === id), 'Same automation window survives native minimize/restore')
    assert.deepEqual(restored.main, before.main, 'Main HWND state unchanged by independent minimize/restore');
    try { const mainMin = nativePair('minimize', floatHandle, mainHandle); report.native.push({label:'main minimized while detached remains usable',...mainMin}); assert.equal(mainMin.tool.iconic,true); assert.equal(mainMin.main.iconic,false); assert.equal(mainMin.main.visible,true); assert.equal(mainMin.main.hwnd,hwnd); } finally { const mainRestore = nativePair('restore', floatHandle, mainHandle); report.native.push({label:'main restored independently',...mainRestore}); assert.equal(mainRestore.tool.iconic,false); assert.equal(mainRestore.main.iconic,false); }
    await live('same DOM after native minimize and restore', 1); await capture('03b-native-restored-same-window', floatID)
  })
  await check(names[4], async () => { pageClick(floatID,'mutate'); await live('floating page click', 2); await capture('04-floating-page-click', floatID) })
  await check(names[5], async () => {
    await selectSession(sessions[1]); assert.ok(!snapshot(mainID).nodes.some(n => n.label === 'Detached sidebar owner' || /^dock-float-/.test(n.label)), 'Main second Session does not inherit owner floating content')
    assert.ok(windows().some(w => w.id === floatID && w.title === 'Detached sidebar owner · DSH-MyGo')); await node(floatID, '停靠面板'); pageClick(floatID,'mutate'); await live('owner while main uses another Session', 3)
    const tree = snapshot(mainID).nodes; if (!tree.some(n => n.label === '浏览器' && n.key === 'browser')) { drive('key', 'Ctrl+Alt+B', '--window', String(mainID), '--settle') }
    await press(mainID, '浏览器', n => n.key === 'browser'); await fill(mainID, '输入 HTTP(S) 地址', origin + '/two'); await press(mainID, '前往'); await until(() => requests.two === 1, 'second Session Browser request')
    const cookies = new Map(cookieRequests.findLast(r => r.page === 'two').cookie.split(';').map(s => s.trim().split('='))); for (const key of ['sidebarNative', 'sidebarPersistent', 'sidebarDOM']) assert.equal(cookies.get(key), cookieValue, key + ' survives native host and Session transitions')
    await capture('05-second-session', mainID); await capture('05-owner-still-live', floatID); assert.equal(selectedSession(), sessions[1].id, 'Main remains in the other Session before native drag')
  })
  await check(names[9], async () => {
    const otherBefore = await until(() => panel(sessions[1]), 'other Session sidebar persisted'); save('other-before-native-drag.json', otherBefore)
    const cancel = native('drag-cancel', undefined, path.join(evidence, '05b-cancelled-titlebar-hover.desktop.png')); report.native.push(cancel); assert.ok(existsSync(cancel.gesture.hoverScreenshot)); assert.equal(cancel.gesture.cancelled, true); assert.ok(cancel.tool, 'Escape leaves detached HWND alive'); assert.equal(cancel.tool.hwnd, floatHandle); assert.equal(cancel.tool.x, cancel.gesture.before.x, 'Escape restores the original X'); assert.equal(cancel.tool.y, cancel.gesture.before.y, 'Escape restores the original Y')
    assert.ok(windows().some(w => w.id === floatID), 'Cancelled caption drag does not dock'); assert.equal(selectedSession(), sessions[1].id); assertOwnerPanel(panel(sessions[0]), 'float', 'cancelled native drag'); await live('same owner after cancelled native drag', 3); await capture('05b-cancelled-titlebar-drag', floatID)
    const returned = native('drag-dock', undefined, path.join(evidence, '05c-dock-preview.desktop.png')); report.native.push(returned); assert.ok(existsSync(returned.gesture.hoverScreenshot)); assert.equal(returned.gesture.cancelled, false); const oldID=floatID
    await until(() => !windows().some(w => w.id === oldID), 'native caption drop destroys detached window')
    assert.equal(selectedSession(), sessions[1].id, 'Dropping owner window does not change the selected Session')
    assert.ok(!snapshot(mainID).nodes.some(n => n.label === 'Detached sidebar owner'), 'Other Session does not receive the returned owner tab')
    const ownerAfter = await until(() => {const p=panel(sessions[0]);return containingPane(p,report.owner.tabID)?.host==='dock'&&p}, 'owner persisted back in its original dock')
    const returnedPane = assertOwnerPanel(ownerAfter, 'dock', 'native caption drop'); report.owner.returnedPaneID=returnedPane.id; save('owner-after-native-drag.json',ownerAfter)
    assert.deepEqual(panel(sessions[1]), otherBefore, 'Other Session sidebar remains unchanged after native drop'); save('other-after-native-drag.json', panel(sessions[1])); await capture('05c-other-session-after-return', mainID)
    // The assertions above run while the other Session remains selected. Switch only to inspect the returned page.
    await selectSession(sessions[0]); floatHandle=mainHandle; await node(mainID,'Detached sidebar owner',n=>n.role==='button'); await live('same DOM after native caption drop to owner', 3); await capture('05d-owner-after-native-return', mainID)
  })
  await check(names[6], async () => {
    await detachOwner('second detach for independent button coverage'); await live('same DOM after second detach', 3)
    const dockButton=await node(floatID,'停靠面板'); drive('press','id='+dockButton.id,'--window',String(floatID)); await until(() => !windows().some(w => w.id === floatID), 'detached OS window destroyed after dock'); await node(mainID, 'Detached sidebar owner', n => n.role === 'button'); await live('after dock', 3)
    floatHandle = mainHandle; pageClick(mainID,'mutate'); await live('docked page click', 4); await press(mainID, '后退'); await live('history back after dock', 4, ''); await press(mainID, '前进'); await live('history forward after dock', 4); await capture('06-docked-same-document', mainID)
  })
  await check(names[7], async () => { assert.deepEqual(report.pageErrors, []); assert.ok(!/panic:|fatal error:|DATA RACE/.test(readFileSync(path.join(evidence, 'desktop.log'), 'utf8'))); await new Promise(resolve => { child.once('exit', resolve); command('taskkill.exe', ['/PID', String(child.pid), '/T', '/F']) }); child = undefined; command(process.execPath, [path.join(root, 'scripts/fixtures/sidebar-dock-sessions.mjs'), '--runtime', path.resolve(runtime), '--scratch', scratch, '--mode', 'verify']); save('session-fixture-final.json', JSON.parse(readFileSync(path.join(scratch, 'seeded-sessions.json')))) })
  report.ok = true; console.log('PASS detached sidebar: ' + report.checks.length + ' checks; report: ' + path.join(evidence, 'report.json'))
} catch (error) {
  report.error = error.stack; report.captureErrors = []
  try { for (const w of windows()) { try { await capture('failure-window-' + w.id, w.id) } catch (e) { report.captureErrors.push(String(e)) } } } catch (e) { report.captureErrors.push(String(e)) }
  console.error(error.stack); process.exitCode = 1
} finally {
  if (child && child.exitCode === null) { try { command('taskkill.exe', ['/PID', String(child.pid), '/T', '/F']) } catch (error) { report.cleanupError = String(error); report.ok = false; process.exitCode = 1 } }
  try { drive('close') } catch { /* The isolated process/socket may already have gone. */ }
  fixture.closeAllConnections(); await new Promise(resolve => fixture.close(resolve)); report.requests = requests; report.cookieRequests = cookieRequests; save('report.json', report)
}
