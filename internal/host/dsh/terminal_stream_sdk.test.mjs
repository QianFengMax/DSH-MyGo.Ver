import assert from "node:assert/strict";
import test from "node:test";
import { mkdtempSync, mkdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { officialModule, resolveNativeProfile } from "./native_profile.mjs";
import { createAdministration } from "./administration.mjs";

const runtime = process.env.DSH_MYGO_RUNTIME_ROOT;

test("installed profile carries protocol replies and person input through a real terminal", { skip: !runtime, timeout: 90_000 }, async (t) => {
  const { default: TerminalController } = await import(officialModule(runtime, "dsh-api-terminal-controller"));
  const hasAgentTerminals = typeof TerminalController.prototype.openForAgent === "function";
  const scratch = mkdtempSync(join(tmpdir(), "mygo-terminal-agent-"));
  const project = join(scratch, "project");
  mkdirSync(project);
  process.env.DSH_HOME = join(scratch, "state");
  process.env.DSH_AGENTS_HOME = join(scratch, "agents");
  process.env.DSH_TELEMETRY_DISABLED = "1";
  process.env.DSH_PERMISSION_MODE = "danger-full-access";
  for (const key of Object.keys(process.env)) {
    if (/(_API_KEY|_AUTH_TOKEN|_ACCESS_TOKEN|_SECRET|_CREDENTIALS?|^GH_TOKEN$|^GITHUB_TOKEN$)/i.test(key)) delete process.env[key];
  }
  const environment = {
    get(name) { const value = process.env[name]; return value === undefined ? undefined : { value, source: "process" }; },
    getFrom(name, sources) { return sources.includes("process") ? this.get(name) : undefined; },
  };
  const { runProfile } = await import(officialModule(runtime, "dsh", "lib/profile-boot.js"));
  const launch = await resolveNativeProfile(runtime, process.env.DSH_HOME);
  globalThis.__DSH_NATIVE_INTERACTIONS = { approval: (_request, next) => next(), question: (_request, next) => next() };
  const { ctx: root } = await runProfile({ ...launch, environment, args: [] });
  let admin;
  let terminalId;
  t.after(async () => {
    try {
      await admin?.close();
      if (terminalId) await controller.close(agent, terminalId);
    } finally {
      await root.fiber.dispose();
      rmSync(scratch, { recursive: true, force: true });
    }
  });
  const { sessionId } = await root.sessionController.create({ cwd: project });
  const resolved = await root.sessionController.resolveAgent(sessionId);
  if (resolved.error) throw resolved.error;
  const agent = resolved.agent;
  const controller = root.get("terminalController");
  const signal = new AbortController().signal;
  if (hasAgentTerminals) {
    terminalId = (await controller.openForAgent(agent, { title: "Agent terminal input", cols: 80, rows: 24, cwd: project, policy: { mode: "danger-full-access" }, preferredShells: [] }, signal)).id;
  } else {
    t.diagnostic("installed SDK predates openForAgent; this test uses a user shell, agent takeover requires a newer runtime");
    terminalId = "native-protocol-person-test";
    await controller.create(agent, { id: terminalId, cols: 80, rows: 24 }, signal);
  }
  const info = () => controller.list(sessionId).find(row => row.id === terminalId);
  const frames = [];
  let wake;
  admin = await createAdministration(root, { runtimeRoot: runtime, administration: false, managed: false, assertSession: async () => agent.session, emitEvent() {}, emitStream(message) { frames.push(message); wake?.(); wake = undefined; } });
  const wait = async (predicate) => {
    for (;;) {
      const failed = frames.find(message => message.error);
      if (failed) throw new Error(failed.error.message);
      const found = frames.find(predicate);
      if (found) return found;
      await new Promise(resolve => { wake = resolve; });
    }
  };
  await admin.attachTerminal(sessionId, terminalId, "agent-source-test");
  await wait(message => message.frame?.type === "snapshot");
  admin.terminalInput("agent-source-test", "write", "\x1b[1;1R");
  // drain through a subsequent acknowledged resize before observing control.
  admin.terminalInput("agent-source-test", "resize", undefined, 81, 24);
  await wait(message => message.frame?.info?.cols === 81);
  if (hasAgentTerminals) assert.equal(info().control, "agent", "automatic DSR reply must not take user control");
  const personMarker = "agent-person-input";
  const personCommand = "node -e \"process.stdout.write(['agent','person','input'].join('-')+String.fromCharCode(10))\"\r";
  admin.terminalInput("agent-source-test", "typed", personCommand);
  if (hasAgentTerminals) {
    await wait(message => message.frame?.info?.control === "user");
    assert.equal(info().control, "user", "the first person input permanently transfers control");
  }
  let output = "";
  await wait(message => { if (message.frame?.type === "output") output += message.frame.data; return output.includes(personMarker); });
  admin.detachTerminal("agent-source-test");

  const eventually = async (predicate, message) => {
    const deadline = Date.now() + 20_000;
    while (!predicate()) {
      if (Date.now() >= deadline) assert.fail(message);
      await new Promise(resolve => setTimeout(resolve, 10));
    }
  };
  const attachWithWriter = async (emitStream) => createAdministration(root, {
    runtimeRoot: runtime, administration: false, managed: false,
    assertSession: async () => agent.session, emitEvent() {}, emitStream,
  });

  await t.test("a slow bridge cannot consume later state or done before its frame settles", async () => {
    let release;
    const gate = new Promise(resolve => { release = resolve; });
    const messages = [];
    const slow = await attachWithWriter(message => {
      messages.push(message);
      return messages.length === 1 ? gate : undefined;
    });
    try {
      await slow.attachTerminal(sessionId, terminalId, "slow-state");
      await eventually(() => messages.length > 0, "missing blocked snapshot");
      assert.equal(messages[0].frame.type, "snapshot");
      slow.terminalInput("slow-state", "resize", undefined, 82, 25);
      await eventually(() => info().cols === 82, "resize RPC did not settle while output was blocked");
      // A separate gateway request must also stay usable while this writer waits.
      const environment = await slow.call("terminal", "environment", [sessionId]);
      assert.ok(environment.maxBufferedBytes > 0);
      await new Promise(resolve => setImmediate(resolve));
      assert.equal(messages.length, 1, "attach eagerly drained later frames into the blocked bridge");
      release();
      await eventually(() => messages.some(message => message.frame?.info?.cols === 82), "state did not follow the released snapshot");
    } finally {
      release();
      slow.detachTerminal("slow-state");
      await slow.close();
    }
  });

  await t.test("detaching a blocked writer releases its attachment for immediate reuse", async () => {
    const messages = [];
    let blocked = true;
    const slow = await attachWithWriter(message => {
      messages.push(message);
      return blocked ? new Promise(() => {}) : undefined;
    });
    try {
      await slow.attachTerminal(sessionId, terminalId, "slow-close");
      await eventually(() => messages.length > 0, "missing blocked baseline");
      slow.detachTerminal("slow-close");
      blocked = false;
      // The cancelled delivery must leave the loop and release its hold even
      // though its old writer Promise will never settle.
      let reattached = false;
      const deadline = Date.now() + 5_000;
      while (!reattached) {
        try {
          await slow.attachTerminal(sessionId, terminalId, "slow-close");
          reattached = true;
        } catch (error) {
          if (!/already open/.test(error.message) || Date.now() >= deadline) throw error;
          await new Promise(resolve => setTimeout(resolve, 10));
        }
      }
      await eventually(() => messages.length > 1, "reattached snapshot never arrived");
      assert.equal(messages[1].frame.type, "snapshot");
      assert.equal(messages[1].frame.writable, true);
      assert.equal(messages.some(message => message.done), false, "explicit detach must not emit a spurious done/error");
    } finally {
      slow.detachTerminal("slow-close");
      await slow.close();
    }
  });

  await t.test("slow output fails explicitly and reconnect restores the persistent screen", async () => {
    let release;
    const gate = new Promise(resolve => { release = resolve; });
    const messages = [];
    const slow = await attachWithWriter(message => {
      messages.push(message);
      return messages.length === 1 ? gate : undefined;
    });
    // A second, fast attachment observes real PTY output, proving the shell
    // finished producing more than the official follower budget before release.
    const observed = [];
    const observer = await attachWithWriter(message => { observed.push(message); });
    const marker = "terminal-slow-screen-recovered";
    try {
      await slow.attachTerminal(sessionId, terminalId, "slow-overflow");
      await eventually(() => messages.length > 0, "missing blocked baseline");
      await observer.attachTerminal(sessionId, terminalId, "fast-observer");
      await eventually(() => observed.some(message => message.frame?.type === "snapshot"), "missing observer baseline");
      const limit = (await observer.call("terminal", "environment", [sessionId])).maxBufferedBytes;
      const shell = info().shell.path.toLowerCase();
      const bytes = Math.max(limit * 2, 4 * 1024 * 1024);
      const command = /pwsh|powershell/.test(shell)
        ? "('x' * " + bytes + "); echo " + marker + "\r"
        : "node -e " + JSON.stringify("process.stdout.write('x'.repeat(" + bytes + ")+String.fromCharCode(10)+'" + marker + "'+String.fromCharCode(10))") + "\r";
      observer.terminalInput("fast-observer", "typed", command);
      let outputBytes = 0;
      let markerSeen = false;
      let index = 0;
      await eventually(() => {
        for (; index < observed.length; index++) {
          const frame = observed[index].frame;
          if (frame?.type === "output") {
            outputBytes += Buffer.byteLength(frame.data);
            if (outputBytes > limit && frame.data.includes(marker)) markerSeen = true;
          }
        }
        return markerSeen;
      }, "real PTY did not emit a full over-budget burst");
      assert.ok(outputBytes > limit);
      assert.equal(messages.length, 1, "slow attachment queued an unbounded bridge tail");
      release();
      await eventually(() => messages.some(message => message.done), "slow follower never reported its overflow");
      const done = messages.find(message => message.done);
      assert.ok(done.error, "capacity failure was silently reported as normal completion");
      assert.match(done.error.message, /buffer|consumer|reconnect/i);
      assert.equal(info().state, "running", "slow consumer killed the persistent shell");
      observer.detachTerminal("fast-observer");
      const recovered = [];
      const reconnect = await attachWithWriter(message => { recovered.push(message); });
      try {
        await reconnect.attachTerminal(sessionId, terminalId, "overflow-recovery");
        await eventually(() => recovered.some(message => message.frame?.type === "snapshot"), "missing reconnect snapshot");
        assert.match(recovered.find(message => message.frame?.type === "snapshot").frame.screen, new RegExp(marker));
      } finally {
        reconnect.detachTerminal("overflow-recovery");
        await reconnect.close();
      }
    } finally {
      release();
      slow.detachTerminal("slow-overflow");
      observer.detachTerminal("fast-observer");
      await slow.close();
      await observer.close();
    }
  });
});
