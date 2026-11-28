/** Account notification capabilities and SDK-owned state/expiry streams. */
import { readFile } from "node:fs/promises";
import { officialModule } from "./native_profile.mjs";

const NOTIFICATION_METHODS = ["getNotifications", "getNotificationContent", "reportNotificationEvent"];
const SOURCE_VERSION = "0.2.3-alpha.2";

function sdkFailure(code, message, details) {
  return Object.assign(new Error(message), { code, details });
}

/**
 * @param root - activated official account Host.
 * @param options - installation path, shared lifetime, and safe native event sink.
 * @returns capability inspection, notification calls, and stream completion.
 */
export async function createNativeAccountNotices(root, { runtimeRoot, signal, emitEvent, administration }) {
  const controller = root.get("accountController") ?? root.get("deepseekAccount");
  const provider = root.get("deepseekAccount");
  const notificationOwner = NOTIFICATION_METHODS.every(method => typeof provider?.[method] === "function") ? provider
    : NOTIFICATION_METHODS.every(method => typeof controller?.[method] === "function") ? controller : undefined;
  const manifest = JSON.parse(await readFile(new URL(officialModule(runtimeRoot, "dsh", "package.json")), "utf8"));
  const clientModules = root.get("clientModules");
  const notificationPollInterval = () => clientModules?.graph?.().entries
    .find(row => row.id === "@deepseek-ai/dsh-client-ui-account-notifications")?.config?.notificationPollIntervalMs ?? 600_000;
  const capabilities = {
    installedVersion: manifest.version,
    notificationContractSourceVersion: SOURCE_VERSION,
    notificationPollIntervalMs: notificationPollInterval(),
    notifications: notificationOwner !== undefined,
    notificationMethods: Object.fromEntries(NOTIFICATION_METHODS.map(method => [method,
      typeof provider?.[method] === "function" || typeof controller?.[method] === "function"])),
    watch: typeof controller?.watch === "function" || typeof controller?.watchState === "function",
    watchExpiry: typeof controller?.watchExpiry === "function",
    stateFormat: typeof controller?.watchState === "function" ? "account-update" : "account-view",
    stateUpdatesHaveDiscriminant: typeof controller?.watchState === "function",
  };
  emitEvent({ type: "account-capabilities", raw: { ...capabilities } });
  const releaseConfig = clientModules?.onGraphChanged?.(() => {
    const interval = notificationPollInterval();
    if (capabilities.notificationPollIntervalMs === interval) return;
    capabilities.notificationPollIntervalMs = interval;
    emitEvent({ type: "account-capabilities", raw: { ...capabilities } });
  });
  if (signal.aborted) releaseConfig?.();
  else signal.addEventListener("abort", () => { releaseConfig?.(); }, { once: true });
  const publishFailure = (stream, error) => {
    if (!signal.aborted) emitEvent({ type: "account-stream-failed", raw: {
      stream, code: typeof error?.code === "string" ? error.code : "account/stream-ended",
    } });
  };
  const stateStream = (async () => {
    let previousStatus;
    let first = true;
    try {
      const watch = controller?.watchState ?? controller?.watch;
      if (typeof watch !== "function") throw sdkFailure("account/state-unavailable", "The SDK has no account state stream");
      for await (const frame of watch.call(controller, signal)) {
        if (signal.aborted) return;
        const state = frame?.state ?? frame;
        if (!["signed-out", "credential-stored"].includes(state?.status)) {
          throw sdkFailure("account/state-invalid", "The SDK account state is invalid");
        }
        // rc.5 projects AccountView only and has no event discriminant. A later
        // signed-in frame can be a replacement grant with the same status.
        const updateType = frame?.type === "credentials-changed" ? "credentials-changed"
          : frame?.state ? "snapshot" : !first && state.status === "credential-stored" ? "credentials-changed" : "snapshot";
        emitEvent({ type: "account", raw: { ...state, updateType } });
        if (!administration && previousStatus === "credential-stored" && state.status === "signed-out" &&
            typeof controller.hasRunningAccountTasks === "function" && controller.hasRunningAccountTasks()) {
          root.emit("deepseek-account/signed-out");
        }
        previousStatus = state.status;
        first = false;
      }
      if (!signal.aborted) publishFailure("watch");
    } catch (error) { publishFailure("watch", error); }
  })();
  const expiryStream = (async () => {
    try {
      if (typeof controller?.watchExpiry !== "function") return;
      for await (const event of controller.watchExpiry(signal)) {
        if (signal.aborted) return;
        if (event === "session-expired") emitEvent({ type: "deepseek-account/session-expired" });
      }
      if (!signal.aborted) publishFailure("watchExpiry");
    } catch (error) { publishFailure("watchExpiry", error); }
  })();
  return {
    capabilities: () => capabilities,
    done: Promise.all([stateStream, expiryStream]),
    async call(method, args) {
      if (!NOTIFICATION_METHODS.includes(method)) throw sdkFailure("native/method-not-allowed", "Unsupported account notification method");
      if (signal.aborted) throw sdkFailure("account/closed", "The account runtime is closed");
      if (notificationOwner === undefined) throw sdkFailure("account/sdk-upgrade-required",
        "Account notifications require an SDK with the " + SOURCE_VERSION + " notification API; installed SDK " + manifest.version + " does not expose the complete notification API", {
          installedVersion: manifest.version, notificationContractSourceVersion: SOURCE_VERSION, missingMethods: NOTIFICATION_METHODS.filter(method => !capabilities.notificationMethods[method]),
        });
      const client = args[args.length - 1];
      if (!client || typeof client.version !== "string" || typeof client.locale !== "string" || !Number.isFinite(client.timezoneOffsetSeconds) ||
          method !== "getNotifications" && typeof args[0] !== "string" ||
          method === "reportNotificationEvent" && !["displayed", "cta_clicked", "dismissed"].includes(args[1])) {
        throw sdkFailure("native/bad-request", "Invalid account notification arguments");
      }
      return notificationOwner[method](...args);
    },
  };
}
