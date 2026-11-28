import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { createRequire, stripTypeScriptTypes } from "node:module";
import { pathToFileURL } from "node:url";
import { runInNewContext } from "node:vm";
import { Writable } from "node:stream";
import { createAdministration } from "./administration.mjs";
import { officialModule } from "./native_profile.mjs";

const runtime = process.env.DSH_MYGO_RUNTIME_ROOT;
const require = createRequire(import.meta.url);

async function dependencies() {
  const { Context } = await import(pathToFileURL(require.resolve("@deepseek-ai/cordis", { paths: [runtime] })).href);
  // Exercise the supplied official follower, including its byte accounting and
  // fail/finish/close behavior; only the external PTY/gateway is a test driver.
  const source = readFileSync(new URL("../../../.research/upstream/dsh-full/packages/api/terminal-controller/src/stream.ts", import.meta.url), "utf8")
    .replace("'@deepseek-ai/dsh-deque'", JSON.stringify(officialModule(runtime, "dsh-deque")));
  const js = stripTypeScriptTypes(source, { mode: "transform" });
  const { TerminalFollower } = await import("data:text/javascript;base64," + Buffer.from(js).toString("base64"));
  return { Context, TerminalFollower };
}

function gate() {
  let resolve;
  const promise = new Promise(yes => { resolve = yes; });
  return { promise, resolve };
}
async function settle() {
  for (let i = 0; i < 5; i++) await new Promise(resolve => setImmediate(resolve));
}
async function until(predicate, message) {
  const deadline = Date.now() + 2_000;
  while (!predicate()) {
    if (Date.now() >= deadline) assert.fail(message);
    await new Promise(resolve => setTimeout(resolve, 5));
  }
}

async function fixture(t, emitStream, maxBytes = 256) {
  const { Context, TerminalFollower } = await dependencies();
  const root = new Context();
  const followers = [];
  let holds = 0;
  let screen = "baseline";
  const info = { id: "terminal", state: "running", cols: 80, rows: 24 };
  root.provide("typertGateway", {
    async invoke() { return { maxBufferedBytes: maxBytes }; },
    async stream({ method, signal }) {
      if (method === "retain") return (async function* () {
        holds++;
        try {
          yield {};
          await new Promise(resolve => {
            signal.addEventListener("abort", resolve, { once: true });
            if (signal.aborted) resolve();
          });
        } finally { holds--; }
      })();
      const follower = new TerminalFollower(maxBytes);
      followers.push(follower);
      follower.push({ type: "snapshot", screen, info, writable: true });
      return follower.read(signal);
    },
  });
  let create = createAdministration;
  if (process.env.DSH_TERMINAL_TEST_EAGER === "1") {
    // Reproduce the prior consumption bug in memory, without changing a shared
    // source file while another agent builds the integration tree.
    const source = readFileSync(new URL("./administration.mjs", import.meta.url), "utf8")
      .replaceAll(/from "(\.\/[^"]+)"/g, (_, path) => "from " + JSON.stringify(new URL(path, import.meta.url).href))
      .replace("const emitFrame = (frame) => deliverTerminalFrame(emitStream, { streamId, frame }, lifetimeSignal);", "const emitFrame = (frame) => { emitStream({ streamId, frame }); };")
      .replaceAll("await emitFrame(", "emitFrame(");
    ({ createAdministration: create } = await import("data:text/javascript;base64," + Buffer.from(source + "\n//# sourceURL=terminal-eager-regression.mjs").toString("base64")));
  }
  const admin = await create(root, {
    runtimeRoot: runtime, administration: false, managed: false,
    assertSession: async () => ({}), emitEvent() {}, emitStream,
  });
  t.after(async () => { await admin.close(); await root.fiber.dispose(); });
  return { admin, followers, info, get holds() { return holds; }, set screen(value) { screen = value; } };
}

test("terminal forwarding waits for each bridge write and drains the exit tail before done", { skip: !runtime }, async t => {
  const messages = [];
  const pending = [];
  const f = await fixture(t, message => {
    messages.push(message);
    const next = gate(); pending.push(next); return next.promise;
  });
  t.after(() => { for (const next of pending) next.resolve(); });
  await f.admin.attachTerminal("session", "terminal", "ordered");
  await until(() => messages.length === 1, "missing baseline");
  f.followers[0].push({ type: "output", sequence: 1, data: "尾部" });
  f.followers[0].push({ type: "state", info: { ...f.info, state: "exited", exitCode: 7 }, writable: false });
  f.followers[0].finish();
  assert.equal((await f.admin.call("terminal", "environment", ["session"])).maxBufferedBytes, 256);
  await settle();
  assert.equal(messages.length, 1, "later frames entered the bridge before baseline consumption");
  pending[0].resolve();
  await until(() => messages.length >= 2, "missing output");
  assert.equal(messages[1].frame.data, "尾部");
  await settle(); assert.equal(messages.length, 2);
  pending[1].resolve();
  await until(() => messages.length >= 3, "missing exit state");
  assert.equal(messages[2].frame.info.exitCode, 7);
  await settle(); assert.equal(messages.length, 3, "done overtook the final exit state");
  pending[2].resolve();
  await until(() => messages.length >= 4, "missing done");
  assert.deepEqual(messages[3], { streamId: "ordered", done: true });
  pending[3].resolve();
  await until(() => f.holds === 0, "finished attachment retained its hold");
});

test("a slow bridge leaves capacity enforcement upstream and reconnects from a fresh snapshot", { skip: !runtime }, async t => {
  const blocked = gate();
  const messages = [];
  const f = await fixture(t, message => { messages.push(message); return messages.length === 1 ? blocked.promise : undefined; });
  t.after(blocked.resolve);
  await f.admin.attachTerminal("session", "terminal", "overflow");
  await until(() => messages.length > 0, "missing baseline");
  const follower = f.followers[0];
  const frame = { type: "output", data: "你".repeat(20) };
  for (let i = 0; i < 10; i++) { follower.push(frame); await settle(); }
  assert.equal(follower.active, false, "eager adapter consumption bypassed the cumulative follower budget");
  assert.equal(messages.length, 1, "terminal filled an unbounded shared stdout tail");
  f.screen = "snapshot-after-overflow";
  blocked.resolve();
  await until(() => messages.some(message => message.done), "missing overflow end");
  const done = messages.find(message => message.done);
  assert.match(done.error.message, /consumer exceeded its buffer; reconnect/);
  await until(() => f.holds === 0, "failed attachment retained its hold");
  assert.equal(f.info.state, "running");
  await f.admin.attachTerminal("session", "terminal", "reconnected");
  await until(() => messages.some(message => message.streamId === "reconnected"), "missing reconnect snapshot");
  const baseline = messages.find(message => message.streamId === "reconnected").frame;
  assert.equal(baseline.type, "snapshot");
  assert.equal(baseline.screen, "snapshot-after-overflow");
  f.admin.detachTerminal("reconnected");
});

test("close releases a blocked terminal writer and permits the same stream id again", { skip: !runtime }, async t => {
  const messages = [];
  let blocked = true;
  const f = await fixture(t, message => { messages.push(message); return blocked ? new Promise(() => {}) : undefined; });
  await f.admin.attachTerminal("session", "terminal", "close");
  await until(() => messages.length > 0, "missing baseline");
  f.admin.detachTerminal("close");
  await until(() => f.holds === 0, "detach waited for shared stdout instead of releasing its hold");
  blocked = false;
  await f.admin.attachTerminal("session", "terminal", "close");
  await until(() => messages.length > 1, "missing replacement baseline");
  assert.equal(messages[1].frame.type, "snapshot");
  assert.equal(messages.some(message => message.done), false);
  f.admin.detachTerminal("close");
});


test("bridge emit completion bounds each terminal while unrelated responses keep their place", { skip: !runtime }, async t => {
  const writes = [];
  const callbacks = [];
  const stdout = new Writable({ write(chunk, _encoding, callback) {
    writes.push(JSON.parse(chunk.toString())); callbacks.push(callback);
  } });
  const bridge = readFileSync(new URL("./bridge.mjs", import.meta.url), "utf8");
  let source = bridge.slice(bridge.indexOf("let outputTail ="), bridge.indexOf("function emitEvent"));
  if (process.env.DSH_TERMINAL_TEST_EMIT_NO_COMPLETION === "1") source = source.replace("return outputTail;", "");
  const emit = runInNewContext(source + "; emit", { process: { stdout } });
  const f = await fixture(t, ({ streamId, ...message }) => emit({ kind: "stream", id: streamId, ...message }));
  await f.admin.attachTerminal("session", "terminal", "bridge");
  await until(() => writes.length === 1, "baseline did not reach stdout");
  f.followers[0].push({ type: "output", data: "after-response" });
  await settle();
  const response = emit({ kind: "response", id: "unrelated", ok: true });
  assert.equal(typeof response?.then, "function", "bridge emit hid write completion from terminal consumers");
  callbacks[0]();
  await until(() => writes.length >= 2, "unrelated response did not reach stdout");
  assert.equal(writes[1].kind, "response", "terminal prefilled the shared output chain ahead of another RPC");
  callbacks[1]();
  await response;
  await until(() => writes.length >= 3, "terminal did not resume after unrelated response");
  assert.equal(writes[2].frame.data, "after-response");
  callbacks[2]();
  f.admin.detachTerminal("bridge");
});
