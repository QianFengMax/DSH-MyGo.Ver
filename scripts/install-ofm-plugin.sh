#!/usr/bin/env bash
# Install dsh-our-free-model into the DSH-MyGo desktop profile.
#
#   bash scripts/install-ofm-plugin.sh [source-package-dir]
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

PROFILE="$HOME/AIWORK/Applications/DSH-MyGo/data/admin/profiles/native-desktop"
SRC="${1:-$HOME/.dsh/profiles/desktop/node_modules/dsh-our-free-model}"

if [ ! -f "$SRC/package.json" ]; then
  echo "source package not found: $SRC" >&2
  exit 1
fi
if [ ! -f "$SRC/cordis.patch.yml" ]; then
  echo "source is not a dsh bundle (no cordis.patch.yml): $SRC" >&2
  exit 1
fi
if [ ! -d "$PROFILE" ]; then
  echo "profile not found: $PROFILE" >&2
  echo "start DSH-MyGo once so it seeds the profile, then rerun." >&2
  exit 1
fi

echo "== stopping DSH-MyGo so nothing holds the package open =="
pkill -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 || true
pkill -f 'DSH-MyGo/data/.*bridge.mjs' >/dev/null 2>&1 || true
sleep 2

mkdir -p "$PROFILE/node_modules"
rm -rf "$PROFILE/node_modules/dsh-our-free-model"
cp -r "$SRC" "$PROFILE/node_modules/"
echo "copied plugin: $(du -sh "$PROFILE/node_modules/dsh-our-free-model" | cut -f1)"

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

echo "installed. restart DSH-MyGo; the providers appear in the model picker:"
echo "  our-free-model, our-free-model-region"
