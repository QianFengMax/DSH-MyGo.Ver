// Rebuild the embedded distribution from an explicitly selected installed package.
// Reads that package and only its declared production dependency closure; no install.
import { readdir, readFile, realpath, stat, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { createRequire } from "node:module";
import { pathToFileURL, fileURLToPath } from "node:url";
import { createHash } from "node:crypto";

const source = process.argv[2];
if (!source) throw new Error("Usage: node vendor_remotion.mjs <installed dsh-remotion package directory>");
const output = dirname(fileURLToPath(import.meta.url));
const packages = new Map();
const files = {};
let total = 0;
async function packageFor(from, name) {
  let directory = dirname(createRequire(join(from, "package.json")).resolve(name));
  for (;;) {
    try {
      const manifest = JSON.parse(await readFile(join(directory, "package.json"), "utf8"));
      if (manifest.name === name) return directory;
    } catch (error) { if (error.code !== "ENOENT") throw error; }
    const parent = dirname(directory);
    if (parent === directory) throw new Error("Cannot resolve production dependency " + name);
    directory = parent;
  }
}
async function copyPackage(directory, expected) {
  directory = await realpath(directory);
  const manifest = JSON.parse(await readFile(join(directory, "package.json"), "utf8"));
  if (expected && manifest.name !== expected) throw new Error("Unexpected dependency " + manifest.name);
  const previous = packages.get(manifest.name);
  if (previous) {
    if (previous.version !== manifest.version) throw new Error("Conflicting dependency versions: " + manifest.name);
    return;
  }
  if (packages.size >= 32) throw new Error("Dependency closure exceeds 32 packages");
  packages.set(manifest.name, { name: manifest.name, version: manifest.version, license: manifest.license ?? null });
  async function walk(folder, relative = "") {
    const entries = await readdir(folder, { withFileTypes: true });
    entries.sort((a, b) => a.name.localeCompare(b.name, "en"));
    for (const entry of entries) {
      if (entry.name === "node_modules" || entry.name === ".git") continue;
      const path = join(folder, entry.name), name = relative + entry.name;
      if (entry.isSymbolicLink()) throw new Error("Unexpected package symlink: " + path);
      if (entry.isDirectory()) await walk(path, name + "/");
      else if (entry.isFile()) {
        const size = (await stat(path)).size;
        total += size;
        if (size > 16 * 1024 * 1024 || total > 32 * 1024 * 1024) throw new Error("Bounded vendor package size exceeded");
        files["node_modules/" + manifest.name + "/" + name] = await readFile(path);
      }
    }
  }
  await walk(directory);
  for (const name of Object.keys(manifest.dependencies ?? {}).sort()) await copyPackage(await packageFor(directory, name), name);
}
const root = await realpath(resolve(source));
const rootManifest = JSON.parse(await readFile(join(root, "package.json"), "utf8"));
if (rootManifest.name !== "dsh-remotion" || rootManifest.version !== "0.10.5") throw new Error("Expected dsh-remotion@0.10.5");
await copyPackage(root, "dsh-remotion");
const fflate = await import(pathToFileURL(createRequire(join(root, "package.json")).resolve("fflate")).href);
const zip = fflate.zipSync(Object.fromEntries(Object.entries(files).map(([name, bytes]) => [name, [bytes, { mtime: new Date("2000-01-01T00:00:00Z") }]])), { level: 9 });
const manifest = { name: rootManifest.name, version: rootManifest.version, archiveSHA256: createHash("sha256").update(zip).digest("hex"), files: Object.keys(files).length, unpackedBytes: total, packages: [...packages.values()].sort((a,b) => a.name.localeCompare(b.name, "en")) };
await writeFile(join(output, "native_remotion_vendor.zip"), zip);
await writeFile(join(output, "native_remotion_vendor.json"), JSON.stringify(manifest, null, 2) + "\n");
console.log(JSON.stringify({ ...manifest, archiveBytes: zip.length }, null, 2));
