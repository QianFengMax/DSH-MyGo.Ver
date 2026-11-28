import test from "node:test";
import assert from "node:assert/strict";
import { mkdtemp, mkdir, readFile, writeFile, rm, access, readdir } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createRequire } from "node:module";
import { setTimeout as delay } from "node:timers/promises";
import { createNativeRemotion } from "./native_remotion.mjs";

const moduleRoot = process.env.DSH_REMOTION_TEST_MODULE_ROOT;
if (!moduleRoot) throw new Error("Run go test ./internal/host/dsh -run TestNativeRemotionProxy -v, or set DSH_REMOTION_TEST_MODULE_ROOT to the isolated extracted vendor directory");
const requireVendor = createRequire(join(moduleRoot, "node_modules", "dsh-remotion", "package.json"));
const { unzipSync } = requireVendor("fflate");
const fields = { template: "title", title: "原生 Remotion", body: "真实存储和传输", format: "landscape", duration: 6 };
const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+a5xkAAAAASUVORK5CYII=", "base64");
async function fixture(t) {
  const home = await mkdtemp(join(tmpdir(), "mygo-remotion-proxy-"));
  const controller = new AbortController();
  const proxy = createNativeRemotion({ managedHome: home, moduleRoot, signal: controller.signal });
  t.after(async () => { await proxy.close(); await rm(home, { recursive: true, force: true }); });
  return { home, proxy, controller, store: join(home, "data", "dsh-remotion") };
}
async function until(check, timeout = 10000) {
  const deadline = Date.now() + timeout;
  for (;;) {
    const value = await check();
    if (value) return value;
    if (Date.now() > deadline) throw new Error("Timed out waiting for real worker state");
    await delay(30);
  }
}

test("real workbench persists CRUD, archive/restore and optimistic conflict status", async t => {
  const { home, proxy } = await fixture(t);
  const catalog = await proxy.request({ action: "list" });
  assert.deepEqual(catalog.projects, []);
  assert.ok(catalog.templates.length >= 3);
  assert.equal(typeof catalog.environment.ready, "boolean");
  let project = await proxy.request({ action: "create", fields });
  assert.equal(project.revision, 1);
  project = await proxy.request({ action: "update", id: project.id, revision: 1, fields: { ...fields, title: "已保存" } });
  assert.equal(project.revision, 2);
  await assert.rejects(proxy.request({ action: "update", id: project.id, revision: 1, fields }), error => error.code === "remotion/http-error" && error.status === 409 && error.details.status === 409 && /工程已/.test(error.message));
  const other = createNativeRemotion({ managedHome: home, moduleRoot });
  try { assert.equal((await other.request({ action: "get", id: project.id })).title, "已保存"); }
  finally { await other.close(); }
  await assert.rejects(proxy.request({ action: "archive", id: project.id, revision: project.revision }), error => error.status === 400 && /确认/.test(error.message));
  await proxy.request({ action: "archive", id: project.id, revision: project.revision, confirmed: true });
  const archived = await proxy.request({ action: "list" });
  assert.equal(archived.projects.length, 0);
  assert.equal(archived.archivedProjects[0].id, project.id);
  await proxy.request({ action: "restore", id: project.id, revision: project.revision, confirmed: true });
  assert.equal((await proxy.request({ action: "list" })).projects[0].id, project.id);
});

test("real upload, image ordering, source ZIP and MP4 download preserve bytes", async t => {
  const { home, proxy, store } = await fixture(t);
  let project = await proxy.request({ action: "create", fields: { ...fields, template: "slideshow" } });
  const source = join(home, "素材 空格.png");
  await writeFile(source, png);
  project = await proxy.upload({ id: project.id, revision: project.revision, path: source });
  const first = project.assets[0].id;
  project = await proxy.upload({ id: project.id, revision: project.revision, path: source });
  const second = project.assets[1].id;
  project = await proxy.request({ action: "reorderImages", id: project.id, revision: project.revision, imageIds: [second, first] });
  assert.deepEqual(project.assets.map(a => a.id), [second, first]);
  const target = join(home, "原生 源码.zip");
  await writeFile(target, "replace selected destination");
  const exported = await proxy.download({ id: project.id, kind: "source", path: target });
  const bytes = await readFile(target);
  assert.equal(exported.bytes, bytes.length);
  assert.equal(exported.path, target);
  const archive = unzipSync(bytes);
  assert.ok(archive["src/index.jsx"]);
  assert.deepEqual(Buffer.from(archive["public/assets/" + project.assets[0].file]), png);
  project = await proxy.request({ action: "removeAsset", id: project.id, revision: project.revision, asset: first });
  assert.deepEqual(project.assets.map(a => a.id), [second]);
  assert.deepEqual(await readFile(source), png);

  // A completed-render fixture exercises the actual plugin GET handler and
  // native binary transfer; this does not claim to test the Remotion renderer.
  const render = "10000000-0000-4000-8000-000000000001";
  const mp4 = Buffer.alloc(1024 * 1024 + 13, 0x35);
  mp4.write("ftyp", 4, "ascii");
  const run = join(store, "projects", project.id, "runs", render);
  await mkdir(run, { recursive: true });
  await writeFile(join(run, "final.mp4"), mp4);
  project.renders.push({ id: render, bytes: mp4.length, revision: project.revision });
  await writeFile(join(store, "projects", project.id, "project.json"), JSON.stringify(project));
  const output = join(home, "结果.mp4");
  const receipt = await proxy.download({ id: project.id, kind: "mp4", render, path: output });
  assert.equal(receipt.bytes, mp4.length);
  assert.deepEqual(await readFile(output), mp4);
  assert.ok(!JSON.stringify(receipt).includes(mp4.toString("base64").slice(0, 80)));
  await assert.rejects(proxy.download({ id: project.id, kind: "mp4", render: "20000000-0000-4000-8000-000000000002", path: output }), error => error.status === 400 && /成品不存在/.test(error.message));
  assert.deepEqual(await readFile(output), mp4);
  assert.equal((await readdir(home)).filter(name => name.startsWith(".remotion-download-")).length, 0);
});

test("native path boundaries reject relative paths, directories and oversized uploads", async t => {
  const { home, proxy } = await fixture(t);
  await assert.rejects(proxy.upload({ path: "relative.png" }), /absolute/);
  await assert.rejects(proxy.upload({ path: home }), /regular file/);
  await assert.rejects(proxy.download({ path: "relative.mp4", kind: "mp4" }), /absolute/);
  await assert.rejects(proxy.download({ path: home, kind: "source" }), /regular file/);
  const large = join(home, "large.png");
  const file = await import("node:fs/promises").then(fs => fs.open(large, "w"));
  try { await file.truncate(20 * 1024 * 1024 + 1); } finally { await file.close(); }
  await assert.rejects(proxy.upload({ path: large }), /20 MB/);
  await assert.rejects(proxy.request({ action: "arbitraryFileRead" }), /Unsupported/);
});

test("unopened proxy is lazy and lifetime abort prevents later work", async t => {
  const home = await mkdtemp(join(tmpdir(), "mygo-remotion-lazy-"));
  t.after(() => rm(home, { recursive: true, force: true }));
  const controller = new AbortController();
  const proxy = createNativeRemotion({ managedHome: home, moduleRoot: join(home, "missing-module"), signal: controller.signal });
  controller.abort();
  await proxy.close();
  assert.deepEqual(await readdir(home), []);
  await assert.rejects(proxy.request({ action: "list" }), { name: "AbortError" });
});

// Enable explicitly outside Windows sandboxes that prohibit Node named pipes.
test("disposal stops actual workbench preview worker and releases its slot", { skip: process.env.DSH_REMOTION_PROCESS_TEST !== "1" ? "set DSH_REMOTION_PROCESS_TEST=1 where Node child stdio pipes are permitted" : false }, async t => {
  const { home, proxy, controller, store } = await fixture(t);
  const catalog = await proxy.request({ action: "list" });
  const runtime = join(store, "runtime");
  const cli = join(runtime, "node_modules", "@remotion", "cli");
  await mkdir(cli, { recursive: true });
  const browser = join(store, "fixture-browser");
  await writeFile(browser, "fixture: lifecycle test never launches a renderer");
  await writeFile(join(cli, "package.json"), JSON.stringify({ version: catalog.environment.version }));
  await writeFile(join(runtime, "ready.json"), JSON.stringify({ version: catalog.environment.version, browserPath: browser }));
  // A local HTTP CLI peer isolates process ownership from external npm/network.
  // The upstream workbench still starts, polls and terminates this actual child.
  await writeFile(join(cli, "remotion-cli.js"), "const http=require('node:http'); const fs=require('node:fs'); fs.writeFileSync('worker.pid',String(process.pid)); const p=process.argv.indexOf('--port'); http.createServer((q,s)=>s.end('preview')).listen(Number(process.argv[p+1]),'127.0.0.1');");
  const project = await proxy.request({ action: "create", fields });
  const job = await proxy.request({ action: "preview", id: project.id, revision: project.revision });
  const ready = await until(async () => { const state = await proxy.request({ action: "job", job: job.id }); if (state.state !== "running") throw new Error(JSON.stringify(state)); return state.url && state; });
  assert.match(ready.url, /^http:\/\/127\.0\.0\.1:\d+\/$/);
  assert.equal((await fetch(ready.url)).status, 200);
  const pid = Number(await readFile(join(store, "projects", project.id, "runs", job.id, "worker.pid"), "utf8"));
  controller.abort();
  await proxy.close();
  await until(() => { try { process.kill(pid, 0); return false; } catch (error) { if (error.code === "ESRCH") return true; throw error; } });
  await until(async () => { try { await access(join(store, "workbench-slot.lock")); return false; } catch (error) { return error.code === "ENOENT"; } });
  await assert.rejects(proxy.request({ action: "job", job: job.id }), { name: "AbortError" });
});
