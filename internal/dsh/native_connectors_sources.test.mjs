import assert from 'node:assert/strict';
import test from 'node:test';
import { EventEmitter } from 'node:events';
import { installNativeConnectors } from './native_connectors.mjs';
import { accountText, cliPathContextText } from './native_connectors_cli.mjs';
import { ServerAccount, present, sectionCopy, requireNativeMCPManager } from './native_connectors_mcp.mjs';

const COPY = {
    title: 'Local MCP account', connect: 'Connect local MCP',
    activation: { title: 'Connect local MCP?', body: 'The connector is enabled.' },
    detail: {
        disconnected: 'Connect to use the local server.', waitingBrowser: 'Confirm on the local page.',
        authorizing: 'Saving the local grant.', connecting: 'Connecting to the local server.',
        connected: 'The local server is available.', rejected: 'The server rejected this grant.', scope: 'A permission is missing.',
    },
    signOut: { title: 'Sign out?', body: 'Remove the local grant.' },
    notice: { connected: 'Local server connected', signedOut: 'Signed out of local server' },
};

// This fixture supplies manager views/events only. These unit cases validate the
// account source and presenter; they do not claim a real MCP/OAuth manager runs.
function managerContract() {
    const events = new EventEmitter();
    let servers = [];
    const calls = [];
    const manager = {
        list: () => servers,
        async startAuthorization(name) {
            calls.push(['connect', name]);
            const attempt = { id: 'contract-attempt', phase: 'starting' };
            publish([{ name, configured: true, status: { state: 'waiting-authorization', reason: 'missing' }, authorization: attempt }]);
            return attempt;
        },
        async cancelAuthorization(name, id) { calls.push(['cancel', name, id]); },
        async signOut(name) { calls.push(['sign-out', name]); },
        async restart(name) { calls.push(['retry', name]); },
    };
    function publish(next) {
        servers = next;
        for (const server of servers) events.emit('mcp-manager/status', server.name, server.status);
    }
    return {
        ctx: { get: (name) => name === 'mcpManager' ? manager : undefined, on(name, listener) { events.on(name, listener); return () => events.off(name, listener); } },
        publish, calls, events,
    };
}

function entry(source) {
    const view = source.snapshot();
    return { view, display: present(view, COPY) };
}

test('CLI path context keeps the literal configured executable and localized text placeholders', () => {
    const cli = { product: 'Local', program: 'local-cli', executable: "C:\\my cli\\owner's.exe", scripts: true };
    const windows = cliPathContextText(cli, 'win32');
    assert.ok(windows.includes("& 'C:\\my cli\\owner''s.exe'"));
    assert.ok(windows.includes("$env:PATH = 'C:\\my cli;' + $env:PATH"));
    const t = accountText({ en: { item: 'Hello {name}, {missing}' }, zh: { item: '你好 {name}，{missing}' } });
    assert.deepEqual(t('item', { name: 'local' }), { en: 'Hello local, {missing}', zh: '你好 local，{missing}' });
});

test('MCP source follows manager status and authorization identities, and stops observing on withdrawal', async () => {
    const fixture = managerContract();
    const source = new ServerAccount(fixture.ctx, 'local');
    const registry = installNativeConnectors({});
    const withdraw = registry.register({
        key: 'mcp:local', packageName: '@local/mcp', source, copy: sectionCopy(COPY),
        operations: [{ kind: 'connect', notice: COPY.notice.connected }, { kind: 'sign-out', notice: COPY.notice.signedOut }, { kind: 'retry' }],
        present: (view) => present(view, COPY),
    });
    const frames = registry.watch(new AbortController().signal)[Symbol.asyncIterator]();
    try {
        assert.equal((await frames.next()).value.accounts[0].display.phase, 'checking');
        fixture.publish([{ name: 'local', configured: true, status: { state: 'waiting-authorization', reason: 'missing' } }]);
        assert.equal((await frames.next()).value.accounts[0].display.phase, 'disconnected');
        const id = await registry.start('mcp:local', 'connect');
        assert.equal(id, 'contract-attempt');
        assert.equal((await frames.next()).value.accounts[0].display.phase, 'connecting');
        fixture.publish([{
            name: 'local', configured: true, status: { state: 'waiting-authorization', reason: 'missing' },
            authorization: { id, phase: 'waiting-browser', authorizationUrl: 'http://127.0.0.1/contract-only' },
        }]);
        const waiting = (await frames.next()).value.accounts[0];
        assert.deepEqual(waiting.operation, { id, authorizationUrl: 'http://127.0.0.1/contract-only' });
        assert.equal(waiting.display.buttons[0].command.kind, 'open');
        await registry.cancel('mcp:local', 'foreign-id');
        assert.deepEqual(fixture.calls.at(-1), ['cancel', 'local', 'foreign-id']);
        fixture.publish([{ name: 'local', configured: true, status: { state: 'connected' }, authorization: { id, phase: 'authorized' } }]);
        const connected = (await frames.next()).value.accounts[0];
        assert.equal(connected.display.phase, 'connected');
        assert.deepEqual(connected.result, { id, notice: COPY.notice.connected });
        const signedOut = await registry.start('mcp:local', 'sign-out');
        assert.deepEqual((await frames.next()).value.accounts[0].result, { id: signedOut, notice: COPY.notice.signedOut });
        const restarted = await registry.start('mcp:local', 'retry');
        assert.deepEqual((await frames.next()).value.accounts[0].result, { id: restarted });
        assert.deepEqual(fixture.calls, [['connect', 'local'], ['cancel', 'local', 'foreign-id'], ['sign-out', 'local'], ['retry', 'local']]);
        withdraw();
        assert.deepEqual((await frames.next()).value, { accounts: [] });
        assert.equal(fixture.events.listenerCount('mcp-manager/status'), 0);
        withdraw();
    } finally {
        registry.close();
        await frames.return();
    }
});

test('MCP presenter preserves reconnect reasons, cancellation/failure and recovery choices from manager views', () => {
    const fixture = managerContract();
    const source = new ServerAccount(fixture.ctx, 'local');
    for (const phase of ['starting', 'exchanging', 'committing']) {
        fixture.publish([{ name: 'local', status: { state: 'waiting-authorization', reason: 'missing' }, authorization: { id: phase, phase } }]);
        const { view, display } = entry(source);
        assert.equal(view.operation.id, phase);
        assert.equal(display.phase, 'connecting');
        assert.equal(display.buttons[0].command.kind, 'cancel');
    }
    for (const [reason, detail] of [['rejected', COPY.detail.rejected], ['scope', COPY.detail.scope]]) {
        fixture.publish([{ name: 'local', status: { state: 'waiting-authorization', reason } }]);
        assert.equal(entry(source).display.detail, detail);
    }
    for (const reason of ['expired', 'binding']) {
        fixture.publish([{ name: 'local', status: { state: 'waiting-authorization', reason } }]);
        const display = entry(source).display;
        assert.equal(display.phase, 'disconnected');
        assert.equal(display.connect.operation, 'connect');
        assert.equal(typeof display.detail.zh, 'string');
    }
    for (const [status, retry] of [
        [{ state: 'closed' }, true], [{ state: 'failed', reason: 'load' }, true],
        [{ state: 'failed', reason: 'cleanup' }, false], [{ state: 'failed', reason: 'unclosed-generation' }, false],
        [{ state: 'waiting-credentials' }, false], [{ state: 'disabled' }, false],
    ]) {
        fixture.publish([{ name: 'local', status }]);
        const display = entry(source).display;
        assert.equal(display.phase, 'unavailable');
        assert.equal(display.buttons.length, retry ? 1 : 0);
    }
    for (const phase of ['failed', 'cancelled']) {
        fixture.publish([{ name: 'local', status: { state: 'waiting-authorization', reason: 'missing' }, authorization: { id: phase, phase } }]);
        const { view, display } = entry(source);
        assert.equal(view.result.outcome, phase);
        assert.equal(display.failure !== undefined, phase === 'failed');
    }
});

test('MCP dependency diagnosis identifies each required official method instead of adopting a namespace plugin', () => {
    assert.throws(() => requireNativeMCPManager({ get: () => undefined }), (error) => {
        assert.equal(error.code, 'connector-accounts/missing-mcp-manager');
        for (const name of ['list', 'startAuthorization', 'cancelAuthorization', 'signOut', 'restart']) {
            assert.ok(error.required.join(',').includes(name));
        }
        return true;
    });
});
