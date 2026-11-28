#!/usr/bin/env node
// Production-only acceptance. Mainline runs under ops/build-lock.ps1 -Resource gui.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import path from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { seedProfile } from './fixtures/fake-profile.mjs'
const root = fileURLToPath(new URL('..', import.meta.url)), args = process.argv.slice(2)
const usage = 'node scripts/test-native-background-notice.mjs --app <production.exe> --runtime <DSH runtime> --evidence <directory>'
if (args.includes('--help')) { console.log(usage); process.exit(0) }
assert.equal(process.platform, 'win32')
const option = (name, fallback) => { const i=args.indexOf(name); assert.ok(i<0 || args[i+1]&&!args[i+1].startsWith('--'), 'Missing value: '+name); return i<0?fallback:args[i+1] }
const app=path.resolve(option('--app',path.join(root,'dist/DSH-MyGo.exe'))), runtime=option('--runtime',process.env.DSH_MYGO_RUNTIME_ROOT)
assert.ok(existsSync(app)&&runtime&&existsSync(runtime),usage)
const evidence=path.resolve(option('--evidence',path.join(root,'.cache/native-background-notice')))
mkdirSync(evidence,{recursive:true})
const scratch=mkdtempSync(path.join(root,'.research/background-notice-')),state=path.join(scratch,'state'),project=path.join(scratch,'project'),marker=path.join(state,'background-close-confirmed')
const systemKeys=new Set(['PATH','PATHEXT','SYSTEMROOT','WINDIR','COMSPEC','SYSTEMDRIVE','NUMBER_OF_PROCESSORS'])
const env={...Object.fromEntries(Object.entries(process.env).filter(([key])=>systemKeys.has(key.toUpperCase()))),HOME:path.join(scratch,'home'),USERPROFILE:path.join(scratch,'home'),TEMP:path.join(scratch,'tmp'),TMP:path.join(scratch,'tmp'),APPDATA:path.join(scratch,'appdata'),LOCALAPPDATA:path.join(scratch,'cache')}
for(const dir of [state,project,env.HOME,env.TEMP,env.APPDATA,env.LOCALAPPDATA])mkdirSync(dir,{recursive:true})
seedProfile(env.HOME)
writeFileSync(path.join(state,'client-preferences.json'),JSON.stringify({locale:'zh-CN',theme:'dark'}))
const names=['isolated production native window','SC_CLOSE displays the exact application modal','Escape dismisses without acknowledging','second SC_CLOSE displays the notice again','Confirm records acknowledgement and hides while process stays alive']
const report={ok:false,status:'running',app,runtime:path.resolve(runtime),scratch,state,marker,promptsSent:0,automationEnvironment:false,checks:names.map(name=>({name,status:'not_run'})),snapshots:[],captures:[]}
const save=(name,value)=>writeFileSync(path.join(evidence,name),JSON.stringify(value,null,2)+'\n')
let child,hwnd='0',sequence=0,lastInspection
function command(program,argv) {
 const base=path.join(evidence,'command-'+String(++sequence).padStart(4,'0')),out=openSync(base+'.stdout','w'),err=openSync(base+'.stderr','w');let r
 try{r=spawnSync(program,argv,{cwd:root,env,windowsHide:true,timeout:55_000,stdio:['ignore',out,err]})}finally{closeSync(out);closeSync(err)}
 if(r.error)throw r.error
 assert.equal(r.status,0,program+' '+argv.join(' ')+'\n'+readFileSync(base+'.stderr','utf8'))
 return readFileSync(base+'.stdout','utf8')
}
class Limited extends Error {}
async function until(test,label) {const end=Date.now()+45_000;for(;;){assert.ok(child?.exitCode===null,'Production process must remain alive');const result=test();if(result)return result;if(Date.now()>=end)throw new Error('Timed out: '+label);await delay(150)}}
async function check(name,fn){const row=report.checks.find(c=>c.name===name);row.status='running';save('report.json',report);try{await fn();row.status='passed'}catch(error){row.status=error instanceof Limited?'limited':'failed';row.error=error.stack;throw error}finally{save('report.json',report)}}
const nativeSource=path.join(scratch,'notice-native.cs'),nativeExe=path.join(scratch,'notice-native.exe'),nativeCompiler=path.join(scratch,'compile-notice.ps1')
writeFileSync(nativeSource,String.raw`using System;using System.Text;using System.Collections.Generic;using System.Runtime.InteropServices;using System.Web.Script.Serialization;using System.Windows.Automation;
public static class NoticeNative {
 public delegate bool EnumProc(IntPtr h,IntPtr p);
 [StructLayout(LayoutKind.Sequential)] public struct Rect {public int Left,Top,Right,Bottom;}
 [StructLayout(LayoutKind.Sequential)] public struct Point {public int X,Y;}
 [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
 [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc f,IntPtr p);
 [DllImport("user32.dll")] public static extern bool EnumChildWindows(IntPtr h,EnumProc f,IntPtr p);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetWindowText(IntPtr h,StringBuilder b,int n);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern int GetClassName(IntPtr h,StringBuilder b,int n);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] public static extern bool IsWindow(IntPtr h);
 [DllImport("user32.dll")] public static extern IntPtr GetAncestor(IntPtr h,uint f);
 [DllImport("user32.dll")] public static extern IntPtr GetParent(IntPtr h);
 [DllImport("user32.dll")] public static extern int GetWindowLong(IntPtr h,int n);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out Rect r);
 [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h,IntPtr z,int x,int y,int w,int height,uint flags);
 [DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(Point p);
 [DllImport("user32.dll")] public static extern bool ScreenToClient(IntPtr h,ref Point p);
 [DllImport("user32.dll",SetLastError=true)] public static extern IntPtr SendMessageTimeout(IntPtr h,uint m,UIntPtr wp,IntPtr lp,uint flags,uint timeout,out UIntPtr result);
 [DllImport("dwmapi.dll")] public static extern int DwmFlush();
 const string Body="正在运行的任务不会中断，可在系统托盘中重新打开窗口";
 public sealed class WindowInfo {public string hwnd,title;public uint pid;public bool visible,childStyle;public int x,y,width,height;}
 public sealed class Node {public string name,type;public bool enabled,offscreen,invoke;public double x,y,width,height;}
 static WindowInfo Info(IntPtr h){Rect r;if(!GetWindowRect(h,out r))throw new Exception("GetWindowRect failed");uint pid;GetWindowThreadProcessId(h,out pid);var b=new StringBuilder(4096);GetWindowText(h,b,b.Capacity);return new WindowInfo{hwnd=h.ToInt64().ToString(),title=b.ToString(),pid=pid,visible=IsWindowVisible(h),childStyle=(GetWindowLong(h,-16)&0x40000000)!=0,x=r.Left,y=r.Top,width=r.Right-r.Left,height=r.Bottom-r.Top};}
 static void RequireOwner(IntPtr h,uint pid){if(!IsWindow(h)||Info(h).pid!=pid||GetAncestor(h,2)!=h||Info(h).childStyle)throw new Exception("Expected exact app PID and top-level HWND");}
 static void Send(IntPtr h,uint message,uint key,IntPtr data){UIntPtr result;if(SendMessageTimeout(h,message,new UIntPtr(key),data,2,5000,out result)==IntPtr.Zero)throw new Exception("Bounded native input failed: "+message);}
 static IntPtr Surface(IntPtr root,uint pid){var a=new List<IntPtr>();EnumChildWindows(root,(h,p)=>{var b=new StringBuilder(128);GetClassName(h,b,b.Capacity);uint owner;GetWindowThreadProcessId(h,out owner);if(b.ToString()=="MyGoSurface"&&GetParent(h)==root&&owner==pid)a.Add(h);return true;},IntPtr.Zero);if(a.Count!=1)throw new Exception("Expected one exact native surface");return a[0];}
 static AutomationElement Root(IntPtr h,uint pid){var e=AutomationElement.FromHandle(h);if(e==null||e.Current.ProcessId!=pid)throw new Exception("UI Automation root ownership mismatch");return e;}
 static List<Node> Nodes(IntPtr h,uint pid){var found=Root(h,pid).FindAll(TreeScope.Descendants,Condition.TrueCondition);if(found.Count>3000)throw new Exception("Unexpectedly large native accessibility tree");var a=new List<Node>();foreach(AutomationElement e in found){var c=e.Current;var r=c.BoundingRectangle;object pattern;a.Add(new Node{name=c.Name,type=c.ControlType.ProgrammaticName,enabled=c.IsEnabled,offscreen=c.IsOffscreen,invoke=e.TryGetCurrentPattern(InvokePattern.Pattern,out pattern),x=r.IsEmpty?0:r.X,y=r.IsEmpty?0:r.Y,width=r.IsEmpty?0:r.Width,height=r.IsEmpty?0:r.Height});}return a;}
 static object Inspect(IntPtr h,uint pid){try{var a=Nodes(h,pid);bool body=a.Exists(n=>n.name==Body&&!n.offscreen),title=a.Exists(n=>n.name=="DSH-MyGo"&&n.type=="ControlType.Text"&&!n.offscreen);int buttons=a.FindAll(n=>n.name=="确认"&&n.type=="ControlType.Button"&&n.enabled&&!n.offscreen).Count;return new {limited=a.Count==0,reason=a.Count==0?"Native UI Automation provider exposed no descendants":null,window=Info(h),nodes=a,notice=body&&title&&buttons==1,confirmButtons=buttons};}catch(Exception error){return new {limited=true,reason=error.ToString(),window=Info(h)};}}
 static object Confirm(IntPtr h,uint pid){var found=Root(h,pid).FindAll(TreeScope.Descendants,new PropertyCondition(AutomationElement.NameProperty,"确认"));var buttons=new List<AutomationElement>();foreach(AutomationElement e in found)if(e.Current.ControlType==ControlType.Button&&e.Current.IsEnabled&&!e.Current.IsOffscreen)buttons.Add(e);if(buttons.Count!=1)throw new Exception("Cannot safely identify exactly one native confirm button");var button=buttons[0];object pattern;if(button.TryGetCurrentPattern(InvokePattern.Pattern,out pattern)){((InvokePattern)pattern).Invoke();return new {method="UIAutomation.InvokePattern"};}var r=button.Current.BoundingRectangle;if(r.IsEmpty||r.Width<=0||r.Height<=0)throw new Exception("Native confirm button has no accessible rectangle");var surface=Surface(h,pid);var p=new Point{X=(int)Math.Round(r.X+r.Width/2),Y=(int)Math.Round(r.Y+r.Height/2)};if(!ScreenToClient(surface,ref p))throw new Exception("ScreenToClient failed");var xy=new IntPtr((p.Y<<16)|(p.X&65535));Send(surface,0x200,0,xy);Send(surface,0x201,1,xy);Send(surface,0x202,0,xy);return new {method="native-surface-mouse",surface=surface.ToInt64().ToString(),x=p.X,y=p.Y};}
 static object Capture(IntPtr h,string output){var i=Info(h);if(!i.visible)throw new Exception("Refuse to capture a hidden window");bool wasTop=(GetWindowLong(h,-20)&8)!=0;try{if(!SetWindowPos(h,new IntPtr(-1),0,0,0,0,0x53))throw new Exception("Temporary topmost failed");DwmFlush();foreach(var p in new[]{new Point{X=i.x+24,Y=i.y+24},new Point{X=i.x+i.width-24,Y=i.y+24},new Point{X=i.x+24,Y=i.y+i.height-24},new Point{X=i.x+i.width-24,Y=i.y+i.height-24},new Point{X=i.x+i.width/2,Y=i.y+i.height/2}})if(GetAncestor(WindowFromPoint(p),2)!=h)throw new Exception("Another HWND occludes the production window");using(var b=new System.Drawing.Bitmap(i.width,i.height))using(var g=System.Drawing.Graphics.FromImage(b)){g.CopyFromScreen(i.x,i.y,0,0,b.Size);var after=Info(h);if(!after.visible||after.x!=i.x||after.y!=i.y||after.width!=i.width||after.height!=i.height)throw new Exception("Native bounds/visibility changed during capture");b.Save(output,System.Drawing.Imaging.ImageFormat.Png);}return new {window=i,output=output,occlusionChecked=true};}finally{if(!SetWindowPos(h,new IntPtr(wasTop?-1:-2),0,0,0,0,0x13))throw new Exception("Failed to restore original topmost state");}}
 public static int Main(string[] args){Console.OutputEncoding=new UTF8Encoding(false);if(args.Length==1&&args[0]=="--help"){Console.WriteLine("notice-native.exe action pid hwnd output");return 0;}try{if(args.Length!=4)throw new Exception("Expected action pid hwnd output");string action=args[0];uint pid=uint.Parse(args[1]);IntPtr h=new IntPtr(long.Parse(args[2]));var json=new JavaScriptSerializer();SetProcessDPIAware();object result;if(action=="list"){var a=new List<WindowInfo>();EnumWindows((w,p)=>{uint owner;GetWindowThreadProcessId(w,out owner);if(owner==pid)a.Add(Info(w));return true;},IntPtr.Zero);result=a;}else{RequireOwner(h,pid);if(action=="inspect")result=Inspect(h,pid);else if(action=="status")result=Info(h);else if(action=="capture")result=Capture(h,args[3]);else if(action=="close"){Send(h,0x112,0xF060,IntPtr.Zero);result=new {sent="WM_SYSCOMMAND/SC_CLOSE"};}else if(action=="escape"){var s=Surface(h,pid);Send(s,0x100,27,new IntPtr(0x00010001));Send(s,0x101,27,new IntPtr(unchecked((int)0xC0010001)));result=new {sent="native Escape keydown/up",surface=s.ToInt64().ToString()};}else if(action=="confirm")result=Confirm(h,pid);else throw new Exception("Unknown native action");}Console.WriteLine(json.Serialize(result));return 0;}catch(Exception error){Console.Error.WriteLine(error);return 1;}}
}
`)
writeFileSync(nativeCompiler,String.raw`param([string]$Source,[string]$Output)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes,WindowsBase
$references=@('System.dll','System.Core.dll','System.Drawing.dll','System.Web.Extensions.dll',[System.Windows.Automation.AutomationElement].Assembly.Location,[System.Windows.Automation.ControlType].Assembly.Location,[System.Windows.Rect].Assembly.Location)
Add-Type -Path $Source -OutputAssembly $Output -OutputType ConsoleApplication -ReferencedAssemblies $references
`)
const native=(action,output='')=>JSON.parse(command(nativeExe,[action,String(child.pid),hwnd,output]))
function inspection(label){const result=native('inspect');lastInspection=result;report.snapshots.push({label,file:label+'.uia.json'});save(label+'.uia.json',result);return result}
function capture(label){const result=native('capture',path.join(evidence,label+'.png'));report.captures.push({label,...result});save(label+'.capture.json',result)}
async function notice(label){try{return await until(()=>{const r=native('inspect');lastInspection=r;return r.notice&&r},label)}catch(error){if(lastInspection?.limited||!lastInspection?.nodes?.some(n=>n.type==='ControlType.Text'))throw new Limited('Production UI Automation cannot establish modal contents: '+JSON.stringify(lastInspection));throw error}}
try {
 save('report.json',report)
 await check(names[0],async()=>{
  assert.ok(!Object.keys(env).some(k=>k.startsWith('MYGO_AUTOMATION')),'No automation bypass environment')
  command('powershell.exe',['-NoProfile','-NonInteractive','-ExecutionPolicy','Bypass','-File',nativeCompiler,'-Source',nativeSource,'-Output',nativeExe])
  const log=openSync(path.join(evidence,'desktop.log'),'a');child=spawn(app,['-runtime',path.resolve(runtime),'-state',state,'-node',process.execPath,'-project',project],{cwd:root,env,stdio:['ignore',log,log]});closeSync(log)
  const window=await until(()=>{const visible=native('list').filter(w=>w.visible&&!w.childStyle&&w.title);assert.ok(visible.length<=1,'One visible production top-level HWND');return visible[0]},'production main HWND');hwnd=window.hwnd;report.window=window
  assert.ok(!existsSync(marker));capture('00-production-main')
 })
 await check(names[1],async()=>{native('close');await notice('first native close notice');inspection('01-first-notice');capture('01-first-notice');assert.ok(!existsSync(marker));assert.equal(native('status').visible,true)})
 await check(names[2],async()=>{native('escape');await until(()=>{const r=native('inspect');lastInspection=r;return !r.limited&&!r.notice&&r.nodes&&!r.nodes.some(n=>n.name==='正在运行的任务不会中断，可在系统托盘中重新打开窗口')},'Escape dismisses the modal');assert.ok(!existsSync(marker),'Escape never persists acknowledgement');assert.equal(native('status').visible,true);inspection('02-escaped');capture('02-escaped')})
 await check(names[3],async()=>{native('close');await notice('second native close notice');inspection('03-second-notice');capture('03-second-notice');assert.ok(!existsSync(marker))})
 await check(names[4],async()=>{report.confirmAction=native('confirm');await until(()=>existsSync(marker)&&native('status').visible===false,'acknowledged marker and hidden window');assert.equal(child.exitCode,null,'Process stays alive in background');assert.equal(native('status').visible,false);assert.equal(readFileSync(marker).length,0,'Official empty acknowledgement marker');save('04-hidden-alive.json',{pid:child.pid,window:native('status'),marker,alive:child.exitCode===null})})
 report.ok=true;report.status='passed';console.log('PASS production background notice: '+names.length+' checks; '+path.join(evidence,'report.json'))
} catch(error) {
 report.status=error instanceof Limited?'limited':'failed';report.error=error.stack;process.exitCode=error instanceof Limited?2:1
 if(child&&child.exitCode===null&&hwnd!=='0'){try{inspection('failure')}catch(e){report.inspectionError=String(e)}try{capture('failure')}catch(e){report.captureError=String(e)}}
 console.error(error.stack)
} finally {
 if(child&&child.exitCode===null){try{command('taskkill.exe',['/PID',String(child.pid),'/T','/F'])}catch(error){report.cleanupError=String(error);report.ok=false;process.exitCode=1}}
 save('report.json',report)
}
