#!/usr/bin/env bash
# Install dsh-our-free-model into the DSH-MyGo desktop profile.
#
#   bash scripts/install-ofm-plugin.sh [source-package-dir] [--no-restart]
#
# DSH-MyGo boots both its administration runtime and every project runtime from
# ONE shared profile:
#   ~/AIWORK/Applications/DSH-MyGo/data/admin/profiles/native-desktop
# so installing the bundle there makes the plugin's providers appear in both.
#
# The plugin is an ordinary cordis bundle: its cordis.patch.yml inserts its Host
# half, which registers model adapters on the `llm` service the dsh-base bundle
# already provides. Its browser half needs the Web client, which the native
# shell does not mount — the providers work, the plugin's own dashboard page
# does not, and the plugin degrades that way by design (`ctx.inject(['webServer'])`
# simply stays pending).
set -euo pipefail

APP="$HOME/AIWORK/Applications/DSH-MyGo"
PROFILE="$APP/data/admin/profiles/native-desktop"
SRC=""
RESTART=1
for arg in "$@"; do
  case "$arg" in
    --no-restart) RESTART=0 ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    *) SRC="$arg" ;;
  esac
done
SRC="${SRC:-$HOME/.dsh/profiles/desktop/node_modules/dsh-our-free-model}"

die() { echo "error: $*" >&2; exit 1; }

[ -f "$SRC/package.json" ]      || die "source package not found: $SRC"
[ -f "$SRC/cordis.patch.yml" ]  || die "source is not a dsh bundle (no cordis.patch.yml): $SRC"
[ -f "$SRC/index.js" ]          || die "source has no Host half (index.js): $SRC"
[ -d "$PROFILE" ]               || die "profile not found: $PROFILE (start DSH-MyGo once, then rerun)"

read_version() { python3 -c "import json,sys;print(json.load(open(sys.argv[1]))['version'])" "$1"; }
SRC_VER=$(read_version "$SRC/package.json")
DST_VER=""
if [ -f "$PROFILE/node_modules/dsh-our-free-model/package.json" ]; then
  DST_VER=$(read_version "$PROFILE/node_modules/dsh-our-free-model/package.json" 2>/dev/null || echo "")
fi

echo "source : $SRC ($SRC_VER)"
echo "profile: $PROFILE"
echo "present: ${DST_VER:-<none>}"

if [ "$SRC_VER" = "$DST_VER" ]; then
  echo "== same version already installed; nothing to copy =="
else
  echo "== stopping DSH-MyGo so nothing holds the package open =="
  pkill -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 || true
  pkill -f 'DSH-MyGo/data/.*bridge.mjs' >/dev/null 2>&1 || true
  # The lock is released when the process exits; wait for it rather than sleeping blind.
  for _ in $(seq 1 40); do
    pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 || break
    sleep 0.25
  done
  pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 && die 'DSH-MyGo did not stop; quit it and rerun'

  mkdir -p "$PROFILE/node_modules"
  rm -rf "$PROFILE/node_modules/dsh-our-free-model"
  cp -r "$SRC" "$PROFILE/node_modules/"
  echo "copied: $(du -sh "$PROFILE/node_modules/dsh-our-free-model" | cut -f1)"
fi

# Add the bundle to the profile manifest without disturbing the others.
python3 - "$PROFILE/package.json" <<'PY'
import json, sys
path = sys.argv[1]
doc = json.load(open(path))
bundles = doc.setdefault('dsh', {}).setdefault('profile', {}).setdefault('bundles', [])
if 'dsh-our-free-model' not in bundles:
    bundles.append('dsh-our-free-model')
open(path, 'w').write(json.dumps(doc, indent=2, ensure_ascii=False) + '\n')
print('bundles:', ', '.join(bundles))
PY

# Prove the bundle resolves and its row is in the composed profile, without
# booting the whole app: a wrong package name or a missing patch shows up here.
RUNTIME=''
for c in "${DSH_MYGO_RUNTIME_ROOT:-}" "/opt/DSH NEXT/resources/app" "$HOME/AIWORK/DSH-SDK"; do
  if [ -n "$c" ] && [ -f "$c/node_modules/@deepseek-ai/dsh/lib/profile-boot.js" ]; then RUNTIME="$c"; break; fi
done
if [ -n "$RUNTIME" ]; then
  CHECK=$(mktemp -t ofm-check-XXXXXX.mjs)
  trap 'rm -f "$CHECK"' EXIT
  cat > "$CHECK" <<'MJS'
import { join } from "node:path";
import { pathToFileURL } from "node:url";
const [root, profileDir] = process.argv.slice(2);
const boot = await import(pathToFileURL(join(root, "node_modules/@deepseek-ai/dsh/lib/profile-boot.js")).href);
const appBoot = await import(pathToFileURL(join(root, "node_modules/@deepseek-ai/dsh-app-boot/lib/index.js")).href);
const p = appBoot.loadProfileDirectory("check", profileDir, boot.INSTALL_ANCHOR);
const names = (p.layers || []).map((l) => l.packageName);
if (!names.includes("dsh-our-free-model")) {
  console.error("NOT COMPOSED:", names.join(", "));
  process.exit(1);
}
const rows = [];
for (const l of p.layers) for (const patch of l.patches || []) for (const ins of patch.insert || []) rows.push(ins);
const row = rows.find((r) => r.id === "our-free-model");
if (!row) { console.error("NO our-free-model ROW"); process.exit(1); }
const mods = await import(pathToFileURL(join(profileDir, "node_modules/dsh-our-free-model/package.json")).href, { with: { type: "json" } }).then((m) => m.default, () => null);
console.log("composed:", names.join(", "));
console.log("row     :", JSON.stringify(row));
if (mods) console.log("version :", mods.version);
MJS
  node "$CHECK" "$RUNTIME" "$PROFILE"
else
  echo "note: no DSH SDK found, skipped the composition check"
fi
echo
echo "installed $SRC_VER. Providers in the model picker:"
echo "  our-free-model, our-free-model-region"

if [ "$RESTART" = 1 ]; then
  echo "== starting DSH-MyGo =="
  ( setsid nohup "$APP/run-dsh-mygo.sh" >/dev/null 2>&1 & )
  for _ in $(seq 1 60); do
    pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 && break
    sleep 0.5
  done
  if pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1; then
    echo "running: pid $(pgrep -f 'Applications/DSH-MyGo/dsh-mygo' | head -1)"
  else
    echo "warning: the app did not come up; check $APP/data/logs" >&2
  fi
else
  echo "not restarted (--no-restart); start it from the GNOME entry when ready"
fi