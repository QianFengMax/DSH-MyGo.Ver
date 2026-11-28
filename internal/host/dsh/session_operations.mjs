import { randomUUID } from "node:crypto";

function failure(code, message) { return Object.assign(new Error(message), { code }); }
function checkArgs(args, min, max = min) {
  if (!Array.isArray(args) || args.length < min || args.length > max) throw failure("native/bad-request", "Invalid Session operation arguments");
}

/** Independent native journal owners; no entry changes the foreground follower. */
export function createSessionOperations({ root, admin, assertSession, addressOf, prepareChildPrompt, eventFromFrame, snapshotWithPaths, eventWithPaths, emit, lifetime }) {
  const owners = new Map();
  const send = (state, event) => emit({ kind: "session-event", id: state.id, event });
  async function releaseIterator(iterator) {
    try { await iterator.return?.(); } catch (error) {
      // The opening request or owner stream already reports its follow failure.
    }
  }
  function owner(id) {
    const state = owners.get(id);
    if (!state) throw failure("session/reference-released", "Session reference has been released");
    return state;
  }
  function disconnect(state) {
    const controller = state.controller;
    state.controller = undefined;
    controller?.abort();
  }
  async function connect(state, signal, keepConnected, publishSnapshot = true) {
    if (state.controller) {
      if (state.snapshot !== undefined) return state.snapshot;
      throw failure("native/not-ready", "Session connection is still opening");
    }
    const controller = new AbortController();
    state.controller = controller;
    const openingSignal = AbortSignal.any([controller.signal, signal, lifetime]);
    const abortOpening = () => controller.abort(openingSignal.reason);
    openingSignal.addEventListener("abort", abortOpening, { once: true });
    if (openingSignal.aborted) abortOpening();
    const iterator = root.sessionController.follow({
      address: state.address, maxMessages: state.maxMessages, assistantStream: true,
    }, controller.signal)[Symbol.asyncIterator]();
    try {
      const first = await iterator.next();
      if (first.done || first.value?.type !== "snapshot") throw failure("session/open-failed", "Session follow ended before its snapshot");
      controller.signal.throwIfAborted();
      if (owners.get(state.id) !== state || state.controller !== controller) throw failure("session/reference-released", "Session connection was superseded");
      state.cursor = first.value.cursor;
      state.snapshot = snapshotWithPaths(first.value);
      if (publishSnapshot) send(state, { sessionId: state.sessionId, type: "snapshot", seq: first.value.cursor, raw: state.snapshot });
      if (!keepConnected) {
        disconnect(state);
        void releaseIterator(iterator);
        return state.snapshot;
      }
      // The request's context owns opening only; the retained connection has its
      // own lifetime and is explicitly disconnected by its owner.
      openingSignal.removeEventListener("abort", abortOpening);
      void (async () => {
        try {
          for (;;) {
            const next = await iterator.next();
            if (next.done) {
              if (!controller.signal.aborted && state.controller === controller) throw failure("session/stream-ended", "Session follow ended; reconnect to restore the journal");
              break;
            }
            if (controller.signal.aborted || state.controller !== controller) break;
            const frame = next.value;
            if (Number.isSafeInteger(frame?.event?.seq)) state.cursor = frame.event.seq;
            else if (Number.isSafeInteger(frame?.seq)) state.cursor = frame.seq;
            send(state, eventFromFrame(state.sessionId, frame));
          }
        } catch (error) {
          if (!controller.signal.aborted && state.controller === controller) send(state, { sessionId: state.sessionId, type: "error", error: { code: error.code ?? "session/stream-failed", message: error.message ?? String(error) } });
        } finally {
          if (state.controller === controller) state.controller = undefined;
          await releaseIterator(iterator);
        }
      })();
      return state.snapshot;
    } catch (error) {
      if (state.controller === controller) disconnect(state);
      void releaseIterator(iterator);
      throw error;
    } finally {
      openingSignal.removeEventListener("abort", abortOpening);
    }
  }
  return {
    async attach(id, sessionId, options, signal) {
      if (!id || owners.has(id)) throw failure("native/bad-request", "A unique Session owner id is required");
      const state = { id, sessionId, maxMessages: options?.maxMessages > 0 ? options.maxMessages : 100, address: addressOf(sessionId), controller: undefined, cursor: -1, snapshot: undefined };
      owners.set(id, state);
      try {
        await assertSession(sessionId, state.address);
        signal.throwIfAborted();
        if (owners.get(id) !== state) throw failure("session/reference-released", "Session owner was released during attach");
        return await connect(state, signal, options?.connected !== false, false);
      } catch (error) {
        if (owners.get(id) === state) owners.delete(id);
        disconnect(state);
        throw error;
      }
    },
    setConnected(id, connected, signal) {
      const state = owner(id);
      if (!connected) { disconnect(state); return null; }
      return connect(state, signal, true);
    },
    detach(id) {
      const state = owners.get(id);
      if (state) { owners.delete(id); disconnect(state); }
      return { accepted: true };
    },
    async page(id, request, signal) {
      const state = owner(id);
      const value = await root.sessionController.page({
        throughSeq: state.cursor, ...request, address: state.address,
      }, signal);
      return { ...value, records: value.records.map(record => ({ ...record, event: eventWithPaths(record.event) })) };
    },
    event(event) { for (const state of owners.values()) { if (state.controller && state.sessionId === event.sessionId) send(state, event); } },
    projection(frame) {
      for (const state of owners.values()) {
        if (!state.controller) continue;
        if (frame.type === "projection" && frame.sessionId === state.sessionId) send(state, { sessionId: state.sessionId, type: "projection", seq: frame.seq, raw: frame });
        if (frame.type === "baseline" && frame.value.projections?.[state.sessionId]) {
          const projections = frame.value.projections[state.sessionId];
          send(state, { sessionId: state.sessionId, type: "projection-baseline", seq: projections.asOfSeq, raw: { type: "projection-baseline", projections } });
        }
      }
    },
    async call(sessionId, method, args, signal) {
      if (method === "beginSubmission") throw failure("native/client-local-operation", "beginSubmission is local Session echo state; register it in the owning client generation");
      await assertSession(sessionId);
      signal.throwIfAborted();
      switch (method) {
        case "prompt": {
          checkArgs(args, 2, 3);
          const [content, mode, requestId] = args;
          if (!Array.isArray(content) || !["queue", "steer"].includes(mode) || (requestId !== undefined && (typeof requestId !== "string" || !requestId))) throw failure("native/bad-request", "prompt requires content, queue/steer mode and optional requestId");
          const address = addressOf(sessionId);
          if (address?.kind === "subagent") {
            if (content.some(part => part?.type === "file")) throw failure("subagent/attachment-invalid", "Subagent continuation does not accept files");
            await prepareChildPrompt(address);
            signal.throwIfAborted();
            await admin.promptChild({ requestId: requestId ?? randomUUID(), parentSessionId: address.parentSessionId, childSessionId: address.childSessionId, mode: address.mode, delivery: mode, content, clientTimeZone: Intl.DateTimeFormat().resolvedOptions().timeZone }, signal);
            return { accepted: true };
          }
          return root.fileUploads.prompt({ sessionId, content, mode, requestId: requestId ?? randomUUID(), clientTimeZone: Intl.DateTimeFormat().resolvedOptions().timeZone }, signal);
        }
        case "readAttachment": checkArgs(args, 1); return root.sessionController.attachment({ sessionId, attachment: args[0], attachmentId: args[0]?.attachmentId ?? args[0] });
        case "updateQueue": checkArgs(args, 2); return root.sessionController.updateQueue({ sessionId, itemId: args[0], action: args[1] });
        case "cancel": {
          checkArgs(args, 0);
          const address = addressOf(sessionId);
          if (address?.kind === "subagent") {
            if (typeof root.subagents.interruptByUser === "function") return root.subagents.interruptByUser(address.childSessionId);
            return root.subagents.interruptByParent(address.childSessionId, address.parentSessionId, address.mode);
          }
          return root.sessionController.cancel({ sessionId });
        }
        case "rename": checkArgs(args, 1); return root.sessionController.rename({ sessionId, title: args[0] });
        case "command": {
          checkArgs(args, 1);
          const value = await admin.call("commands", "execute", [sessionId, args[0], []], signal);
          return { matched: value !== null && value !== undefined };
        }
        default: throw failure("native/method-not-allowed", "This Session operation is not available");
      }
    },
    close() { for (const state of owners.values()) disconnect(state); owners.clear(); },
  };
}
