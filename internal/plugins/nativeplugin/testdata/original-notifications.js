var __accountModules={};
__accountModules["./notification-controller.ts"]=(function(){var exports={};var require=function(name){if(name==="./AccountNotifications.tsx")return {AccountNotifications:"AccountNotifications"};return __accountModules[name]};
"use strict";
var __assign = (this && this.__assign) || function () {
    __assign = Object.assign || function(t) {
        for (var s, i = 1, n = arguments.length; i < n; i++) {
            s = arguments[i];
            for (var p in s) if (Object.prototype.hasOwnProperty.call(s, p))
                t[p] = s[p];
        }
        return t;
    };
    return __assign.apply(this, arguments);
};
var __awaiter = (this && this.__awaiter) || function (thisArg, _arguments, P, generator) {
    function adopt(value) { return value instanceof P ? value : new P(function (resolve) { resolve(value); }); }
    return new (P || (P = Promise))(function (resolve, reject) {
        function fulfilled(value) { try { step(generator.next(value)); } catch (e) { reject(e); } }
        function rejected(value) { try { step(generator["throw"](value)); } catch (e) { reject(e); } }
        function step(result) { result.done ? resolve(result.value) : adopt(result.value).then(fulfilled, rejected); }
        step((generator = generator.apply(thisArg, _arguments || [])).next());
    });
};
var __generator = (this && this.__generator) || function (thisArg, body) {
    var _ = { label: 0, sent: function() { if (t[0] & 1) throw t[1]; return t[1]; }, trys: [], ops: [] }, f, y, t, g = Object.create((typeof Iterator === "function" ? Iterator : Object).prototype);
    return g.next = verb(0), g["throw"] = verb(1), g["return"] = verb(2), typeof Symbol === "function" && (g[Symbol.iterator] = function() { return this; }), g;
    function verb(n) { return function (v) { return step([n, v]); }; }
    function step(op) {
        if (f) throw new TypeError("Generator is already executing.");
        while (g && (g = 0, op[0] && (_ = 0)), _) try {
            if (f = 1, y && (t = op[0] & 2 ? y["return"] : op[0] ? y["throw"] || ((t = y["return"]) && t.call(y), 0) : y.next) && !(t = t.call(y, op[1])).done) return t;
            if (y = 0, t) op = [op[0] & 2, t.value];
            switch (op[0]) {
                case 0: case 1: t = op; break;
                case 4: _.label++; return { value: op[1], done: false };
                case 5: _.label++; y = op[1]; op = [0]; continue;
                case 7: op = _.ops.pop(); _.trys.pop(); continue;
                default:
                    if (!(t = _.trys, t = t.length > 0 && t[t.length - 1]) && (op[0] === 6 || op[0] === 2)) { _ = 0; continue; }
                    if (op[0] === 3 && (!t || (op[1] > t[0] && op[1] < t[3]))) { _.label = op[1]; break; }
                    if (op[0] === 6 && _.label < t[1]) { _.label = t[1]; t = op; break; }
                    if (t && _.label < t[2]) { _.label = t[2]; _.ops.push(op); break; }
                    if (t[2]) _.ops.pop();
                    _.trys.pop(); continue;
            }
            op = body.call(thisArg, _);
        } catch (e) { op = [6, e]; y = 0; } finally { f = t = 0; }
        if (op[0] & 5) throw op[1]; return { value: op[0] ? op[1] : void 0, done: true };
    }
};
var __values = (this && this.__values) || function(o) {
    var s = typeof Symbol === "function" && Symbol.iterator, m = s && o[s], i = 0;
    if (m) return m.call(o);
    if (o && typeof o.length === "number") return {
        next: function () {
            if (o && i >= o.length) o = void 0;
            return { value: o && o[i++], done: !o };
        }
    };
    throw new TypeError(s ? "Object is not iterable." : "Symbol.iterator is not defined.");
};
var __read = (this && this.__read) || function (o, n) {
    var m = typeof Symbol === "function" && o[Symbol.iterator];
    if (!m) return o;
    var i = m.call(o), r, ar = [], e;
    try {
        while ((n === void 0 || n-- > 0) && !(r = i.next()).done) ar.push(r.value);
    }
    catch (error) { e = { error: error }; }
    finally {
        try {
            if (r && !r.done && (m = i["return"])) m.call(i);
        }
        finally { if (e) throw e.error; }
    }
    return ar;
};
var __spreadArray = (this && this.__spreadArray) || function (to, from, pack) {
    if (pack || arguments.length === 2) for (var i = 0, l = from.length, ar; i < l; i++) {
        if (ar || !(i in from)) {
            if (!ar) ar = Array.prototype.slice.call(from, 0, i);
            ar[i] = from[i];
        }
    }
    return to.concat(ar || Array.prototype.slice.call(from));
};
Object.defineProperty(exports, "__esModule", { value: true });
exports.createNotificationController = createNotificationController;
/**
 * @param displayUntil - server expiration timestamp.
 * @param at - milliseconds since epoch.
 * @returns whether the notification can no longer be shown.
 */
function expired(displayUntil, at) {
    if (displayUntil === null)
        return false;
    var expires = Date.parse(displayUntil);
    // An unparsable timestamp is not evidence of expiry, so the notice still shows.
    return !Number.isNaN(expires) && expires <= at;
}
/**
 * Own the read, display, and interaction reporting lifecycle of account notifications.
 * @param options - collaborators and timings.
 * @returns the controller the account plugin drives from account and settings state.
 */
function createNotificationController(options) {
    var _this = this;
    var scope;
    var locale = options.locale;
    var contentGeneration = 0;
    /** Notice currently published to the sidebar, including the expiration checked at display time. */
    var current = [];
    var poll;
    /** Notifications the card on screen already reported, so one mount cannot report display twice. */
    var reported = new Set();
    var setCurrent = function (notices) {
        var e_1, _a;
        if (notices.length === current.length && notices.every(function (notice, index) {
            return JSON.stringify(notice) === JSON.stringify(current[index]);
        }))
            return;
        var retained = new Set(notices.map(function (notice) { return notice.id; }));
        try {
            for (var reported_1 = __values(reported), reported_1_1 = reported_1.next(); !reported_1_1.done; reported_1_1 = reported_1.next()) {
                var id = reported_1_1.value;
                if (!retained.has(id))
                    reported.delete(id);
            }
        }
        catch (e_1_1) { e_1 = { error: e_1_1 }; }
        finally {
            try {
                if (reported_1_1 && !reported_1_1.done && (_a = reported_1.return)) _a.call(reported_1);
            }
            finally { if (e_1) throw e_1.error; }
        }
        current = notices;
        options.publish(notices);
    };
    /**
     * Keep a presented foreground card until dismissal or expiration, refreshing
     * its copy when offered again; other live candidates follow in server order.
     */
    var apply = function (batch, preserveCopy) {
        var _a;
        var notifications = batch.notifications.map(function (notice) {
            var previous = preserveCopy ? current.find(function (value) { return value.id === notice.id; }) : undefined;
            return previous === undefined ? notice : __assign(__assign({}, notice), { title: previous.title, body: previous.body, actions: previous.actions });
        });
        var foreground = current[0];
        var retained = foreground !== undefined && reported.has(foreground.id)
            ? (_a = notifications.find(function (notice) { return notice.id === foreground.id; })) !== null && _a !== void 0 ? _a : foreground
            : undefined;
        var at = Date.now();
        var candidates = notifications.filter(function (notice) { return !expired(notice.displayUntil, at); });
        setCurrent(retained !== undefined && !expired(retained.displayUntil, at)
            ? __spreadArray([retained], __read(candidates.filter(function (notice) { return notice.id !== retained.id; })), false) : candidates);
    };
    /** Refresh only cards that still belong to this account and language when the replies settle. */
    function refreshContent() {
        return __awaiter(this, void 0, Promise, function () {
            var scopeAtCall, generation, requestedLocale, responses, updates;
            var _this = this;
            return __generator(this, function (_a) {
                switch (_a.label) {
                    case 0:
                        scopeAtCall = scope;
                        if (scopeAtCall === undefined || current.length === 0)
                            return [2 /*return*/];
                        generation = ++contentGeneration;
                        requestedLocale = locale;
                        return [4 /*yield*/, Promise.allSettled(current.map(function (notice) { return __awaiter(_this, void 0, void 0, function () { return __generator(this, function (_a) {
                                return [2 /*return*/, options.readContent(notice.id, requestedLocale)];
                            }); }); }))];
                    case 1:
                        responses = _a.sent();
                        if (scope !== scopeAtCall || generation !== contentGeneration)
                            return [2 /*return*/];
                        if (responses.some(function (response) { return response.status === 'rejected'; }))
                            console.error('[deepseek-account] notification content read failed');
                        updates = responses.flatMap(function (response) { return response.status === 'fulfilled' && response.value !== null ? [response.value] : []; });
                        setCurrent(current.map(function (notice) {
                            var update = updates.find(function (value) { return value.id === notice.id; });
                            return update == null ? notice : __assign(__assign({}, notice), { title: update.title, body: update.body, actions: update.actions });
                        }));
                        return [2 /*return*/];
                }
            });
        });
    }
    /**
     * Read once for the active poll, retaining cards on failure. Replacement and
     * sign-out discard late replies and prevent another read from being scheduled.
     * @param pollAtRead - query cycle that owns this read.
     * @returns after this read settles.
     */
    function runRead(pollAtRead) {
        return __awaiter(this, void 0, Promise, function () {
            var requestedLocale, batch, _error_1;
            var _a;
            return __generator(this, function (_b) {
                switch (_b.label) {
                    case 0:
                        requestedLocale = locale;
                        _b.label = 1;
                    case 1:
                        _b.trys.push([1, 3, , 4]);
                        return [4 /*yield*/, options.read(requestedLocale)];
                    case 2:
                        batch = _b.sent();
                        return [3 /*break*/, 4];
                    case 3:
                        _error_1 = _b.sent();
                        if (poll !== pollAtRead)
                            return [2 /*return*/];
                        console.error('[deepseek-account] notification read failed; retaining cards and retrying on the next poll');
                        batch = null;
                        return [3 /*break*/, 4];
                    case 4:
                        if (poll !== pollAtRead)
                            return [2 /*return*/];
                        if (!(batch !== null)) return [3 /*break*/, 6];
                        pollAtRead.intervalMs = batch.nextPollAfterSeconds * 1000;
                        apply(batch, requestedLocale !== locale);
                        if (!(requestedLocale !== locale)) return [3 /*break*/, 6];
                        return [4 /*yield*/, refreshContent()];
                    case 5:
                        _b.sent();
                        _b.label = 6;
                    case 6:
                        if (poll !== pollAtRead)
                            return [2 /*return*/];
                        pollAtRead.timer = setTimeout(function () { void runRead(pollAtRead); }, (_a = pollAtRead.intervalMs) !== null && _a !== void 0 ? _a : options.pollIntervalMs());
                        return [2 /*return*/];
                }
            });
        });
    }
    var stopPolling = function () {
        if ((poll === null || poll === void 0 ? void 0 : poll.timer) !== undefined)
            clearTimeout(poll.timer);
        poll = undefined;
    };
    var restartPolling = function () {
        stopPolling();
        poll = {};
        return runRead(poll);
    };
    /** Attempt each interaction once without changing the card on failure. */
    var report = function (id, event) { return __awaiter(_this, void 0, Promise, function () {
        var scopeAtReport, _error_2;
        var _a;
        return __generator(this, function (_b) {
            switch (_b.label) {
                case 0:
                    scopeAtReport = scope;
                    if (scopeAtReport === undefined || ((_a = current[0]) === null || _a === void 0 ? void 0 : _a.id) !== id || (event === 'displayed' && reported.has(id)))
                        return [2 /*return*/];
                    if (event === 'displayed')
                        reported.add(id);
                    _b.label = 1;
                case 1:
                    _b.trys.push([1, 3, , 4]);
                    return [4 /*yield*/, options.reportEvent(id, event)];
                case 2:
                    _b.sent();
                    return [3 /*break*/, 4];
                case 3:
                    _error_2 = _b.sent();
                    if (scope === scopeAtReport) {
                        console.error('[deepseek-account] notification event report failed; keeping local state without retry', { event: event });
                    }
                    return [3 /*break*/, 4];
                case 4: return [2 /*return*/];
            }
        });
    }); };
    var endLifecycle = function () {
        if (scope === undefined)
            return;
        stopPolling();
        scope = undefined;
        contentGeneration++;
        reported.clear();
        setCurrent([]);
    };
    return {
        begin: function () {
            scope !== null && scope !== void 0 ? scope : (scope = {});
            void restartPolling();
        },
        end: endLifecycle,
        refresh: function () {
            if (scope === undefined)
                return Promise.resolve();
            return restartPolling();
        },
        setLocale: function (value) {
            return __awaiter(this, void 0, void 0, function () {
                return __generator(this, function (_a) {
                    switch (_a.label) {
                        case 0:
                            if (value === locale)
                                return [2 /*return*/];
                            locale = value;
                            contentGeneration++;
                            return [4 /*yield*/, refreshContent()];
                        case 1:
                            _a.sent();
                            return [2 /*return*/];
                    }
                });
            });
        },
        shown: function (id) {
            var _a;
            setCurrent(current.filter(function (notice) { return !expired(notice.displayUntil, Date.now()); }));
            if (((_a = current[0]) === null || _a === void 0 ? void 0 : _a.id) !== id)
                return;
            void report(id, 'displayed');
        },
        ctaClicked: function (id) {
            var _a;
            setCurrent(current.filter(function (notice) { return !expired(notice.displayUntil, Date.now()); }));
            if (((_a = current[0]) === null || _a === void 0 ? void 0 : _a.id) !== id)
                return;
            void report(id, 'cta_clicked');
        },
        dismiss: function (id) {
            var _a;
            setCurrent(current.filter(function (notice) { return !expired(notice.displayUntil, Date.now()); }));
            if (((_a = current[0]) === null || _a === void 0 ? void 0 : _a.id) !== id)
                return;
            void report(id, 'dismissed');
            setCurrent(current.slice(1).filter(function (notice) { return !expired(notice.displayUntil, Date.now()); }));
        },
    };
}

return exports})();
__accountModules["./locales.ts"]=(function(){var exports={};var require=function(name){if(name==="./AccountNotifications.tsx")return {AccountNotifications:"AccountNotifications"};return __accountModules[name]};
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.pt = exports.ru = exports.de = exports.fr = exports.es = exports.ja = exports.zh = exports.en = void 0;
/** Close-control copy owned by account notifications; notification content is server-localized. */
exports.en = { close: 'Close' };
/** Chinese notification controls. */
exports.zh = { close: '关闭' };
/** Japanese notification controls. */
exports.ja = { close: '閉じる' };
/** Spanish notification controls. */
exports.es = { close: 'Cerrar' };
/** French notification controls. */
exports.fr = { close: 'Fermer' };
/** German notification controls. */
exports.de = { close: 'Schließen' };
/** Russian notification controls. */
exports.ru = { close: 'Закрыть' };
/** Portuguese notification controls. */
exports.pt = { close: 'Fechar' };

return exports})();
__accountModules["./index.ts"]=(function(){var exports={};var require=function(name){if(name==="./AccountNotifications.tsx")return {AccountNotifications:"AccountNotifications"};return __accountModules[name]};
"use strict";
var __awaiter = (this && this.__awaiter) || function (thisArg, _arguments, P, generator) {
    function adopt(value) { return value instanceof P ? value : new P(function (resolve) { resolve(value); }); }
    return new (P || (P = Promise))(function (resolve, reject) {
        function fulfilled(value) { try { step(generator.next(value)); } catch (e) { reject(e); } }
        function rejected(value) { try { step(generator["throw"](value)); } catch (e) { reject(e); } }
        function step(result) { result.done ? resolve(result.value) : adopt(result.value).then(fulfilled, rejected); }
        step((generator = generator.apply(thisArg, _arguments || [])).next());
    });
};
var __generator = (this && this.__generator) || function (thisArg, body) {
    var _ = { label: 0, sent: function() { if (t[0] & 1) throw t[1]; return t[1]; }, trys: [], ops: [] }, f, y, t, g = Object.create((typeof Iterator === "function" ? Iterator : Object).prototype);
    return g.next = verb(0), g["throw"] = verb(1), g["return"] = verb(2), typeof Symbol === "function" && (g[Symbol.iterator] = function() { return this; }), g;
    function verb(n) { return function (v) { return step([n, v]); }; }
    function step(op) {
        if (f) throw new TypeError("Generator is already executing.");
        while (g && (g = 0, op[0] && (_ = 0)), _) try {
            if (f = 1, y && (t = op[0] & 2 ? y["return"] : op[0] ? y["throw"] || ((t = y["return"]) && t.call(y), 0) : y.next) && !(t = t.call(y, op[1])).done) return t;
            if (y = 0, t) op = [op[0] & 2, t.value];
            switch (op[0]) {
                case 0: case 1: t = op; break;
                case 4: _.label++; return { value: op[1], done: false };
                case 5: _.label++; y = op[1]; op = [0]; continue;
                case 7: op = _.ops.pop(); _.trys.pop(); continue;
                default:
                    if (!(t = _.trys, t = t.length > 0 && t[t.length - 1]) && (op[0] === 6 || op[0] === 2)) { _ = 0; continue; }
                    if (op[0] === 3 && (!t || (op[1] > t[0] && op[1] < t[3]))) { _.label = op[1]; break; }
                    if (op[0] === 6 && _.label < t[1]) { _.label = t[1]; t = op; break; }
                    if (t && _.label < t[2]) { _.label = t[2]; _.ops.push(op); break; }
                    if (t[2]) _.ops.pop();
                    _.trys.pop(); continue;
            }
            op = body.call(thisArg, _);
        } catch (e) { op = [6, e]; y = 0; } finally { f = t = 0; }
        if (op[0] & 5) throw op[1]; return { value: op[0] ? op[1] : void 0, done: true };
    }
};
var __values = (this && this.__values) || function(o) {
    var s = typeof Symbol === "function" && Symbol.iterator, m = s && o[s], i = 0;
    if (m) return m.call(o);
    if (o && typeof o.length === "number") return {
        next: function () {
            if (o && i >= o.length) o = void 0;
            return { value: o && o[i++], done: !o };
        }
    };
    throw new TypeError(s ? "Object is not iterable." : "Symbol.iterator is not defined.");
};
Object.defineProperty(exports, "__esModule", { value: true });
exports.inject = void 0;
exports.apply = apply;
var AccountNotifications_tsx_1 = require("./AccountNotifications.tsx");
var notification_controller_ts_1 = require("./notification-controller.ts");
var locales_ts_1 = require("./locales.ts");
/** Initial polling delay while the Host sends none; equals the Host schema default. */
var ABSENT_POLL_INTERVAL_MS = 600000;
/** Services used for notification lifecycle and presentation. */
exports.inject = ['slots', 'locale', 'remote', 'remote.account', 'accountUi'];
/**
 * @param ctx - client plugin context sharing the account owner's existing state stream.
 * @param config - Host-synced initial polling delay, read whenever a poll without a server-provided delay is scheduled.
 */
function apply(ctx, config) {
    var _this = this;
    ctx.effect(function () { return ctx.locale.register('account.notifications', { en: locales_ts_1.en, zh: locales_ts_1.zh, ja: locales_ts_1.ja, es: locales_ts_1.es, fr: locales_ts_1.fr, de: locales_ts_1.de, ru: locales_ts_1.ru, pt: locales_ts_1.pt }); }, 'notifications: dictionaries');
    var snapshot = [];
    var listeners = new Set();
    var controller = (0, notification_controller_ts_1.createNotificationController)({
        locale: ctx.locale.getSnapshot().active,
        pollIntervalMs: function () { var _a; return (_a = config.notificationPollIntervalMs.get()) !== null && _a !== void 0 ? _a : ABSENT_POLL_INTERVAL_MS; },
        read: function (locale) { return __awaiter(_this, void 0, void 0, function () {
            var result;
            return __generator(this, function (_a) {
                switch (_a.label) {
                    case 0: return [4 /*yield*/, ctx.remote.account.getNotifications(ctx.accountUi.clientMetadata(locale))];
                    case 1:
                        result = _a.sent();
                        if (!result.ok)
                            throw new Error('account notification read failed');
                        return [2 /*return*/, result.value];
                }
            });
        }); },
        readContent: function (id, locale) { return __awaiter(_this, void 0, void 0, function () {
            var result;
            return __generator(this, function (_a) {
                switch (_a.label) {
                    case 0: return [4 /*yield*/, ctx.remote.account.getNotificationContent(id, ctx.accountUi.clientMetadata(locale))];
                    case 1:
                        result = _a.sent();
                        if (!result.ok)
                            throw new Error('account notification content read failed');
                        return [2 /*return*/, result.value];
                }
            });
        }); },
        reportEvent: function (id, event) { return __awaiter(_this, void 0, void 0, function () {
            var result;
            return __generator(this, function (_a) {
                switch (_a.label) {
                    case 0: return [4 /*yield*/, ctx.remote.account.reportNotificationEvent(id, event, ctx.accountUi.clientMetadata(ctx.locale.getSnapshot().active))];
                    case 1:
                        result = _a.sent();
                        if (!result.ok)
                            throw new Error('account notification event report failed');
                        return [2 /*return*/, result.value];
                }
            });
        }); },
        publish: function (notices) {
            var e_1, _a;
            snapshot = notices;
            try {
                for (var listeners_1 = __values(listeners), listeners_1_1 = listeners_1.next(); !listeners_1_1.done; listeners_1_1 = listeners_1.next()) {
                    var listener = listeners_1_1.value;
                    listener();
                }
            }
            catch (e_1_1) { e_1 = { error: e_1_1 }; }
            finally {
                try {
                    if (listeners_1_1 && !listeners_1_1.done && (_a = listeners_1.return)) _a.call(listeners_1);
                }
                finally { if (e_1) throw e_1.error; }
            }
        },
    });
    var update = function (state, reset) {
        var _a;
        var signedIn = ((_a = state.view) === null || _a === void 0 ? void 0 : _a.status) === 'credential-stored' && !state.failed;
        if (reset || !signedIn)
            controller.end();
        if (signedIn && reset)
            controller.begin();
    };
    ctx.effect(function () { return function () { controller.end(); }; }, 'notifications: account lifetime');
    ctx.on('account-ui/change', update);
    ctx.on('account-ui/refresh', function () { return controller.refresh(); });
    ctx.on('locale/change', function (state) { void controller.setLocale(state.active); });
    update(ctx.accountUi.getSnapshot(), true);
    var state = {
        getSnapshot: function () { return snapshot; },
        subscribe: function (listener) { listeners.add(listener); return function () { listeners.delete(listener); }; },
    };
    var injected = {
        hooks: { notices: state },
        shown: function (id) { controller.shown(id); },
        ctaClicked: function (id) { controller.ctaClicked(id); },
        dismiss: function (id) { controller.dismiss(id); },
    };
    ctx.slots.inject('settings.launcher.notifications', function () { return ctx.slots.register({
        name: 'settings.launcher.notifications', locale: 'account.notifications',
        inject: function () { return injected; },
    }, AccountNotifications_tsx_1.AccountNotifications); });
}

return exports})();
globalThis.__np={apply:function(ctx){globalThis.accountCtx=ctx;globalThis.accountChanges=[];ctx.on("account-ui/change",function(state,reset){accountChanges.push({same:state===ctx.accountUi.getSnapshot(),state:state,reset:reset})});__accountModules["./index.ts"].apply(ctx,{notificationPollIntervalMs:{get:function(){return 600000}}});}};
globalThis.__np.noticeRead=function(ctx){globalThis.noticeProps=ctx.props;globalThis.noticeSnapshot=ctx.props.hooks.notices.getSnapshot();return noticeSnapshot.map(function(n){return n.title}).join('|')};
