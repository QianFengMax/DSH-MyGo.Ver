// Recon: which packages register a component whose source uses useState?
import fs from 'node:fs'
import path from 'node:path'

const repo = path.resolve(import.meta.dirname, '..', '..', '..')
const root = path.join(repo, '.research/upstream/dsh-full/packages/client')

const walk = (dir, filter, out = []) => {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      if (entry.name === 'node_modules') continue
      walk(p, filter, out)
    } else if (filter(entry.name)) out.push(p)
  }
  return out
}

const rows = []
for (const name of fs.readdirSync(root).sort()) {
  const dir = path.join(root, name)
  if (!fs.statSync(dir).isDirectory()) continue
  const src = path.join(dir, 'src')
  if (!fs.existsSync(src)) continue
  const entry = path.join(src, 'client', 'index.ts')
  if (!fs.existsSync(entry)) continue
  const files = walk(src, (n) => n.endsWith('.tsx') || n.endsWith('.ts'))
  const sources = new Map(files.map((f) => [f, fs.readFileSync(f, 'utf8')]))
  // Slot registration component identifiers across the whole package.
  const componentNames = new Set()
  for (const text of sources.values()) {
    for (const match of text.matchAll(/\.register\(\s*\{[\s\S]*?\}\s*,\s*([A-Z][A-Za-z0-9_]*)\s*\)/g)) componentNames.add(match[1])
  }
  if (componentNames.size === 0) continue
  const withState = new Map()
  for (const component of componentNames) {
    for (const [file, text] of sources) {
      const declaration = new RegExp(`(?:export\\s+)?(?:function|const)\\s+${component}\\b`)
      if (!declaration.test(text)) continue
      if (text.includes('useState')) withState.set(component, file)
      break
    }
  }
  if (withState.size === 0) continue
  const totalTsx = files.filter((f) => f.endsWith('.tsx')).reduce((sum, f) => sum + fs.statSync(f).size, 0)
  const totalCss = files.filter((f) => f.endsWith('.css')).reduce((sum, f) => sum + fs.statSync(f).size, 0)
  rows.push({ name, components: [...componentNames], withState: [...withState.keys()], totalTsx, totalCss })
}

rows.sort((a, b) => a.totalTsx + a.totalCss - (b.totalTsx + b.totalCss))
for (const row of rows) console.log(`${row.name.padEnd(30)} tsx=${row.totalTsx} css=${row.totalCss} useStateIn=${row.withState.join(',')} (registered: ${row.components.join(',')})`)
