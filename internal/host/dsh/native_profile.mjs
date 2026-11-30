import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const requiredHost = [
  ["client-modules", "@deepseek-ai/dsh-client-modules"],
  ["workspace", "@deepseek-ai/dsh-workspace"],
  ["native-session-stats", "@deepseek-ai/dsh-session-stats"],
  ["file-uploads", "./file-uploads.mjs"],
  ["bridge-interactions", "./interactions.mjs"],
  ["session-controller", "@deepseek-ai/dsh-api-session-controller", "        nativeOpen: false\n"],
  ["settings-controller", "@deepseek-ai/dsh-api-settings-controller"],
  ["account-controller", "@deepseek-ai/dsh-api-account-controller"],
  ["plugin-inventory", "@deepseek-ai/dsh-host-plugin-inventory"],
  ["schedule", "@deepseek-ai/dsh-schedule"],
  ["api-remotes", "@deepseek-ai/dsh-api-remotes"],
];

const managedHost = [
  ["agent-preset-registry", "@deepseek-ai/dsh-agent-preset-registry", "        default: standard\n"],
  ["cordis-host-runner", "@deepseek-ai/dsh-cordis-host-runner"],
  ["cordis-inspect-providers", "@deepseek-ai/dsh-tool-cordis/host"],
  ["subagent-model-selection-settings", "@deepseek-ai/dsh-tool-subagent/model-selection-settings"],
  // These are the published *host* entries registering official settings
  // schemas. No client bundles, connection plugins, or Web launcher mount.
  ["ui-theme", "@deepseek-ai/dsh-client-ui-theme"],
  ["locale", "@deepseek-ai/dsh-client-locale"],
  ["ui-chat", "@deepseek-ai/dsh-client-ui-chat"],
  ["ui-conversation", "@deepseek-ai/dsh-client-ui-conversation"],
  ["ui-settings", "@deepseek-ai/dsh-client-ui-settings"],
  ["ui-settings-account", "@deepseek-ai/dsh-client-ui-settings-account"],
];

const shellSettings = ["tool-bash", "tool-pwsh", "tool-jobs", "tool-fs", "tool-fs-search", "skill-filesystem", "tool-skill", "command-goal", "tool-goal", "plan-mode", "compaction-basic", "command-compact", "tool-result-pruner", "tool-subagent-control", "tool-subagent-list-agents", "tool-subagent", "tool-subagent-fork", "workflow-ptc", "tool-workflow", "agent-instructions", "tool-todo", "tool-web"];

// The official Host plugin (packages/client/file-upload/src/index.ts) mounts a
// Typert remote service and a `connection` HTTP route. The native profile mounts
// no connection plugin, so this adapter owns the same storage semantics through
// the services the Host does provide: agents, attachments, commands and events.
const fileUploads = `import { randomUUID } from "node:crypto";
export const name = "file-uploads";
export const inject = ["agents", "attachments"];
export function apply(ctx) {
  const staged = new WeakMap();
  const agentResolution = { resolver: undefined };
  const stagedOf = (agent) => {
    let map = staged.get(agent.session);
    if (map === undefined) { map = new Map(); staged.set(agent.session, map); }
    return map;
  };
  const attachmentError = (message, reason) => Object.assign(new Error(message), { code: "session/attachment-invalid", reason });
  const resolveAgent = async (sessionId) => {
    const live = ctx.agents.get(sessionId);
    if (live !== undefined) return live;
    if (agentResolution.resolver === undefined) {
      throw Object.assign(new Error("session is not attached"), { code: "session/not-found", sessionId });
    }
    return agentResolution.resolver(sessionId);
  };
  const assertOrdinary = (agent) => {
    if (agent.session.header.origin === "subagent") {
      throw attachmentError("subagent conversations do not accept file uploads", "SUBAGENT_FILE_UNSUPPORTED");
    }
  };
  const stage = (agent, attachment, encodedImage) => {
    if (ctx.agents.get(agent.id) !== agent) {
      throw Object.assign(new Error("session was disposed before its file upload completed"), { code: "session/not-found", sessionId: agent.id });
    }
    const receiptId = randomUUID();
    stagedOf(agent).set(receiptId, { attachment, encodedImage });
    return receiptId;
  };
  // rc.5 resolves file receipts to the bare FileAttachmentRef and adds its own
  // file discriminant. Image receipts use prompt() below, which keeps them images.
  const resolve = (agent, receiptId) => {
    const part = staged.get(agent.session)?.get(receiptId)?.attachment;
    return part?.type === "file" ? part.attachment : undefined;
  };
  const retire = (session, requestId) => {
    const map = staged.get(session);
    if (map === undefined) return;
    for (const [receiptId, upload] of map) {
      if (upload.requestId === requestId) map.delete(receiptId);
    }
    if (map.size === 0) staged.delete(session);
  };
  const chunks = async (data, limit, signal) => {
    const parts = [];
    let length = 0;
    for await (const part of data) {
      if (signal !== undefined) signal.throwIfAborted();
      length += part.byteLength;
      if (limit !== undefined && length > limit) throw attachmentError("Image exceeds the configured byte limit.", "IMAGE_TOO_LARGE");
      parts.push(part);
    }
    const bytes = new Uint8Array(length);
    let offset = 0;
    for (const part of parts) { bytes.set(part, offset); offset += part.byteLength; }
    return bytes;
  };
  ctx.provide("fileUploads", {
    registerAgentResolver(fn) {
      if (agentResolution.resolver !== undefined) throw new Error("file-upload: Agent resolver is already registered");
      agentResolution.resolver = fn;
      return () => { if (agentResolution.resolver === fn) agentResolution.resolver = undefined; };
    },
    async upload(agent, request, signal) {
      if (signal !== undefined) signal.throwIfAborted();
      assertOrdinary(agent);
      const file = await ctx.attachments.admitEncodedFile({
        data: request.data,
        ...(request.name === undefined ? {} : { name: request.name }),
      });
      return { receiptId: stage(agent, { type: "file", attachment: file }), file };
    },
    async uploadStream(request) {
      const agent = await resolveAgent(request.sessionId);
      assertOrdinary(agent);
      const file = await ctx.attachments.saveFileStream({
        data: request.data,
        ...(request.signal === undefined ? {} : { signal: request.signal }),
        ...(request.name === undefined ? {} : { name: request.name }),
      });
      return { receiptId: stage(agent, { type: "file", attachment: file }), file };
    },
    async uploadImageStream(request) {
      const agent = await resolveAgent(request.sessionId);
      assertOrdinary(agent);
      const limits = ctx.attachments.imageLimits;
      const mediaType = limits.mediaTypes.find((type) => type === request.mediaType);
      if (mediaType === undefined) throw attachmentError("Image type is not accepted by this deployment.", "UNSUPPORTED_IMAGE_TYPE");
      const data = await chunks(request.data, limits.maxBytes, request.signal);
      const refs = await ctx.attachments.saveImages([{
        data,
        mediaType,
        ...(request.name === undefined ? {} : { name: request.name }),
      }]);
      const encodedImage = { type: "image", mediaType: request.mediaType, data: Buffer.from(data).toString("base64"), ...(refs[0].name === undefined ? {} : { name: refs[0].name }) };
      return { receiptId: stage(agent, { type: "image", attachment: refs[0], encodedBytes: data.byteLength }, encodedImage), image: refs[0] };
    },
    resolve,
    // The installed rc.5 controller supports encoded image admission but treats
    // every receipt as a file. Translate image receipts before that boundary and
    // bind their lifetime to the same accepted user request as ordinary receipts.
    async prompt(request, signal) {
      if (signal !== undefined) signal.throwIfAborted();
      const agent = await resolveAgent(request.sessionId);
      const imageReceipts = [];
      const content = request.content.map(part => {
        if (part?.type !== "file") return part;
        const upload = staged.get(agent.session)?.get(part.receiptId);
        if (upload?.encodedImage === undefined) return part;
        imageReceipts.push(part.receiptId);
        return upload.encodedImage;
      });
      if (imageReceipts.length === 0) return ctx.get("sessionController").prompt(request, signal);
      const binding = ctx.get("fileUploads").bindPrompt(agent, [...new Set(imageReceipts)], request.requestId);
      try {
        const answer = await ctx.get("sessionController").prompt({ ...request, content }, signal);
        binding.commit();
        return answer;
      } finally {
        binding[Symbol.dispose]();
      }
    },
    bindPrompt(agent, receiptIds, requestId) {
      const map = staged.get(agent.session);
      const bound = receiptIds.map((receiptId) => {
        const upload = map === undefined ? undefined : map.get(receiptId);
        if (upload === undefined) throw attachmentError("file is not staged", "FILE_NOT_STAGED");
        return { upload, previous: upload.requestId };
      });
      for (const { upload } of bound) upload.requestId = requestId;
      let settled = false;
      return {
        commit() { settled = true; },
        [Symbol.dispose]() {
          if (settled) return;
          for (const { upload, previous } of bound) {
            if (previous === undefined) delete upload.requestId;
            else upload.requestId = previous;
          }
        },
      };
    },
    retirePrompt(agent, requestId) { retire(agent.session, requestId); },
  });
  ctx.effect(() => ctx.on("session/event", (session, event) => {
    if (event.type !== "user/message" || event.data.source?.kind !== "user" || typeof event.data.source?.rpcId !== "string") return;
    retire(session, event.data.source.rpcId);
  }), "file-upload: retire receipts");
  ctx.effect(() => ctx.on("session/disposed", (session) => { staged.delete(session); }), "file-upload: dispose staging");
}
`;
const interactions = `export const name = "bridge-interactions";
export function apply(ctx) {
  const bridge = globalThis.__DSH_NATIVE_INTERACTIONS;
  if (!bridge) throw new Error("native interaction bridge was not installed");
  ctx.on("approval/request", (request, next) => bridge.approval(request, next));
  ctx.on("user-questions/request", (request, next) => bridge.question(request, next));
}
`;

const SESSION_QUERY_OVERRIDE_ID = "- id: session-query-sqlite\n  config:";

// sessionQueryOverride enables the official full-text Session search on the
// mounted query index. The derived index lives beside the runtime state; it is
// disposable and rebuilt from the Session logs.
function sessionQueryOverride(dshHome) {
  const path = join(dshHome, "session-query", "index.sqlite").replaceAll("\\", "/");
  return SESSION_QUERY_OVERRIDE_ID + "\n    path: " + JSON.stringify(path) + "\n    openAt: first-search\n";
}

function seed(path, data) {
  try { writeFileSync(path, data, { encoding: "utf8", flag: "wx", mode: 0o600 }); }
  catch (error) { if (error.code !== "EEXIST") throw error; }
}

export function officialModule(runtimeRoot, pkg, file = "lib/index.js") {
  return pathToFileURL(join(runtimeRoot, "node_modules", "@deepseek-ai", pkg, file)).href;
}

// Use one SDK-owned profile for settings and installed packages, with a separate
// DSH_HOME and cwd per process. Never copy credentials or borrow ~/.dsh.
export async function resolveNativeProfile(runtimeRoot, dshHome, managementHome) {
  const managed = managementHome !== undefined;
  const profileName = managed ? "native-desktop" : "native-runtime";
  const profileDir = join(managementHome ?? dshHome, "profiles", profileName);
  mkdirSync(profileDir, { recursive: true });
  const rows = [...requiredHost];
  // The official Host plugin behind the rightbar terminal. The base bundle
  // provides subprocess, sandboxPolicy, workingDirectory and typert, so the
  // same TerminalController the Web app mounts is available here.
  const terminalHost = existsSync(join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh-api-terminal-controller", "package.json"));
  if (terminalHost) rows.push(["terminal-controller", "@deepseek-ai/dsh-api-terminal-controller"]);
  const notificationsHost = existsSync(join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh-client-ui-account-notifications", "package.json"));
  if (notificationsHost) rows.push(["ui-account-notifications", "@deepseek-ai/dsh-client-ui-account-notifications"]);
  if (managed) rows.push(...managedHost);
  else rows.push(["tool-ask-user", "@deepseek-ai/dsh-tool-ask-user", "        mode: timed\n        timeout: -1\n"]);
  seed(join(profileDir, "file-uploads.mjs"), fileUploads);
  seed(join(profileDir, "interactions.mjs"), interactions);
  const patchPath = join(profileDir, "cordis.patch.yml");
  // The old native-runtime file was regenerated at launch; keep that behavior
  // for standalone clients. A desktop profile is seeded once, never reset.
  if (!managed || !existsSync(patchPath)) {
    let patch = "- insert:\n" + rows.map(([id, name, config]) =>
      `    - id: ${id}\n      name: '${name}'\n${config ? `      config:\n${config}` : ""}`,
    ).join("");
    if (managed) {
      // Select the official Team and Market host bundles, not their UI rows.
      for (const id of [...shellSettings, "ui-agent-team", "ui-plugin-market"]) patch += `- id: ${id}\n  disabled: true\n`;
      // The agent-plane definitions are data from the installed official app.
      // They do not mount @deepseek-ai/dsh-web-app or its network transport.
      for (const id of ["standard", "ptc", "minimal", "cordis"]) {
        const source = join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh-web-app", "presets", `${id}.patch.yml`);
        const preset = readFileSync(source, "utf8").trimEnd().replace(
          /^([ ]+)name: '@deepseek-ai\/dsh-tool-ask-user'$/m,
          (line, indent) => `${line}\n${indent}config:\n${indent}  mode: timed\n${indent}  timeout: -1`,
        );
        patch += "\n" + preset + "\n";
      }
      patch += `- id: deepseek-account\n  config:\n    desktopPlatform: !!js "['win32','darwin'].includes(process.platform) ? process.platform : null"\n`;
      // The base bundle mounts the SQLite session-query index with openAt
      // "never", which the sidebar content search cannot use. This later layer
      // enables it with a disposable index next to this runtime's own state,
      // as the bundle's README directs (dsh-base/cordis.patch.yml:149-161).

      // The native shell draws its own settings pages, so it mounts no Web
      // client and no HTTP transport. A plugin whose UI is a React bundle (the
      // Our Free Model settings page) still needs one: its host half registers
      // /api/our-free-model on ctx.webServer, and a web view in the native shell
      // loads the page from that same origin. Binding to loopback on an
      // OS-assigned port keeps the listener off the user's network.
      if (existsSync(join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh-host-webserver", "package.json"))) {
        patch += "\n- insert:\n    - id: host-webserver\n      name: '@deepseek-ai/dsh-host-webserver'\n      config:\n        host: 127.0.0.1\n        port: 0\n"
      }
      patch += sessionQueryOverride(dshHome);
    }
    if (managed) seed(patchPath, patch);
    else writeFileSync(patchPath, patch, "utf8");
  } else if (!readFileSync(patchPath, "utf8").includes(SESSION_QUERY_OVERRIDE_ID)) {
    // A profile seeded before this layer existed still gets the same override
    // once; the rest of the file is left untouched.
    writeFileSync(patchPath, readFileSync(patchPath, "utf8").trimEnd() + "\n" + sessionQueryOverride(dshHome), "utf8");
  }
  // A profile seeded before the panel existed has no host-webserver row: add it
  // and the plugin then gets its API origin. Re-seeding the whole file would
  // discard the rows the app writes there for the user.
  if (managed && existsSync(join(profileDir, "node_modules", "dsh-our-free-model", "package.json")) &&
      !readFileSync(patchPath, "utf8").includes("id: host-webserver") &&
      existsSync(join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh-host-webserver", "package.json"))) {
    writeFileSync(patchPath, readFileSync(patchPath, "utf8").trimEnd() +
      "\n- insert:\n    - id: host-webserver\n      name: '@deepseek-ai/dsh-host-webserver'\n      config:\n        host: 127.0.0.1\n        port: 0\n", "utf8")
  }
  if (terminalHost && !readFileSync(patchPath, "utf8").includes("id: terminal-controller")) {
    // A desktop profile is seeded once. Add the official terminal service to
    // an older profile without resetting the rest of its composed layers.
    writeFileSync(patchPath, readFileSync(patchPath, "utf8").trimEnd()
      + "\n- insert:\n    - id: terminal-controller\n      name: '@deepseek-ai/dsh-api-terminal-controller'\n", "utf8");
  }
  if (notificationsHost && !readFileSync(patchPath, "utf8").includes("id: ui-account-notifications")) {
    writeFileSync(patchPath, readFileSync(patchPath, "utf8").trimEnd()
      + "\n- insert:\n    - id: ui-account-notifications\n      name: '@deepseek-ai/dsh-client-ui-account-notifications'\n", "utf8");
  }
  if (!readFileSync(patchPath, "utf8").includes("id: client-modules")) {
    writeFileSync(patchPath, readFileSync(patchPath, "utf8").trimEnd()
      + "\n- insert:\n    - id: client-modules\n      name: '@deepseek-ai/dsh-client-modules'\n", "utf8");
  }
  const bundles = ["@deepseek-ai/dsh-base"];
  if (managed) bundles.push("@deepseek-ai/dsh-experimental-agent-team-profile", "@deepseek-ai/dsh-experimental-plugin-market-bundle");
  seed(join(profileDir, "package.json"), JSON.stringify({
    name: "dsh-mygo-native-profile", private: true, type: "module",
    dsh: { profile: { bundles } },
  }, null, 2) + "\n");
  const patchFiles = [];
  if (managed) {
    // A runtime-only path override is not part of the editable settings. The
    // SDK credentials provider watches and locks this single managed document.
    const overlay = join(dshHome, "adapter", "shared-profile.patch.yml");
    mkdirSync(join(dshHome, "adapter"), { recursive: true });
    writeFileSync(overlay, `- id: credentials\n  config:\n    path: ${JSON.stringify(join(managementHome, ".credentials.yaml"))}\n`, "utf8");
    patchFiles.push(overlay);
  }
  const { loadProfileDirectory, reportSkippedBundles } = await import(officialModule(runtimeRoot, "dsh-app-boot"));
  const { INSTALL_ANCHOR } = await import(officialModule(runtimeRoot, "dsh", "lib/profile-boot.js"));
  const profile = loadProfileDirectory("dsh-mygo", profileDir, INSTALL_ANCHOR);
  reportSkippedBundles("dsh-mygo", profile);
  return { profile: profileName, patchFiles, resolvedProfile: { profile, installAnchor: INSTALL_ANCHOR } };
}
