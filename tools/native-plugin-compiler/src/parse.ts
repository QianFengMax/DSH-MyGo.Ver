import fs from 'node:fs';
import path from 'node:path';
import { parseSync } from '@swc/core';
import type { Node, Program } from './ast.ts';
import { isNode } from './ast.ts';
import { CompileError, SourceFile } from './diagnostics.ts';

export interface ImportBinding {
  /** Local name used by the module code. */
  local: string;
  /** Imported name (`'default'` / `'*'` for namespace imports). */
  imported: string;
  /** `true` when the whole declaration or this specifier is type-only. */
  typeOnly: boolean;
}

export interface ImportRecord {
  specifier: string;
  bindings: ImportBinding[];
  typeOnly: boolean;
  /** Offset of the declaration (diagnostics). */
  start: number;
}

export type TopLevel =
  | { kind: 'function'; node: Node; exported: boolean }
  | { kind: 'variable'; node: Node; init: Node | null; exported: boolean; declarationKind?: string }
  | { kind: 'class'; node: Node; exported: boolean }
  | { kind: 're-export'; from: string; imported: string; exported: boolean };

export interface ModuleInfo {
  file: string;
  source: SourceFile;
  program: Program;
  imports: ImportRecord[];
  /** Exported names, as written by the module (`export function X`). */
  exports: Map<string, TopLevel>;
  /** `export * from '…'` sources, searched lazily by the compiler. */
  exportAll: string[];
  /** Every top-level declaration by name, exported or not. */
  declarations: Map<string, TopLevel>;
}

/**
 * @swc/core keeps one global source map per process: a later parse() starts
 * after every earlier file and reports cumulative UTF-8 byte offsets. Track the
 * running base so every module's spans can be rebased onto its own file.
 */
let nextParseBase = 0;

function rebaseSpans(program: Program, base: number): void {
  if (base === 0) return;
  const seen = new Set<unknown>();
  const stack: unknown[] = [program];
  while (stack.length > 0) {
    const current = stack.pop();
    if (current === null || typeof current !== 'object' || seen.has(current)) continue;
    seen.add(current);
    if (Array.isArray(current)) {
      for (const item of current) stack.push(item);
      continue;
    }
    const record = current as { span?: { start?: unknown; end?: unknown } };
    const span = record.span;
    if (typeof span === 'object' && span !== null && typeof span.start === 'number' && typeof span.end === 'number') {
      span.start = Math.max(1, span.start - base);
      span.end = Math.max(1, span.end - base);
    }
    for (const [key, value] of Object.entries(current)) {
      if (key === 'span') continue;
      stack.push(value);
    }
  }
}

function parseProgram(source: SourceFile): Program {
  const base = nextParseBase;
  try {
    const program = parseSync(source.code, {
      syntax: 'typescript',
      tsx: true,
      target: 'es2022',
      comments: false,
      // swc keeps `import type` as `typeOnly` on the declaration.
    }) as unknown as Program;
    const absoluteEnd = program.span.end;
    rebaseSpans(program, base);
    // swc advances its internal source map by the parsed file plus one byte.
    nextParseBase = absoluteEnd + 1;
    return program;
  } catch (error) {
    nextParseBase = base + Buffer.byteLength(source.code, 'utf8') + 1;
    const message = error instanceof Error ? error.message : String(error);
    throw source.error(`cannot parse TypeScript/TSX: ${message}`, 1);
  }
}

function specifierBindings(node: Node): ImportBinding[] {
  const specifiers = (node.specifiers as Node[] | undefined) ?? [];
  const declarationTypeOnly = node.typeOnly === true;
  return specifiers.map((specifier) => {
    const localNode = specifier.local;
    const local = isNode(localNode) && typeof localNode.value === 'string' ? localNode.value : '';
    let imported = 'default';
    if (specifier.type === 'ImportNamespaceSpecifier') imported = '*';
    else if (specifier.type === 'ImportSpecifier') {
      const importedNode = specifier.imported;
      imported = isNode(importedNode) && typeof importedNode.value === 'string' ? importedNode.value : local;
    }
    const specifierTypeOnly = specifier.typeOnly === true || declarationTypeOnly;
    return { local, imported, typeOnly: specifierTypeOnly };
  });
}

function variableNames(node: Node): string[] {
  const declarations = (node.declarations as Node[] | undefined) ?? [];
  const names: string[] = [];
  const collect = (pattern: Node | undefined): void => {
    if (!isNode(pattern)) return;
    switch (pattern.type) {
      case 'Identifier':
        if (typeof pattern.value === 'string') names.push(pattern.value);
        break;
      case 'ArrayPattern':
        for (const element of (pattern.elements as unknown[] | undefined) ?? []) if (isNode(element)) collect(element);
        break;
      case 'ObjectPattern':
        for (const property of (pattern.properties as Node[] | undefined) ?? []) {
          if (property.type === 'KeyValuePatternProperty' && isNode(property.value)) collect(property.value);
          else if (property.type === 'AssignmentPatternProperty' && isNode(property.key)) collect(property.key);
          else if (property.type === 'RestElement' && isNode(property.argument)) collect(property.argument);
        }
        break;
      case 'AssignmentPattern':
        if (isNode(pattern.left)) collect(pattern.left);
        break;
      default:
        break;
    }
  };
  for (const declaration of declarations) collect(declaration.id as Node | undefined);
  return names;
}

/** Parse one module and index its imports/exports/top-level declarations. */
export function parseModule(file: string): ModuleInfo {
  const source = new SourceFile(file, fs.readFileSync(file, 'utf8'));
  const program = parseProgram(source);
  const imports: ImportRecord[] = [];
  const exports = new Map<string, TopLevel>();
  const exportAll: string[] = [];
  const declarations = new Map<string, TopLevel>();

  for (const statement of program.body) {
    switch (statement.type) {
      case 'ImportDeclaration': {
        const sourceNode = statement.source;
        if (!isNode(sourceNode) || typeof sourceNode.value !== 'string') break;
        imports.push({
          specifier: sourceNode.value,
          bindings: specifierBindings(statement),
          typeOnly: statement.typeOnly === true,
          start: statement.span.start,
        });
        break;
      }
      case 'ExportDeclaration': {
        const declaration = statement.declaration;
        if (!isNode(declaration)) break;
        if (declaration.type === 'FunctionDeclaration') {
          const nameNode = declaration.identifier;
          const name = isNode(nameNode) && typeof nameNode.value === 'string' ? nameNode.value : '';
          if (name) {
            const entry: TopLevel = { kind: 'function', node: declaration, exported: true };
            exports.set(name, entry);
            declarations.set(name, entry);
          }
        } else if (declaration.type === 'VariableDeclaration') {
          const declarationsList = (declaration.declarations as Node[] | undefined) ?? [];
          for (const item of declarationsList) {
            const init = isNode(item.init) ? item.init : null;
            for (const name of variableNames({ ...declaration, declarations: [item] } as Node)) {
              const entry: TopLevel = { kind: 'variable', node: item, init, exported: true, declarationKind: String(declaration.kind ?? 'const') };
              exports.set(name, entry);
              declarations.set(name, entry);
            }
          }
        } else if (declaration.type === 'ClassDeclaration') {
          const nameNode = declaration.identifier;
          const name = isNode(nameNode) && typeof nameNode.value === 'string' ? nameNode.value : '';
          if (name) {
            const entry: TopLevel = { kind: 'class', node: declaration, exported: true };
            exports.set(name, entry);
            declarations.set(name, entry);
          }
        }
        break;
      }
      case 'ExportAllDeclaration': {
        const sourceNode = statement.source;
        if (isNode(sourceNode) && typeof sourceNode.value === 'string' && statement.typeOnly !== true) {
          exportAll.push(sourceNode.value);
        }
        break;
      }
      case 'ExportNamedDeclaration': {
        const sourceNode = statement.source;
        const from = isNode(sourceNode) && typeof sourceNode.value === 'string' ? sourceNode.value : undefined;
        if (from !== undefined) {
          const statementTypeOnly = statement.typeOnly === true;
          for (const specifier of (statement.specifiers as Node[] | undefined) ?? []) {
            // swc: ExportSpecifier { orig, exported|null, isTypeOnly }.
            const origNode = specifier.orig ?? specifier.local;
            const exportedNode = specifier.exported;
            const local = isNode(origNode) && typeof origNode.value === 'string' ? origNode.value : '';
            const exportedName = isNode(exportedNode) && typeof exportedNode.value === 'string' ? exportedNode.value : local;
            const typeOnly = statementTypeOnly || specifier.isTypeOnly === true;
            if (local && !typeOnly) exports.set(exportedName, { kind: 're-export', from, imported: local, exported: true });
          }
        }
        break;
      }
      case 'FunctionDeclaration': {
        const nameNode = statement.identifier;
        const name = isNode(nameNode) && typeof nameNode.value === 'string' ? nameNode.value : '';
        if (name) declarations.set(name, { kind: 'function', node: statement, exported: false });
        break;
      }
      case 'ClassDeclaration': {
        const nameNode = statement.identifier;
        const name = isNode(nameNode) && typeof nameNode.value === 'string' ? nameNode.value : '';
        if (name) declarations.set(name, { kind: 'class', node: statement, exported: false });
        break;
      }
      case 'VariableDeclaration': {
        for (const item of (statement.declarations as Node[] | undefined) ?? []) {
          const init = isNode(item.init) ? item.init : null;
          for (const name of variableNames({ ...statement, declarations: [item] } as Node)) {
            declarations.set(name, { kind: 'variable', node: item, init, exported: false, declarationKind: String(statement.kind ?? 'const') });
          }
        }
        break;
      }
      default:
        break;
    }
  }

  return { file, source, program, imports, exports, exportAll, declarations };
}

/** Throw a CompileError anchored at `start` in `module`. */
export function fail(module: ModuleInfo, message: string, start: number): never {
  throw module.source.error(message, start);
}

export function assertFile(file: string): void {
  if (!fs.existsSync(file)) throw new CompileError(`missing file: ${path.relative(process.cwd(), file)}`);
}
