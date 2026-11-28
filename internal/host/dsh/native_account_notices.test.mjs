import test from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { join, resolve } from "node:path";
import { tmpdir } from "node:os";
import { pathToFileURL } from "node:url";
import { createServer } from "node:http";
import { setTimeout as delay } from "node:timers/promises";
import { createHash } from "node:crypto";
import { createNativeAccountNotices } from "./native_account_notices.mjs";

const sourceRoot = process.env.DSH_MYGO_ACCOUNT_SOURCE_ROOT;
const runtimeRoot = process.env.DSH_MYGO_RUNTIME_ROOT;
const timeout = AbortSignal.timeout(15000);
async function until(predicate) {
  while (!predicate()) { timeout.throwIfAborted(); await delay(10); }
}

test("current official account provider: real notification HTTP, credentials-changed and expiry streams", {
  skip: !sourceRoot || !runtimeRoot ? "set DSH_MYGO_ACCOUNT_SOURCE_ROOT and DSH_MYGO_RUNTIME_ROOT" : false,
}, async () => {
  const source = resolve(sourceRoot);
  const packagePath = join(source, "packages/account/deepseek-account");
  const require = createRequire(join(packagePath, "package.json"));
  const load = spec => import(pathToFileURL(require.resolve(spec)).href);
  const [{ Context }, { default: Authorization }, { LocalCredentialProvider }, { credentialKey }, { DeepSeekAccount }] = await Promise.all([
    load("@deepseek-ai/cordis"), load("@deepseek-ai/dsh-authorization"), import(pathToFileURL(join(source, "packages/credentials/credentials-local/lib/index.js")).href),
    load("@deepseek-ai/dsh-credentials"), import(pathToFileURL(join(packagePath, "lib/index.js")).href),
  ]);
  const sourceManifest = JSON.parse(await readFile(join(packagePath, "package.json"), "utf8"));
  assert.equal(sourceManifest.version, "0.2.3-alpha.2");
  const requests = [];
  const id = "product notice/opaque?一";
  let reject = false;
  let responseGate;
  let listStarted;
  const wire = (locale) => ({ id, created_at: "2026-10-21T08:00:00Z", display_until: null,
    title: locale === "zh_CN" ? "产品更新" : "Product update", body: "Nonbilling product message", actions: [{ label: "Account", style: "primary", target: { type: "app_route", name: "account" } }], data: { kind: "product" } });
  const server = createServer(async (req, res) => {
    let body = "";
    for await (const part of req) body += part;
    const locale = req.headers["x-client-locale"];
    requests.push({ path: req.url, method: req.method, locale, platform: req.headers["x-client-platform"], body: body ? JSON.parse(body) : null, hasToken: typeof req.headers["x-dsh-auth-token"] === "string" });
    listStarted?.();
    if (req.url === "/api/v0/users/notifications/list") await responseGate;
    res.setHeader("content-type", "application/json");
    if (reject) { res.writeHead(401).end("{}"); return; }
    let payload;
    if (req.url === "/api/v0/users/notifications/list") payload = { next_poll_after: 37.5, notifications: [wire(locale)] };
    else if (req.url.startsWith("/api/v0/users/notifications/content?")) payload = wire(locale);
    else if (req.url === "/api/v0/users/notifications/events") payload = { acked: false };
    else { res.writeHead(404).end("{}"); return; }
    res.end(JSON.stringify({ code: 0, data: { biz_code: 0, biz_data: payload } }));
  });
  await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
  const origin = "http://127.0.0.1:" + server.address().port;
  const home = await mkdtemp(join(tmpdir(), "native-account-notices-"));
  const ctx = new Context();
  const credentials = ctx.plugin(LocalCredentialProvider, { path: join(home, "credentials.yaml"), watch: false });
  await credentials;
  const authorization = ctx.plugin(Authorization);
  await authorization;
  const provider = ctx.plugin(DeepSeekAccount, { platformOrigin: origin, harnessOrigin: origin,
    allowLoopbackHttp: true, desktopPlatform: "win32", requestTimeoutMs: 5000 });
  await provider;
  const lifetime = new AbortController();
  const events = [];
  let adapter;
  try {
    adapter = await createNativeAccountNotices(ctx, { runtimeRoot: resolve(runtimeRoot), signal: lifetime.signal, administration: true, emitEvent: event => events.push(event) });
    assert.equal(adapter.capabilities().notifications, true);
    assert.equal(adapter.capabilities().watchExpiry, true);
    await until(() => events.some(event => event.type === "account" && event.raw.status === "signed-out"));
    const key = credentialKey("deepseek-account-platform", "default");
    const grant = async token => ctx.credentials.modifyRecord(key, () => Promise.resolve({ kind: "grant", payload: { version: 1, token, issuer: origin } }));
    await grant("source-local-notice-token");
    await until(() => events.some(event => event.type === "account" && event.raw.updateType === "credentials-changed" && event.raw.status === "credential-stored"));
    const meta = { version: "mygo-test", locale: "en-US", timezoneOffsetSeconds: 28800 };
    const batch = await adapter.call("getNotifications", [meta]);
    assert.equal(batch.nextPollAfterSeconds, 37.5);
    assert.equal(batch.notifications[0].id, id);
    assert.equal(batch.notifications[0].body, "Nonbilling product message");
    assert.deepEqual(batch.notifications[0].data, { kind: "product" });
    const content = await adapter.call("getNotificationContent", [id, { ...meta, locale: "zh-CN" }]);
    assert.equal(content.title, "产品更新");
    for (const event of ["displayed", "cta_clicked", "dismissed"]) {
      assert.equal(await adapter.call("reportNotificationEvent", [id, event, meta]), true, "acked=false is a server consumption decision, not a failed event");
    }
    assert.equal(requests[1].path, "/api/v0/users/notifications/content?id=" + encodeURIComponent(id));
    assert.deepEqual(requests.slice(2, 5).map(request => request.body), ["displayed", "cta_clicked", "dismissed"].map(type => ({ notification_id: id, type })));
    assert.ok(requests.every(request => request.hasToken && request.platform === "desktop-win"));
    assert.ok(requests.every(request => !request.path.includes("bonus") && !request.path.includes("wallet")));
    let releaseResponse;
    responseGate = new Promise(resolve => { releaseResponse = resolve; });
    const listSeen = new Promise(resolve => { listStarted = resolve; });
    const stale = adapter.call("getNotifications", [meta]);
    await listSeen;
    await grant("source-local-replacement-token");
    releaseResponse();
    assert.equal(await stale, null, "a response from the prior grant must not reach the UI");
    responseGate = undefined;
    reject = true;
    assert.equal(await adapter.call("getNotifications", [meta]), null);
    await until(() => events.some(event => event.type === "deepseek-account/session-expired"));
    await until(() => events.some((event,index) => index > 1 && event.type === "account" && event.raw.status === "signed-out"));
    assert.equal((await ctx.deepseekAccount.getState()).status, "signed-out");
    assert.equal(events.filter(event => event.type === "deepseek-account/session-expired").length, 1);
    assert.ok(!JSON.stringify(events).includes("source-local-"));
    assert.ok(!events.some(event => event.type === "account-stream-failed"));
    if (process.env.DSH_MYGO_ACCOUNT_SOURCE_EVIDENCE) {
      const hashes = {};
      for (const relative of ["src/index.ts", "src/types.ts", "src/notifications.ts", "src/protocol.ts", "lib/index.js"]) {
        hashes[relative] = createHash("sha256").update(await readFile(join(packagePath, relative))).digest("hex");
      }
      await writeFile(process.env.DSH_MYGO_ACCOUNT_SOURCE_EVIDENCE, JSON.stringify({ sourceVersion: sourceManifest.version, batch, content,
        note: "The unchanged current-source provider is loaded in an isolated Cordis context; this is not a full upgraded native-profile boot.",
        requests, eventTypes: events.map(event => ({ type: event.type, status: event.raw?.status, updateType: event.raw?.updateType })),
        credentialLeak: false, hashes }, null, 2) + String.fromCharCode(10));
    }
  } finally {
    lifetime.abort();
    await adapter?.done;
    await provider.dispose(); await authorization.dispose(); await credentials.dispose();
    await new Promise(resolve => { server.close(resolve); server.closeAllConnections(); });
    await rm(home, { recursive: true, force: true });
  }
});
