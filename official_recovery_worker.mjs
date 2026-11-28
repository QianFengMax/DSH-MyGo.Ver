import { existsSync, mkdirSync, renameSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
const [runtimeRoot, stateDir] = process.argv.slice(2);
if (!runtimeRoot || !stateDir) throw new Error("runtime root and owned state directory are required");
const { sanitizeProfile } = await import(pathToFileURL(join(runtimeRoot, "node_modules/@deepseek-ai/dsh-app-boot/lib/index.js")).href);
const profile = join(stateDir, "admin/profiles/native-desktop");
const backups = [];
if (existsSync(profile)) {
 const backup = sanitizeProfile("dsh-mygo", profile, ["@deepseek-ai/dsh-base", "@deepseek-ai/dsh-experimental-agent-team-profile", "@deepseek-ai/dsh-experimental-plugin-market-bundle"]);
 if (backup) backups.push(backup);
}
const native = join(stateDir, "native-plugins");
if (existsSync(native)) {
 const backup = native + ".disabled-" + Date.now();
 renameSync(native, backup);
 mkdirSync(native, { mode: 0o700 });
 backups.push(backup);
}
process.stdout.write(JSON.stringify({ disabled: true, backups }) + "\n");
