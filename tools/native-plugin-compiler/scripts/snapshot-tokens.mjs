/**
 * Build-time snapshot of the official design tokens.
 *
 * The web shell's tokens live across `ui-theme/src/styles/*.css`: `base.css`
 * declares the static radius / font families, `design-platform.css` declares
 * the `--dsw-*` palette twice — `body` (light) and `body[data-ds-dark-theme]`
 * (dark). The compiler never reads the web runtime, so it snapshots both maps
 * and resolves `var()` / `calc()` / `color-mix()` at compile time.
 *
 * usage: node scripts/snapshot-tokens.mjs <stylesDir> [design-platform.css] [out.json]
 */
import fs from 'node:fs';
import path from 'node:path';
import postcss from 'postcss';

const args = process.argv.slice(2);
const stylesDir = args[0];
if (!stylesDir) {
  console.error('usage: node scripts/snapshot-tokens.mjs <ui-theme/src/styles> [design-platform.css] [out.json]');
  process.exit(2);
}
const designCss = args[1] ?? path.join(stylesDir, 'design-platform.css');
const out = args[2] ?? path.join(import.meta.dirname, '..', 'src', 'tokens.snapshot.json');

const light = {};
const dark = {};
const platformOverrides = new Set();
const sources = [];

/** Tokens from `design-platform.css` split by theme selector; other sheets are theme-neutral. */
for (const file of fs.readdirSync(stylesDir).filter((name) => name.endsWith('.css')).sort()) {
  const full = path.join(stylesDir, file);
  const root = postcss.parse(fs.readFileSync(full, 'utf8'));
  sources.push(file);
  for (const rule of root.nodes) {
    if (rule.type !== 'rule') continue;
    const selector = rule.selector.replace(/\s+/g, ' ').trim();
    const themed = selector.includes('data-ds-dark-theme');
    const platformOnly = selector.startsWith('html[');
    if (platformOnly) {
      platformOverrides.add(selector);
      continue;
    }
    const target = themed ? dark : light;
    rule.walkDecls((decl) => {
      if (!decl.prop.startsWith('--')) return;
      target[decl.prop] = decl.value.trim();
      if (!themed) {
        // Light declares the default; a dark block later overrides it.
        if (dark[decl.prop] === undefined) dark[decl.prop] = decl.value.trim();
      }
    });
  }
}

const snapshot = {
  sources,
  designSource: path.relative(process.cwd(), designCss).replace(/\\/g, '/'),
  themes: { light, dark },
  platformOverrides: [...platformOverrides],
};
fs.mkdirSync(path.dirname(out), { recursive: true });
fs.writeFileSync(out, `${JSON.stringify(snapshot, null, 2)}\n`, 'utf8');
console.log(`wrote ${path.relative(process.cwd(), out)}: light=${Object.keys(light).length} dark=${Object.keys(dark).length} sources=${sources.length} platformOverrides=${platformOverrides.size}`);
