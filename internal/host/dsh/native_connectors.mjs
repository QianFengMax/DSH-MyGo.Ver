/**
 * Host-owned implementation of the official connector account registry.
 *
 * The installed runtime ships no `@deepseek-ai/dsh-client-ui-connector-account`
 * package, so this adapter keeps the same in-memory records the official Host
 * service keeps (packages/client/ui-connector-account/src/index.ts): a
 * registrant supplies its account `source` and `present` mapping, `watch`
 * rereads every source after each change, and `start`/`cancel` route a page
 * action to the account that registered it.
 *
 * Registrants own the account state. This service fabricates no account, phase,
 * operation result, or notice: a frame only projects `source.snapshot()`
 * through `present`, and only a succeeded result that names a registered
 * operation carries that operation's notice.
 */

const CLOSED_MESSAGE = "connectorAccounts: registry disposed";

function failure(code, message) {
  return Object.assign(new Error(message), { code });
}

function closedError() {
  return failure("connector-accounts/closed", CLOSED_MESSAGE);
}

function deferred() {
  let resolve;
  let reject;
  const promise = new Promise((settle, fail) => { resolve = settle; reject = fail; });
  return { promise, resolve, reject };
}

/**
 * Mount the connector account registry used by the native Host.
 * @param root - the Host Context: when it exposes `effect`, the registry closes
 *   with that fiber; the mounting plugin also calls `close()` on disposal.
 * @returns the `connectorAccounts` service.
 */
export function installNativeConnectors(root) {
  const accounts = new Map();
  const listeners = new Set();
  const pendingStarts = new Set();
  const lifetime = new AbortController();
  let subscribers = 0;
  let closing = false;

  const assertOpen = () => { if (closing) throw closedError(); };
  const changed = () => { for (const notify of listeners) notify(); };
  const registeredOf = (key) => {
    const registered = accounts.get(key);
    if (registered === undefined) {
      throw failure("connector-accounts/not-registered", `connectorAccounts: ${key} is not registered`);
    }
    return registered;
  };
  // One entry as the Plugins page receives it. The operation keeps only its id
  // and authorization page, and a success keeps only its registered notice.
  const entryOf = (key, registered) => {
    const view = registered.source.snapshot();
    if (view === null || typeof view !== "object") {
      throw failure("connector-accounts/invalid-view", `connectorAccounts: ${key} snapshot() returned no account view`);
    }
    const display = registered.present(view);
    if (display === null || typeof display !== "object") {
      throw failure("connector-accounts/invalid-display", `connectorAccounts: ${key} present(view) returned no display`);
    }
    const { operation, result } = view;
    const notice = result?.outcome === "succeeded"
      ? registered.operations.find((candidate) => candidate.kind === result.kind)?.notice
      : undefined;
    return {
      key,
      ...registered.packageName === undefined ? {} : { packageName: registered.packageName },
      copy: registered.copy,
      display,
      ...operation === undefined ? {} : {
        operation: {
          id: operation.id,
          ...operation.authorizationUrl === undefined ? {} : { authorizationUrl: operation.authorizationUrl },
        },
      },
      ...result === undefined ? {} : {
        result: { id: result.id, ...notice === undefined ? {} : { notice } },
      },
    };
  };

  /**
   * Show one connector account for as long as the returned disposer has not run.
   * @param registration - the account key, its bundle package, the account source,
   *   the page operations, the registrant copy, and the display mapping.
   * @returns an idempotent disposer that withdraws the account.
   * @throws when the fields a real account view needs are missing, or another
   *   account already uses the key or the package.
   */
  function register(registration) {
    assertOpen();
    if (registration === null || typeof registration !== "object") {
      throw new TypeError("connectorAccounts: register requires a registration object");
    }
    const { key, packageName, source, operations, copy, present } = registration;
    if (typeof key !== "string" || key.length === 0) {
      throw new TypeError("connectorAccounts: a registration requires a non-empty key");
    }
    if (packageName !== undefined && (typeof packageName !== "string" || packageName.length === 0)) {
      throw new TypeError(`connectorAccounts: ${key} has an invalid packageName`);
    }
    if (accounts.has(key)) {
      throw failure("connector-accounts/already-registered", `connectorAccounts: ${key} is already registered`);
    }
    if (packageName !== undefined) {
      for (const account of accounts.values()) {
        if (account.packageName === packageName) {
          throw failure("connector-accounts/package-taken", `connectorAccounts: ${packageName} already has an account`);
        }
      }
    }
    if (!Array.isArray(operations)) {
      throw new TypeError(`connectorAccounts: ${key} requires an operations array`);
    }
    for (const operation of operations) {
      if (operation === null || typeof operation !== "object" || typeof operation.kind !== "string" || operation.kind.length === 0) {
        throw new TypeError(`connectorAccounts: ${key} has an operation without a kind`);
      }
    }
    if (copy === null || typeof copy !== "object") {
      throw new TypeError(`connectorAccounts: ${key} requires copy`);
    }
    if (source === null || typeof source !== "object" ||
        ["snapshot", "observe", "refresh", "start", "cancel"].some((name) => typeof source[name] !== "function")) {
      throw new TypeError(`connectorAccounts: ${key} requires a source with snapshot, observe, refresh, start, and cancel`);
    }
    if (typeof present !== "function") {
      throw new TypeError(`connectorAccounts: ${key} requires present(view)`);
    }

    const registered = { key, packageName, source, operations: [...operations], copy, present, stop: undefined };
    const stop = source.observe(() => { changed(); });
    registered.stop = stop;
    accounts.set(key, registered);
    try {
      // A page that already follows the accounts checks a newly registered one.
      if (subscribers > 0) source.refresh();
    } catch (error) {
      stop();
      accounts.delete(key);
      throw error;
    }
    changed();

    let active = true;
    return () => {
      if (!active) return;
      active = false;
      stop();
      if (accounts.get(key) === registered) accounts.delete(key);
      changed();
    };
  }

  /**
   * Follow every registered account, current accounts first and then each change.
   * @param signal - the caller's observation lifetime; aborting it releases the
   *   follower, as does `close()` on the registry.
   * @returns the current accounts, then each changed set. Changes that arrive
   *   before the next read are coalesced into one frame.
   */
  async function* watch(signal) {
    const combined = signal === undefined ? lifetime.signal : AbortSignal.any([signal, lifetime.signal]);
    let wake = deferred();
    let dirty = true;
    const notify = () => { dirty = true; wake.resolve(); };
    listeners.add(notify);
    combined.addEventListener("abort", notify, { once: true });
    subscribers += 1;
    try {
      // Each new subscriber starts a check of each account that is not running
      // an operation; the source itself skips a running account.
      for (const registered of accounts.values()) registered.source.refresh();
      for (;;) {
        if (!dirty) await wake.promise;
        if (combined.aborted) break;
        wake = deferred();
        dirty = false;
        yield { accounts: [...accounts.entries()].map(([key, registered]) => entryOf(key, registered)) };
      }
    } finally {
      subscribers -= 1;
      listeners.delete(notify);
      combined.removeEventListener("abort", notify);
    }
  }

  /**
   * Start one operation the account registered as a page action.
   * @param key - the account key.
   * @param operation - the operation kind.
   * @returns the operation id the account's source assigned.
   * @throws for an unknown account or operation, for a key that already runs or
   *   is already starting an operation, or when the registry closes first.
   */
  async function start(key, operation) {
    assertOpen();
    const registered = registeredOf(key);
    const kind = registered.operations.find((candidate) => candidate.kind === operation)?.kind;
    if (kind === undefined) {
      throw failure("connector-accounts/unknown-operation", `connectorAccounts: ${key} has no page operation ${operation}`);
    }
    if (registered.starting === true || registered.source.snapshot()?.operation !== undefined) {
      throw failure("connector-accounts/operation-in-progress", `connectorAccounts: ${key} already has an operation in progress`);
    }

    registered.starting = true;
    const pending = { reject: undefined };
    const waiting = deferred();
    pending.reject = waiting.reject;
    pendingStarts.add(pending);
    try {
      const id = await Promise.race([Promise.resolve(registered.source.start(kind)), waiting.promise]);
      if (typeof id !== "string" || id.length === 0) {
        throw failure("connector-accounts/invalid-operation-id", `connectorAccounts: ${key} source returned no operation id`);
      }
      return id;
    } finally {
      pendingStarts.delete(pending);
      registered.starting = false;
    }
  }

  /**
   * Cancel one operation while its phase is cancellable, and wait for it to settle.
   * @param key - the account key.
   * @param operationId - the operation to cancel; the source ignores an id that is
   *   finished or not cancellable, so another operation is never touched.
   * @throws for an unknown account or a closed registry.
   */
  async function cancel(key, operationId) {
    assertOpen();
    await registeredOf(key).source.cancel(operationId);
    // The native wire reports success with an explicit JSON null; undefined
    // would be dropped by the bridge and read as a failure.
    return null;
  }

  /**
   * Close the registry: end every follower and reject each start still waiting on
   * its source. Operations whose id was already returned belong to their source,
   * which disposes them with the registrant.
   */
  function close() {
    if (closing) return;
    closing = true;
    lifetime.abort(closedError());
    for (const pending of pendingStarts) pending.reject(closedError());
    pendingStarts.clear();
    for (const registered of accounts.values()) {
      try { registered.stop(); }
      catch { /* A registrant's observer disposer must not block registry teardown. */ }
    }
    accounts.clear();
    listeners.clear();
  }

  const service = { register, watch, start, cancel, close };
  if (typeof root?.effect === "function") {
    root.effect(() => () => { service.close(); }, "connector-accounts: registry lifetime");
  }
  return service;
}
