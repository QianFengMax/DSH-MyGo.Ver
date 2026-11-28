import { createInterface } from "node:readline";
import { fileURLToPath, pathToFileURL } from "node:url";
import { createServer } from "node:http";
import { createHash, randomUUID } from "node:crypto";

// A separate process speaking MCP JSON-RPC. The manager and client remain real.
if (process.argv[2] === "--stdio" && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const input = createInterface({ input: process.stdin });
  input.on("line", line => {
    const request = JSON.parse(line);
    if (request.id === undefined) return;
    let result;
    if (request.method === "initialize") result = { protocolVersion: request.params.protocolVersion, capabilities: { tools: { listChanged: true } }, serverInfo: { name: "native-mcp-test", version: "1" } };
    else if (request.method === "tools/list") result = { tools: [{ name: "echo", description: "Echo through the real stdio server", inputSchema: { type: "object", properties: { text: { type: "string" } }, required: ["text"] } }] };
    else if (request.method === "tools/call") result = { content: [{ type: "text", text: JSON.stringify({ text: request.params.arguments.text, pid: process.pid }) }] };
    else result = {};
    process.stdout.write(JSON.stringify({ jsonrpc: "2.0", id: request.id, result }) + "\n");
  });
}

export const stdioFixture = fileURLToPath(import.meta.url);

/** A local protocol peer implementing OAuth discovery, PKCE exchange, and MCP HTTP. */
export async function loopbackOAuth() {
  const clients = new Map();
  const codes = new Map();
  const grants = new Map();
  const requests = [];
  let origin;
  let registrations = 0;
  let exchanges = 0;
  let revoked = false;
  const json = (res, value, status = 200) => res.writeHead(status, { "content-type": "application/json" }).end(JSON.stringify(value));
  const server = createServer(async (req, res) => {
    try {
      const url = new URL(req.url, origin);
      requests.push({ path: url.pathname, method: req.method });
      if (url.pathname === "/.well-known/oauth-protected-resource/mcp" || url.pathname === "/.well-known/oauth-protected-resource") {
        json(res, { resource: origin + "/mcp", authorization_servers: [origin], scopes_supported: ["tools"] }); return;
      }
      if (url.pathname === "/.well-known/oauth-authorization-server") {
        json(res, { issuer: origin, authorization_endpoint: origin + "/authorize", token_endpoint: origin + "/token", registration_endpoint: origin + "/register", response_types_supported: ["code"], grant_types_supported: ["authorization_code", "refresh_token"], token_endpoint_auth_methods_supported: ["none"], code_challenge_methods_supported: ["S256"], scopes_supported: ["tools"], authorization_response_iss_parameter_supported: true }); return;
      }
      let body = "";
      for await (const part of req) body += part;
      if (url.pathname === "/register") {
        const input = JSON.parse(body);
        const client_id = "client-" + (++registrations);
        clients.set(client_id, input);
        json(res, { ...input, client_id }, 201); return;
      }
      if (url.pathname === "/authorize") {
        const input = Object.fromEntries(url.searchParams);
        if (!clients.has(input.client_id) || input.code_challenge_method !== "S256") { json(res, { error: "invalid_request" }, 400); return; }
        const code = randomUUID();
        codes.set(code, input);
        const callback = new URL(input.redirect_uri);
        callback.searchParams.set("code", code);
        callback.searchParams.set("state", input.state);
        callback.searchParams.set("iss", origin);
        res.writeHead(302, { location: callback.href }).end(); return;
      }
      if (url.pathname === "/token") {
        const input = new URLSearchParams(body);
        if (input.get("grant_type") === "refresh_token") {
          json(res, { error: "invalid_grant" }, 400); return;
        }
        const code = codes.get(input.get("code"));
        const challenge = createHash("sha256").update(input.get("code_verifier") ?? "").digest("base64url");
        if (!code || challenge !== code.code_challenge || input.get("client_id") !== code.client_id || input.get("redirect_uri") !== code.redirect_uri) {
          json(res, { error: "invalid_grant" }, 400); return;
        }
        codes.delete(input.get("code"));
        const access_token = "loopback-access-" + (++exchanges);
        grants.set(access_token, code.client_id);
        revoked = false;
        json(res, { access_token, token_type: "Bearer", refresh_token: "loopback-refresh", scope: "tools", expires_in: 3600 }); return;
      }
      if (url.pathname === "/mcp") {
        const token = req.headers.authorization?.replace(/^Bearer /, "");
        if (revoked || !grants.has(token)) {
          res.writeHead(401, { "content-type": "application/json", "www-authenticate": 'Bearer resource_metadata="' + origin + '/.well-known/oauth-protected-resource/mcp", scope="tools"' }).end(JSON.stringify({ error: "unauthorized" })); return;
        }
        if (req.method === "GET" || req.method === "DELETE") { res.writeHead(405).end(); return; }
        const message = JSON.parse(body);
        if (message.id === undefined) { res.writeHead(202).end(); return; }
        let result;
        if (message.method === "initialize") result = { protocolVersion: message.params.protocolVersion, capabilities: { tools: {} }, serverInfo: { name: "loopback-oauth", version: "1" } };
        else if (message.method === "tools/list") result = { tools: [{ name: "echo", inputSchema: { type: "object", properties: { text: { type: "string" } }, required: ["text"] } }] };
        else if (message.method === "tools/call") result = { content: [{ type: "text", text: JSON.stringify({ text: message.params.arguments.text, authenticated: true }) }] };
        else result = {};
        json(res, { jsonrpc: "2.0", id: message.id, result }); return;
      }
      res.writeHead(404).end();
    } catch (error) { json(res, { error: String(error) }, 500); }
  });
  await new Promise((resolve, reject) => { server.once("error", reject); server.listen(0, "127.0.0.1", resolve); });
  origin = "http://127.0.0.1:" + server.address().port;
  return { origin, requests, get registrations() { return registrations; }, get exchanges() { return exchanges; }, revoke() { revoked = true; }, close: async () => {
    const closed = new Promise(resolve => server.close(resolve));
    server.closeAllConnections();
    await closed;
  } };
}

