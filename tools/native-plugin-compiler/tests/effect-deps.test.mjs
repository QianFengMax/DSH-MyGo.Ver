/** Compiler dependency values and owner-local callback identity; no generated golden. */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import vm from 'node:vm'
import { makeTempDir, readJson, repoRoot, runCli } from './helpers.mjs'
function consumer(t) {
  const dir=makeTempDir('effect-deps');t.after(()=>fs.rmSync(dir,{recursive:true,force:true}))
  const source=path.join(dir,'source'),out=path.join(dir,'out');fs.mkdirSync(path.join(source,'src/client'),{recursive:true})
  fs.writeFileSync(path.join(source,'package.json'),JSON.stringify({name:'@mygo-fixture/effect-deps',type:'module',dsh:{client:{platform:'web',inject:[]}}}))
  fs.writeFileSync(path.join(source,'src/client/index.ts'),"import {View} from './View.tsx';export function apply(ctx){ctx.slots.register({name:'settings.general.item',id:'effects'},View)}")
  fs.writeFileSync(path.join(source,'src/client/View.tsx'),`import {useState,useCallback,useEffect} from 'react';
export function View(props){
 const [open,setOpen]=useState(false);
 const stable=useCallback(()=>props.record('stable'),[]);
 const changing=useCallback(()=>props.record('changing'),[props.version]);
 useEffect(()=>{props.record('each');return()=>props.record('each-clean')});
 useEffect(()=>{props.record('mount');return()=>props.record('unmount')},[]);
 useEffect(()=>{props.record('dep');return()=>props.record('dep-clean')},[open,stable,setOpen,changing]);
 return <button onClick={()=>setOpen(!open)} onFocus={stable} onBlur={changing}>Toggle</button>
}`)
  const result=runCli(['compile',source,'-o',out]);assert.equal(result.status,0,result.stderr)
  return{dir,out,ir:readJson(path.join(out,'plugin.ir.json')),logic:fs.readFileSync(path.join(out,'logic.js'),'utf8')}
}
function runtime(ir,logic){
 const sandbox=vm.createContext({});vm.runInContext(logic,sandbox)
 const component=Object.values(ir.components)[0],state=[],records=[]
 for(const hook of component.hooks)if('init'in hook)state[hook.slot]=structuredClone(hook.init)
 const makeCtx=version=>({props:{version},state:slot=>state[slot],setState:(slot,value)=>state[slot]=typeof value==='function'?value(state[slot]):value,hostCall:(_method,args)=>records.push((typeof args==='string'?JSON.parse(args):args)[0])})
 const render=ctx=>{let node=ir.nodes[component.render];while(node.kind==='conditional'&&node.children.length===1&&sandbox.__np[node.expr](ctx))node=ir.nodes[node.children[0]]}
 return {np:sandbox.__np,component,state,records,makeCtx,render}
}
test('effect deps: omitted differs from empty, callback and setter identities stay stable',t=>{
 const{dir,ir,logic}=consumer(t),rt=runtime(ir,logic),effects=rt.component.hooks.filter(h=>h.kind==='effect')
 assert.equal(effects.length,3)
 for(const effect of effects)assert.match(effect.depsExpr,/^e[0-9]+$/)
 let ctx=rt.makeCtx(1);rt.render(ctx)
 assert.equal(rt.np[effects[0].depsExpr](ctx),undefined)
 assert.deepEqual(Array.from(rt.np[effects[1].depsExpr](ctx)),[])
 const first=Array.from(rt.np[effects[2].depsExpr](ctx));assert.equal(first[0],false)
 for(const fn of first.slice(1))assert.equal(typeof fn,'function')
 ctx=rt.makeCtx(1);rt.render(ctx)
 const unchanged=Array.from(rt.np[effects[2].depsExpr](ctx));assert.ok(first.every((value,index)=>Object.is(value,unchanged[index])))
 ctx=rt.makeCtx(2);rt.render(ctx)
 const changed=Array.from(rt.np[effects[2].depsExpr](ctx));assert.equal(changed[1],first[1]);assert.equal(changed[2],first[2]);assert.notEqual(changed[3],first[3])
 ctx=rt.makeCtx(NaN);rt.render(ctx);const nan=Array.from(rt.np[effects[2].depsExpr](ctx));
 ctx=rt.makeCtx(NaN);rt.render(ctx);assert.equal(rt.np[effects[2].depsExpr](ctx)[3],nan[3]);
 ctx=rt.makeCtx(0);rt.render(ctx);const positiveZero=rt.np[effects[2].depsExpr](ctx)[3];
 ctx=rt.makeCtx(-0);rt.render(ctx);assert.notEqual(rt.np[effects[2].depsExpr](ctx)[3],positiveZero);
 const invalid=structuredClone(ir);Object.values(invalid.components)[0].hooks.find(h=>h.kind==='effect').depsExpr='h0'
 const file=path.join(dir,'invalid.json');fs.writeFileSync(file,JSON.stringify(invalid))
 const result=runCli(['validate',file]);assert.equal(result.status,1);assert.match(result.stderr,/depsExpr.*expression id/)
})
test('effect deps: compiled cleanup runs before changed dependencies and once on unmount',t=>{
 const{ir,logic}=consumer(t),rt=runtime(ir,logic),effects=rt.component.hooks.filter(h=>h.kind==='effect'),running=new Map()
 const commit=version=>{const ctx=rt.makeCtx(version);rt.render(ctx);for(const hook of effects){
  const deps=rt.np[hook.depsExpr](ctx),old=running.get(hook.slot)
  if(old&&deps!==undefined&&old.deps!==undefined&&deps.length===old.deps.length&&deps.every((value,index)=>Object.is(value,old.deps[index])))continue
  if(old?.cleanup)old.cleanup()
  const cleanup=rt.np[hook.run](ctx);running.set(hook.slot,{deps,cleanup})
 }}
 commit(1);assert.deepEqual(rt.records,['each','mount','dep'])
 commit(1);assert.deepEqual(rt.records.slice(3),['each-clean','each'])
 commit(2);assert.deepEqual(rt.records.slice(5),['each-clean','each','dep-clean','dep'])
 for(const {cleanup}of running.values())if(cleanup)cleanup()
 assert.deepEqual(rt.records.slice(9),['each-clean','unmount','dep-clean'])
})

function events(){
 const listeners=new Map()
 return{addEventListener:(name,fn,capture=false)=>{const key=name+':'+!!capture;if(!listeners.has(key))listeners.set(key,new Set());listeners.get(key).add(fn)},removeEventListener:(name,fn,capture=false)=>listeners.get(name+':'+!!capture)?.delete(fn),emit:(name,event)=>{for(const [key,fns]of listeners)if(key.startsWith(name+':'))for(const fn of [...fns])fn(event)},count:()=>[...listeners.values()].reduce((total,set)=>total+set.size,0)}
}
test('effect deps: original Warning listeners follow open state and stable grace survives a commit',t=>{
 const source=path.join(path.resolve(process.env.DSH_NATIVE_OFFICIAL_SOURCE_ROOT??path.join(repoRoot,'.research/upstream/dsh-full')),'packages/client/ui-approval')
 if(!fs.existsSync(path.join(source,'src/client/index.ts'))){t.skip('optional original source absent; set DSH_NATIVE_OFFICIAL_SOURCE_ROOT');return}
 const out=makeTempDir('original-effect-deps');t.after(()=>fs.rmSync(out,{recursive:true,force:true}))
 const compiled=runCli(['compile',source,'-o',out]);assert.equal(compiled.status,0,compiled.stderr)
 const ir=readJson(path.join(out,'plugin.ir.json')),logic=fs.readFileSync(path.join(out,'logic.js'),'utf8')
 const doc=events(),win=events(),timers=new Map();let timerId=0
 Object.assign(doc,{defaultView:win,activeElement:null,visibilityState:'visible'})
 Object.assign(win,{document:doc,matchMedia:()=>({matches:true})})
 const sandbox=vm.createContext({document:doc,window:win,Node:class {},setTimeout:fn=>{const id=++timerId;timers.set(id,fn);return id},clearTimeout:id=>timers.delete(id)})
 vm.runInContext(logic,sandbox);const np=sandbox.__np
 const nodes=id=>{const node=ir.nodes[id];return[node,...(node.children??[]).flatMap(nodes)]}
 const component=Object.values(ir.components).find(comp=>nodes(comp.render).some(node=>node.anchorNameExpr))
 const trigger=nodes(component.render).find(node=>node.ref==='Button'&&node.anchorNameExpr)
 const effects=component.hooks.filter(hook=>hook.kind==='effect'),openSlot=component.hooks.find(hook=>hook.kind==='state').slot
 const instance=()=>{
  const state=[],running=new Map();for(const hook of component.hooks)if('init'in hook)state[hook.slot]=structuredClone(hook.init)
  const ctx=()=>({props:{warning:{label:'Warning',detail:'Paragraph'}},state:slot=>state[slot],setState:(slot,value)=>state[slot]=typeof value==='function'?value(state[slot]):value})
  return {state,ctx,commit(){const owner=ctx();let node=ir.nodes[component.render];while(node.kind==='conditional'&&node.children.length===1&&np[node.expr](owner))node=ir.nodes[node.children[0]];for(const hook of effects){
   const deps=np[hook.depsExpr](owner),old=running.get(hook.slot)
   if(old&&deps!==undefined&&old.deps!==undefined&&deps.length===old.deps.length&&deps.every((value,index)=>Object.is(value,old.deps[index])))continue
   if(old?.cleanup)old.cleanup()
   running.set(hook.slot,{deps,cleanup:np[hook.run](owner)})
  }},unmount(){for(const {cleanup}of running.values())if(cleanup)cleanup();running.clear()}}
 }
 let view=instance();view.commit();assert.equal(doc.count()+win.count(),0)
 np[trigger.events.onClick](view.ctx(),{currentTarget:{matches:()=>false},detail:1});view.commit()
 assert.equal(view.state[openSlot],true);const opened=doc.count()+win.count();assert.ok(opened>0)
 np[trigger.events.onPointerLeave](view.ctx(),{pointerType:'mouse'});assert.equal(timers.size,1)
 view.commit();assert.equal(doc.count()+win.count(),opened);assert.equal(timers.size,1,'stable cleanup dependency must not cancel armed grace')
 const pending=[...timers.values()];timers.clear();for(const fn of pending)fn();view.commit()
 assert.equal(view.state[openSlot],false);assert.equal(doc.count()+win.count(),0)
 view.unmount();assert.equal(timers.size,0)
 view=instance();view.commit();np[trigger.events.onClick](view.ctx(),{currentTarget:{matches:()=>false},detail:1});view.commit()
 assert.equal(doc.count()+win.count(),opened,'remount must not duplicate listeners')
 doc.emit('keydown',{key:'Escape',preventDefault(){},stopPropagation(){}});view.commit()
 assert.equal(view.state[openSlot],false);assert.equal(doc.count()+win.count(),0)
 view.unmount();assert.equal(doc.count()+win.count(),0)
})
