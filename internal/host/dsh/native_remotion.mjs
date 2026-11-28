import { constants } from "node:fs";
import { lstat, open, readFile, rename, stat, unlink } from "node:fs/promises";
import { basename, dirname, isAbsolute, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { Readable } from "node:stream";
import { pipeline } from "node:stream/promises";
import { randomUUID } from "node:crypto";
import { setTimeout as delay } from "node:timers/promises";

const route = "http://dsh.internal/api/dsh-remotion/workbench";
const actions = new Set(["list", "create", "get", "update", "removeAsset", "reorderImages", "archive", "restore", "prepare", "preview", "render", "job", "cancel"]);
function failure(message, status = 400, code = "remotion/http-error") {
  return Object.assign(new Error(message), { code, status, details: { status } });
}
function object(value) {
  if (!value || typeof value !== "object" || Array.isArray(value)) throw failure("Invalid Remotion request", 400, "native/bad-request");
  return value;
}
function absoluteFile(value) {
  if (typeof value !== "string" || !isAbsolute(value) || value.includes("\0")) throw failure("Remotion file path must be absolute", 400, "native/bad-request");
  return value;
}
async function jsonValue(response) {
  let result;
  try { result = await response.json(); }
  catch { throw failure("Invalid response from Remotion workbench", response.status); }
  if (!response.ok || result?.ok !== true) throw failure(result?.message || "Remotion workbench request failed", response.status);
  return result.value;
}

// One lazily imported, real community workbench per administration lifetime.
// The module path is an embedded, content-addressed distribution staged by Go;
// Node package resolution never consults a user's DSH profiles or NODE_PATH.
export function createNativeRemotion({ managedHome, moduleRoot, signal }) {
  if (typeof managedHome !== "string" || !isAbsolute(managedHome)) throw failure("Remotion requires application-owned managed state", 400, "native/wrong-runtime");
  const lifetime = new AbortController();
  let pending, workbench, closing;
  const aborted = () => { void close().catch(() => {}); };
  signal?.addEventListener("abort", aborted, { once: true });
  if (signal?.aborted) lifetime.abort(signal.reason);
  function active(signal) {
    const combined = signal ? AbortSignal.any([lifetime.signal, signal]) : lifetime.signal;
    combined.throwIfAborted();
    return combined;
  }
  async function instance(signal) {
    active(signal);
    pending ??= (async () => {
      let root = moduleRoot;
      if (!root) {
        const manifest = JSON.parse(await readFile(new URL("./native_remotion_vendor.json", import.meta.url), "utf8"));
        if (!/^[a-f0-9]{64}$/.test(manifest.archiveSHA256)) throw failure("Invalid embedded Remotion manifest");
        root = join(dirname(fileURLToPath(import.meta.url)), "remotion-" + manifest.archiveSHA256.slice(0, 16));
      }
      const { MediaWorkbench } = await import(pathToFileURL(join(root, "node_modules", "dsh-remotion", "lib", "media-workbench.js")).href);
      lifetime.signal.throwIfAborted();
      workbench = new MediaWorkbench("remotion", join(managedHome, "data", "dsh-remotion"));
      return workbench;
    })();
    const value = await pending;
    active(signal);
    return value;
  }
  async function fetch(request, signal) {
    const service = await instance(signal);
    active(signal);
    return service.fetch(request);
  }
  async function close() {
    if (closing) return closing;
    lifetime.abort();
    signal?.removeEventListener("abort", aborted);
    closing = (async () => {
      if (pending) await pending.catch(() => {});
      workbench?.dispose();
      // dispose aborts actual CLI process groups. Wait for their close handlers
      // and lock releases before the owning administration process exits.
      const deadline = Date.now() + 5000;
      while (workbench && [...workbench.jobs.values()].some(job => job.child || job.view.state === "running")) {
        if (Date.now() >= deadline) throw failure("Remotion worker did not stop during disposal", 503);
        await delay(20);
      }
    })();
    return closing;
  }
  return {
    async request(payload, signal) {
      const combined = active(signal);
      if (!actions.has(object(payload).action)) throw failure("Unsupported Remotion action", 400, "native/bad-request");
      const body = JSON.stringify(payload);
      if (Buffer.byteLength(body) > 16384) throw failure("Remotion request is too large", 400, "native/bad-request");
      return jsonValue(await fetch(new Request(route, { method: "POST", headers: { "content-type": "application/json", "x-dsh-media": "1" }, body, signal: combined }), combined));
    },
    async upload(payload, signal) {
      const combined = active(signal);
      const { id, revision, path } = object(payload);
      const source = absoluteFile(path);
      const info = await lstat(source);
      if (!info.isFile() || info.isSymbolicLink()) throw failure("Remotion upload must be a regular file", 400, "native/bad-request");
      if (info.size > 20 * 1024 * 1024) throw failure("单个素材不能超过 20 MB。", 400);
      const file = await open(source, constants.O_RDONLY | (constants.O_NOFOLLOW ?? 0));
      let stream;
      try {
        const opened = await file.stat();
        if (!opened.isFile() || opened.dev !== info.dev || opened.ino !== info.ino) throw failure("Remotion upload changed before it could be opened");
        stream = file.createReadStream({ autoClose: false });
        return await jsonValue(await fetch(new Request(route + "/upload", { method: "POST", headers: { "content-type": "application/octet-stream", "x-dsh-media": "1", "x-project-id": String(id), "x-project-revision": String(revision), "x-file-name": encodeURIComponent(basename(source)) }, body: Readable.toWeb(stream), duplex: "half", signal: combined }), combined));
      } finally {
        stream?.destroy();
        await file.close();
      }
    },
    async download(payload, signal) {
      const combined = active(signal);
      const { id, kind, render, path } = object(payload);
      const target = absoluteFile(path);
      if (!["source", "mp4"].includes(kind)) throw failure("Invalid Remotion download kind", 400, "native/bad-request");
      try {
        const info = await lstat(target);
        if (!info.isFile() || info.isSymbolicLink()) throw failure("Remotion download target must be a regular file", 400, "native/bad-request");
      } catch (error) { if (error.code !== "ENOENT") throw error; }
      const url = new URL(route);
      url.searchParams.set("id", String(id));
      url.searchParams.set("kind", kind);
      url.searchParams.set("download", "1");
      if (render !== undefined) url.searchParams.set("render", String(render));
      const response = await fetch(new Request(url, { signal: combined }), combined);
      if (!response.ok || response.headers.get("content-type")?.includes("application/json")) {
        await jsonValue(response);
        throw failure("Remotion download returned no file", response.status);
      }
      if (!response.body) throw failure("Remotion download returned no file", response.status);
      const temporary = join(dirname(target), ".remotion-download-" + randomUUID());
      let file;
      try {
        file = await open(temporary, "wx", 0o600);
        await pipeline(Readable.fromWeb(response.body), file.createWriteStream(), { signal: combined });
        file = undefined;
        const { size } = await stat(temporary);
        active(combined);
        await rename(temporary, target);
        const filename = /filename="([^"]+)"/.exec(response.headers.get("content-disposition") || "")?.[1] || basename(target);
        return { path: target, bytes: size, filename };
      } finally {
        await file?.close().catch(() => {});
        await unlink(temporary).catch(error => { if (error.code !== "ENOENT") throw error; });
      }
    },
    close,
  };
}
