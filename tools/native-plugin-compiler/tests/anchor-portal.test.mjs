/**
 * Portable anchor/portal compiler gates: node --test tests/anchor-portal.test.mjs.
 * Uses only the existing helpers; no checked-in generated outputs or SDK copy.
 * The final integration test uses DSH_NATIVE_OFFICIAL_SOURCE_ROOT (dsh-full root)
 * or the existing .research/upstream/dsh-full checkout, and explicitly skips if
 * that optional source checkout is absent. Compile it unchanged in its own tree.
 */
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import vm from 'node:vm'
import { makeTempDir, readJson, repoRoot, runCli } from './helpers.mjs'

function temporary(t, label) {
  const dir = makeTempDir(label)
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }))
  return dir
}
function compile(t, source, label) {
  const output = temporary(t, label + '-output')
  const result = runCli(['compile', source, '-o', output])
  assert.equal(result.status, 0, result.stderr)
  return { ir: readJson(path.join(output, 'plugin.ir.json')), coverage: readJson(path.join(output, 'coverage.json')), logic: fs.readFileSync(path.join(output, 'logic.js'), 'utf8') }
}
function fixture(t, label, view, css) {
  const source = temporary(t, label)
  fs.mkdirSync(path.join(source, 'src/client'), { recursive: true })
  fs.writeFileSync(path.join(source, 'package.json'), JSON.stringify({ name: '@mygo-fixture/' + label, type: 'module', dsh: { client: { platform: 'web', inject: [] } } }))
  fs.writeFileSync(path.join(source, 'src/client/index.ts'), "import { View } from './View.tsx'; export function apply(ctx) { ctx.slots.register({name:'settings.general.item',id:'anchor-portal'}, View) }")
  fs.writeFileSync(path.join(source, 'src/client/View.tsx'), view)
  if (css !== undefined) fs.writeFileSync(path.join(source, 'src/client/View.module.css'), css)
  return source
}
function rejected(t, ir, pattern) {
  const file = path.join(temporary(t, 'anchor-invalid'), 'plugin.ir.json')
  fs.writeFileSync(file, JSON.stringify(ir))
  const result = runCli(['validate', file])
  assert.equal(result.status, 1, result.stderr)
  assert.match(result.stderr, pattern)
}
function evaluate(logic, environment = {}) {
  const sandbox = vm.createContext(environment)
  vm.runInContext(logic, sandbox)
  return sandbox.__np
}
function owner(component, props) {
  const state = []
  for (const hook of component.hooks ?? []) if ('init' in hook) state[hook.slot] = structuredClone(hook.init)
  return { props, state: slot => state[slot], setState(slot, value) { return state[slot] = typeof value === 'function' ? value(state[slot]) : value }, hostCall() { throw new Error('owner JSON data must remain local') } }
}
function descendants(ir, root, seen = new Set()) {
  if (seen.has(root)) return []
  seen.add(root)
  const node = ir.nodes[root]
  return [node, ...(node.children ?? []).flatMap(child => descendants(ir, child, seen))]
}

test('anchor: preserves nested AST and ordered fallback declarations, rejects malformed IR', t => {
  const source = fixture(t, 'anchor-ast', "import css from './View.module.css'; export function View(){return <div className={css.popover}>detail</div>}",     '.popover { position:fixed; position-anchor:--warning; bottom:max(12px,calc(anchor(top) + 8px)); right:max(12px,anchor(right)); justify-self:end; position-try-fallbacks:--below,--fit; }\n' +
    '@position-try --below { top:calc(anchor(bottom) + 8px); bottom:12px; align-self:start; }\n' +
    '@position-try --fit { right:12px; justify-self:safe end; }')
  const { ir } = compile(t, source, 'anchor-ast')
  const style = Object.values(ir.styles).find(value => value.positionTryFallbacks)
  assert.equal(style.positionAnchor, '--warning')
  assert.deepEqual(style.position.inset.bottom, { kind:'max', terms:[12, {kind:'calc',op:'add',terms:[{kind:'anchor',side:'top'},8]}] })
  assert.deepEqual(style.positionTryFallbacks.map(rule => rule.name), ['--below', '--fit'])
  assert.deepEqual(style.positionTryFallbacks[0].inset.top, {kind:'calc',op:'add',terms:[{kind:'anchor',side:'bottom'},8]})
  assert.equal(style.positionTryFallbacks[0].alignSelf, 'start')
  assert.equal(style.positionTryFallbacks[1].justifySelf, 'safe end')
  const badSide = structuredClone(ir)
  Object.values(badSide.styles).find(value => value.positionTryFallbacks).position.inset.bottom = {kind:'anchor',side:'middle'}
  rejected(t, badSide, /side.*top.*right.*bottom.*left/)
  style.positionTryFallbacks[0].discard = true
  rejected(t, ir, /unknown fallback field/)
})

test('anchor: owner expressions remain distinct and primitive refs mount and clear', t => {
  const source = fixture(t, 'anchor-owner-ref', "import {useRef,useState} from 'react'; import {Button} from '@deepseek-ai/dsh-client-ui-primitives'; export function View({id}) { const ref=useRef(null); const [label,setLabel]=useState('none'); const anchorName=`--warning-${id}`; return <><Button ref={ref} style={{anchorName}} onClick={()=>{if(ref.current)ref.current.focus();setLabel(ref.current===null?'none':'mounted')}}>{label}</Button><div style={{positionAnchor:anchorName}}>detail</div></> }")
  const { ir, logic } = compile(t, source, 'anchor-owner-ref')
  const np = evaluate(logic)
  const component = Object.values(ir.components)[0]
  const first = owner(component, {id:'first'}), second = owner(component, {id:'second'})
  const trigger = Object.values(ir.nodes).find(node => node.anchorNameExpr)
  const panel = Object.values(ir.nodes).find(node => node.positionAnchorExpr)
  assert.equal(np[trigger.anchorNameExpr](first), '--warning-first')
  assert.equal(np[trigger.anchorNameExpr](second), '--warning-second')
  assert.equal(np[panel.positionAnchorExpr](first), np[trigger.anchorNameExpr](first))
  assert.match(trigger.refCallback, /^h[0-9]+$/)
  let focused = 0
  np[trigger.refCallback](first, {mounted:true,ref:{focus(){focused++}}})
  np[trigger.events.onClick](first, {})
  assert.equal(focused, 1)
  const labelSlot = component.hooks.find(hook => hook.kind === 'state').slot
  assert.equal(first.state(labelSlot), 'mounted')
  np[trigger.refCallback](first, {mounted:false})
  np[trigger.events.onClick](first, {})
  assert.equal(first.state(labelSlot), 'none')
  assert.equal(focused, 1)
  const invalid = structuredClone(ir)
  Object.values(invalid.nodes).find(node => node.anchorNameExpr).anchorNameExpr = 'missing'
  rejected(t, invalid, /anchorNameExpr.*expression id/)
  Object.values(ir.nodes).find(node => node.refCallback).refCallback = 'missing'
  rejected(t, ir, /refCallback.*handler id/)
})

test('portal: document.body remains an explicit overlay node and foreign targets fail', t => {
  const source = fixture(t, 'body-portal', "import {createPortal} from 'react-dom'; export function View(){return createPortal(<div>detail</div>,document.body)}")
  const { ir } = compile(t, source, 'body-portal')
  const portal = Object.values(ir.nodes).find(node => node.kind === 'portal')
  assert.equal(portal.target, 'body')
  assert.equal(portal.children.length, 1)
  assert.equal(ir.nodes[portal.children[0]].tag, 'div')
  portal.target = 'foreign'
  rejected(t, ir, /portal target must be body/)
  const foreign = fixture(t, 'foreign-portal', "import {createPortal} from 'react-dom'; export function View(){return createPortal(<div>detail</div>,document.head)}")
  const result = runCli(['compile', foreign, '-o', temporary(t, 'foreign-output')])
  assert.equal(result.status, 1, result.stderr)
  assert.match(result.stderr, /document.body/)
})

test('official approval: unchanged sources retain warning hooks and real answer lifecycle', async t => {
  const official = path.resolve(process.env.DSH_NATIVE_OFFICIAL_SOURCE_ROOT ?? path.join(repoRoot, '.research/upstream/dsh-full'))
  const source = path.join(official, 'packages/client/ui-approval')
  if (!fs.existsSync(path.join(source, 'src/client/index.ts'))) {
    t.skip('optional official source checkout absent; set DSH_NATIVE_OFFICIAL_SOURCE_ROOT to run this integration gate')
    return
  }
  const inputs = ['src/client/index.ts','src/client/ApprovalCard.tsx','src/client/ApprovalPanel.module.css','src/client/ApprovalWarning.tsx','src/client/ApprovalPanel.tsx','src/client/contract/slots.ts','src/client/locales.ts',
    '../ui-primitives/src/index.ts','../ui-primitives/src/useDismissOnOutsidePointer.ts','../ui-primitives/src/pointer-grace.ts','../ui-primitives/src/keyboard-composition.ts','../ui-primitives/src/useModalLayer.ts']
  const before = new Map(inputs.map(file => [file, fs.readFileSync(path.resolve(source, file))]))
  const { ir, logic, coverage } = compile(t, source, 'original-approval')
  for (const [file, bytes] of before) assert.ok(bytes.equals(fs.readFileSync(path.resolve(source, file))), 'original source changed: ' + file)
  for (const file of inputs) assert.ok(coverage.compiled.modulesRead.includes(file), 'original input bypassed: ' + file)
  const popover = Object.values(ir.styles).find(style => style.positionTryFallbacks)
  assert.equal(popover.positionTryFallbacks.length, 5)
  const timers = new Map(); let nextTimer = 0
  const np = evaluate(logic, {AbortController,setTimeout:fn=>{const id=++nextTimer;timers.set(id,fn);return id},clearTimeout:id=>timers.delete(id)})
  const component = Object.values(ir.components).find(value => descendants(ir, value.render).some(node => node.anchorNameExpr))
  assert.ok(component, 'original Warning component must be present')
  const warning = owner(component, {warning:{label:'Warning',detail:'First paragraph\n\nSecond paragraph'}})
  let root = ir.nodes[component.render]
  while (root.kind === 'conditional' && root.children.length === 1 && np[root.expr](warning)) root = ir.nodes[root.children[0]]
  const nodes = descendants(ir, component.render)
  const trigger = nodes.find(node => node.ref === 'Button' && node.anchorNameExpr)
  np[trigger.events.onClick](warning, {currentTarget:{matches:()=>false},detail:1})
  const openSlot = component.hooks.find(hook => hook.kind === 'state' && hook.init === false).slot
  assert.equal(warning.state(openSlot), true)
  const paragraphs = nodes.find(node => node.kind === 'list')
  assert.deepEqual(Array.from(np[paragraphs.expr](warning)), ['First paragraph','Second paragraph'])
  np[trigger.events.onPointerLeave](warning, {})
  assert.equal(timers.size, 1)
  for (const fn of timers.values()) fn()
  assert.equal(warning.state(openSlot), false)
  let listener, pending, removed = 0, registered = 0
  np.apply({locale:{bind:()=>key=>key},effect:fn=>fn(),inject:(_names,fn)=>fn({effect:fn=>fn(),shortcuts:{registerFixed:()=>()=>{}}}),uiSession:{registerPendingInteraction:()=>value=>{pending=value;return()=>{removed++}}},sessions:{scopeOf:()=> 'session-a'},remote:{$on:(_name,fn)=>{listener=fn;return()=>{}}},slots:{register:()=>{registered++;return()=>{}},registerFactory:()=>()=>{}}})
  assert.equal(registered, 1)
  assert.equal(typeof listener, 'function')
  const result = listener.call({}, {toolName:'shell',reason:'read config'}, ()=>Promise.resolve('delegated'))
  assert.ok(pending, 'original controller must publish PendingApproval')
  assert.equal(np[ir.slots[0].select]({pendingInteraction:pending}), pending, 'controller and selector must share class identity')
  await pending.answer('allowed-once')
  assert.equal(await result, 'allowed-once')
  assert.equal(removed, 1)
})
