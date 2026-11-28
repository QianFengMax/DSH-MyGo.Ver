/** Validate generated interface packages before the installed PluginManager can execute them. */
import { lstat, readdir, readFile, readlink, realpath } from "node:fs/promises";
import { dirname, extname, isAbsolute, resolve, sep } from "node:path";
import { createRequire } from "node:module";
import { officialModule } from "./native_profile.mjs";

/** Load the installed runtime's YAML and package-export parsers; no upstream source is executed.
 * @param runtimeRoot - Installed SDK directory.
 * @returns A validator for the reserved directory and exact package name.
 */
export function generatedBundleValidator(runtimeRoot) {
  if (typeof runtimeRoot !== "string" || runtimeRoot.length === 0) throw new TypeError("creation requires DSH_RUNTIME_ROOT");
  const require = createRequire(officialModule(runtimeRoot, "dsh-plugin-manager"));
  const { parseDocument } = require("yaml");
  const { resolve: resolveExport } = require("resolve.exports");
  const object = (v) => v !== null && typeof v === "object" && !Array.isArray(v);
  const built = (target) => typeof target === "string" && [".js", ".mjs", ".cjs"].includes(extname(target));
  const contained = async (directory, file) => {
    const root = await realpath(directory);
    const path = await realpath(resolve(directory, file));
    if (!path.startsWith(root + sep)) throw new Error("Generated bundle files must remain inside their reserved directory.");
    return path;
  };
  const entryOf = (manifest, name) => {
    if (manifest.exports === undefined) return name === manifest.name ? manifest.main ?? "./index.js" : "./" + name.slice(manifest.name.length + 1);
    try { return resolveExport(manifest, name)?.[0]; }
    catch (error) { return undefined; } // Missing subpath exports are rejected by the built-entry check.
  };
  const validateEntry = async (directory, manifest, name) => {
    const target = entryOf(manifest, name);
    if (!built(target) || !(await lstat(await contained(directory, target))).isFile()) {
      throw new Error("Build and export the runtime entry for " + name + " before installation.");
    }
  };
  const links = async (root, directory) => {
    for (const entry of await readdir(directory, { withFileTypes: true })) {
      const path = resolve(directory, entry.name);
      if (entry.isSymbolicLink()) {
        const target = await readlink(path);
        if (isAbsolute(target)) throw new Error("Generated bundle links must be relative and stay inside the bundle.");
        await contained(root, resolve(dirname(path), target));
      } else if (entry.isDirectory()) await links(root, path);
    }
  };
  return async (directory, name) => {
    const manifest = JSON.parse(await readFile(await contained(directory, "package.json"), "utf8"));
    if (!object(manifest) || manifest.name !== name || typeof manifest.version !== "string" || !manifest.version.length ||
        manifest.dsh?.bundle?.patch !== "./cordis.patch.yml" ||
        (manifest.dsh?.client !== undefined && !object(manifest.dsh.client))) {
      throw new Error("Generated packages require the reserved name, a version and dsh.bundle.patch=./cordis.patch.yml.");
    }
    const document = parseDocument(await readFile(await contained(directory, "cordis.patch.yml"), "utf8"), { schema: "core", customTags: [] });
    if (document.errors.length || document.warnings.length) throw new Error("Generated patches must use plain YAML without custom tags or includes.");
    const patch = document.toJS({ maxAliasCount: 0 });
    if (!Array.isArray(patch) || patch.length === 0) throw new Error("Generated patches must contain insert operations.");
    const ids = new Set();
    for (const operation of patch) {
      if (!object(operation) || Object.keys(operation).length !== 1 || !Array.isArray(operation.insert) || operation.insert.length === 0) {
        throw new Error("Generated bundles may only insert their own rows.");
      }
      for (const row of operation.insert) {
        if (!object(row) || typeof row.id !== "string" || !row.id.startsWith(name + ":") || ids.has(row.id) ||
            typeof row.name !== "string" || (row.name !== name && !row.name.startsWith(name + "/")) ||
            (row.group !== undefined && row.group !== false)) {
          throw new Error("Generated bundles must add unique rows from their own package, without nested groups.");
        }
        ids.add(row.id);
        await validateEntry(directory, manifest, row.name);
      }
    }
    if (manifest.dsh.client !== undefined) {
      // Client packages always need an explicit ./client export, even with a legacy main.
      if (manifest.exports === undefined) throw new Error("Build and export the ./client entry before installation.");
      await validateEntry(directory, manifest, name + "/client");
    }
    await links(await realpath(directory), directory);
  };
}
