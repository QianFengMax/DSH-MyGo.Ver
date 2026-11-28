// Ported from packages/mcp/mcp-account/src/{index,account}.ts.
/**
 * One connector's MCP server account as the Plugins page shows it: the manager's view of the server, with its running
 * authorization as the operation, and the page's operations run through the manager.
 */
import { randomUUID } from 'node:crypto';
import { text } from './native_connectors_mcp_locales.mjs';
function assertNever() { throw new Error('mcpAccounts: unsupported manager state or operation'); }
function isRunning(phase) {
    return phase !== 'authorized' && phase !== 'cancelled' && phase !== 'failed';
}
/** The page follows an authorization by the manager's attempt identity. */
function operationId(id) {
    return id;
}
/** Reads one server's account from the MCP manager and runs the page's operations through it. */
export class ServerAccount {
    ctx;
    server;
    /** The latest sign-out or restart the page ran, until the next authorization starts. */
    finished;
    listeners = new Set();
    /**
     * @param ctx - the context carrying the MCP manager.
     * @param server - the server's name with the manager.
     */
    constructor(ctx, server) {
        this.ctx = ctx;
        this.server = server;
    }
    /** @returns the server's view, with a running authorization as the operation and the latest finished operation. */
    snapshot() {
        const account = this.ctx.get('mcpManager').list().find(view => view.name === this.server);
        const attempt = account?.authorization;
        if (attempt === undefined)
            return { account, ...this.finished === undefined ? {} : { result: this.finished } };
        const id = operationId(attempt.id);
        const { phase } = attempt;
        if (isRunning(phase)) {
            const link = attempt.authorizationUrl === undefined ? {} : { authorizationUrl: attempt.authorizationUrl };
            return { account, operation: { id, kind: 'connect', phase, cancellable: true, ...link } };
        }
        return { account, result: this.finished ?? { id, kind: 'connect', outcome: phase === 'authorized' ? 'succeeded' : phase } };
    }
    /**
     * @param listener - called after each change of the server's status or authorization, and after the page's sign-out
     *   or restart.
     * @returns a disposer that stops the calls.
     */
    observe(listener) {
        this.listeners.add(listener);
        const stop = this.ctx.on('mcp-manager/status', (name) => { if (name === this.server)
            listener(); });
        return () => {
            this.listeners.delete(listener);
            stop();
        };
    }
    /** The manager publishes every change of the server, so there is nothing to check. */
    refresh() {
        // The view is always current.
    }
    /**
     * @param kind - the page operation.
     * @returns the authorization attempt's identity, or a new identity once a sign-out or restart has finished.
     * @throws what the manager throws, such as for a server without OAuth or whose configuration is changing.
     */
    async start(kind) {
        switch (kind) {
            case 'connect':
                this.finished = undefined;
                return operationId((await this.ctx.get('mcpManager').startAuthorization(this.server)).id);
            case 'sign-out':
                await this.ctx.get('mcpManager').signOut(this.server);
                return this.finish(kind);
            case 'retry':
                await this.ctx.get('mcpManager').restart(this.server);
                return this.finish(kind);
            /* v8 ignore next -- closed operation kind union */
            default: return assertNever(kind);
        }
    }
    /**
     * @param id - the authorization to cancel; the manager ignores any other identity.
     * @returns after the authorization's work drains.
     */
    async cancel(id) {
        await this.ctx.get('mcpManager').cancelAuthorization(this.server, id);
    }
    finish(kind) {
        const id = operationId(randomUUID());
        this.finished = { id, kind, outcome: 'succeeded' };
        for (const listener of this.listeners)
            listener();
        return id;
    }
}
const CONNECT = { kind: 'start', operation: 'connect' };
const CANCEL = { label: text('action.cancel'), command: { kind: 'cancel' }, variant: 'ghost' };
function connecting(status, detail, buttons) {
    return { phase: 'connecting', status: text(status), badge: text('badge.connecting'), detail, buttons, notes: [] };
}
function unavailable(retryable, failure) {
    const buttons = retryable ? [{ label: text('action.retry'), command: { kind: 'start', operation: 'retry' } }] : [];
    return {
        phase: 'unavailable', status: text('status.unavailable'), badge: text('badge.unavailable'), detail: text('detail.unavailable'),
        buttons, notes: [], ...failure,
    };
}
function reconnectDetail(reason, copy) {
    switch (reason) {
        case 'rejected': return copy.detail.rejected;
        case 'scope': return copy.detail.scope;
        case 'expired': return text('detail.reconnect.expired');
        case 'binding': return text('detail.reconnect.binding');
        /* v8 ignore next -- closed reason union */
        default: return assertNever(reason);
    }
}
/**
 * What the section shows for one server: the manager's status and the latest authorization, in the shared copy and the
 * connector's text. A server that needs authorization again shows as disconnected, with the reason in its detail; a
 * connected server can authorize again without signing out first.
 * @param view - the server as the manager lists it.
 * @param copy - the connector's text.
 * @returns the section's display.
 */
export function present(view, copy) {
    const server = view.account;
    if (server === undefined)
        return { phase: 'checking', status: text('status.checking'), buttons: [], notes: [] };
    const attempt = server.authorization;
    switch (attempt?.phase) {
        case 'waiting-browser':
            return connecting('status.waiting-browser', copy.detail.waitingBrowser, [
                { label: text('action.open'), command: { kind: 'open' }, variant: 'primary' }, CANCEL,
            ]);
        case 'starting':
        case 'exchanging':
        case 'committing':
            return connecting('status.authorizing', copy.detail.authorizing, [CANCEL]);
        default:
            break;
    }
    const failure = attempt?.phase === 'failed' ? { failure: { text: text('failed') } } : {};
    const status = server.status;
    switch (status.state) {
        case 'connected': {
            const signOut = text('action.signOut');
            return {
                phase: 'connected', status: text('status.connected'), badge: text('badge.connected'), detail: copy.detail.connected, notes: [],
                buttons: [
                    // Authorizing again changes the account or workspace; the manager keeps the saved grant until the new one is saved.
                    { label: text('action.reauthorize'), command: CONNECT },
                    {
                        label: signOut, command: { kind: 'start', operation: 'sign-out' },
                        confirm: { title: copy.signOut.title, body: copy.signOut.body, label: signOut },
                    },
                ],
            };
        }
        case 'connecting':
        case 'reconnecting':
            return connecting('status.connecting', copy.detail.connecting, []);
        case 'waiting-authorization':
            return status.reason === 'missing'
                ? {
                    phase: 'disconnected', status: text('status.disconnected'), badge: text('badge.disconnected'), detail: copy.detail.disconnected,
                    buttons: [{ label: copy.connect, command: CONNECT, variant: 'primary' }], connect: CONNECT, notes: [], ...failure,
                }
                : {
                    phase: 'disconnected', status: text('status.reconnect'), badge: text('badge.reconnect'), detail: reconnectDetail(status.reason, copy),
                    buttons: [{ label: text('action.reconnect'), command: CONNECT, variant: 'primary' }], connect: CONNECT, notes: [], ...failure,
                };
        // A restart recovers a closed server; a credential update or re-enabling the entry recovers the next two.
        case 'closed':
            return unavailable(true, failure);
        case 'waiting-credentials':
        case 'disabled':
            return unavailable(false, failure);
        // Only a Host restart recovers incomplete cleanup.
        case 'failed':
            return unavailable(status.reason !== 'cleanup' && status.reason !== 'unclosed-generation', failure);
        /* v8 ignore next -- closed managed status union */
        default:
            return assertNever(status);
    }
}
/**
 * The section's fixed text: the connector's title and activation prompt, under the shared line on where authorization
 * completes.
 * @param copy - the connector's text.
 * @returns the registry's copy.
 */
export function sectionCopy(copy) {
    return {
        title: copy.title, hint: text('hostBrowser'),
        activation: { title: copy.activation.title, body: copy.activation.body, connect: copy.connect },
    };
}

const MANAGER_METHODS = ['list', 'startAuthorization', 'cancelAuthorization', 'signOut', 'restart'];

/**
 * Check the MCP dependency without treating rc5's namespace mcp-client as a manager.
 * @param root - the activated Host context.
 * @returns the real manager when it supports the official account API.
 * @throws a coded dependency error naming the required manager methods and event.
 */
export function requireNativeMCPManager(root) {
    const manager = root.get('mcpManager', false);
    const missing = MANAGER_METHODS.filter((method) => typeof manager?.[method] !== 'function');
    if (missing.length !== 0) {
        throw Object.assign(new Error('mcpAccounts requires @deepseek-ai/dsh-mcp-manager with OAuth-capable McpClientHost; the rc5 mcp-client plugin does not provide it'), {
            code: 'connector-accounts/missing-mcp-manager',
            required: [...missing.map((method) => 'mcpManager.' + method), 'mcp-manager/status'],
        });
    }
    return manager;
}

/**
 * Mount the official MCP account service once its manager and connector registry are ready.
 * @param root - the activated Host carrying the real manager and connectorAccounts.
 * @param options - Service from the installed SDK's Cordis module.
 * @returns the service plugin fork; official plugins register with ctx.mcpAccounts.register.
 */
export async function registerNativeMCPAccounts(root, { Service }) {
    if (typeof Service !== 'function') throw new TypeError('mcpAccounts: pass the installed Cordis Service class');
    requireNativeMCPManager(root);
    if (typeof root.get('connectorAccounts', false)?.register !== 'function') {
        throw Object.assign(new Error('mcpAccounts requires connectorAccounts'), {
            code: 'connector-accounts/missing-registry', required: ['connectorAccounts'],
        });
    }
    class NativeMCPAccounts extends Service {
        static inject = ['mcpManager', 'connectorAccounts'];
        constructor(ctx) {
            super(ctx, 'mcpAccounts');
            this.ownerContext = ctx;
        }

        /**
         * Register one official MCP connector account under mcp:<server>.
         * @param registration - the server, owning package and McpAccountCopy.
         * @returns the idempotent registry disposer; the caller owns it through ctx.effect().
         */
        register({ server, packageName, copy }) {
            const owner = this.ownerContext;
            return owner.get('connectorAccounts').register({
                key: 'mcp:' + server, packageName, source: new ServerAccount(owner, server), copy: sectionCopy(copy),
                operations: [
                    { kind: 'connect', notice: copy.notice.connected },
                    { kind: 'sign-out', notice: copy.notice.signedOut },
                    { kind: 'retry' },
                ],
                present: (view) => present(view, copy),
            });
        }
    }
    return await root.plugin(NativeMCPAccounts);
}
