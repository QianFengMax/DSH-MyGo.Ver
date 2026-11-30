import readline from "node:readline";
import { existsSync, mkdirSync } from "node:fs";
import { join, resolve } from "node:path";
import { randomUUID } from "node:crypto";
import { createAdministration } from "./administration.mjs";
import { installNativeServices } from "./native_services.mjs";
import { createNativePlatform } from "./native_platform.mjs";
import { officialModule, resolveNativeProfile } from "./native_profile.mjs";
import { eventWithAttachmentPaths, withAttachmentPaths } from "./presentation.mjs";
import { createSessionOperations } from "./session_operations.mjs";

const runtimeRoot = process.env.DSH_RUNTIME_ROOT;
if (!runtimeRoot) throw new Error("DSH_RUNTIME_ROOT is required");
const homeOverride = process.env.DSH_RUNTIME_HOME;
if (!homeOverride) throw new Error("DSH_RUNTIME_HOME must point to application-owned isolated state");
const dshHome = resolve(homeOverride);
const agentsHome = resolve(process.env.DSH_RUNTIME_AGENTS_HOME ?? join(dshHome, "agents"));
const cwdDefault = resolve(process.env.DSH_RUNTIME_CWD ?? process.cwd());
const managementHome = process.env.DSH_RUNTIME_MANAGEMENT_HOME;
const administration = process.env.DSH_RUNTIME_ADMINISTRATION === "1";
mkdirSync(agentsHome, { recursive: true });
process.env.DSH_HOME = dshHome;
process.env.DSH_AGENTS_HOME = agentsHome;
process.env.DSH_PERMISSION_MODE = process.env.DSH_PERMISSION_MODE ?? "workspace-write";
if (process.env.DSH_RUNTIME_INHERIT_CREDENTIALS !== "1") {
  for (const name of Object.keys(process.env)) {
    if (/(_API_KEY|_AUTH_TOKEN|_ACCESS_TOKEN|_SECRET|_CREDENTIALS?|_ACCESS_KEY_ID|^GH_TOKEN$|^GITHUB_TOKEN$)/i.test(name)) delete process.env[name];
  }
}

const bootURL = officialModule(runtimeRoot, "dsh", "lib/profile-boot.js");
const envSnapshot = {
  get(name) {
    const value = process.env[name];
    return value === undefined ? undefined : { value, source: "process" };
  },
  getFrom(name, sources) {
    return sources.includes("process") ? this.get(name) : undefined;
  },
};

let root;
let shutdown;
let admin;
let platform;
let sessionOperations;
const requests = new Map();
const followers = new Map();
const followCursors = new Map();
const childAddresses = new Map();
const controlController = new AbortController();
const pendingApprovals = new Map();
const pendingQuestions = new Map();
let outputTail = Promise.resolve();
let closing = false;
let analyticsMountError = "";

function emit(value) {
  outputTail = outputTail.then(() => new Promise((resolveOutput) => {
    process.stdout.write(JSON.stringify(value) + "\n", resolveOutput);
  })).catch(() => {});
  return outputTail;
}
function emitEvent(event) { emit({ kind: "event", event }); }
function jsonError(error) {
  if (error && typeof error === "object") {
    return {
      code: typeof error.code === "string" ? error.code : "runtime/error",
      message: typeof error.message === "string" ? error.message : String(error),
      details: error.details ?? undefined,
    };
  }
  return { code: "runtime/error", message: String(error) };
}
function textFrom(value) {
  if (typeof value === "string") return value;
  if (Array.isArray(value)) return value.map(textFrom).filter(Boolean).join("");
  if (!value || typeof value !== "object") return "";
  if (typeof value.text === "string") return value.text;
  if (typeof value.content === "string") return value.content;
  if (Array.isArray(value.content)) return textFrom(value.content);
  if (value.message) return textFrom(value.message);
  if (value.chunk) return textFrom(value.chunk);
  return "";
}
function roleFor(type, data) {
  if (type === "user/message") return data?.source?.kind === "user" ? "user" : "";
  if (type === "assistant/message") return "assistant";
  if (type === "system/message") return "system";
  if (type === "developer/message") return "developer";
  if (type === "tool/result" || type === "tool/ptc-dispatch-start" || type === "tool/ptc-dispatch") return "tool";
  return data?.message?.role ?? data?.role ?? "";
}
// Durable envelopes stay unchanged; resolved paths are a UI-only sidecar.
function eventWithPaths(event) {
  return eventWithAttachmentPaths(event, root.attachments);
}
function chunkWithPaths(frame) {
  const content = frame?.chunk?.type === "block-end" ? [frame.chunk.block] : undefined;
  return withAttachmentPaths(frame, content, root.attachments);
}
const presentationEventTypes = new Set([
  "user/message", "assistant/message", "assistant/attempt", "tool/call", "tool/result",
  "tool/ptc-dispatch-start", "tool/ptc-dispatch",
  "turn/start", "turn/end", "step/start", "step/end", "todo/write", "goal/change",
  "tool-workflow/run-start", "tool-workflow/agent-start",
  "tool-workflow/agent-end", "tool-workflow/run-end",
]);
function isPresentationEvent(event) {
  return presentationEventTypes.has(event?.type) && (event.type !== "user/message" || roleFor(event.type, event.data) === "user");
}
function snapshotWithPaths(frame) {
  const records = frame.records.map((record) => ({ ...record, event: eventWithPaths(record.event) }));
  const opening = frame.assistantStream?.activeAttempt;
  if (!opening) return { ...frame, records };
  return {
    ...frame, records,
    assistantStream: {
      ...frame.assistantStream,
      activeAttempt: { ...opening, stream: opening.stream.map(chunkWithPaths) },
    },
  };
}
function eventToPublic(sessionId, event) {
  const data = event?.data;
  return {
    sessionId,
    type: event?.type ?? "",
    seq: event?.seq,
    time: event?.time,
    role: roleFor(event?.type, data),
    text: textFrom(data),
    toolName: event?.type === "tool/call" || event?.type === "tool/ptc-dispatch-start" || event?.type === "tool/ptc-dispatch" ? data?.name : (data?.toolName ?? data?.call?.toolName ?? data?.tool?.name),
    callId: event?.type === "tool/call" ? data?.callId : event?.type === "tool/ptc-dispatch-start" || event?.type === "tool/ptc-dispatch" ? data?.subCallId : data?.message?.source?.callId,
    status: event?.type === "tool/result" ? (data?.message?.isError ? "error" : "done") : event?.type === "tool/ptc-dispatch" ? (data?.isError ? "error" : "done") : (data?.status ?? (event?.type === "turn/start" ? "running" : undefined)),
    raw: eventWithPaths(event),
  };
}
function eventFromFrame(sessionId, frame) {
  if (frame.type === "event") return eventToPublic(sessionId, frame.event);
  return {
    sessionId, type: "assistant-stream", time: frame.frame?.time,
    role: "assistant", text: textFrom(frame.frame?.chunk), status: frame.frame?.type,
    raw: { ...frame, frame: chunkWithPaths(frame.frame) },
  };
}
function messageFromEvent(event) {
  const data = event?.data;
  const role = roleFor(event?.type, data);
  const text = textFrom(data);
  if (!isPresentationEvent(event) && !(text && (role === "system" || role === "developer"))) return undefined;
  return {
    id: `${event.seq}`, role, text, createdAt: event.time,
    status: event.type === "tool/result" && data?.message?.isError || event.type === "tool/ptc-dispatch" && data?.isError ? "error" : "done",
    type: event.type, raw: eventWithPaths(event),
  };
}
function summaryToSession(summary, messages = [], subagents = undefined) {
  return {
    id: summary.sessionId,
    cwd: summary.cwd ?? "",
    title: summary.title ?? "",
    state: summary.running ? "running" : (summary.agentAvailable ? "ready" : "cold"),
    updatedAt: summary.updatedAt,
    blank: summary.blank === true,
    ...(typeof summary.projections?.values?.agentPreset === "string"
      ? { agentPreset: summary.projections.values.agentPreset } : {}),
    // A child Session is not a top-level sidebar row (tree.ts sessionVisible
    // hides `origin === 'subagent'`). The list still reports the row, marked,
    // so the parent's running-child totals above keep their list round trip.
    ...(summary.origin === "subagent" ? { origin: "subagent" } : {}),
    // Direct subagent children and how many of them have a running Agent, so
    // the sidebar can show the official running-subagent indicator per parent.
    ...(subagents === undefined || subagents.length === 0 ? {} : {
      subagentCount: subagents.length,
      runningSubagentCount: subagents.filter((child) => child.running).length,
    }),
    messages,
  };
}
// A child Session's list summary carries its direct parent and its live Agent.
// The subagent catalog itself is not a summary projection: `subagentCatalog`
// omits the `wire.summary` flag, so a list row never carries it. Deriving the
// rows from child summaries keeps one list round trip.
function subagentsByParent(items) {
  const byParent = new Map();
  for (const item of items) {
    if (item.origin !== "subagent" || !item.parentSessionId) continue;
    const children = byParent.get(item.parentSessionId) ?? [];
    children.push({ id: item.sessionId, running: item.running === true });
    byParent.set(item.parentSessionId, children);
  }
  return byParent;
}
function projectCwd(value) {
  const cwd = resolve(value || cwdDefault);
  const left = process.platform === "win32" ? cwd.toLowerCase() : cwd;
  const right = process.platform === "win32" ? cwdDefault.toLowerCase() : cwdDefault;
  if (left !== right) throw new Error(`this DSH runtime is scoped to ${cwdDefault}; create a new client for ${cwd}`);
  return cwd;
}
async function inspectSession(id, address) {
  const inspection = await root.sessionController.inspect(id);
  const meta = inspection.meta;
  if (meta.origin === "subagent" && (!address || meta.parentSession !== address.parentSessionId)) {
    throw Object.assign(new Error("This child session requires its owning parent"), { code: "subagent/unauthorized" });
  }
  const messages = inspection.events.map(messageFromEvent).filter(Boolean);
  return {
    id: meta.id, cwd: meta.cwd ?? "", title: "",
    state: root.agents.get(meta.id) ? "ready" : "cold",
    updatedAt: inspection.events.at(-1)?.time ?? meta.createdAt, messages,
  };
}
// A child Session is only readable under its direct-parent address. Default to
// the address recorded by open-subagent; callers that already hold one (the
// open-subagent path itself) pass it explicitly.
async function assertSession(id, address = childAddresses.get(id)) {
  const session = await inspectSession(id, address);
  projectCwd(session.cwd);
  return session;
}
// The Host exposes Session fork and content search as business methods on the
// session-controller service, not as client-object calls:
//   fork(request)            packages/api/session-controller/src/index.ts:422-433
//                            -> src/commands.ts:230 -> {sessionId: childId}
//   search(request, signal)  src/index.ts:268-272 -> src/list.ts:168
//                            -> {items: [{sessionId, snippet}], hasMore}
// The generated Remote routes declare the same requests and values
// (lib/typert.remote-client.d.ts:23,32,48,57). The installed 0.2.1-rc.5 build
// carries the same methods (lib/index.js:3206 fork, 3075 search) and request
// fields (lib/types/types.d.ts:319-330 SessionForkRequest, 274-282 search).
// The Host fork request has no title field. The official client increments an
// inherited durable title after the fork and renames the child
// (lib/types/client/sessions/service.js:339-358); increaseTitle reproduces
// that client-side rule here because the bridge calls the Host service
// directly. The rule itself is increasedForkTitle (same file:61-71).
function increasedForkTitle(title) {
  const ascii = /^(.*?)\((\d+)\)$/u.exec(title);
  if (ascii?.[1] !== undefined && ascii[2] !== undefined) return `${ascii[1]}(${BigInt(ascii[2]) + 1n})`;
  const fullWidth = /^(.*?)（(\d+)）$/u.exec(title);
  if (fullWidth?.[1] !== undefined && fullWidth[2] !== undefined) return `${fullWidth[1]}（${BigInt(fullWidth[2]) + 1n}）`;
  return `${title} (1)`;
}
async function forkSourceTitle(sessionId) {
  const result = await root.sessionController.list({});
  const item = result.items.find((entry) => entry.sessionId === sessionId);
  const title = item?.projections?.values?.title;
  return typeof title === "string" && title !== "" ? title : undefined;
}
async function checkChildAddress(address) {
  // Ask the same official journal reader used by Web to verify the durable
  // descriptor and continuation mode. A -1 cut reads no transcript rows and
  // neither this check nor follow resumes an Agent.
  await root.sessionController.page({ address, throughSeq: -1, maxMessages: 1 }, controlController.signal);
}
async function prepareChildPrompt(address) {
  if (root.agents.get(address.parentSessionId)) return;
  const parent = await root.sessionController.resolveAgent(address.parentSessionId);
  if (parent.error) {
    throw Object.assign(new Error(parent.error.message ?? "The parent session is unavailable"), { code: parent.error.code });
  }
}
async function stopFollower(id) {
  const controller = followers.get(id);
  if (!controller) return;
  followers.delete(id);
  controller.abort();
}
function startFollower(id, address = { kind: "session", sessionId: id }) {
  void stopFollower(id).then(async () => {
    const controller = new AbortController();
    followers.set(id, controller);
    try {
      const stream = root.sessionController.follow({
        address, maxMessages: 500, assistantStream: true,
      }, controller.signal);
      for await (const frame of stream) {
        if (controller.signal.aborted) break;
        if (frame.type === "snapshot") {
          followCursors.set(id, frame.cursor);
          emitEvent({ sessionId: id, type: "snapshot", status: "ready", seq: frame.cursor, raw: snapshotWithPaths(frame) });
          const pending = frame.projections?.values?.userQuestions?.active ?? [];
          for (const question of pending) {
            emitEvent({ sessionId: id, type: "question", callId: question.callId, questions: question.questions, status: question.state });
          }
        } else {
          if (typeof frame?.seq === "number") followCursors.set(id, frame.seq);
          else if (typeof frame?.event?.seq === "number") followCursors.set(id, frame.event.seq);
          emitEvent(eventFromFrame(id, frame));
        }
      }
    } catch (error) {
      if (!controller.signal.aborted) emitEvent({ sessionId: id, type: "error", status: "error", error: jsonError(error) });
    } finally {
      if (followers.get(id) === controller) followers.delete(id);
    }
  });
}
function startControl() {
  void (async () => {
    try {
      for await (const frame of root.sessionController.control(controlController.signal)) {
        if (controlController.signal.aborted) break;
        sessionOperations?.projection(frame);
        if (frame.type === 'projection') {
          emitEvent({sessionId: frame.sessionId, type: 'projection', seq: frame.seq, raw: frame});
        } else if (frame.type === 'baseline') {
          for (const [sessionId, projections] of Object.entries(frame.value.projections ?? {})) {
            emitEvent({sessionId, type: 'projection-baseline', seq: projections.asOfSeq, raw: {type:'projection-baseline',projections}});
          }
        }
      }
    } catch (error) {
      if (!controlController.signal.aborted) console.error('Native session control:', jsonError(error).message);
    }
  })();
}
function interactionEvent(kind, request) {
  return {
    sessionId: request?.agent?.session?.id ?? request?.agent?.id ?? "",
    type: kind, callId: request?.callId ?? request?.wait?.callId, questions: request?.questions,
    toolName: request?.toolName, reason: request?.reason,
    timed: request?.wait?.timed === true,
  };
}
function installInteractions() {
  globalThis.__DSH_NATIVE_INTERACTIONS = {
    approval(request, next) {
      const callId = request?.callId;
      if (!callId) return next();
      if (request.signal?.aborted) return "cancelled";
      emitEvent(interactionEvent("approval", request));
      return new Promise((resolveApproval) => {
        const onAbort = () => {
          pendingApprovals.delete(String(callId));
          resolveApproval("cancelled");
        };
        request.signal?.addEventListener("abort", onAbort, { once: true });
        pendingApprovals.set(String(callId), {
          sessionId: request.agent?.session?.id,
          resolve: (outcome) => {
            request.signal?.removeEventListener("abort", onAbort);
            resolveApproval(outcome);
          },
        });
      });
    },
    question(request, next) {
      const callId = request?.callId ?? request?.wait?.callId;
      if (!callId) return next();
      const questionEvent = { ...interactionEvent("question", { ...request, callId }), timed: request?.wait?.timed === true };
      emitEvent(questionEvent);
      return new Promise((resolveQuestion, rejectQuestion) => {
        let entry;
        const settleWait = () => {
          request.signal?.removeEventListener("abort", onAbort);
          entry?.waitController?.abort();
        };
        const onAbort = () => {
          settleWait();
          if (request.signal?.reason?.code === "ASK_TIMED_OUT") {
            entry.continued = true;
            emitEvent({ ...questionEvent, status: "continued" });
          } else {
            pendingQuestions.delete(String(callId));
          }
          rejectQuestion(request.signal?.reason ?? new Error("question request cancelled"));
        };
        entry = {
          sessionId: request.agent?.session?.id,
          agent: request.agent,
          continued: false,
          waitController: null,
          resolve: (answer) => {
            settleWait();
            resolveQuestion(answer);
          },
          // The Client's countdown ended: reject the waterfall with the code the
          // Host maps to a pending result, then keep the call answerable through
          // the continued answer path.
          reject: (error) => {
            settleWait();
            if (error?.code === "ASK_TIMED_OUT") {
              entry.continued = true;
              emitEvent({ ...questionEvent, status: "continued" });
            } else {
              pendingQuestions.delete(String(callId));
            }
            rejectQuestion(error);
          },
        };
        request.signal?.addEventListener("abort", onAbort, { once: true });
        pendingQuestions.set(String(callId), entry);
        if (request.wait?.timed && request.agent) {
          // attachWait yields the Host-computed remaining duration before this
          // Client starts its local countdown.
          entry.waitController = new AbortController();
          void (async () => {
            try {
              for await (const frame of root.userQuestions.attachWait(request.agent, callId, entry.waitController.signal)) {
                if (entry.continued) break;
                emitEvent({ sessionId: entry.sessionId, type: "question-wait", callId, remainingMs: frame.remainingMs });
              }
            } catch {
              // A closed wait stream is an ordinary settlement, not a bridge error.
            }
          })();
        }
      });
    },
  };
}
async function handle(command, signal = controlController.signal) {
  if (administration && command.op !== "call" && command.op !== "close" && command.op !== "inspect-quit" && command.op !== "quiesce-account-tasks" && command.op !== "platform-prepare" && command.op !== "platform-release") {
    throw Object.assign(new Error("Use the owning project runtime for sessions"), { code: "native/wrong-runtime" });
  }
  switch (command.op) {
    case "platform-prepare":
    case "platform-release": {
      if (!administration || !platform) throw Object.assign(new Error("Use the account Host for Platform pages"), { code: "native/wrong-runtime" });
      const expected = command.op === "platform-prepare" ? 2 : 1;
      if (!Array.isArray(command.args) || command.args.length !== expected) throw Object.assign(new Error("Invalid Platform request"), { code: "native/bad-request" });
      return command.op === "platform-prepare" ? platform.prepare(...command.args) : platform.release(...command.args);
    }
    case "call": return admin.call(command.service, command.method, command.args, signal);
    case "export-session": return admin.exportSession(command.sessionId, command.exportFormat, command.outputPath, command.includeDescendants === true, signal);
    case "inspect-quit": return admin.inspectQuit(signal);
    case "session-call": return sessionOperations.call(command.sessionId, command.method, command.args ?? [], signal);
    case "session-attach": return sessionOperations.attach(command.streamId, command.sessionId, command.args?.[0], signal);
    case "session-connect": return sessionOperations.setConnected(command.streamId, command.args?.[0] === true, signal);
    case "session-detach": return sessionOperations.detach(command.streamId);
    case "session-page": return sessionOperations.page(command.streamId, command.args?.[0] ?? {}, signal);
    case "terminal-attach": return admin.attachTerminal(command.sessionId, command.terminalId, command.streamId);
    case "terminal-input": return admin.terminalInput(command.streamId, command.input, command.data, command.cols, command.rows);
    case "terminal-detach": return admin.detachTerminal(command.streamId);
    case "quiesce-account-tasks": return admin.quiesceAccountTasks(command.requestId);
    case "list": {
      const result = await root.sessionController.list({});
      const cwd = projectCwd(command.cwd);
      const children = subagentsByParent(result.items);
      return result.items
        .filter((item) => resolve(item.cwd ?? cwdDefault) === cwd)
        .map((item) => {
          const title = item.projections?.values?.title;
          return summaryToSession(
            { ...item, title: typeof title === "string" ? title : "" },
            [],
            children.get(item.sessionId),
          );
        });
    }
    case "session-create":
    case "create": {
      const cwd = projectCwd(command.cwd);
      const result = await root.sessionController.create({
        cwd,
        ...(typeof command.sessionId === "string" && command.sessionId !== "" ? { sessionId: command.sessionId } : {}),
        ...(typeof command.agentPreset === "string" && command.agentPreset !== "" ? { agentPreset: command.agentPreset } : {}),
      });
      const session = await inspectSession(result.sessionId);
      if (typeof result.agentPreset === "string") session.agentPreset = result.agentPreset;
      if (command.op === "create") startFollower(result.sessionId);
      return session;
    }
    case "open": {
      const expectedCwd = projectCwd(command.cwd);
      const session = await inspectSession(command.sessionId);
      if (resolve(session.cwd || cwdDefault) !== expectedCwd) throw new Error(`session ${command.sessionId} belongs to ${session.cwd}, not ${expectedCwd}`);
      startFollower(command.sessionId);
      return session;
    }
    case "session-fork": {
      // Fork one cold-readable exact event prefix into a new ordinary Session.
      // The source must belong to this runtime's project, like every other
      // session-addressed operation. An omitted atSeq selects the Host's latest
      // completed-turn prefix; allowMigration=false makes the Host preflight a
      // required source migration instead of starting one (types.d.ts:319-330).
      const sourceId = command.sessionId;
      if (typeof sourceId !== "string" || sourceId === "") {
        throw Object.assign(new Error("session id is required"), { code: "native/bad-request" });
      }
      if (command.atSeq !== undefined && command.atSeq !== null
        && (!Number.isSafeInteger(command.atSeq) || command.atSeq <= 0)) {
        throw Object.assign(new Error("atSeq must be a positive event sequence"), { code: "native/bad-request" });
      }
      for (const flag of ["increaseTitle", "allowMigration"]) {
        if (command[flag] !== undefined && command[flag] !== null && typeof command[flag] !== "boolean") {
          throw Object.assign(new Error(`${flag} must be a boolean`), { code: "native/bad-request" });
        }
      }
      await assertSession(sourceId, childAddresses.get(sourceId));
      const forkRequest = { sessionId: sourceId };
      if (command.atSeq !== undefined && command.atSeq !== null) forkRequest.atSeq = command.atSeq;
      if (typeof command.allowMigration === "boolean") forkRequest.allowMigration = command.allowMigration;
      const forked = await root.sessionController.fork(forkRequest);
      const childId = forked?.sessionId;
      if (typeof childId !== "string" || childId === "") throw new Error("the Host did not return a forked session id");
      if (command.increaseTitle !== true) return { childId };
      const sourceTitle = await forkSourceTitle(sourceId);
      if (sourceTitle === undefined) return { childId };
      try {
        const renamed = await root.sessionController.rename({ sessionId: childId, title: increasedForkTitle(sourceTitle) });
        return { childId, title: renamed.title };
      } catch (error) {
        // The Host created the child before the rename, exactly as the official
        // client does; keep the child addressable in the error details.
        throw Object.assign(new Error(`forked session ${childId} but its title rename failed: ${jsonError(error).message}`), {
          code: typeof error?.code === "string" ? error.code : "gateway/internal",
          details: { childId },
        });
      }
    }
    case "session-search": {
      // Search the Host's visible message content without resuming an Agent.
      // The Host fixes the result bound at 20 (types.d.ts:179-182), so limit
      // can only narrow that page; hasMore also reports a local truncation.
      if (typeof command.query !== "string" || command.query.trim() === "") {
        throw Object.assign(new Error("search query is required"), { code: "native/bad-request" });
      }
      let limit = 0;
      if (command.limit !== undefined && command.limit !== null) {
        if (!Number.isSafeInteger(command.limit) || command.limit < 1 || command.limit > 20) {
          throw Object.assign(new Error("limit must be between 1 and 20"), { code: "native/bad-request" });
        }
        limit = command.limit;
      }
      const value = await root.sessionController.search({ query: command.query }, signal);
      const items = Array.isArray(value?.items) ? value.items : [];
      const hasMore = value?.hasMore === true;
      if (limit > 0 && items.length > limit) return { items: items.slice(0, limit), hasMore: true };
      return { items, hasMore };
    }
    case "open-subagent": {
      const expectedCwd = projectCwd(command.cwd);
      const { sessionId: childSessionId, parentSessionId } = command;
      if (!parentSessionId || !childSessionId || childSessionId === parentSessionId) throw new Error("A distinct parent and child session are required");
      const address = { kind: "subagent", parentSessionId, childSessionId, mode: "continuable" };
      await assertSession(parentSessionId);
      await checkChildAddress(address);
      const session = await assertSession(childSessionId, address);
      if (resolve(session.cwd) !== expectedCwd) throw new Error("The child session belongs to another project");
      childAddresses.set(childSessionId, address);
      startFollower(childSessionId, address);
      return session;
    }
    case "history": return assertSession(command.sessionId, childAddresses.get(command.sessionId));
    case "probe": {
      // Native capability probe. These are the exact services and tool the
      // runtime-data surfaces read; a missing one is reported to the UI as a
      // gap instead of being papered over.
      let presentTool = false;
      try { presentTool = Boolean(root.get("tools")?.get("present")); } catch { /* Optional service lookup. */ }
      return {
        jobController: Boolean(root.get("jobController")),
        messageFeedback: Boolean(root.get("messageFeedback")),
        workspaceChanges: Boolean(root.get("workspaceChanges")),
        presentTool,
        productAnalytics: Boolean(root.get("productAnalytics")),
        productTelemetry: Boolean(root.get("productTelemetry")),
        otel: Boolean(root.get("otel")),
        analyticsMountError,
      };
    }
    case "changes-events": {
      // `workspace/changes` carries only the turn number; the summary and
      // comparison stay on the Host. The adapter exposes the announcements so
      // the Go client can address `workspaceChanges/summary` without folding a
      // client-side projection of the Session log.
      await assertSession(command.sessionId, childAddresses.get(command.sessionId));
      const inspection = await root.sessionController.inspect(command.sessionId);
      const changes = [];
      for (const event of inspection.events ?? []) {
        if (event?.type !== "workspace/changes") continue;
        const turn = event.data?.turn;
        if (!Number.isSafeInteger(event.seq) || !Number.isSafeInteger(turn) || turn < 1) continue;
        changes.push({ seq: event.seq, turn });
      }
      return changes;
    }
    case "send": {
      const address = childAddresses.get(command.sessionId);
      await assertSession(command.sessionId, address);
      const requestId = String(command.promptId || randomUUID());
      const content = [{ type: "text", text: String(command.prompt ?? "") }];
    for (const attachment of Array.isArray(command.attachments) ? command.attachments : []) {
      if (!attachment || attachment.type !== "file" || typeof attachment.receiptId !== "string") continue;
      content.push({ type: "file", receiptId: attachment.receiptId });
    }
      const delivery = command.mode === "steer" ? "steer" : "queue";
      if (address) {
        await prepareChildPrompt(address);
        const { parentSessionId, childSessionId, mode } = address;
        return admin.promptChild({ requestId, parentSessionId, childSessionId, mode, delivery, content }, signal);
      }
      return root.fileUploads.prompt({ requestId, sessionId: command.sessionId, mode: delivery, content }, signal);
    }
    case "page": {
      await assertSession(command.sessionId, childAddresses.get(command.sessionId));
      const cursor = followCursors.get(command.sessionId);
      if (cursor === undefined) throw Object.assign(new Error("The session has no follow cursor yet"), { code: "native/not-ready" });
      const address = childAddresses.get(command.sessionId) ?? { kind: "session", sessionId: command.sessionId };
      return root.sessionController.page({
        address,
        throughSeq: cursor,
        ...(Number.isSafeInteger(command.beforeSeq) && command.beforeSeq > 0 ? { beforeSeq: command.beforeSeq } : {}),
        ...(Number.isSafeInteger(command.maxMessages) && command.maxMessages > 0 ? { maxMessages: command.maxMessages } : {}),
      }, controlController.signal);
    }
    case "tool-schema": {
      const tools = root.get("tools");
      if (!tools || typeof tools.get !== "function" || !command.name) return { found: false };
      const agent = command.sessionId ? root.agents?.get?.(command.sessionId) : undefined;
      let definition;
      try { definition = agent ? tools.get(command.name, agent) : tools.get(command.name); } catch { definition = undefined; }
      if (!definition) { try { definition = tools.get(command.name); } catch { definition = undefined; } }
      if (!definition) return { found: false };
      return {
        found: true,
        definition: {
          name: definition.name,
          description: definition.description,
          parameters: definition.parameters,
          output: definition.output?.schema,
        },
      };
    }
    case "analytics-enabled": {
      const analytics = root.get("productAnalytics");
      return { enabled: Boolean(analytics && analytics.enabled) };
    }
    case "analytics-report": {
      const analytics = root.get("productAnalytics");
      if (!analytics || !analytics.enabled) return { accepted: false };
      await analytics.report(command.action);
      return { accepted: true };
    }
    case "queue-update": {
      await assertSession(command.sessionId);
      if (!command.itemId || !command.action || typeof command.action !== "object") {
        throw Object.assign(new Error("Invalid queue action"), { code: "native/bad-request" });
      }
      return root.sessionController.updateQueue({
        sessionId: command.sessionId,
        itemId: command.itemId,
        action: command.action,
      });
    }
    case "cancel": {
      const address = childAddresses.get(command.sessionId);
      if (address) return root.subagents.interruptByParent(address.childSessionId, address.parentSessionId, address.mode);
      await assertSession(command.sessionId);
      return root.sessionController.cancel({ sessionId: command.sessionId });
    }
    case "timeout-question": {
      const callId = String(command.callId);
      const pending = pendingQuestions.get(callId);
      if (!pending) return { accepted: false };
      pending.reject(Object.assign(new Error("ask_user_question timed out before the user answered"), { code: "ASK_TIMED_OUT" }));
      return { accepted: true };
    }
    case "answer-question": {
      const callId = String(command.callId);
      const pending = pendingQuestions.get(callId);
      if (pending) {
        if (command.sessionId && pending.sessionId && pending.sessionId !== command.sessionId) throw new Error("question belongs to a different session");
        if (pending.continued) {
          const accepted = root.userQuestions.answer(pending.agent, callId, command.answer);
          if (!accepted) throw new Error(`unknown or no longer pending question ${callId}`);
          pendingQuestions.delete(callId);
          emitEvent({ sessionId: pending.sessionId, type: "question-resolved", callId });
          return { accepted: true, continued: true };
        }
        pendingQuestions.delete(callId);
        pending.resolve(command.answer);
        emitEvent({ sessionId: pending.sessionId, type: "question-resolved", callId });
        return { accepted: true, continued: false };
      }
      const resolved = await root.sessionController.resolveAgent(command.sessionId);
      const agent = resolved?.agent ?? resolved;
      if (!agent) throw new Error(`session ${command.sessionId} is not active yet`);
      const accepted = root.userQuestions.answer(agent, callId, command.answer);
      if (!accepted) throw new Error(`unknown or no longer pending question ${callId}`);
      emitEvent({ sessionId: command.sessionId, type: "question-resolved", callId });
      return { accepted: true, continued: true };
    }
    case "answer-approval": {
      const callId = String(command.callId);
      const pending = pendingApprovals.get(callId);
      if (!pending) throw new Error(`unknown pending approval ${callId}`);
      if (command.sessionId && pending.sessionId && pending.sessionId !== command.sessionId) throw new Error("approval belongs to a different session");
      pendingApprovals.delete(callId);
      pending.resolve(command.outcome === "allowed-once" ? "allowed-once" : command.outcome === "cancelled" ? "cancelled" : "rejected");
      emitEvent({ sessionId: pending.sessionId, type: "approval-resolved", callId });
      return { accepted: true };
    }
    case "close": {
      closing = true; sessionOperations?.close(); controlController.abort(); connectorWatch?.abort(); for (const controller of followers.values()) controller.abort(); followers.clear();
      // The SDK's own shutdown is bounded at 5s and then exits the process, but
      // it only starts once these settle. A teardown that never settles (seen
      // after a terminal exits on its own) would otherwise keep the runtime, and
      // the app's quit, waiting forever: bound each step and start the SDK bound.
      const bounded = (work, ms) => Promise.race([
        Promise.resolve().then(work).catch(() => {}),
        new Promise(resolve => setTimeout(resolve, ms)),
      ]);
      try { await bounded(() => platform?.close(), 2000); await bounded(() => admin?.close(), 2000); }
      finally {
        if (shutdown) {
          void shutdown.shutdown(0);
          // The SDK sets its exit code once the tree disposes, but a handle left
          // by a shell that exited on its own (observed with a ConPTY child)
          // keeps Node's loop alive and the process never ends. The parent waits
          // for this process, so bound it: reply is already out, teardown started.
          setTimeout(() => process.exit(0), 6000);
        }
      }
      return { closed: true };
    }
    default: throw new Error(`unknown operation ${command.op}`);
  }
}

installInteractions();
// The browser bundle composes message feedback as a web-app row; the native
// profile has no browser plane, so the conversation's Like/Dislike controls
// mount the same official service with the same note limit
// (packages/bundle/web-app/cordis.patch.yml:61-64, maxNoteBytes: 8192).
// Availability is probed rather than assumed: an installed runtime without
// the package keeps booting and the controls report that the capability is
// absent instead of recording a rating nowhere.
function runtimePackage(pkg) {
  return join(runtimeRoot, "node_modules", "@deepseek-ai", pkg, "package.json");
}
async function mountMessageFeedback() {
  if (administration || root.get("messageFeedback")) return;
  if (!existsSync(runtimePackage("dsh-message-feedback"))) return;
  try {
    const { default: MessageFeedback } = await import(officialModule(runtimeRoot, "dsh-message-feedback"));
    await root.plugin(MessageFeedback, { maxNoteBytes: 8192 });
  } catch (error) {
    console.error("Native message feedback:", jsonError(error).message);
  }
}
// The Web app mounts `job-controller` as a host row
// (packages/bundle/web-app/cordis.patch.yml:125-127) over the `jobs` service
// the base bundle already mounts. The native profile composes no Web rows, so
// the bridge mounts the same Typert Remote when the runtime ships it; the
// jobs section then reads the real `job/list` roster and `job/kill`.
async function mountJobController() {
  if (administration || root.get("jobController")) return;
  if (!existsSync(runtimePackage("dsh-api-job-controller"))) return;
  try {
    const { default: JobController } = await import(officialModule(runtimeRoot, "dsh-api-job-controller"));
    await root.plugin(JobController);
  } catch (error) {
    console.error("Native job controller:", jsonError(error).message);
  }
}
// `workspace/changes` is a Session event appended by this host plugin; its
// summary and per-file comparison stay on the same process under
// `ctx.workspaceChanges` (packages/bundle/web-app/cordis.patch.yml:352-357).
async function mountWorkspaceChanges() {
  if (administration || root.get("workspaceChanges")) return;
  if (!existsSync(runtimePackage("dsh-workspace-changes"))) return;
  try {
    const workspaceChanges = await import(officialModule(runtimeRoot, "dsh-workspace-changes"));
    await root.plugin(workspaceChanges, { maxFiles: 500 });
  } catch (error) {
    console.error("Native workspace changes:", jsonError(error).message);
  }
}
// The official `present` tool appends `deliverables/presented`, the event the
// delivery cards fold. The Web app mounts it per Agent preset; the native
// profile has no preset composition, so it mounts the same tool on the root.
async function mountPresentTool() {
  if (administration) return;
  if (!existsSync(runtimePackage("dsh-tool-present"))) return;
  try {
    const present = await import(officialModule(runtimeRoot, "dsh-tool-present"));
    await root.plugin(present, { maxFiles: 8 });
  } catch (error) {
    console.error("Native present tool:", jsonError(error).message);
  }
}
// Desktop analytics is a Host plugin plus the OTel provider it reports
// through (packages/client/product-analytics/src/index.ts). The native profile
// composes no Web rows, so mount both when the installed runtime ships them;
// report() is a no-op while the Host policy is disabled or a provider is absent.
async function mountProductAnalytics() {
  if (administration || root.get("productAnalytics")) return;
  if (existsSync(runtimePackage("dsh-host-product-telemetry-otel"))) {
    try {
      const { default: ProductTelemetry } = await import(officialModule(runtimeRoot, "dsh-host-product-telemetry-otel"));
      const version = process.env.DSH_CLIENT_VERSION || process.env.DSH_MYGO_APP_VERSION || "dev";
      await root.plugin(ProductTelemetry, {
        serviceName: "deepseek-harness-desktop",
        serviceVersion: version,
        scheduledDelayMillis: 30000,
        timeoutMillis: 15000,
        exportTimeoutMillis: 20000,
        shutdownTimeoutMillis: 2000,
        ...(process.env.DSH_PRODUCT_ANALYTICS_OTLP_URL ? { endpoint: process.env.DSH_PRODUCT_ANALYTICS_OTLP_URL } : {}),
      });
    } catch (error) {
      analyticsMountError = "product telemetry: " + jsonError(error).message;
      console.error("Native product telemetry:", jsonError(error).message);
    }
  }
  if (!root.get("productTelemetry")) return;
  if (!existsSync(runtimePackage("dsh-client-product-analytics"))) return;
  try {
    const { default: ProductAnalytics } = await import(officialModule(runtimeRoot, "dsh-client-product-analytics"));
    await root.plugin(ProductAnalytics, {
      enabled: true,
      appVersion: process.env.DSH_CLIENT_VERSION || process.env.DSH_MYGO_APP_VERSION || "dev",
    });
  } catch (error) {
    analyticsMountError = "product analytics: " + jsonError(error).message;
    console.error("Native product analytics:", jsonError(error).message);
  }
}
const { runProfile } = await import(bootURL);
const launch = await resolveNativeProfile(runtimeRoot, dshHome, managementHome);
const booted = await runProfile({ ...launch, environment: envSnapshot, args: [] });
root = booted.ctx; shutdown = booted.shutdown;
// The loopback origin the profile's host-webserver bound, when it mounted one. A
// plugin whose UI is a React bundle registers its API routes there, and the
// native shell's web view reaches them through this address. Empty means the
// composition has no HTTP transport, which is the default for this shell.
const ofmOrigin = (() => {
  try {
    const server = root.get("webServer");
    return server && typeof server.getOrigin === "function" ? server.getOrigin() : "";
  } catch {
    return "";
  }
})();
if (!root.get("sessionController") || !root.get("typertGateway")) throw new Error("The installed SDK did not activate required native services");
admin = await createAdministration(root, {
  runtimeRoot, administration, managed: managementHome !== undefined, managedHome: managementHome ?? dshHome, assertSession, emitEvent,
  emitStream: ({ streamId, ...message }) => emit({ kind: "stream", id: streamId, ...message }),
});
if (administration) {
  const { platformClientHeaders } = await import(officialModule(runtimeRoot, "dsh-deepseek-account"));
  platform = createNativePlatform(root, { emitEvent, platformClientHeaders });
}
// Host services the installed runtime does not ship. They mount on the plane
// that owns their data: Session reading on the project runtime, connector
// accounts on the administration runtime that loads enabled bundles.
await installNativeServices(root, { administration });
// The Plugins page follows connector accounts through the official watch
// stream (ui-connector-account/src/index.ts:105-135). The native protocol is
// request/response, so this runtime subscribes once and forwards each frame as
// one event; the shell applies it with the same validator the Web client uses.
let connectorWatch;
if (administration) {
  const accounts = root.get("connectorAccounts");
  if (accounts) {
    const controller = new AbortController();
    connectorWatch = controller;
    void (async () => {
      try {
        for await (const frame of accounts.watch(controller.signal)) {
          if (controller.signal.aborted) break;
          emitEvent({ type: "connector-accounts", raw: frame });
        }
      } catch (error) {
        if (!controller.signal.aborted) console.error("Native connector accounts:", jsonError(error).message);
      }
    })();
  }
}
if (!administration) {
  await mountMessageFeedback();
  await mountJobController();
  await mountWorkspaceChanges();
  await mountPresentTool();
  await mountProductAnalytics();
  root.on("api-session/status", (id, running) => { const event = { sessionId: id, type: "status", status: running ? "running" : "ready" }; emitEvent(event); sessionOperations?.event(event); });
  root.on("api-session/error", (id, message) => { const event = { sessionId: id, type: "error", status: "error", error: { code: "agent/error", message } }; emitEvent(event); sessionOperations?.event(event); });
  sessionOperations = createSessionOperations({ root, admin, assertSession, prepareChildPrompt, addressOf: id => childAddresses.get(id) ?? {kind:"session",sessionId:id}, eventFromFrame, snapshotWithPaths, eventWithPaths, emit, lifetime: controlController.signal });
  startControl();
}
// Reuse the official Host registry, which owns the release fixed into its artifact.
// A native connection owns one Host process; its release cannot change in-place.
const moduleRegistry = root.get("clientModules");
if (!moduleRegistry) throw new Error("native modules: official Host registry failed to activate");
emit({ kind: "ready", profile: launch.profile, home: dshHome, moduleRelease: moduleRegistry.graph().release, apiOrigin: ofmOrigin });

const input = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
input.on("line", (line) => {
  if (closing || !line.trim()) return;
  let command;
  try { command = JSON.parse(line); } catch (error) { emit({ kind: "response", id: "", ok: false, error: jsonError(error) }); return; }
  if (command.op === "request-cancel") {
    const controller = requests.get(String(command.targetRequestId));
    if (controller) {
      if (Object.hasOwn(command, "reason")) controller.abort(command.reason);
      else controller.abort();
    }
    return;
  }
  const id = String(command.requestId);
  const controller = new AbortController();
  requests.set(id, controller);
  const signal = AbortSignal.any([controller.signal, controlController.signal]);
  // Never await a request in the line listener: its cancellation must remain readable.
  Promise.resolve().then(() => handle(command, signal)).then((value) => emit({ kind: "response", id, ok: true, value }), (error) => emit({ kind: "response", id, ok: false, error: jsonError(error) })).finally(() => { if (requests.get(id) === controller) requests.delete(id); });
});
input.on("close", () => { if (!closing) void handle({ op: "close" }); });
