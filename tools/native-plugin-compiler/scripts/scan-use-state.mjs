// Recon: compile every client package whose TSX uses useState and report the first diagnostic.
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'

const repo = path.resolve(import.meta.dirname, '..', '..', '..')
const root = path.join(repo, '.research/upstream/dsh-full/packages/client')
const cli = path.join(repo, 'tools/native-plugin-compiler/dist/cli.js')
const outRoot = path.join(repo, '.research/tmp/us')

const hasUseState = (dir) => {
  const walk = (d) => {
    for (const entry of fs.readdirSync(d, { withFileTypes: true })) {
      const p = path.join(d, entry.name)
      if (entry.isDirectory()) {
        if (entry.name === 'node_modules' || entry.name === 'lib') continue
        if (walk(p)) return true
      } else if (entry.name.endsWith('.tsx') && fs.readFileSync(p, 'utf8').includes('useState')) return true
    }
    return false
  }
  return fs.existsSync(dir) ? walk(dir) : false
}

for (const name of fs.readdirSync(root).sort()) {
  const dir = path.join(root, name)
  if (!fs.statSync(dir).isDirectory() || !hasUseState(path.join(dir, 'src'))) continue
  try {
    execFileSync(process.execPath, [cli, 'compile', dir, '-o', path.join(outRoot, name)], { stdio: 'pipe' })
    console.log(`OK  ${name}`)
  } catch (error) {
    const stderr = String(error.stderr ?? '')
    const line = stderr.split(/\r?\n/).find((l) => l.includes('error:')) ?? stderr.split(/\r?\n/)[0] ?? ''
    console.log(`ERR ${name} :: ${line.replace(/^.*?error:\s*/, '').replace(/\s+/g, ' ').slice(0, 180)}`)
  }
}
