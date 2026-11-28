/**
 * Design-token resolution for the compile-time stylesheet snapshot.
 *
 * The snapshot (`tokens.snapshot.json`) is generated from
 * `packages/client/ui-theme/src/styles/*.css` by `scripts/snapshot-tokens.mjs`.
 * This module resolves `var()`, `calc()` / `min()` / `max()` / `clamp()`,
 * `color-mix(in srgb, ...)`, `rgb()` / `hsl()` and normalises the result to the
 * value forms IR v0 accepts (px number, `%` string, `#rrggbbaa` color).
 */
import snapshotJson from './tokens.snapshot.json';
import { CompileError, type SourceLocation } from './diagnostics.ts';

export type ThemeName = 'dark' | 'light';

/**
 * Root font size the compiler resolves relative units against. There is no
 * layout engine at compile time, so `em` / `rem` / `ch` are converted here to
 * px numbers IR v0 can carry:
 *
 *  - `rem` is relative to the document root font size (16px, the browser
 *    default the official theme sets).
 *  - `em` is relative to the element's own font size in CSS; IR v0 has no
 *    cascade, so the same 16px root is used (exact for text at the default
 *    size, an approximation inside a scaled subtree; the deviation is recorded
 *    in `coverage.notes` per stylesheet that uses it).
 *  - `ch` is the advance of "0" in the current font, which needs font metrics
 *    the compiler does not have. The UI text font's tabular digits advance
 *    0.5em, so one `ch` is 8px at the 16px root.
 */
export const ROOT_FONT_SIZE = 16;
export const CH_WIDTH = ROOT_FONT_SIZE / 2;

/** px value of one relative length unit, or undefined for absolute/unknown units. */
export function relativeUnitPx(unit: string): number | undefined {
  switch (unit.toLowerCase()) {
    case 'em':
    case 'rem':
      return ROOT_FONT_SIZE;
    case 'ch':
      return CH_WIDTH;
    default:
      return undefined;
  }
}

export interface TokenSnapshot {
  sources: string[];
  designSource: string;
  themes: Record<ThemeName, Record<string, string>>;
  platformOverrides: string[];
}

export interface TokenResolver {
  theme: ThemeName;
  /** Raw token value after `var()` substitution (fallbacks keep parentheses). */
  raw(name: string, at: SourceLocation): string;
  /** `var(...)` substitution over a whole declaration value. */
  substitute(value: string, at: SourceLocation): string;
  /** A CSS length: px number, or a `%` / `auto` / `fill` string. */
  length(value: string, at: SourceLocation): number | string;
  /** A CSS color normalised to `#rrggbb` / `#rrggbbaa`. */
  color(value: string, at: SourceLocation): string;
  /** Resolve a `<number>` / `<percentage>` token. */
  number(value: string, at: SourceLocation): number;
}

const snapshot = snapshotJson as unknown as TokenSnapshot;

export function defaultSnapshot(): TokenSnapshot {
  return snapshot;
}

/** `var(--token, fallback)` references (see findVarReference for the scanner). */

interface VarReference {
  start: number;
  end: number;
  name: string;
  fallback?: string;
}

/**
 * Find the first `var(...)` occurrence with balanced parentheses, splitting
 * `name` and the optional fallback at the top-level comma. A regex cannot do
 * this: `var(--x, calc(4px))` inside `calc(...)` would swallow the outer `)`.
 */
function findVarReference(value: string): VarReference | null {
  const lower = value.toLowerCase();
  let index = lower.indexOf('var(');
  while (index !== -1) {
    const before = index === 0 ? undefined : value[index - 1]!;
    if (before === undefined || !/[A-Za-z0-9_-]/.test(before)) break;
    index = lower.indexOf('var(', index + 4);
  }
  if (index === -1) return null;
  const open = index + 3;
  let depth = 0;
  let end = -1;
  for (let cursor = open; cursor < value.length; cursor += 1) {
    const char = value[cursor]!;
    if (char === '(') depth += 1;
    else if (char === ')') {
      depth -= 1;
      if (depth === 0) { end = cursor; break; }
    }
  }
  if (end === -1) return null;
  const inner = value.slice(open + 1, end);
  let innerDepth = 0;
  let comma = -1;
  for (let cursor = 0; cursor < inner.length; cursor += 1) {
    const char = inner[cursor]!;
    if (char === '(') innerDepth += 1;
    else if (char === ')') innerDepth -= 1;
    else if (char === ',' && innerDepth === 0) { comma = cursor; break; }
  }
  const name = (comma === -1 ? inner : inner.slice(0, comma)).trim();
  const fallback = comma === -1 ? undefined : inner.slice(comma + 1).trim();
  return { start: index, end: end + 1, name, ...(fallback === undefined ? {} : { fallback }) };
}

/** Substitute the innermost `var()` occurrence until none remain. */
function substituteVars(
  value: string,
  lookup: (name: string) => string | undefined,
  at: SourceLocation,
  depth = 0,
  approximateUndefined?: (name: string) => string | undefined,
): string {
  if (depth > 24) throw new CompileError('token reference cycle (var() nesting > 24)', [at]);
  const reference = findVarReference(value);
  if (reference === null) return value.trim();
  const replacement = lookup(reference.name) ?? reference.fallback ?? approximateUndefined?.(reference.name);
  if (replacement === undefined) {
    throw new CompileError(`undefined design token '${reference.name}' (no value in the ${'theme'} snapshot)`, [at]);
  }
  const next = `${value.slice(0, reference.start)}${replacement}${value.slice(reference.end)}`;
  return substituteVars(next, lookup, at, depth + 1, approximateUndefined);
}

export function createResolver(
  theme: ThemeName,
  tokens: TokenSnapshot = snapshot,
  at?: SourceLocation,
  fallback?: (name: string) => string | undefined,
  onApproximation?: (message: string) => void,
  approximateUndefined?: (name: string) => string | undefined,
): TokenResolver {
  const table = tokens.themes[theme];
  if (table === undefined) throw new CompileError(`unknown theme '${theme}' (expected dark|light)`, at ? [at] : []);
  const where = at ?? { file: '<tokens>', line: 1, column: 1 };

  const lookup = (name: string): string | undefined => table[name] ?? fallback?.(name);
  const substitute = (value: string, location: SourceLocation): string => substituteVars(value, lookup, location, 0, approximateUndefined);
  const raw = (name: string, location: SourceLocation): string => {
    const direct = table[name];
    if (direct === undefined) throw new CompileError(`undefined design token '${name}'`, [location]);
    return substituteVars(direct, lookup, location, 0, approximateUndefined);
  };
  return {
    theme,
    raw,
    substitute,
    length: (value, location) => resolveLength(substitute(value, location), location, onApproximation),
    color: (value, location) => resolveColor(substitute(value, location), location),
    number: (value, location) => {
      const resolved = substitute(value, location);
      const parsed = parseNumber(resolved);
      if (parsed === undefined) throw new CompileError(`expected a number, got '${value}'`, [location]);
      return parsed;
    },
  };
}

function parseNumber(value: string): number | undefined {
  const match = /^\s*(-?\d+(?:\.\d+)?)\s*$/.exec(value);
  return match === null ? undefined : Number(match[1]);
}

interface Quantity {
  value: number;
  unit: '%' | 'px' | '';
}

type Token = { kind: 'number'; value: number; unit: string } | { kind: 'op'; value: string } | { kind: 'name'; value: string };

function tokenizeExpression(value: string): Token[] {
  const tokens: Token[] = [];
  let index = 0;
  while (index < value.length) {
    const char = value[index]!;
    if (/\s/.test(char)) { index += 1; continue; }
    if (char === '-' && /[0-9.]/.test(value[index + 1] ?? '') && (tokens.length === 0 || tokens[tokens.length - 1]!.kind === 'op')) {
      const match = /^-\d*\.?\d+/.exec(value.slice(index));
      if (match === null) throw new Error(`bad number in '${value}'`);
      index += match[0].length;
      const unitMatch = /^(%|px|em|rem|ch|vw|vh|vmin|vmax|s|ms|deg|turn|fr)?/.exec(value.slice(index));
      const unit = unitMatch?.[0] ?? '';
      index += unit.length;
      tokens.push({ kind: 'number', value: Number(match[0]), unit });
      continue;
    }
    if (/[0-9.]/.test(char)) {
      const match = /^\d*\.?\d+/.exec(value.slice(index));
      if (match === null) throw new Error(`bad number in '${value}'`);
      index += match[0].length;
      const unitMatch = /^(%|px|em|rem|ch|vw|vh|vmin|vmax|s|ms|deg|turn|fr)?/.exec(value.slice(index));
      const unit = unitMatch?.[0] ?? '';
      index += unit.length;
      tokens.push({ kind: 'number', value: Number(match[0]), unit });
      continue;
    }
    if ('+-*/(),'.includes(char)) { tokens.push({ kind: 'op', value: char }); index += 1; continue; }
    const nameMatch = /^[A-Za-z][A-Za-z0-9-]*/.exec(value.slice(index));
    if (nameMatch !== null) { tokens.push({ kind: 'name', value: nameMatch[0] }); index += nameMatch[0].length; continue; }
    throw new Error(`unexpected character '${char}' in '${value}'`);
  }
  return tokens;
}

function evaluateExpression(value: string, at: SourceLocation, onApproximation?: (message: string) => void): Quantity {
  value = value.replace(/anchor\([^)]*\)/gi, '0px');
  let tokens: Token[];
  try {
    tokens = tokenizeExpression(value);
  } catch (error) {
    throw new CompileError(error instanceof Error ? error.message : String(error), [at]);
  }
  let cursor = 0;
  const peek = (): Token | undefined => tokens[cursor];
  const eat = (op: string): boolean => {
    const token = peek();
    if (token?.kind === 'op' && token.value === op) { cursor += 1; return true; }
    return false;
  };

  const combine = (left: Quantity, right: Quantity, op: string, source: string): Quantity => {
    if (op === '+' || op === '-') {
      if (left.unit === '' ) return { value: op === '+' ? left.value + right.value : left.value - right.value, unit: right.unit };
      if (right.unit === '') return { value: op === '+' ? left.value + right.value : left.value - right.value, unit: left.unit };
      if (left.unit !== right.unit) {
        if (left.unit === '%' || right.unit === '%') {
          const other = left.unit === '%' ? right : left;
          onApproximation?.(`calc percentage branch dropped in '${source}'`);
          return { value: other.value, unit: other.unit };
        }
        throw new CompileError(`cannot mix ${left.unit} and ${right.unit} in '${source}' at compile time (needs a layout engine)`, [at]);
      }
      return { value: op === '+' ? left.value + right.value : left.value - right.value, unit: left.unit };
    }
    if (op === '*') {
      if (left.unit !== '' && right.unit !== '') throw new CompileError(`cannot multiply two lengths in '${source}'`, [at]);
      return { value: left.value * right.value, unit: left.unit || right.unit };
    }
    if (right.value === 0) throw new CompileError(`division by zero in '${source}'`, [at]);
    return { value: left.value / right.value, unit: left.unit };
  };

  const parsePrimary = (source: string): Quantity => {
    const token = peek();
    if (token === undefined) throw new CompileError(`incomplete expression '${source}'`, [at]);
    if (token.kind === 'number') {
      cursor += 1;
      return normalizeQuantity(token.value, token.unit, source, at);
    }
    if (token.kind === 'op' && token.value === '(') {
      cursor += 1;
      const inner = parseAdditive(source);
      if (!eat(')')) throw new CompileError(`missing ')' in '${source}'`, [at]);
      return inner;
    }
    if (token.kind === 'name') {
      cursor += 1;
      const fn = token.value.toLowerCase();
      if (!eat('(')) throw new CompileError(`unsupported function '${token.value}' in '${source}'`, [at]);
      const args: Quantity[] = [];
      if (!eat(')')) {
        do {
          args.push(parseAdditive(source));
        } while (eat(','));
        if (!eat(')')) throw new CompileError(`missing ')' in '${source}'`, [at]);
      }
      return applyMathFunction(fn, args, source, at, onApproximation);
    }
    throw new CompileError(`unexpected token '${String((token as { value?: string }).value)}' in '${source}'`, [at]);
  };

  const parseMultiplicative = (source: string): Quantity => {
    let left = parsePrimary(source);
    for (;;) {
      if (eat('*')) { left = combine(left, parsePrimary(source), '*', source); continue; }
      if (eat('/')) { left = combine(left, parsePrimary(source), '/', source); continue; }
      return left;
    }
  };

  const parseAdditive = (source: string): Quantity => {
    let left = parseMultiplicative(source);
    for (;;) {
      if (eat('+')) { left = combine(left, parseMultiplicative(source), '+', source); continue; }
      if (eat('-')) { left = combine(left, parseMultiplicative(source), '-', source); continue; }
      return left;
    }
  };

  const result = parseAdditive(value);
  if (cursor !== tokens.length) throw new CompileError(`trailing tokens in '${value}'`, [at]);
  return result;
}

/**
 * Normalise a `calc()` / `min()` / `max()` / `clamp()` operand. Relative units
 * are converted to px at compile time (see `ROOT_FONT_SIZE`); a unit that needs
 * a layout engine (`vw`, `vh`, ...) stays an error.
 */
function normalizeQuantity(value: number, unit: string, source: string, at: SourceLocation): Quantity {
  if (unit === '') return { value, unit: '' };
  if (unit === 'px') return { value, unit: 'px' };
  if (unit === '%') return { value, unit: '%' };
  const factor = relativeUnitPx(unit);
  if (factor !== undefined) return { value: value * factor, unit: 'px' };
  throw new CompileError(`unit '${unit}' in '${source}' has no compile-time value (needs a layout engine)`, [at]);
}

function applyMathFunction(name: string, args: Quantity[], source: string, at: SourceLocation, onApproximation?: (message: string) => void): Quantity {
  if (args.length === 0) throw new CompileError(`empty ${name}() in '${source}'`, [at]);
  let effective = args;
  const units = new Set(effective.map((arg) => arg.unit));
  if (units.size > 1) {
    if (name !== 'calc' && units.has('%')) {
      const withoutPercent = effective.filter((arg) => arg.unit !== '%');
      if (withoutPercent.length > 0) {
        onApproximation?.(`${name}() dropped percentage branch(es) in '${source}' (px branch wins)`);
        effective = withoutPercent;
      }
    }
    const remainingUnits = new Set(effective.map((arg) => arg.unit));
    if (remainingUnits.size > 1) throw new CompileError(`${name}() mixes units in '${source}'`, [at]);
  }
  const unit = effective[0]!.unit;
  const values = effective.map((arg) => arg.value);
  switch (name) {
    case 'calc':
      if (effective.length !== 1) throw new CompileError(`calc() takes one expression in '${source}'`, [at]);
      return effective[0]!;
    case 'min':
      return { value: Math.min(...values), unit };
    case 'max':
      return { value: Math.max(...values), unit };
    case 'clamp': {
      if (effective.length === 1) return effective[0]!;
      if (effective.length === 2) return { value: Math.min(values[0]!, values[1]!), unit };
      if (effective.length !== 3) throw new CompileError(`clamp() takes three arguments in '${source}'`, [at]);
      return { value: Math.min(Math.max(values[0]!, values[1]!), values[2]!), unit };
    }
    default:
      throw new CompileError(`unsupported CSS function '${name}()' in '${source}'`, [at]);
  }
}

function resolveLength(value: string, at: SourceLocation, onApproximation?: (message: string) => void): number | string {
  const trimmed = value.trim();
  if (trimmed === 'auto' || trimmed === 'fill' || trimmed === 'none' || trimmed === 'max-content'
    || trimmed === 'min-content' || trimmed === 'fit-content') return trimmed;
  if (trimmed === 'inherit') return 'auto';
  if (/^[\d.]/.test(trimmed) && /^-?\d*\.?\d+%$/.test(trimmed)) return trimmed;
  if (/^(calc|min|max|clamp)\(/.test(trimmed)) {
    const quantity = evaluateExpression(trimmed, at, onApproximation);
    if (quantity.unit === '%') {
      throw new CompileError(`'${trimmed}' has only a percentage branch; no px/number branch to fall back to`, [at]);
    }
    if (quantity.unit === '') throw new CompileError(`'${trimmed}' is not a length (missing unit)`, [at]);
    return trim(quantity.value);
  }
  const number = parseNumber(trimmed);
  if (number !== undefined) return number;
  const px = /^(-?\d*\.?\d+)px$/.exec(trimmed);
  if (px !== null) return Number(px[1]);
  const relative = /^(-?\d*\.?\d+)(em|rem|ch)$/.exec(trimmed);
  if (relative !== null) return trim(Number(relative[1]) * relativeUnitPx(relative[2]!)!);
  throw new CompileError(`unsupported length '${trimmed}'`, [at]);
}

function trim(value: number): number {
  return Math.round(value * 1000) / 1000;
}

interface Rgba { r: number; g: number; b: number; a: number }

function parseColor(value: string, at: SourceLocation): Rgba {
  const trimmed = value.trim().toLowerCase();
  if (trimmed === 'transparent') return { r: 0, g: 0, b: 0, a: 0 };
  if (trimmed === 'currentcolor') throw new CompileError('currentColor has no compile-time value; set an explicit token color', [at]);
  const hex = /^#([0-9a-f]{3,8})$/.exec(trimmed);
  if (hex !== null) {
    const digits = hex[1]!;
    const expand = (part: string): number => Number.parseInt(part.length === 1 ? part + part : part, 16);
    if (digits.length === 3 || digits.length === 4) {
      return {
        r: expand(digits[0]!), g: expand(digits[1]!), b: expand(digits[2]!),
        a: digits.length === 4 ? expand(digits[3]!) / 255 : 1,
      };
    }
    if (digits.length === 6 || digits.length === 8) {
      return {
        r: expand(digits.slice(0, 2)), g: expand(digits.slice(2, 4)), b: expand(digits.slice(4, 6)),
        a: digits.length === 8 ? expand(digits.slice(6, 8)) / 255 : 1,
      };
    }
    throw new CompileError(`unsupported color '${value}'`, [at]);
  }
  const rgbMatch = /^rgba?\(([^)]*)\)$/.exec(trimmed);
  if (rgbMatch !== null) {
    const parts = rgbMatch[1]!.split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3 || parts.length > 4) throw new CompileError(`unsupported color '${value}'`, [at]);
    const channel = (part: string): number => part.endsWith('%')
      ? Math.round((Number.parseFloat(part) / 100) * 255)
      : Number.parseFloat(part);
    const alpha = parts[3] === undefined ? 1 : (parts[3].endsWith('%') ? Number.parseFloat(parts[3]) / 100 : Number.parseFloat(parts[3]));
    return { r: channel(parts[0]!), g: channel(parts[1]!), b: channel(parts[2]!), a: alpha };
  }
  const hslMatch = /^hsla?\(([^)]*)\)$/.exec(trimmed);
  if (hslMatch !== null) {
    const parts = hslMatch[1]!.split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3) throw new CompileError(`unsupported color '${value}'`, [at]);
    const hue = ((Number.parseFloat(parts[0]!) % 360) + 360) % 360;
    const saturation = Number.parseFloat(parts[1]!) / 100;
    const lightness = Number.parseFloat(parts[2]!) / 100;
    const alpha = parts[3] === undefined ? 1 : (parts[3].endsWith('%') ? Number.parseFloat(parts[3]) / 100 : Number.parseFloat(parts[3]));
    return { ...hslToRgb(hue, saturation, lightness), a: alpha };
  }
  throw new CompileError(`unsupported color '${value}' (only hex/rgb/hsl/transparent/color-mix are lowered)`, [at]);
}

function hslToRgb(hue: number, saturation: number, lightness: number): { r: number; g: number; b: number } {
  const chroma = (1 - Math.abs(2 * lightness - 1)) * saturation;
  const segment = hue / 60;
  const second = chroma * (1 - Math.abs((segment % 2) - 1));
  let rgb: [number, number, number];
  if (segment < 1) rgb = [chroma, second, 0];
  else if (segment < 2) rgb = [second, chroma, 0];
  else if (segment < 3) rgb = [0, chroma, second];
  else if (segment < 4) rgb = [0, second, chroma];
  else if (segment < 5) rgb = [second, 0, chroma];
  else rgb = [chroma, 0, second];
  const match = lightness - chroma / 2;
  return {
    r: Math.round((rgb[0] + match) * 255),
    g: Math.round((rgb[1] + match) * 255),
    b: Math.round((rgb[2] + match) * 255),
  };
}

function mixColors(value: string, at: SourceLocation): string {
  const match = /^color-mix\(\s*in\s+srgb\s*,([\s\S]*)\)$/i.exec(value.trim());
  if (match === null) throw new CompileError(`unsupported color-mix '${value}' (only 'in srgb' with two colors)`, [at]);
  const parts = splitTopLevel(match[1]!, ',').map((part) => part.trim()).filter(Boolean);
  if (parts.length !== 2) throw new CompileError(`color-mix needs exactly two colors, got ${parts.length}`, [at]);
  const parsed = parts.map((part) => {
    const percentMatch = /(\d*\.?\d+)%\s*$/.exec(part);
    const percent = percentMatch === null ? undefined : Number(percentMatch[1]);
    const color = percentMatch === null ? part : part.slice(0, percentMatch.index).trim();
    return { rgba: parseColor(color, at), percent };
  });
  let [left, right] = parsed;
  const leftPercent = left!.percent;
  const rightPercent = right!.percent;
  if (leftPercent === undefined && rightPercent === undefined) { left!.percent = 50; right!.percent = 50; }
  else if (leftPercent === undefined) left!.percent = 100 - rightPercent!;
  else if (rightPercent === undefined) right!.percent = 100 - leftPercent;
  const total = left!.percent! + right!.percent!;
  if (total === 0) throw new CompileError(`color-mix percentages sum to zero in '${value}'`, [at]);
  const weightLeft = left!.percent! / total;
  const weightRight = 1 - weightLeft;
  const mix = (channel: 'r' | 'g' | 'b'): number => Math.round(left!.rgba[channel] * weightLeft + right!.rgba[channel] * weightRight);
  return toHex({ r: mix('r'), g: mix('g'), b: mix('b'), a: left!.rgba.a * weightLeft + right!.rgba.a * weightRight });
}

function splitTopLevel(value: string, delimiter: string): string[] {
  const parts: string[] = [];
  let depth = 0;
  let start = 0;
  for (let index = 0; index < value.length; index += 1) {
    const char = value[index]!;
    if (char === '(') depth += 1;
    else if (char === ')') depth -= 1;
    else if (char === delimiter && depth === 0) { parts.push(value.slice(start, index)); start = index + 1; }
  }
  parts.push(value.slice(start));
  return parts;
}

function toHex(color: Rgba): string {
  const channel = (value: number): string => Math.max(0, Math.min(255, Math.round(value))).toString(16).padStart(2, '0');
  const base = `#${channel(color.r)}${channel(color.g)}${channel(color.b)}`;
  return color.a >= 0.999 ? base : `${base}${channel(color.a * 255)}`;
}

function resolveColor(value: string, at: SourceLocation): string {
  const trimmed = value.trim();
  if (/^color-mix\(/i.test(trimmed)) return mixColors(trimmed, at);
  return toHex(parseColor(trimmed, at));
}
