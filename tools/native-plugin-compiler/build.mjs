/** Bundle the compiler into the single-file CLI the Go side invokes. */
import { build } from 'esbuild'
import fs from 'node:fs'
import path from 'node:path'

const root = import.meta.dirname
await build({
  entryPoints: [path.join(root, 'src', 'cli.ts')],
  outfile: path.join(root, 'dist', 'cli.js'),
  bundle: true,
  platform: 'node',
  format: 'cjs',
  target: 'node18',
  // @swc/core ships a native binding; keep it resolvable from dist/ instead of inlining it.
  external: ['@swc/core'],
  charset: 'utf8',
  legalComments: 'none',
  loader: { '.json': 'json' },
  logLevel: 'info',
})
// package.json says `"type": "module"`; the bundle is CommonJS because postcss is CJS.
fs.writeFileSync(path.join(root, 'dist', 'package.json'), `${JSON.stringify({ type: 'commonjs' }, null, 2)}\n`, 'utf8')
console.log('built dist/cli.js')
