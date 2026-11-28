/**
 * Minimal structural helpers over the swc ESTree-like AST. The transpiler only
 * reads the node kinds it lowers; everything else is rejected by name, so these
 * helpers stay deliberately loose (`Node` with an index signature).
 */

export interface Span {
  start: number;
  end: number;
}

export interface Node {
  type: string;
  span: Span;
  [key: string]: unknown;
}

export interface Program extends Node {
  type: 'Program';
  body: Node[];
}

export function isNode(value: unknown): value is Node {
  return typeof value === 'object' && value !== null && typeof (value as Node).type === 'string'
    && typeof (value as Node).span === 'object' && (value as Node).span !== null;
}

/** Depth-first walk over every node reachable from `root` (skips parent cycles). */
export function walk(root: unknown, visit: (node: Node) => void): void {
  const seen = new Set<unknown>();
  const stack: unknown[] = [root];
  while (stack.length > 0) {
    const current = stack.pop();
    if (current === null || typeof current !== 'object' || seen.has(current)) continue;
    seen.add(current);
    if (Array.isArray(current)) {
      for (const item of current) stack.push(item);
      continue;
    }
    if (!isNode(current)) {
      // swc wraps call arguments in `{spread, expression}` records: keep their children.
      for (const [key, value] of Object.entries(current)) {
        if (key === 'span') continue;
        stack.push(value);
      }
      continue;
    }
    visit(current);
    for (const [key, value] of Object.entries(current)) {
      if (key === 'span') continue;
      stack.push(value);
    }
  }
}

export function children(node: unknown): Node[] {
  const result: Node[] = [];
  walk(node, (child) => {
    if (child !== node) result.push(child);
  });
  return result;
}

export function isFunctionNode(node: Node): boolean {
  return node.type === 'FunctionDeclaration' || node.type === 'FunctionExpression' || node.type === 'ArrowFunctionExpression';
}

export function functionBody(node: Node): Node | null {
  const body = node.body;
  if (!isNode(body)) return null;
  if (body.type === 'BlockStatement') return body;
  return null;
}

export function functionParams(node: Node): Node[] {
  const params = node.params;
  if (!Array.isArray(params)) return [];
  const result: Node[] = [];
  for (const param of params as unknown[]) {
    if (!isNode(param)) continue;
    // swc wraps each parameter as `{ type: 'Parameter', pat, decorators }`.
    if (param.type === 'Parameter') {
      const pat = param.pat;
      if (isNode(pat)) result.push(pat);
      continue;
    }
    result.push(param);
  }
  return result;
}

/** Expression body of an arrow function, or the single `return` of a block. */
export function functionExpressionBody(node: Node): Node | null {
  const body = node.body;
  if (!isNode(body)) return null;
  if (body.type !== 'BlockStatement') return body;
  const statements = (body.stmts as Node[] | undefined) ?? [];
  if (statements.length === 1 && statements[0]!.type === 'ReturnStatement') {
    const argument = statements[0]!.argument;
    return isNode(argument) ? argument : null;
  }
  return null;
}

/** Unwrap TypeScript-only wrappers that do not change the runtime value. */
export function unwrapTs(node: Node): Node {
  let current = node;
  for (;;) {
    switch (current.type) {
      case 'TsAsExpression':
      case 'TsSatisfiesExpression':
      case 'TsNonNullExpression':
      case 'TsTypeAssertion':
      case 'TsConstAssertion':
      case 'TsInstantiation':
      case 'TsInstantiationExpression':
      case 'ParenthesisExpression': {
        const expression = current.expression;
        if (!isNode(expression)) return current;
        current = expression;
        continue;
      }
      default:
        return current;
    }
  }
}

export function propertyName(member: Node): string | undefined {
  const property = member.property;
  if (!isNode(property)) return undefined;
  if (property.type === 'Identifier' && typeof property.value === 'string') return property.value;
  if (property.type === 'Computed' && isNode(property.expression)) return propertyName({ ...member, property: property.expression } as Node);
  return undefined;
}

export function isIdentifier(node: unknown, name?: string): node is Node & { value: string } {
  if (!isNode(node) || node.type !== 'Identifier') return false;
  return name === undefined || node.value === name;
}

/** Object-literal or array-literal shape check used for static evaluability. */
export function isLiteral(node: Node): boolean {
  const value = unwrapTs(node);
  switch (value.type) {
    case 'StringLiteral':
    case 'NumericLiteral':
    case 'BooleanLiteral':
    case 'NullLiteral':
    case 'BigIntLiteral':
      return true;
    default:
      return false;
  }
}

/** A literal's JSON value; throws for non-literals (callers check `isLiteral`). */
export function literalValue(node: Node): string | number | boolean | null {
  const value = unwrapTs(node);
  switch (value.type) {
    case 'StringLiteral':
    case 'NumericLiteral':
    case 'BooleanLiteral':
      return value.value as string | number | boolean;
    case 'NullLiteral':
      return null;
    default:
      throw new Error(`not a literal: ${value.type}`);
  }
}

/**
 * swc wraps call arguments as `{ spread, expression }` records; this returns
 * the expression nodes in order.
 */
export function callArguments(node: Node): Node[] {
  const args = node.arguments;
  if (!Array.isArray(args)) return [];
  const result: Node[] = [];
  for (const argument of args as unknown[]) {
    if (isNode(argument)) result.push(argument);
    else if (argument !== null && typeof argument === 'object' && isNode((argument as { expression?: unknown }).expression)) {
      result.push((argument as { expression: Node }).expression);
    }
  }
  return result;
}

/** The expression of a JSX spread attribute (swc's `SpreadElement`). */
export function jsxSpreadExpression(node: Node): Node | undefined {
  const spread = node.spread;
  if (isNode(spread)) return spread;
  const args = node.arguments;
  if (Array.isArray(args)) {
    for (const argument of args as unknown[]) if (isNode(argument)) return argument;
  }
  return isNode(args) ? args : undefined;
}

/** Array literal elements, unwrapping swc's `{spread, expression}` records (holes → undefined). */
export function arrayElements(node: Node): (Node | undefined)[] {
  const elements = node.elements;
  if (!Array.isArray(elements)) return [];
  return (elements as unknown[]).map((element) => {
    if (element === null || element === undefined) return undefined;
    if (isNode(element)) return element;
    const expression = (element as { expression?: unknown }).expression;
    return isNode(expression) ? expression : undefined;
  });
}
