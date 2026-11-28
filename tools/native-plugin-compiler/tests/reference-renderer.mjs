/**
 * Reference renderer for IR v0.
 *
 * Proves that `plugin.ir.json` + `logic.js` are self-consistent and that the
 * generated ES5 logic module runs: it loads the logic into a `vm` context the
 * way goja would, resolves every expression id through `__np`, and renders the
 * node tree to plain objects. It is a test oracle, not the runtime.
 */
import fs from 'node:fs'
import path from 'node:path'
import vm from 'node:vm'

export function loadPlugin(expectedDir) {
  const ir = JSON.parse(fs.readFileSync(path.join(expectedDir, 'plugin.ir.json'), 'utf8'))
  const logic = fs.readFileSync(path.join(expectedDir, 'logic.js'), 'utf8')
  const sandbox = {
    JSON, Math, Object, Array, String, Number, Boolean, Date, RegExp, Error,
    parseInt, parseFloat, isNaN, isFinite, encodeURIComponent, decodeURIComponent,
    console: { log() {}, warn() {}, error() {} },
  }
  sandbox.globalThis = sandbox
  vm.createContext(sandbox)
  vm.runInContext(logic, sandbox, { filename: 'logic.js' })
  if (typeof sandbox.__np !== 'object' || sandbox.__np === null) throw new Error('logic.js did not define __np')
  return { ir, np: sandbox.__np }
}

function call(np, id, ctx) {
  const fn = np[id]
  if (typeof fn !== 'function') throw new Error(`logic.js has no function '${id}'`)
  return fn(ctx)
}

/**
 * Create a render context. `state` is the hook-slot array of the component
 * being rendered; expressions read it through `ctx.state(slot)`.
 */
export function createCtx({ np, props = {}, state = [], hooks = [], locals = new Map(), item, index, log = [] }) {
  const ctx = {
    props,
    item,
    index,
    log: (message) => log.push(message),
    _logQueue: log,
    state: (slot) => state[slot],
    setState: (slot, value) => { state[slot] = typeof value === 'function' ? value(state[slot]) : value },
    local: (slot, value) => {
      if (value !== undefined) locals.set(slot, value)
      return locals.get(slot)
    },
    setLocal: (slot, value) => { locals.set(slot, value) },
    setStyle: () => {},
    t: (text) => `t:${text}`,
    openURL: () => {},
    readClipboard: () => '',
    writeClipboard: () => {},
    hostCall: (method, payload) => {
      log.push(`hostCall:${method}:${payload}`)
      return 'null'
    },
    now: () => 0,
    onCleanup: () => {},
    _np: np,
  }
  for (const hook of hooks) {
    if (hook.kind === 'local') {
      if (!locals.has(hook.slot)) locals.set(hook.slot, structuredClone(hook.init))
    } else if (['state', 'ref', 'memo'].includes(hook.kind) && !(hook.slot in state)) {
      state[hook.slot] = hook.initExpr === undefined ? structuredClone(hook.init) : call(np, hook.initExpr, ctx)
    }
  }
  return ctx
}

function resolveProps(ir, np, ctx, props = {}, spreads = []) {
  const resolved = {}
  for (const [key, value] of Object.entries(props)) {
    if (value !== null && typeof value === 'object' && typeof value.expr === 'string') {
      resolved[key] = call(np, value.expr, ctx)
      continue
    }
    // A JSX prop value: the runtime materialises the referenced node.
    resolved[key] = value !== null && typeof value === 'object' && typeof value.node === 'string'
      ? render(ir, np, ctx, value.node)
      : value
  }
  for (const id of spreads) {
    const extra = call(np, id, ctx)
    if (extra === null || typeof extra !== 'object' || Array.isArray(extra)) {
      throw new Error(`spread '${id}' did not evaluate to an object`)
    }
    Object.assign(resolved, extra)
  }
  return resolved
}

/** Render one node id into a plain tree (elements/components/text/鈥?. */
export function render(ir, np, ctx, nodeId) {
  const node = ir.nodes[nodeId]
  if (node === undefined) throw new Error(`unknown node '${nodeId}'`)
  switch (node.kind) {
    case 'text': {
      const value = node.expr === undefined ? node.value : call(np, node.expr, ctx)
      return { kind: 'text', value: value === null || value === undefined ? '' : String(value) }
    }
    case 'element':
      return {
        kind: 'element',
        tag: node.tag,
        style: node.style === undefined ? undefined : ir.styles[node.style],
        props: resolveProps(ir, np, ctx, node.props),
        events: node.events,
        children: (node.children ?? []).map((child) => render(ir, np, ctx, child)),
      }
    case 'component': {
      const props = resolveProps(ir, np, ctx, node.props, node.spreads)
      const component = ir.components[node.ref]
      if (component === undefined) {
        return {
          kind: 'primitive',
          ref: node.ref,
          props,
          events: node.events,
          children: (node.children ?? []).map((child) => render(ir, np, ctx, child)),
        }
      }
      // State slots start from the IR initial value; a deferred `initExpr` is
      // evaluated once with the component's props (the runtime contract).
      const childCtx = createCtx({ np, props, hooks: component.hooks, log: ctx._logQueue ?? [] })
      return {
        kind: 'component',
        ref: node.ref,
        props,
        children: [render(ir, np, childCtx, component.render)],
      }
    }
    case 'conditional': {
      const showThen = Boolean(call(np, node.expr, ctx))
      const target = showThen ? node.children[0] : node.children[1]
      return target === undefined
        ? { kind: 'text', value: '' }
        : render(ir, np, ctx, target)
    }
    case 'list': {
      const items = call(np, node.expr, ctx)
      if (!Array.isArray(items)) throw new Error(`list '${node.expr}' did not evaluate to an array`)
      return {
        kind: 'list',
        children: items.map((item, index) => {
          const itemCtx = Object.create(ctx)
          itemCtx.item = item
          itemCtx.index = index
          return render(ir, np, itemCtx, node.children[0])
        }),
      }
    }
    case 'svgUse':
      return { kind: 'svgUse', icon: node.icon, style: node.style === undefined ? undefined : ir.styles[node.style], props: resolveProps(ir, np, ctx, node.props) }
    case 'slot':
      return { kind: 'slot', name: node.name, props: resolveProps(ir, np, ctx, node.props, node.spreads) }
    case 'fragment':
      return { kind: 'fragment', children: node.children.map((child) => render(ir, np, ctx, child)) }
    default:
      throw new Error(`unsupported node kind '${node.kind}' in the reference renderer`)
  }
}

/** Run one handler id the way the runtime would (ctx + event record). */
export function runHandler(np, ctx, id, event = {}) {
  const fn = np[id]
  if (typeof fn !== 'function') throw new Error(`logic.js has no handler '${id}'`)
  return fn(ctx, event)
}

/** Collect every text value in a rendered tree (for assertions). */
export function texts(tree, result = []) {
  if (tree === undefined || tree === null) return result
  if (Array.isArray(tree)) {
    for (const item of tree) texts(item, result)
    return result
  }
  if (tree.kind === 'text') result.push(tree.value)
  for (const child of tree.children ?? []) texts(child, result)
  return result
}

