import { nativeMCPDependencies } from "./native_mcp_runtime.mjs";
import { createNativeMCPClient } from "./native_mcp_client.mjs";
import { createNativeMCPManager } from "./native_mcp_manager.mjs";

/**
 * Mount the official MCP manager and its real client Host below an owned Cordis fiber.
 * The booted SDK supplies tools and credentials; explicit OAuth starts also use
 * authorization and webServer. Passive connection never opens an authorization flow.
 * @param root Activated profile Context with its official runtime resolver.
 * @param options Installed runtimeRoot and optional initial managed servers.
 * @returns The official mcpManager service; disposing the profile removes its children.
 */
export async function installNativeMCPManager(root, { runtimeRoot = process.env.DSH_RUNTIME_ROOT, servers = {} } = {}) {
  const existing = root.get("mcpManager", false);
  if (existing !== undefined) return existing;
  const dependencies = await nativeMCPDependencies(runtimeRoot);
  const client = createNativeMCPClient(dependencies);
  const { default: Manager } = createNativeMCPManager({ ...dependencies, "@deepseek-ai/dsh-mcp-client": client });
  const fiber = root.plugin(Manager, { servers });
  await fiber.await();
  return root.get("mcpManager", false);
}
