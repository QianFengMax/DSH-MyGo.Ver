/**
 * Input sequencing for one official `terminal/attach` attachment.
 *
 * The Host numbers every write and resize consecutively from one and answers
 * each with an `ack`; an out-of-order command fails the attachment. The
 * native terminal emits raw key bytes without sequence numbers, so this module
 * owns the one attachment's numbering, acknowledgement window and refusal
 * state. It mirrors `TerminalView.send`/`flushInput` in
 * packages/api/terminal-controller/src/client/model.ts.
 */

/** Largest raw input byte count one attachment may have unacknowledged. */
const DEFAULT_MAX_INPUT_BYTES = 64 * 1024;
/** Largest encoded input frame count one attachment may have unacknowledged. */
const DEFAULT_MAX_BUFFERED_BYTES = 2 * 1024 * 1024;

/** One attachment's ordered input queue. */
export class TerminalAttachment {
  /**
   * @param {object} options
   * @param {(command: object) => void} options.send - queue one uplink command.
   * @param {(error: Error) => void} options.onFailure - fail the whole attachment.
   * @param {number} [options.maxInputBytes] - Host environment input limit.
   * @param {number} [options.maxBufferedBytes] - Host environment frame limit.
   * @param {number} [options.maxCols] - Host environment column limit.
   * @param {number} [options.maxRows] - Host environment row limit.
   */
  constructor({ send, onFailure, maxInputBytes = DEFAULT_MAX_INPUT_BYTES, maxBufferedBytes = DEFAULT_MAX_BUFFERED_BYTES, maxCols = 500, maxRows = 200 }) {
    this.send = send;
    this.onFailure = onFailure;
    this.maxInputBytes = maxInputBytes;
    this.maxBufferedBytes = maxBufferedBytes;
    this.maxCols = maxCols;
    this.maxRows = maxRows;
    this.sequence = 0;
    this.acknowledged = 0;
    this.pending = new Map();
    this.queued = [];
    this.window = undefined;
    this.bytes = 0;
    this.bufferedBytes = 0;
    this.inFlightBytes = 0;
    this.writable = false;
    this.closed = false;
  }

  /**
   * Start a generation from the Host's screen baseline.
   * @param {boolean} writable - whether this attachment owns input.
   * @param {{maxBytes: number, frameOverheadBytes: number}|undefined} window - carrier frame capacity.
   */
  reset(writable, window) {
    this.sequence = 0;
    this.acknowledged = 0;
    this.pending.clear();
    this.queued.length = 0;
    this.window = window;
    this.bytes = 0;
    this.bufferedBytes = 0;
    this.inFlightBytes = 0;
    this.writable = writable;
  }

  /**
   * Apply a published writable state.
   * @param {boolean} writable - whether input control is held.
   */
  update(writable) {
    this.writable = writable;
    if (writable) this.flush();
  }

  /**
   * Queue raw terminal input as one write.
   * @param {string} data - UTF-8 text produced by the native terminal.
   * @param {boolean} typed - true only for person input; terminal-protocol
   * replies must not pass an agent-owned terminal to the user.
   */
  write(data, typed = false) {
    if (this.closed || !this.writable || data.length === 0) return;
    const bytes = Buffer.byteLength(data, "utf8");
    if (this.bytes + bytes > this.maxInputBytes) {
      this.fail("终端输入超过本次连接的字节上限");
      return;
    }
    this.enqueue({ type: "write", data, ...(typed ? { typed: true } : {}) }, bytes);
  }

  /**
   * Queue a terminal size change.
   * @param {number} cols - new columns.
   * @param {number} rows - new rows.
   */
  resize(cols, rows) {
    if (this.closed || !this.writable) return;
    if (!Number.isSafeInteger(cols) || !Number.isSafeInteger(rows) || cols < 2 || rows < 1) return;
    cols = Math.min(cols, this.maxCols);
    rows = Math.min(rows, this.maxRows);
    this.enqueue({ type: "resize", cols, rows }, 0);
  }

  /**
   * Record one Host acknowledgement and release its queued bytes.
   * @param {{sequence: number, refusal?: string}} frame - Host acknowledgement.
   * @returns {string|undefined} the refusal reason when input was refused.
   */
  acknowledge(frame) {
    if (this.closed) return undefined;
    const pending = this.pending.get(frame.sequence);
    if (frame.sequence !== this.acknowledged + 1 || pending === undefined) {
      this.fail("终端输入的确认顺序不连续");
      return undefined;
    }
    this.acknowledged = frame.sequence;
    this.bytes -= pending.inputBytes;
    this.bufferedBytes -= pending.frameBytes;
    this.inFlightBytes -= pending.frameBytes;
    this.pending.delete(frame.sequence);
    if (frame.refusal !== undefined) this.writable = false;
    this.flush();
    return frame.refusal;
  }

  /** Stop accepting input after the attachment ended. */
  close() {
    this.closed = true;
    this.queued.length = 0;
    this.pending.clear();
  }

  enqueue(command, inputBytes) {
    const next = { ...command, sequence: this.sequence + 1 };
    const frameBytes = Buffer.byteLength(JSON.stringify(next), "utf8") + (this.window?.frameOverheadBytes ?? 0);
    if (this.bufferedBytes + frameBytes > this.maxBufferedBytes
      || (this.window !== undefined && frameBytes > this.window.maxBytes)) {
      this.fail("终端输入超过本次连接的缓冲上限");
      return;
    }
    this.sequence = next.sequence;
    this.bytes += inputBytes;
    this.bufferedBytes += frameBytes;
    this.queued.push({ command: next, inputBytes, frameBytes });
    this.flush();
  }

  flush() {
    while (!this.closed && this.writable && this.queued.length > 0) {
      const next = this.queued[0];
      if (this.window !== undefined && this.inFlightBytes + next.frameBytes > this.window.maxBytes) return;
      this.queued.shift();
      try {
        this.send(next.command);
      } catch (error) {
        this.fail(error instanceof Error ? error.message : String(error));
        return;
      }
      this.pending.set(next.command.sequence, { inputBytes: next.inputBytes, frameBytes: next.frameBytes });
      this.inFlightBytes += next.frameBytes;
    }
  }

  fail(message) {
    if (this.closed) return;
    this.closed = true;
    this.onFailure(new Error(message));
  }
}

/**
 * Release one terminal frame only after its bridge write settles. Cancellation
 * releases the attachment independently of a stalled shared stdout writer.
 * @param {(message: object) => void|Promise<void>} emit - shared bridge writer.
 * @param {object} message - one ordered terminal frame envelope.
 * @param {AbortSignal} signal - attachment lifetime.
 * @returns {Promise<void>} delivery or attachment cancellation.
 */
export async function deliverTerminalFrame(emit, message, signal) {
  signal.throwIfAborted();
  let onAbort;
  try {
    await new Promise((resolve, reject) => {
      onAbort = () => reject(signal.reason);
      signal.addEventListener("abort", onAbort, { once: true });
      Promise.resolve().then(() => {
        signal.throwIfAborted();
        return emit(message);
      }).then(resolve, reject);
    });
  } finally {
    signal.removeEventListener("abort", onAbort);
  }
}

/**
 * One async uplink queue read by the Gateway's attach invocation.
 * @returns {{push: (item: object) => void, end: () => void, [Symbol.asyncIterator]: () => AsyncGenerator<object>}}
 */
export function terminalUplink() {
  const items = [];
  let ended = false;
  let wake;
  return {
    push(item) {
      if (ended) return;
      items.push(item);
      wake?.();
      wake = undefined;
    },
    end() {
      ended = true;
      wake?.();
      wake = undefined;
    },
    async *[Symbol.asyncIterator]() {
      while (true) {
        if (items.length > 0) {
          yield items.shift();
          continue;
        }
        if (ended) return;
        await new Promise((resolve) => { wake = resolve; });
      }
    },
  };
}
