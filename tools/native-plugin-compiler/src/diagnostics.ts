/** Source-anchored compile diagnostics: every failure names 文件:行号. */
import path from 'node:path';

export interface SourceLocation {
  file: string;
  line: number;
  column: number;
}

export class CompileError extends Error {
  readonly locations: SourceLocation[];

  constructor(message: string, locations: SourceLocation[] = []) {
    super(message);
    this.name = 'CompileError';
    this.locations = locations;
  }

  /** `file:line:col: message`, one line per location; used on stderr. */
  format(cwd: string = process.cwd()): string {
    if (this.locations.length === 0) return `error: ${this.message}`;
    return this.locations
      .map((location) => {
        const file = path.relative(cwd, location.file).replace(/\\/g, '/');
        return `${file}:${location.line}:${location.column}: error: ${this.message}`;
      })
      .join('\n');
  }
}

/** A source file with lazily built line starts for span → line/column. */
export class SourceFile {
  readonly file: string;
  readonly code: string;
  /** swc spans are UTF-8 byte offsets, so slicing and line lookup work on bytes. */
  private readonly bytes: Buffer;
  private readonly lineStarts: number[];

  constructor(file: string, code: string) {
    this.file = file;
    this.code = code;
    this.bytes = Buffer.from(code, 'utf8');
    this.lineStarts = [0];
    for (let i = 0; i < this.bytes.length; i += 1) {
      if (this.bytes[i] === 10) this.lineStarts.push(i + 1);
    }
  }

  /**
   * Convert a swc span offset (1-based UTF-8 byte offset into this file's
   * source) to a 1-based line/column pair.
   */
  location(start: number): SourceLocation {
    const offset = Math.max(0, Math.min(start - 1, this.bytes.length));
    let low = 0;
    let high = this.lineStarts.length - 1;
    while (low < high) {
      const mid = (low + high + 1) >> 1;
      if (this.lineStarts[mid]! <= offset) low = mid;
      else high = mid - 1;
    }
    const prefix = this.bytes.subarray(this.lineStarts[low]!, offset).toString('utf8');
    return { file: this.file, line: low + 1, column: prefix.length + 1 };
  }

  slice(start: number, end: number): string {
    return this.bytes.subarray(Math.max(0, start - 1), Math.max(0, end - 1)).toString('utf8');
  }

  error(message: string, start: number): CompileError {
    return new CompileError(message, [this.location(start)]);
  }
}

export function isCompileError(error: unknown): error is CompileError {
  return error instanceof CompileError;
}
