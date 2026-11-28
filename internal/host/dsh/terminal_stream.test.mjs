import assert from "node:assert/strict";
import { TerminalAttachment, deliverTerminalFrame, terminalUplink } from "./terminal_stream.mjs";

function attachment(options = {}) {
  const sent = [];
  const failures = [];
  const value = new TerminalAttachment({
    send: (command) => sent.push(command),
    onFailure: (error) => failures.push(error.message),
    ...options,
  });
  return { value, sent, failures };
}

{
  const { value, sent, failures } = attachment();
  value.reset(true, undefined);
  value.write("a", true);
  value.resize(100, 30);
  assert.deepEqual(sent, [
    { type: "write", data: "a", typed: true, sequence: 1 },
    { type: "resize", cols: 100, rows: 30, sequence: 2 },
  ]);
  assert.equal(value.acknowledge({ sequence: 1 }), undefined);
  assert.equal(value.acknowledge({ sequence: 2 }), undefined);
  assert.equal(failures.length, 0);
}

{
  const { value, sent, failures } = attachment({ maxCols: 40, maxRows: 10 });
  value.reset(true, undefined);
  value.resize(999, 999);
  value.write("after-resize", true);
  assert.deepEqual(sent, [
    { type: "resize", cols: 40, rows: 10, sequence: 1 },
    { type: "write", data: "after-resize", typed: true, sequence: 2 },
  ]);
  value.acknowledge({ sequence: 1 });
  value.acknowledge({ sequence: 2 });
  assert.equal(failures.length, 0);
  assert.equal(value.closed, false);
}

{
  const { value, sent, failures } = attachment();
  value.reset(true, { maxBytes: 1000, frameOverheadBytes: 0 });
  value.write("a", true);
  assert.equal(sent.length, 1);
  value.update(false);
  value.write("b", true);
  assert.equal(sent.length, 1, "a read-only attachment drops input");
  value.update(true);
  value.write("b", true);
  value.acknowledge({ sequence: 1 });
  assert.deepEqual(sent[1], { type: "write", data: "b", typed: true, sequence: 2 });
  assert.equal(failures.length, 0);
}

{
  const { value, sent, failures } = attachment();
  value.reset(true, { maxBytes: 18, frameOverheadBytes: 0 });
  value.write("aa");
  value.write("bb");
  assert.equal(sent.length, 0, "the encoded frame exceeds the carrier window");
  assert.equal(failures.length, 1);
  assert.match(failures[0], /缓冲上限/);
}

{
  const { value, sent, failures } = attachment();
  value.reset(true, undefined);
  value.write("a", true);
  assert.equal(value.acknowledge({ sequence: 2 }), undefined);
  assert.equal(failures.length, 1);
  assert.match(failures[0], /确认顺序/);
}

{
  const { value, sent, failures } = attachment();
  value.reset(true, undefined);
  value.write("a", true);
  assert.equal(value.acknowledge({ sequence: 1, refusal: "read-only" }), "read-only");
  value.write("b", true);
  assert.equal(sent.length, 1);
  assert.equal(failures.length, 0);
}

{
  const uplink = terminalUplink();
  const seen = [];
  const reading = (async () => {
    for await (const item of uplink) seen.push(item);
  })();
  uplink.push(1);
  uplink.push(2);
  uplink.end();
  await reading;
  assert.deepEqual(seen, [1, 2]);
}

// Protocol reports never transfer control; explicit keyboard/paste input does.
{
  const { value, sent, failures } = attachment();
  value.reset(true, undefined);
  value.write("\x1b[1;1R");
  value.write("\x1b[?1;2c");
  value.write("你好", true);
  assert.deepEqual(sent, [
    { type: "write", data: "\x1b[1;1R", sequence: 1 },
    { type: "write", data: "\x1b[?1;2c", sequence: 2 },
    { type: "write", data: "你好", typed: true, sequence: 3 },
  ]);
  value.close();
  value.write("must not replay", true);
  value.resize(120, 40);
  assert.equal(sent.length, 3);
  assert.deepEqual(failures, []);
}

// A cancelled delivery must release the terminal even if stdout never drains.
{
  const controller = new AbortController();
  let release;
  let emitted;
  const started = new Promise(resolve => { emitted = resolve; });
  const pending = deliverTerminalFrame(() => {
    emitted();
    return new Promise(resolve => { release = resolve; });
  }, { frame: { type: "output", data: "tail" } }, controller.signal);
  await started;
  const reason = new Error("terminal detached");
  controller.abort(reason);
  await assert.rejects(pending, error => error === reason);
  release();
}
{
  const controller = new AbortController();
  controller.abort(new Error("already detached"));
  let writes = 0;
  await assert.rejects(deliverTerminalFrame(() => { writes++; }, {}, controller.signal), /already detached/);
  assert.equal(writes, 0);
  await assert.rejects(deliverTerminalFrame(() => { throw new Error("write failed"); }, {}, new AbortController().signal), /write failed/);
}

console.log("terminal attachment checks passed");
