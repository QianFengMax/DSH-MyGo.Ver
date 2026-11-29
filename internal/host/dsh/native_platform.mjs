/** Private Host preparation for account-owned Platform documents; never register as an account RPC. */
const METADATA_KEYS = ["version", "locale", "timezoneOffsetSeconds"];
const DESKTOP_PLATFORMS = ["win32", "darwin"];
const HEADER_NAME = /^[!#$%&'*+.^_`|~0-9A-Za-z-]+$/u;

class PlatformFailure extends Error {
  constructor(code, message) {
    super(message);
    this.code = "platform/" + code;
  }
}

function failure(code, message) {
  return new PlatformFailure(code, message);
}

function metadataOf(value) {
  if (!value || typeof value !== "object" || Array.isArray(value) ||
      METADATA_KEYS.some(key => !Object.hasOwn(value, key)) ||
      typeof value.version !== "string" || !value.version.trim() || /[\r\n\0]/u.test(value.version) ||
      typeof value.locale !== "string" || !value.locale.trim() || /[\r\n\0]/u.test(value.locale) ||
      !Number.isSafeInteger(value.timezoneOffsetSeconds)) {
    throw failure("bad-request", "Platform client metadata is invalid");
  }
  return { version: value.version, locale: value.locale, timezoneOffsetSeconds: value.timezoneOffsetSeconds };
}

function headersOf(value) {
  if (value === undefined) return {};
  if (!value || typeof value !== "object" || Array.isArray(value)) throw failure("unavailable", "Platform session is unavailable");
  const headers = {};
  for (const [name, content] of Object.entries(value)) {
    if (!HEADER_NAME.test(name) || typeof content !== "string" || /[\r\n\0]/u.test(content)) {
      throw failure("unavailable", "Platform session is unavailable");
    }
    Object.defineProperty(headers, name.toLowerCase(), { value: content, enumerable: true, configurable: true, writable: true });
  }
  return headers;
}

function sessionOf(value) {
  if (value === null) return null;
  if (!value || typeof value !== "object" || typeof value.origin !== "string" ||
      typeof value.token !== "string" || !value.token || /[\r\n\0]/u.test(value.token) ||
      !(value.userId === null || typeof value.userId === "string") ||
      !(value.embeddedPageDist === undefined || typeof value.embeddedPageDist === "string")) {
    throw failure("unavailable", "Platform session is unavailable");
  }
  const origin = new URL(value.origin);
  const loopback = origin.hostname === "127.0.0.1" || origin.hostname === "localhost" || origin.hostname === "[::1]";
  if (origin.origin !== value.origin || origin.username || origin.password ||
      !(origin.protocol === "https:" || origin.protocol === "http:" && loopback)) {
    throw failure("unavailable", "Platform session is unavailable");
  }
  return {
    origin: value.origin, token: value.token, userId: value.userId,
    embeddedPageDist: value.embeddedPageDist, requestHeaders: headersOf(value.requestHeaders),
  };
}

function sameSession(previous, next) {
  if (previous === null || next === null) return previous === next;
  if (previous.origin !== next.origin || previous.token !== next.token || previous.embeddedPageDist !== next.embeddedPageDist ||
      previous.userId !== null && previous.userId !== next.userId) return false;
  const names = Object.keys(previous.requestHeaders);
  return names.length === Object.keys(next.requestHeaders).length && names.every(name => previous.requestHeaders[name] === next.requestHeaders[name]);
}

/**
 * @param root - activated Host Context that owns deepseekAccount.
 * @param options - private event sink, installed account header function, and desktop OS.
 * @returns prepare/release/close methods; only the administration transport may use prepare.
 */
export function createNativePlatform(root, { emitEvent, platformClientHeaders, platform = process.platform }) {
  if (typeof emitEvent !== "function" || typeof platformClientHeaders !== "function") {
    throw failure("unavailable", "Platform service is unavailable");
  }
  // Platform documents (usage, top-up) are a feature of the signed Windows and
  // macOS desktop clients. Another OS is a supported configuration, not a
  // broken one: the service answers every preparation with platform/unavailable
  // so Settings keeps loading, instead of throwing here and taking the whole
  // administration runtime down with it (the shell then reports every page as
  // "runtime exited before ready").
  if (!DESKTOP_PLATFORMS.includes(platform)) {
    let closed = false;
    const unsupported = () => failure("unavailable",
      "Platform documents are available in the Windows and macOS desktop clients only");
    return {
      async prepare() {
        throw closed ? failure("closed", "Platform service is closed") : unsupported();
      },
      release() {},
      async close() { closed = true; },
    };
  }
  let account;
  try { account = root.get("deepseekAccount"); }
  catch (_lookupFailure) { throw failure("unavailable", "Platform account is unavailable"); }
  if (typeof account?.getPlatformSession !== "function" || typeof account?.watch !== "function") {
    throw failure("unavailable", "Platform account is unavailable");
  }
  const lifetime = new AbortController();
  let generation = 0;
  let operation;
  let active;
  let accountEpoch = 0;
  let readSequence = 0;
  let unavailable = false;
  let resolveReady;
  const ready = new Promise(resolve => { resolveReady = resolve; });
  const cancelled = () => lifetime.signal.aborted ? failure("closed", "Platform service is closed")
    : unavailable ? failure("unavailable", "Platform account is unavailable")
    : failure("superseded", "Platform preparation is no longer current");

  const invalidate = () => {
    operation?.abort();
    operation = undefined;
    const previous = active;
    active = undefined;
    if (previous !== undefined) {
      try { emitEvent({ type: "platform-invalidated", raw: { generation: previous.generation } }); }
      catch (_eventSinkFailure) { /* Event delivery belongs to the Host transport; never expose its diagnostics. */ }
    }
  };
  const awaitCurrent = async (promise, signal) => {
    signal.throwIfAborted();
    let onAbort;
    try {
      return await Promise.race([promise, new Promise((_resolve, reject) => {
        onAbort = () => reject(cancelled());
        signal.addEventListener("abort", onAbort, { once: true });
      })]);
    } finally {
      signal.removeEventListener("abort", onAbort);
    }
  };
  const readSession = async signal => {
    const sequence = ++readSequence;
    try {
      const session = sessionOf(await awaitCurrent(Promise.resolve().then(() => account.getPlatformSession()), signal));
      return { session, sequence };
    } catch (_sessionFailure) {
      if (signal.aborted) throw cancelled();
      throw failure("unavailable", "Platform account is unavailable");
    }
  };
  const watcher = (async () => {
    try {
      for await (const _state of account.watch(lifetime.signal, true)) {
        ++accountEpoch;
        const observed = await readSession(lifetime.signal);
        if (active !== undefined && observed.sequence >= active.sequence) {
          if (!sameSession(active.session, observed.session)) invalidate();
          else active.session = observed.session;
        }
        resolveReady();
      }
      if (!lifetime.signal.aborted) unavailable = true;
    } catch (_watchFailure) {
      if (!lifetime.signal.aborted) unavailable = true;
    } finally {
      if (unavailable) invalidate();
      resolveReady();
    }
  })();

  return {
    /** Return one credential snapshot to the Host; each valid request supersedes the prior document. */
    async prepare(page, clientMetadata) {
      if (page !== "usage" && page !== "top-up") throw failure("bad-request", "Unsupported Platform page");
      const client = metadataOf(clientMetadata);
      if (lifetime.signal.aborted) throw failure("closed", "Platform service is closed");
      if (unavailable) throw failure("unavailable", "Platform account is unavailable");
      invalidate();
      const currentGeneration = ++generation;
      const current = new AbortController();
      operation = current;
      try {
        await awaitCurrent(ready, current.signal);
        if (unavailable) throw failure("unavailable", "Platform account is unavailable");
        const epoch = accountEpoch;
        const observed = await readSession(current.signal);
        if (epoch !== accountEpoch || operation !== current || lifetime.signal.aborted) throw cancelled();
        if (observed.session === null) throw failure("signed-out", "Platform account is signed out");
        const session = observed.session;
        const headers = { ...session.requestHeaders, ...headersOf(platformClientHeaders(platform, client)) };
        const locale = headers["x-client-locale"];
        if (locale !== "zh_CN" && locale !== "en_US") throw failure("unavailable", "Platform client identity is unavailable");
        const url = new URL(page === "usage" ? "/usage" : "/top_up", session.origin);
        if (session.embeddedPageDist) url.searchParams.set("dist", session.embeddedPageDist);
        active = { generation: currentGeneration, ...observed };
        return { generation: currentGeneration, origin: session.origin, url: url.href, token: session.token, userId: session.userId, headers, locale };
      } catch (error) {
        if (current.signal.aborted || lifetime.signal.aborted) throw cancelled();
        if (error instanceof PlatformFailure) throw error;
        throw failure("unavailable", "Platform document could not be prepared");
      } finally {
        if (operation === current) operation = undefined;
      }
    },
    /** A late release cannot close a newer document or cancel its preparation. */
    release(releasedGeneration) {
      if (!Number.isSafeInteger(releasedGeneration) || releasedGeneration <= 0) throw failure("bad-request", "Invalid Platform generation");
      if (releasedGeneration === generation) invalidate();
    },
    /** Stop observation and invalidate both the current document and unfinished preparations. */
    async close() {
      lifetime.abort();
      invalidate();
      await watcher;
    },
  };
}
