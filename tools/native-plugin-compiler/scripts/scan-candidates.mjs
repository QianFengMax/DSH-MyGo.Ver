// Throwaway reconnaissance: which official client plugin packages use only the
// CSS properties and React hooks that the native compiler v0 supports?
import fs from 'node:fs'
import path from 'node:path'
import postcss from 'postcss'

const root = process.argv[2]
if (!root) throw new Error('usage: node scan-candidates.mjs <packages/client>')

const SUPPORTED = new Set([
  'display', 'flex-direction', 'align-items', 'justify-content', 'gap', 'row-gap', 'column-gap',
  'padding', 'padding-top', 'padding-right', 'padding-bottom', 'padding-left',
  'padding-block', 'padding-inline', 'padding-block-start', 'padding-block-end', 'padding-inline-start', 'padding-inline-end',
  'margin', 'margin-top', 'margin-right', 'margin-bottom', 'margin-left',
  'margin-block', 'margin-inline', 'margin-block-start', 'margin-block-end', 'margin-inline-start', 'margin-inline-end',
  'width', 'height', 'min-width', 'min-height', 'max-width', 'max-height',
  'flex', 'flex-grow', 'flex-shrink', 'flex-basis',
  'border', 'border-width', 'border-color', 'border-style', 'border-radius',
  'border-top', 'border-right', 'border-bottom', 'border-left',
  'border-top-width', 'border-right-width', 'border-bottom-width', 'border-left-width',
  'border-top-color', 'border-right-color', 'border-bottom-color', 'border-left-color',
  'background', 'background-color', 'color', 'font-size', 'font-weight', 'line-height',
  'opacity', 'overflow', 'cursor', 'text-align', 'white-space', 'text-overflow',
  'box-sizing', 'position', 'top', 'right', 'bottom', 'left', 'inset', 'flex-wrap',
  'align-self', 'justify-self', 'overflow-wrap', 'word-break', 'font-family', 'letter-spacing',
  'pointer-events', 'text-transform', 'visibility', 'vertical-align', 'user-select',
])

const UNSUPPORTED_HOOKS = ['useId', 'useLayoutEffect', 'useReducer', 'useSyncExternalStore', 'useDeferredValue', 'useTransition', 'useImperativeHandle', 'useDebugValue', 'useInsertionEffect']

const rows = []
for (const name of fs.readdirSync(root)) {
  const dir = path.join(root, name)
  const src = path.join(dir, 'src')
  if (!fs.existsSync(src)) continue
  const files = []
  const walk = (d) => {
    for (const e of fs.readdirSync(d, { withFileTypes: true })) {
      const p = path.join(d, e.name)
      if (e.isDirectory()) walk(p)
      else files.push(p)
    }
  }
  walk(src)

  const cssBad = new Set()
  let cssOk = true
  for (const file of files.filter(f => f.endsWith('.css'))) {
    let root_
    try { root_ = postcss.parse(fs.readFileSync(file, 'utf8')) } catch { cssOk = false; continue }
    root_.walkDecls((decl) => {
      const prop = decl.prop.toLowerCase()
      if (prop.startsWith('--') || !SUPPORTED.has(prop)) { cssBad.add(prop); cssOk = false }
    })
    root_.walkAtRules((at) => {
      if (!at.name.toLowerCase().startsWith('media')) { cssBad.add('@' + at.name); cssOk = false }
    })
    root_.walkRules((rule) => {
      if (/[~+]|:not\(|:active|:first-child|:last-child|:nth-|::/.test(rule.selector)) { cssBad.add(rule.selector.slice(0, 40)); cssOk = false }
    })
  }
  const hooksBad = new Set()
  let hooksOk = true
  for (const file of files.filter(f => f.endsWith('.tsx'))) {
    const code = fs.readFileSync(file, 'utf8')
    for (const h of UNSUPPORTED_HOOKS) if (code.includes(h)) { hooksBad.add(h); hooksOk = false }
    if (/<svg\b/.test(code)) hooksBad.add('<svg>')
    if (/ReactNode|children/.test(code)) hooksBad.add('children')
  }
  const tsx = files.filter(f => f.endsWith('.tsx'))
  rows.push({
    pkg: name,
    tsx: tsx.length,
    bytes: tsx.reduce((n, f) => n + fs.statSync(f).size, 0),
    cssOk,
    hooksOk,
    cssBad: [...cssBad].slice(0, 6).join(' '),
    hooksBad: [...hooksBad].slice(0, 6).join(' '),
  })
}

rows.sort((a, b) => a.bytes - b.bytes)
for (const r of rows) {
  console.log(`${r.pkg.padEnd(32)} tsx=${r.tsx} bytes=${String(r.bytes).padStart(6)} css=${r.cssOk ? 'OK ' : 'BAD'} hooks=${r.hooksOk ? 'OK ' : 'BAD'} ${r.cssOk ? '' : '| css: ' + r.cssBad} ${r.hooksOk ? '' : '| hooks: ' + r.hooksBad}`)
}
