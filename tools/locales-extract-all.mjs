// Generate the non-English UI dictionaries from the official client bundles.
// Usage: node --expose-internals tools/locales-extract-all.mjs [--check]
// Source: .research/upstream/dsh-full/packages/client/*/lib/client.js.
// Output: internal/ui/locale/languages_generated.go (ja/es/fr/de/ru/pt + package-scoped maps).
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
let acorn;
try { acorn = require('acorn'); } catch { acorn = require('internal/deps/acorn/acorn/dist/acorn'); }

const here = dirname(fileURLToPath(import.meta.url));
const repo = resolve(here, '..');
const source = join(repo, '.research', 'upstream', 'dsh-full', 'packages', 'client');
const target = join(repo, 'internal', 'ui', 'locale', 'languages_generated.go');
const check = process.argv.includes('--check');
assert(existsSync(source), 'Missing the official client source tree: ' + source);

const LANGS = ['ja', 'es', 'fr', 'de', 'ru', 'pt'];
const CAP = { ja: 'Ja', es: 'Es', fr: 'Fr', de: 'De', ru: 'Ru', pt: 'Pt' };
const sorted = (items) => [...items].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
const goString = (text) => {
  assert(text.isWellFormed(), 'Locale dictionary contains an unpaired surrogate');
  return JSON.stringify(text).replace(/\u007f/g, '\\x7f');
};
const literal = (node) => {
  if (node?.type === 'Literal' && typeof node.value === 'string') return node.value;
  if (node?.type === 'TemplateLiteral' && node.expressions.length === 0) {
    return node.quasis.map((quasi) => quasi.value.cooked ?? quasi.value.raw).join('');
  }
  return undefined;
};
const propertyKey = (prop) => {
  if (prop.computed) return undefined;
  if (prop.key?.type === 'Identifier') return prop.key.name;
  return literal(prop.key);
};

// Language declarations are either the bare language name or a package-prefixed
// name ending in its capitalized form, such as guideZh or accessJa. A name such
// as keyNames or prompt is not a dictionary.
function languageOf(name) {
  const bare = name.match(/^(zh|en|ja|es|fr|de|ru|pt)(\$(\d+))?$/);
  if (bare) return { prefix: '', lang: bare[1], suffix: bare[3] ?? '' };
  for (const [lang, cap] of [['zh', 'Zh'], ['en', 'En']].concat(Object.entries(CAP))) {
    const match = name.match(new RegExp('^(.*?)' + cap + '(\\$(\\d+))?$'));
    if (match) return { prefix: match[1], lang, suffix: match[3] ?? '' };
  }
  return undefined;
}

function objectValues(init, objects, strings) {
  const values = new Map();
  for (const prop of init.properties) {
    if (prop.type === 'SpreadElement' && prop.argument.type === 'Identifier' && objects.has(prop.argument.name)) {
      for (const [key, value] of objects.get(prop.argument.name)) values.set(key, value);
    } else if (prop.type === 'Property' && prop.kind === 'init' && !prop.method && !prop.computed) {
      const key = propertyKey(prop);
      const value = literal(prop.value) ?? (prop.value.type === 'Identifier' ? strings.get(prop.value.name) : undefined);
      if (key === undefined || value === undefined || key === '__proto__') return undefined;
      values.set(key, value);
    } else {
      return undefined;
    }
  }
  return values;
}

function declarations(file) {
  const tree = acorn.parse(readFileSync(file, 'utf8'), { ecmaVersion: 'latest', sourceType: 'module' });
  const wrapper = tree.body.find((node) => node.type === 'ExpressionStatement'
    && node.expression.type === 'CallExpression'
    && node.expression.arguments[0]?.type === 'ObjectExpression');
  const factory = wrapper?.expression.arguments[0].properties.find((prop) => propertyKey(prop) === 'factory')?.value;
  const body = factory?.body?.body ?? tree.body;
  const objects = new Map();
  const strings = new Map();
  const groups = new Map();
  for (const node of body) {
    if (node.type !== 'VariableDeclaration' || node.kind !== 'const') continue;
    for (const { id, init } of node.declarations) {
      if (id.type !== 'Identifier') continue;
      const string = literal(init);
      if (string !== undefined) { strings.set(id.name, string); continue; }
      if (init?.type !== 'ObjectExpression') continue;
      const values = objectValues(init, objects, strings);
      if (values === undefined) continue;
      objects.set(id.name, values);
      const language = languageOf(id.name);
      if (!language || values.size === 0) continue;
      const key = language.prefix + '\u0000' + language.suffix;
      if (!groups.has(key)) groups.set(key, {});
      groups.get(key)[language.lang] = { name: id.name, values };
    }
  }
  return groups;
}

const global = Object.fromEntries(LANGS.map((lang) => [lang, new Map()]));
const packages = [];
const unsupported = [];
let scanned = 0;
for (const pkg of readdirSync(source).sort()) {
  const file = join(source, pkg, 'lib', 'client.js');
  if (!existsSync(file)) continue;
  scanned++;
  let pairs = 0;
  for (const group of declarations(file).values()) {
    const zh = group.zh;
    if (!zh) continue;
    for (const lang of LANGS) {
      const other = group[lang];
      if (!other) continue;
      let shared = 0;
      for (const key of zh.values.keys()) if (other.values.has(key)) shared++;
      if (shared < Math.max(1, Math.floor(zh.values.size * 0.5))) { unsupported.push(pkg + ' ' + other.name); continue; }
      pairs++;
      for (const [key, chinese] of zh.values) {
        const translated = other.values.get(key);
        if (translated === undefined || translated === '' || translated === chinese) continue;
        if (!/\p{Script=Han}/u.test(chinese)) continue;
        if (!global[lang].has(chinese)) global[lang].set(chinese, new Map());
        if (!global[lang].get(chinese).has(translated)) global[lang].get(chinese).set(translated, new Set());
        global[lang].get(chinese).get(translated).add(pkg);
      }
    }
  }
  if (pairs > 0) packages.push(pkg);
}

const mapped = Object.fromEntries(LANGS.map((lang) => [lang, []]));
const qualifiedOut = Object.fromEntries(LANGS.map((lang) => [lang, new Map()]));
for (const lang of LANGS) {
  for (const [chinese, values] of sorted(global[lang])) {
    if (values.size === 1) {
      const [translated] = values.keys();
      mapped[lang].push([chinese, translated]);
      continue;
    }
    const byPackage = new Map();
    for (const [translated, sources] of values) {
      for (const pkg of sources) {
        if (!byPackage.has(pkg)) byPackage.set(pkg, new Set());
        byPackage.get(pkg).add(translated);
      }
    }
    for (const [pkg, translations] of byPackage) {
      if (translations.size !== 1) continue;
      const [translated] = translations;
      if (!qualifiedOut[lang].has(pkg)) qualifiedOut[lang].set(pkg, []);
      qualifiedOut[lang].get(pkg).push([chinese, translated]);
    }
  }
}

const names = { ja: 'Japanese', es: 'Spanish', fr: 'French', de: 'German', ru: 'Russian', pt: 'Portuguese' };
const entries = (items, indent = '\t') => items.map(([zh, translated]) => indent + goString(zh) + ': ' + goString(translated) + ',').join('\n\n');
const begin = '// BEGIN GENERATED OFFICIAL LANGUAGES';
const end = '// END GENERATED OFFICIAL LANGUAGES';
const chunks = [
  'package locale', '', begin,
  '// Literal zh/<language> dictionary pairs, generated from the official client',
  '// bundles by tools/locales-extract-all.mjs; do not edit by hand.',
];
for (const lang of LANGS) {
  chunks.push('var official' + names[lang] + ' = map[string]string{', entries(mapped[lang]), '}', '');
}
for (const lang of LANGS) {
  const items = sorted(qualifiedOut[lang]);
  chunks.push('// Package-scoped ' + names[lang].toLowerCase() + ' copy for globally ambiguous Chinese strings.');
  chunks.push('var official' + names[lang] + 'ByPackage = map[string]map[string]string{');
  chunks.push(items.map(([pkg, list]) => '\t' + goString(pkg) + ': {\n' + entries(list, '\t\t') + '\n\t},').join('\n'));
  chunks.push('}', '');
}
chunks.push(end, '');
const generated = chunks.join('\n');
if (check) {
  assert(existsSync(target), 'Missing ' + target);
  assert.equal(readFileSync(target, 'utf8').replace(/\r\n/g, '\n'), generated, 'Generated language table is out of date');
} else if (!existsSync(target) || readFileSync(target, 'utf8').replace(/\r\n/g, '\n') !== generated) {
  writeFileSync(target, generated);
}
console.log(JSON.stringify({
  scanned,
  packagesWithCopy: packages.length,
  entries: Object.fromEntries(LANGS.map((lang) => [lang, mapped[lang].length])),
  qualified: Object.fromEntries(LANGS.map((lang) => [lang, [...qualifiedOut[lang].values()].reduce((n, items) => n + items.length, 0)])),
  unsupported,
}, null, 1));
