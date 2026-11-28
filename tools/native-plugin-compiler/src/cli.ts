#!/usr/bin/env node
/**
 * `node dist/cli.js compile <pkgDir> -o <outDir> [--theme dark|light] [--strict]`
 *
 * Writes `plugin.ir.json`, `logic.js` and `coverage.json`. Strict mode is the
 * only mode: any unsupported tag / CSS property / hook aborts with `file:line`.
 */
import fs from 'node:fs';
import path from 'node:path';
import { compilePackage } from './compile.ts';
import { CompileError } from './diagnostics.ts';
import { validate } from './ir.ts';
import type { ThemeName } from './tokens.ts';

interface Options {
  packageDir: string;
  outDir: string;
  theme: ThemeName;
  strict: boolean;
  includeComponents?: string[];
  reactNodeProps?: boolean;
  applyEffects?: 'fail' | 'report';
}

const USAGE = `usage:
  node dist/cli.js compile <pkgDir> -o <outDir> [--theme dark|light] [--strict] [--apply-effects fail|report]
  node dist/cli.js validate <plugin.ir.json>

compile writes <outDir>/plugin.ir.json, <outDir>/logic.js and <outDir>/coverage.json.
validate checks one IR v0 document against the frozen schema (exit 1 on problems).
Strict mode is on by default; there is no silent fallback.
--apply-effects fail (default) stops at an apply() side effect the native replay cannot express;
--apply-effects report records the same findings in coverage.deferred.applySideEffects instead, for
fixtures that exist to prove the render surface (explicit opt-in, never silent).`;

function parseArgs(argv: string[]): Options {
  const [command, ...rest] = argv;
  if (command === '--help' || command === '-h' || command === undefined) {
    console.log(USAGE);
    process.exit(command === undefined ? 2 : 0);
  }
  if (command !== 'compile') {
    console.error(`unknown command '${command}'\n${USAGE}`);
    process.exit(2);
  }
  let packageDir: string | undefined;
  let outDir: string | undefined;
  let theme: ThemeName = 'dark';
  let strict = true;
  let includeComponents: string[] | undefined;
  let reactNodeProps = false;
  let applyEffects: 'fail' | 'report' = 'fail';
  for (let index = 0; index < rest.length; index += 1) {
    const arg = rest[index]!;
    if (arg === '-o' || arg === '--out') {
      outDir = rest[++index];
      if (outDir === undefined) throw new CompileError('-o needs a directory');
      continue;
    }
    if (arg === '--theme') {
      const value = rest[++index];
      if (value !== 'dark' && value !== 'light') throw new CompileError('--theme must be dark or light');
      theme = value;
      continue;
    }
    if (arg === '--strict') { strict = true; continue; }
    if (arg === '--no-strict') throw new CompileError('strict mode is mandatory: unsupported tags/CSS/hooks must fail the compile (no silent fallback)');
    if (arg === '--include-components') {
      const value = rest[++index];
      if (value === undefined) throw new CompileError('--include-components needs a comma-separated list of component names');
      includeComponents = value.split(',').map((name) => name.trim()).filter(Boolean);
      continue;
    }
    if (arg === '--react-node-props') { reactNodeProps = true; continue; }
    if (arg === '--apply-effects') {
      const value = rest[++index];
      if (value !== 'fail' && value !== 'report') throw new CompileError('--apply-effects must be fail or report');
      applyEffects = value;
      continue;
    }
    if (arg.startsWith('-')) throw new CompileError(`unknown option '${arg}'`);
    if (packageDir === undefined) { packageDir = arg; continue; }
    throw new CompileError(`unexpected argument '${arg}'`);
  }
  if (packageDir === undefined) throw new CompileError(`missing <pkgDir>\n${USAGE}`);
  if (outDir === undefined) throw new CompileError(`missing -o <outDir>\n${USAGE}`);
  return { packageDir, outDir, theme, strict, ...(includeComponents === undefined ? {} : { includeComponents }), ...(reactNodeProps ? { reactNodeProps: true } : {}), applyEffects };
}

function main(): void {
  try {
    const argv = process.argv.slice(2);
    if (argv[0] === 'validate') {
      const file = argv[1];
      if (file === undefined) throw new CompileError(`validate needs an IR file\n${USAGE}`);
      const ir = JSON.parse(fs.readFileSync(file, 'utf8')) as unknown;
      const problems = validate(ir);
      if (problems.length > 0) {
        for (const problem of problems) console.error(`invalid: ${problem}`);
        process.exit(1);
      }
      console.error(`valid: ${path.relative(process.cwd(), file)}`);
      return;
    }
    const options = parseArgs(argv);
    const result = compilePackage(options.packageDir, {
      theme: options.theme,
      ...(options.includeComponents === undefined ? {} : { includeComponents: options.includeComponents }),
      ...(options.reactNodeProps === true ? { reactNodeProps: true } : {}),
      applyEffects: options.applyEffects,
    });
    fs.mkdirSync(options.outDir, { recursive: true });
    fs.writeFileSync(path.join(options.outDir, 'plugin.ir.json'), `${JSON.stringify(result.ir, null, 2)}\n`, 'utf8');
    fs.writeFileSync(path.join(options.outDir, 'logic.js'), result.logic, 'utf8');
    fs.writeFileSync(path.join(options.outDir, 'coverage.json'), `${JSON.stringify(result.coverage, null, 2)}\n`, 'utf8');
    for (const warning of result.warnings) console.error(`warning: ${warning}`);
    for (const note of result.coverage.notes) console.error(`note: ${note}`);
    const componentCount = Object.keys(result.ir.components).length;
    const nodeCount = Object.keys(result.ir.nodes).length;
    console.error(
      `compiled ${result.ir.plugin.name}: ${componentCount} component(s), ${nodeCount} node(s), `
      + `${Object.keys(result.ir.styles).length} style(s), ${result.ir.slots.length} slot(s) 鈫?${path.relative(process.cwd(), options.outDir)}`,
    );
  } catch (error) {
    if (error instanceof CompileError) {
      console.error(error.format());
      process.exit(1);
    }
    if (error instanceof Error) {
      console.error(`error: ${error.stack ?? error.message}`);
      process.exit(1);
    }
    console.error(`error: ${String(error)}`);
    process.exit(1);
  }
}

main();

