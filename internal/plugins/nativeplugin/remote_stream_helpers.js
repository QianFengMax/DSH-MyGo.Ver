var __defProp = Object.defineProperty;
var __knownSymbol = (name, symbol) => (symbol = Symbol[name]) ? symbol : Symbol.for("Symbol." + name);
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
var __await = function(promise, isYieldStar) {
  this[0] = promise;
  this[1] = isYieldStar;
};
var __asyncGenerator = (__this, __arguments, generator) => {
  var resume = (k, v, yes, no) => {
    try {
      var x = generator[k](v), isAwait = (v = x.value) instanceof __await, done = x.done;
      Promise.resolve(isAwait ? v[0] : v).then((y) => isAwait ? resume(k === "return" ? k : "next", v[1] ? { done: y.done, value: y.value } : y, yes, no) : yes({ value: y, done })).catch((e) => resume("throw", e, yes, no));
    } catch (e) {
      no(e);
    }
  }, method = (k) => it[k] = (x) => new Promise((yes, no) => resume(k, x, yes, no)), it = {};
  return generator = generator.apply(__this, __arguments), it[__knownSymbol("asyncIterator")] = () => it, method("next"), method("throw"), method("return"), it;
};
var __forAwait = (obj, it, method) => (it = obj[__knownSymbol("asyncIterator")]) ? it.call(obj) : (obj = obj[__knownSymbol("iterator")](), it = {}, method = (key, fn) => (fn = obj[key]) && (it[key] = (arg) => new Promise((yes, no, done) => (arg = fn.call(obj, arg), done = arg.done, Promise.resolve(arg.value).then((value) => yes({ value, done }), no)))), method("next"), method("return"), it);
/* @__PURE__ */ (function() {
  class RemoteError extends Error {
    /**
     * @param code - stable failure code declared in {@link RemoteErrorDetailsMap}.
     * @param message - human diagnostic carried across the wire.
     * @param details - structured payload typed by the code.
     * @param options - standard Error options (`cause` survives in-process only).
     */
    constructor(code, message, details, options) {
      super(message, options);
      __publicField(this, "code");
      __publicField(this, "details");
      /** Structural marker: cross-realm/bundle identification never uses instanceof. */
      __publicField(this, "isDSHRemoteError", true);
      this.code = code;
      this.details = details;
      this.name = "RemoteError";
    }
  }
  function remoteErrorOf(value) {
    if (typeof value === "object" && value !== null && value.isDSHRemoteError === true && typeof value.code === "string") {
      return value;
    }
    return void 0;
  }
  var RemoteStreamCarrierError = class extends Error {
    /**
    * @param message - physical carrier failure description.
    * @param options - optional causal error.
    */
    constructor(message, options) {
      super(message, options);
      this.name = "RemoteStreamCarrierError";
    }
  };
  var RemoteStream = class {
    /**
    * @param connection - observable Host generation source used to pace retries.
    * @param options - domain stream opener, end classification, and diagnostics.
    */
    constructor(connection, options) {
      __publicField(this, "connection");
      __publicField(this, "options");
      __publicField(this, "lifetime", new AbortController());
      __publicField(this, "generationAbort");
      __publicField(this, "iterator");
      __publicField(this, "closing");
      __publicField(this, "revision", 0);
      __publicField(this, "taken", false);
      this.connection = connection;
      this.options = options;
    }
    /** Cancellation lifetime shared by the stream and sibling page requests. */
    get signal() {
      return this.lifetime.signal;
    }
    /** Interrupt the current generation and immediately request a replacement. */
    restart() {
      var _a;
      if (this.lifetime.signal.aborted) return;
      this.revision++;
      (_a = this.generationAbort) == null ? void 0 : _a.abort(/* @__PURE__ */ new Error(`${this.options.name} generation restarted`));
    }
    /**
    * Permanently stop this stream and wait for its iterator to close.
    * @returns when the active generation and consumer iterator are quiescent.
    */
    dispose() {
      var _a;
      if (this.closing !== void 0) return this.closing;
      if (!this.lifetime.signal.aborted) {
        const reason = /* @__PURE__ */ new Error(`${this.options.name} disposed`);
        this.lifetime.abort(reason);
        (_a = this.generationAbort) == null ? void 0 : _a.abort(reason);
      }
      const iterator = this.iterator;
      if (iterator === void 0) return Promise.resolve();
      const closing = closeRemoteStreamIterator(iterator);
      this.closing = closing;
      return closing;
    }
    /** @inheritdoc */
    [Symbol.asyncIterator]() {
      if (this.taken) throw new Error(`${this.options.name} already has a consumer`);
      this.taken = true;
      const iterator = this.read();
      this.iterator = iterator;
      return iterator;
    }
    read() {
      return __asyncGenerator(this, null, function* () {
        var _a, _b, _c;
        let attempt = 0;
        let generation = 0;
        let observedRevision = this.revision;
        try {
          while (!isAborted(this.lifetime.signal)) {
            if (observedRevision !== this.revision) {
              observedRevision = this.revision;
              attempt = 0;
            }
            const revision = this.revision;
            const generationAbort = new AbortController();
            this.generationAbort = generationAbort;
            const signal = AbortSignal.any([this.lifetime.signal, generationAbort.signal]);
            const generationId = ++generation;
            let accepted = false;
            try {
              try {
                for (var iter = __forAwait(this.options.open(signal)), more, temp, error; more = !(temp = yield new __await(iter.next())).done; more = false) {
                  const value = temp.value;
                  if (isAborted(this.lifetime.signal)) return;
                  if (revision !== this.revision) break;
                  yield {
                    generation: generationId,
                    value,
                    signal,
                    accept: () => {
                      if (this.generationAbort !== generationAbort || revision !== this.revision) return;
                      accepted = true;
                      attempt = 0;
                    }
                  };
                }
              } catch (temp) {
                error = [temp];
              } finally {
                try {
                  more && (temp = iter.return) && (yield new __await(temp.call(iter)));
                } finally {
                  if (error)
                    throw error[0];
                }
              }
              if (isAborted(this.lifetime.signal)) return;
              if (revision !== this.revision) continue;
              throw this.options.ended(accepted);
            } catch (error2) {
              if (isAborted(this.lifetime.signal)) return;
              if (revision !== this.revision) continue;
              if (!isNativeRemoteStreamCarrierError(error2)) throw terminalStreamFailure(error2);
              (_b = (_a = this.options).carrierFailed) == null ? void 0 : _b.call(_a, error2);
              if (revision !== this.revision) continue;
              attempt++;
              try {
                yield new __await(waitForRemoteStreamRetry(this.connection, error2, attempt, signal));
              } catch (retryError) {
                if (isAborted(this.lifetime.signal)) return;
                if (revision !== this.revision) continue;
                throw terminalStreamFailure(retryError);
              }
            } finally {
              this.generationAbort = void 0;
              if (!generationAbort.signal.aborted) generationAbort.abort(/* @__PURE__ */ new Error(`${this.options.name} generation ended`));
            }
          }
        } finally {
          if (!this.lifetime.signal.aborted) this.lifetime.abort(/* @__PURE__ */ new Error(`${this.options.name} consumer closed`));
          (_c = this.generationAbort) == null ? void 0 : _c.abort(this.lifetime.signal.reason);
          this.generationAbort = void 0;
        }
      });
    }
  };
  async function waitForRemoteStreamRetry(connection, error, attempt, signal) {
    signal.throwIfAborted();
    if (connection.generation.getSnapshot() !== void 0) {
      if (attempt === 1) return;
      throw error;
    }
    await new Promise((resolve, reject) => {
      const subscription = { finished: false };
      const finish = (failure) => {
        var _a;
        if (subscription.finished) return;
        subscription.finished = true;
        (_a = subscription.dispose) == null ? void 0 : _a.call(subscription);
        signal.removeEventListener("abort", aborted);
        if (failure === void 0) resolve();
        else reject(failure);
      };
      const inspect = () => {
        if (connection.generation.getSnapshot() !== void 0) finish();
      };
      const aborted = () => {
        finish(new Error("Remote stream retry aborted", { cause: signal.reason }));
      };
      const dispose = connection.generation.subscribe(inspect);
      subscription.dispose = dispose;
      if (subscription.finished) dispose();
      signal.addEventListener("abort", aborted, { once: true });
      if (signal.aborted) aborted();
      else inspect();
    });
  }
  function terminalStreamFailure(error) {
    var _a;
    return (_a = remoteErrorOf(error)) != null ? _a : new RemoteError("gateway/internal", error instanceof Error ? error.message : String(error), {}, { cause: error });
  }
  function isAborted(signal) {
    return signal.aborted;
  }
  async function closeRemoteStreamIterator(iterator) {
    var _a;
    try {
      await ((_a = iterator.return) == null ? void 0 : _a.call(iterator));
    } catch (e) {
    }
  }
  function isNativeRemoteStreamCarrierError(error) {
    return error instanceof RemoteStreamCarrierError || error instanceof Error && error.name === "RemoteStreamCarrierError";
  }
  return { open: function(connection, options) {
    return new RemoteStream(connection, options);
  }, carrierError: function(message) {
    return new RemoteStreamCarrierError(message);
  } };
})();
