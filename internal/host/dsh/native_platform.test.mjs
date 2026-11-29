import assert from "node:assert/strict";
import test from "node:test";
import { setImmediate } from "node:timers/promises";
import { createNativePlatform } from "./native_platform.mjs";

const META = { version: "fixture-1", locale: "en-US", timezoneOffsetSeconds: 28800 };
const SESSION = { origin: "https://platform.example.test", token: "fixture-private-token", userId: "fixture-user" };
const clientHeaders = (platform, metadata) => ({
  "x-client-bundle-id": "", "x-client-platform": platform === "win32" ? "desktop-win" : "desktop-mac",
  "x-client-locale": "en_US", "x-client-version": metadata.version,
  "x-client-timezone-offset": String(metadata.timezoneOffsetSeconds),
});
const deferred = () => Promise.withResolvers();

function fixture(t, initial = SESSION, headerFunction = clientHeaders) {
  let snapshot = structuredClone(initial);
  let wake;
  let dirty = true;
  let watchFailure;
  let subscribed = false;
  let read = async () => structuredClone(snapshot);
  const events = [];
  const account = {
    getPlatformSession: () => read(),
    async *watch(signal, includeIdentityChanges) {
      assert.equal(includeIdentityChanges, true);
      subscribed = true;
      const notify = () => { dirty = true; wake?.(); };
      signal.addEventListener("abort", notify, { once: true });
      try {
        while (!signal.aborted) {
          if (watchFailure) throw watchFailure;
          if (dirty) { dirty = false; yield {}; }
          else await new Promise(resolve => { wake = resolve; });
        }
      } finally {
        subscribed = false;
        signal.removeEventListener("abort", notify);
      }
    },
  };
  const service = createNativePlatform({ get: name => { assert.equal(name, "deepseekAccount"); return account; } }, {
    emitEvent: event => events.push(event), platformClientHeaders: headerFunction, platform: "win32",
  });
  t.after(() => service.close());
  return {
    service, events,
    set(next) { snapshot = structuredClone(next); dirty = true; wake?.(); },
    readWith(fn) { read = fn; },
    failWatch(error) { watchFailure = error; dirty = true; wake?.(); },
    subscribed: () => subscribed,
  };
}

async function until(predicate) {
  for (let n = 0; n < 100; n++) { if (predicate()) return; await setImmediate(); }
  assert.fail("Expected platform state did not settle");
}

function safeFailure(error, code) {
  assert.equal(error.code, code);
  const diagnostics = JSON.stringify({ message: error.message, stack: error.stack, ...error });
  for (const secret of [SESSION.token, "fixture-header-secret", "fixture-provider-secret"]) assert.ok(!diagnostics.includes(secret));
  return true;
}

test("prepares only official page paths and deployment dist, with client headers overriding deployment identity", async t => {
  const f = fixture(t, { ...SESSION, embeddedPageDist: "preview branch&v=1", requestHeaders: { "X-Deployment": "fixture-header-secret", "X-Client-Locale": "spoofed" } });
  const usage = await f.service.prepare("usage", META);
  const url = new URL(usage.url);
  assert.equal(url.origin, SESSION.origin);
  assert.equal(url.pathname, "/usage");
  assert.deepEqual([...url.searchParams], [["dist", "preview branch&v=1"]]);
  assert.equal(usage.token, SESSION.token);
  assert.equal(usage.userId, SESSION.userId);
  assert.equal(usage.headers["x-deployment"], "fixture-header-secret");
  assert.equal(usage.headers["x-client-locale"], "en_US");
  assert.equal(usage.headers["x-client-platform"], "desktop-win");
  assert.equal(usage.headers["x-client-timezone-offset"], "28800");
  assert.equal(usage.locale, "en_US");
  const topUp = await f.service.prepare("top-up", META);
  assert.equal(new URL(topUp.url).pathname, "/top_up");
  assert.ok(topUp.generation > usage.generation);
  assert.deepEqual(f.events, [{ type: "platform-invalidated", raw: { generation: usage.generation } }]);
});

test("rejects wire metadata and unsupported pages without emitting credentials", async t => {
  const f = fixture(t);
  for (const page of ["top_up", "/usage", "https://evil.test"]) await assert.rejects(f.service.prepare(page, META), e => safeFailure(e, "platform/bad-request"));
  for (const meta of [null, [], {}, { ...META, locale: null }, { ...META, version: "" }, { ...META, version: "x\r\ny" }, { ...META, timezoneOffsetSeconds: NaN }, { ...META, timezoneOffsetSeconds: 1.5 }]) {
    await assert.rejects(f.service.prepare("usage", meta), e => safeFailure(e, "platform/bad-request"));
  }
  assert.deepEqual(f.events, []);
  const missing = fixture(t, null);
  await assert.rejects(missing.service.prepare("usage", META), e => safeFailure(e, "platform/signed-out"));
});

test("unchanged snapshots and initial identity enrichment preserve a temporary document; later identity changes invalidate", async t => {
  const f = fixture(t, { ...SESSION, userId: null });
  const document = await f.service.prepare("usage", META);
  f.set({ ...SESSION, userId: null });
  await setImmediate();
  assert.deepEqual(f.events, []);
  f.set(SESSION);
  await setImmediate();
  assert.deepEqual(f.events, []);
  f.set({ ...SESSION, userId: "different-user" });
  await until(() => f.events.length === 1);
  assert.deepEqual(f.events, [{ type: "platform-invalidated", raw: { generation: document.generation } }]);
});

for (const [name, next] of [
  ["sign-out", null], ["token", { ...SESSION, token: "new-private-token" }],
  ["origin", { ...SESSION, origin: "https://other.example.test" }],
  ["deployment", { ...SESSION, embeddedPageDist: "new-dist" }],
  ["headers", { ...SESSION, requestHeaders: { cookie: "fixture-header-secret" } }],
]) test(name + " changes invalidate exactly the issued generation", async t => {
  const f = fixture(t);
  const document = await f.service.prepare("usage", META);
  f.set(next);
  await until(() => f.events.length === 1);
  assert.deepEqual(f.events, [{ type: "platform-invalidated", raw: { generation: document.generation } }]);
});

test("a superseded prepare rejects promptly and its late account result cannot replace the new generation", async t => {
  const f = fixture(t);
  await f.service.prepare("usage", META);
  const held = deferred();
  const entered = deferred();
  f.readWith(() => { entered.resolve(); return held.promise; });
  const old = f.service.prepare("usage", META);
  const oldRejected = assert.rejects(old, e => safeFailure(e, "platform/superseded"));
  await entered.promise;
  f.readWith(async () => SESSION);
  const latest = await f.service.prepare("top-up", META);
  await oldRejected;
  held.resolve({ ...SESSION, token: "late-private-token" });
  await setImmediate();
  f.service.release(latest.generation - 1);
  const count = f.events.length;
  f.service.release(latest.generation);
  assert.deepEqual(f.events[count], { type: "platform-invalidated", raw: { generation: latest.generation } });
});

test("account changes during prepare reject the old snapshot and a later prepare uses the new account", async t => {
  const f = fixture(t);
  await f.service.prepare("usage", META);
  const held = deferred();
  const entered = deferred();
  f.readWith(() => { entered.resolve(); return held.promise; });
  const preparing = f.service.prepare("usage", META);
  const rejected = assert.rejects(preparing, e => safeFailure(e, "platform/superseded"));
  await entered.promise;
  f.readWith(async () => ({ ...SESSION, token: "next-token" }));
  f.set({ ...SESSION, token: "next-token" });
  await setImmediate();
  held.resolve(SESSION);
  await rejected;
  assert.equal((await f.service.prepare("usage", META)).token, "next-token");
});

test("close aborts pending work, disposes its watch and prevents late account results", async t => {
  const f = fixture(t);
  const document = await f.service.prepare("usage", META);
  await f.service.close();
  assert.equal(f.subscribed(), false);
  assert.deepEqual(f.events, [{ type: "platform-invalidated", raw: { generation: document.generation } }]);
  await assert.rejects(f.service.prepare("usage", META), e => safeFailure(e, "platform/closed"));

  const pending = fixture(t);
  await pending.service.prepare("usage", META);
  const held = deferred();
  const entered = deferred();
  pending.readWith(() => { entered.resolve(); return held.promise; });
  const preparation = pending.service.prepare("usage", META);
  const rejected = assert.rejects(preparation, e => safeFailure(e, "platform/closed"));
  await entered.promise;
  await pending.service.close();
  await rejected;
  held.resolve(SESSION);
});

test("release is generation-scoped and invalid generations cannot close the current document", async t => {
  const f = fixture(t);
  const first = await f.service.prepare("usage", META);
  const latest = await f.service.prepare("usage", META);
  f.service.release(first.generation);
  for (const generation of [0, -1, "2", NaN, 1.5]) assert.throws(() => f.service.release(generation), { code: "platform/bad-request" });
  assert.equal(f.events.length, 1);
  f.service.release(latest.generation);
  f.service.release(latest.generation);
  assert.equal(f.events.length, 2);
});

test("provider and header exceptions are sanitized even when they spoof a platform error code", async t => {
  const f = fixture(t);
  await f.service.prepare("usage", META);
  f.readWith(async () => { throw Object.assign(new Error("fixture-provider-secret " + SESSION.token), { code: "platform/unavailable", details: { cookie: "fixture-header-secret" } }); });
  await assert.rejects(f.service.prepare("usage", META), e => safeFailure(e, "platform/unavailable"));
  const badHeaders = fixture(t, SESSION, () => { throw Object.assign(new Error("fixture-header-secret " + SESSION.token), { code: "platform/unavailable" }); });
  await assert.rejects(badHeaders.service.prepare("usage", META), e => safeFailure(e, "platform/unavailable"));
});

test("a late watch read cannot invalidate a document prepared from a newer snapshot", async t => {
  const f = fixture(t);
  await f.service.prepare("usage", META);
  const held = deferred();
  const entered = deferred();
  f.readWith(() => { entered.resolve(); return held.promise; });
  f.set({ ...SESSION, token: "obsolete-watch-token" });
  await entered.promise;
  f.readWith(async () => SESSION);
  const latest = await f.service.prepare("top-up", META);
  const count = f.events.length;
  held.resolve({ ...SESSION, token: "obsolete-watch-token" });
  await setImmediate();
  assert.equal(f.events.length, count);
  f.set(null);
  f.readWith(async () => null);
  await until(() => f.events.length === count + 1);
  assert.deepEqual(f.events[count], { type: "platform-invalidated", raw: { generation: latest.generation } });
});

test("invalid account destinations and headers fail without reflecting provider input", async t => {
  for (const session of [
    { ...SESSION, origin: "https://user:fixture-provider-secret@platform.example.test" },
    { ...SESSION, origin: "https://platform.example.test/path?token=" + SESSION.token },
    { ...SESSION, origin: "http://platform.example.test" },
    { ...SESSION, requestHeaders: { cookie: "fixture-header-secret\r\nInjected: 1" } },
  ]) {
    const f = fixture(t, session);
    await assert.rejects(f.service.prepare("usage", META), e => safeFailure(e, "platform/unavailable"));
    assert.deepEqual(f.events, []);
  }
});

test("an account watch failure invalidates the active document and fails closed", async t => {
  const f = fixture(t);
  const document = await f.service.prepare("usage", META);
  f.failWatch(new Error("fixture-provider-secret " + SESSION.token));
  await until(() => f.events.length === 1);
  assert.deepEqual(f.events, [{ type: "platform-invalidated", raw: { generation: document.generation } }]);
  await assert.rejects(f.service.prepare("usage", META), e => safeFailure(e, "platform/unavailable"));
});
test("an unsupported desktop platform degrades instead of failing construction", async () => {
  const service = createNativePlatform({ get: () => { throw new Error("must not be consulted"); } }, {
    emitEvent: () => {}, platformClientHeaders: () => ({ "x-client-locale": "en_US" }), platform: "linux",
  });
  await assert.rejects(service.prepare("usage", META), e => safeFailure(e, "platform/unavailable"));
  service.release(1);
  await service.close();
  await assert.rejects(service.prepare("usage", META), e => safeFailure(e, "platform/closed"));
});

test("a supported desktop platform still requires the account service", () => {
  assert.throws(
    () => createNativePlatform({ get: () => { throw new Error("missing"); } }, {
      emitEvent: () => {}, platformClientHeaders: () => ({}), platform: "win32",
    }),
    e => safeFailure(e, "platform/unavailable"),
  );
});
