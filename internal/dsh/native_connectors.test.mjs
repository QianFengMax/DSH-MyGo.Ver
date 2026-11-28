import assert from "node:assert/strict";
import test from "node:test";
import { installNativeConnectors } from "./native_connectors.mjs";

const COPY = {
  title: { en: "Fixture account", zh: "演示账号" },
  hint: { en: "Shared with the terminal.", zh: "与终端共用。" },
  activation: {
    title: { en: "Connect Fixture", zh: "连接演示账号" },
    body: { en: "The plugin is on.", zh: "插件已开启。" },
    connect: { en: "Connect", zh: "连接" },
  },
};
const CONNECTED_NOTICE = { en: "Fixture connected", zh: "演示账号已连接" };

function display(view) {
  if (view.account.state === "in") {
    return { phase: "connected", status: { en: "Connected", zh: "已连接" }, buttons: [], notes: [] };
  }
  if (view.operation !== undefined) {
    return {
      phase: "connecting",
      status: { en: `Connecting: ${view.operation.phase}`, zh: `正在连接：${view.operation.phase}` },
      buttons: [{ label: { en: "Cancel", zh: "取消" }, command: { kind: "cancel" }, variant: "ghost" }],
      notes: [],
    };
  }
  return {
    phase: "disconnected",
    status: { en: "Not connected", zh: "未连接" },
    buttons: [{ label: { en: "Connect", zh: "连接" }, command: { kind: "start", operation: "connect" }, variant: "primary" }],
    notes: [],
  };
}

function fakeAccount(initial = { account: { state: "out" } }) {
  let view = initial;
  const listeners = new Set();
  const calls = { refresh: 0, start: [], cancel: [] };
  const notify = () => { for (const listener of [...listeners]) listener(); };
  const source = {
    snapshot: () => view,
    observe(listener) {
      listeners.add(listener);
      return () => { listeners.delete(listener); };
    },
    refresh() { calls.refresh += 1; },
    start(kind) {
      calls.start.push(kind);
      const operation = { id: `op-${calls.start.length}`, kind, phase: "starting", cancellable: true };
      view = { ...view, operation };
      notify();
      return operation.id;
    },
    async cancel(id) {
      calls.cancel.push(id);
      if (view.operation?.id !== id) return;
      view = { account: view.account, result: { id, kind: view.operation.kind, outcome: "cancelled" } };
      notify();
    },
  };
  return {
    source,
    listeners,
    calls,
    publish(next) { view = next; notify(); },
    view: () => view,
  };
}

function registration(key, account, packageName = key) {
  return {
    key,
    ...packageName === null ? {} : { packageName },
    source: account.source,
    operations: [{ kind: "check" }, { kind: "connect", notice: CONNECTED_NOTICE }],
    copy: COPY,
    present: display,
  };
}

async function nextFrame(iterator) {
  const result = await iterator.next();
  assert.equal(result.done, false, "watch ended before the expected frame");
  return result.value;
}

test("an empty registry watches an empty list and closes its streams", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const iterator = service.watch(new AbortController().signal)[Symbol.asyncIterator]();
  assert.deepEqual(await nextFrame(iterator), { accounts: [] });

  const pending = iterator.next();
  service.close();
  assert.deepEqual(await pending, { done: true, value: undefined });
  assert.deepEqual(
    await service.watch(new AbortController().signal)[Symbol.asyncIterator]().next(),
    { done: true, value: undefined },
    "a stream opened after close has nothing to serve",
  );

  assert.throws(() => service.register(registration("@acme/late", fakeAccount())), {
    code: "connector-accounts/closed",
    message: "connectorAccounts: registry disposed",
  });
  await assert.rejects(() => service.start("@acme/late", "check"), { code: "connector-accounts/closed" });
  await assert.rejects(() => service.cancel("@acme/late", "op-1"), { code: "connector-accounts/closed" });
});

test("register publishes an account and its disposer withdraws it", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const iterator = service.watch(new AbortController().signal)[Symbol.asyncIterator]();
  assert.deepEqual(await nextFrame(iterator), { accounts: [] });

  const account = fakeAccount();
  const dispose = service.register(registration("@acme/fixture", account));
  assert.equal(account.calls.refresh, 1, "a page that already follows checks a newly registered account");
  assert.deepEqual((await nextFrame(iterator)).accounts, [{
    key: "@acme/fixture",
    packageName: "@acme/fixture",
    copy: COPY,
    display: display({ account: { state: "out" } }),
  }]);

  const pending = iterator.next();
  dispose();
  assert.deepEqual((await pending).value, { accounts: [] });
  dispose();
  assert.equal(account.listeners.size, 0, "the disposer stops observing and is idempotent");

  const second = fakeAccount();
  service.register(registration("@acme/fixture", second));
  assert.equal(second.calls.refresh, 1);
  assert.equal((await nextFrame(iterator)).accounts.length, 1);
  service.close();
  assert.equal(second.listeners.size, 0, "closing releases every remaining observer");
});

test("a key and a package each accept only one account", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  service.register(registration("@acme/fixture", fakeAccount()));
  assert.throws(() => service.register(registration("@acme/fixture", fakeAccount())), {
    code: "connector-accounts/already-registered",
    message: "connectorAccounts: @acme/fixture is already registered",
  });
  assert.throws(() => service.register(registration("mcp:fixture", fakeAccount(), "@acme/fixture")), {
    code: "connector-accounts/package-taken",
    message: "connectorAccounts: @acme/fixture already has an account",
  });
  // An account no bundle owns has no package to collide on.
  service.register(registration("mcp:custom", fakeAccount(), null));
  service.close();
});

test("start runs the registered operation and source changes reach each frame", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const account = fakeAccount();
  service.register(registration("@acme/fixture", account));
  const iterator = service.watch(new AbortController().signal)[Symbol.asyncIterator]();
  const first = await nextFrame(iterator);
  assert.equal(first.accounts[0].display.phase, "disconnected");
  assert.equal(account.calls.refresh, 1, "the first subscriber checks every account it follows");

  await assert.rejects(() => service.start("@acme/fixture", "sign-out"), {
    code: "connector-accounts/unknown-operation",
    message: "connectorAccounts: @acme/fixture has no page operation sign-out",
  });
  assert.deepEqual(account.calls.start, [], "an unknown operation never reaches the account source");

  assert.equal(await service.start("@acme/fixture", "connect"), "op-1");
  assert.deepEqual(account.calls.start, ["connect"]);
  const starting = (await nextFrame(iterator)).accounts[0];
  assert.deepEqual(starting.operation, { id: "op-1" });
  assert.equal(starting.display.phase, "connecting");
  assert.equal(starting.display.status.en, "Connecting: starting");

  await assert.rejects(() => service.start("@acme/fixture", "connect"), {
    code: "connector-accounts/operation-in-progress",
    message: "connectorAccounts: @acme/fixture already has an operation in progress",
  });

  account.publish({
    ...account.view(),
    operation: { id: "op-1", kind: "connect", phase: "authorizing", cancellable: true, authorizationUrl: "https://example.com/authorize" },
  });
  const authorizing = (await nextFrame(iterator)).accounts[0];
  assert.deepEqual(authorizing.operation, { id: "op-1", authorizationUrl: "https://example.com/authorize" });
  assert.equal(authorizing.display.status.en, "Connecting: authorizing");

  account.publish({ account: { state: "in" }, result: { id: "op-1", kind: "connect", outcome: "succeeded" } });
  const connected = (await nextFrame(iterator)).accounts[0];
  assert.equal(connected.display.phase, "connected");
  assert.equal(connected.operation, undefined);
  assert.deepEqual(connected.result, { id: "op-1", notice: CONNECTED_NOTICE });

  // Only a success names its registered operation's notice; other outcomes keep the id alone.
  account.publish({ account: { state: "in" }, result: { id: "op-1", kind: "check", outcome: "succeeded" } });
  assert.deepEqual((await nextFrame(iterator)).accounts[0].result, { id: "op-1" });
  account.publish({ account: { state: "out" }, result: { id: "op-1", kind: "connect", outcome: "failed" } });
  assert.deepEqual((await nextFrame(iterator)).accounts[0].result, { id: "op-1" });

  // A settled operation no longer blocks the next one.
  assert.equal(await service.start("@acme/fixture", "connect"), "op-2");
  service.close();
});

test("cancel ends only the named account's matching operation", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const a = fakeAccount();
  const b = fakeAccount();
  service.register(registration("@acme/a", a));
  service.register(registration("@acme/b", b));
  const iterator = service.watch(new AbortController().signal)[Symbol.asyncIterator]();
  assert.equal((await nextFrame(iterator)).accounts.length, 2);

  assert.equal(await service.start("@acme/a", "connect"), "op-1");
  assert.equal(await service.start("@acme/b", "connect"), "op-1");
  assert.equal(await service.cancel("@acme/a", "op-1"), null, "cancel reports the wire's explicit null");
  assert.deepEqual(a.calls.cancel, ["op-1"]);
  assert.deepEqual(b.calls.cancel, [], "the other account's operation is not touched");

  const frame = await nextFrame(iterator);
  const entryA = frame.accounts.find((entry) => entry.key === "@acme/a");
  const entryB = frame.accounts.find((entry) => entry.key === "@acme/b");
  assert.deepEqual(entryA.result, { id: "op-1" });
  assert.equal(entryA.operation, undefined);
  assert.deepEqual(entryB.operation, { id: "op-1" });
  assert.equal(entryB.result, undefined);

  // A foreign id is passed through unchanged; the source decides and nothing else moves.
  await service.cancel("@acme/b", "op-404");
  assert.deepEqual(b.calls.cancel, ["op-404"]);
  assert.deepEqual(b.view().operation, { id: "op-1", kind: "connect", phase: "starting", cancellable: true });

  for (const call of [
    () => service.start("@acme/other", "connect"),
    () => service.cancel("@acme/other", "op-1"),
  ]) {
    await assert.rejects(call, {
      code: "connector-accounts/not-registered",
      message: "connectorAccounts: @acme/other is not registered",
    });
  }
  service.close();
});

test("a registration without a source or present is refused", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const account = fakeAccount();
  assert.throws(() => service.register({ key: "x", copy: COPY, operations: [] }),
    /requires a source with snapshot, observe, refresh, start, and cancel/);
  assert.throws(() => service.register({ key: "x", source: account.source, copy: COPY, operations: [] }),
    /requires present\(view\)/);
  assert.throws(() => service.register({ key: "", source: account.source, copy: COPY, operations: [], present: display }),
    /non-empty key/);
  service.close();
});

test("aborting one follower ends only that stream", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const account = fakeAccount();
  service.register(registration("@acme/fixture", account));
  const controller = new AbortController();
  const aborted = service.watch(controller.signal)[Symbol.asyncIterator]();
  assert.equal((await nextFrame(aborted)).accounts.length, 1);
  const remaining = service.watch(new AbortController().signal)[Symbol.asyncIterator]();
  assert.equal((await nextFrame(remaining)).accounts.length, 1);

  const pending = aborted.next();
  controller.abort();
  assert.deepEqual(await pending, { done: true, value: undefined });

  // The other follower still delivers changes after the first one leaves.
  account.publish({ account: { state: "in" } });
  assert.equal((await nextFrame(remaining)).accounts[0].display.phase, "connected");
  service.close();
});

test("a Host context owns the registry lifetime when it exposes effect", { timeout: 10_000 }, async () => {
  let dispose;
  const root = {
    effect(callback, label) {
      assert.equal(label, "connector-accounts: registry lifetime");
      dispose = callback();
    },
  };
  const service = installNativeConnectors(root);
  const iterator = service.watch(new AbortController().signal)[Symbol.asyncIterator]();
  await nextFrame(iterator);
  const pending = iterator.next();
  dispose();
  assert.deepEqual(await pending, { done: true, value: undefined });
  assert.throws(() => service.register(registration("@acme/after", fakeAccount())), {
    code: "connector-accounts/closed",
  });
});

test("close rejects a start still waiting on its source", { timeout: 10_000 }, async () => {
  const service = installNativeConnectors({});
  const account = fakeAccount();
  account.source.start = () => new Promise(() => {});
  service.register(registration("@acme/slow", account));
  const pending = service.start("@acme/slow", "connect");
  service.close();
  await assert.rejects(() => pending, {
    code: "connector-accounts/closed",
    message: "connectorAccounts: registry disposed",
  });
});
