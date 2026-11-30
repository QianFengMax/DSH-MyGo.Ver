#!/usr/bin/env bash
# Sync the DSH NEXT credential store into DSH-MyGo.
#
#   bash scripts/sync-credentials-from-next.sh [--dry-run] [--no-restart]
#
# DSH NEXT keeps one credential document at ~/.dsh/.credentials.yaml; DSH-MyGo
# points its credentials provider at <data>/admin/.credentials.yaml through the
# managed overlay, and that file does not exist until something writes to it.
#
# Both readers accept the same schema (dsh-credentials-local, version 1):
#   version: 1
#   refs:    <NAME>: <opaque string>      # environment-style references
#   records: <scope>/<id>: {kind, payload}
#
# The merge is additive and never destructive: refs and records present in the
# destination but absent from the source are kept, and keys present in both take
# the source value only with --overwrite. Without it a conflict is reported and
# left alone, so a credential earned in MyGo is not silently replaced.
set -euo pipefail

APP="$HOME/AIWORK/Applications/DSH-MyGo"
SRC="$HOME/.dsh/.credentials.yaml"
DST="$APP/data/admin/.credentials.yaml"
DRY=0
OVERWRITE=0
RESTART=1
for arg in "$@"; do
  case "$arg" in
    --dry-run)    DRY=1 ;;
    --overwrite)  OVERWRITE=1 ;;
    --no-restart) RESTART=0 ;;
    -h|--help)    sed -n '2,20p' "$0"; exit 0 ;;
    *) echo "unknown argument: $arg" >&2; exit 2 ;;
  esac
done

die() { echo "error: $*" >&2; exit 1; }
[ -f "$SRC" ] || die "no DSH NEXT credentials at $SRC"
[ -d "$APP/data/admin" ] || die "no DSH-MyGo admin directory; run DSH-MyGo once first"

# A copy of the destination before any write, named by second, so a merge can
# always be undone without guessing what it replaced.
backup() {
  [ -f "$DST" ] || return 0
  local dir="$APP/data/admin/_backup/credentials-$(date +%Y%m%d-%H%M%S)"
  mkdir -p "$dir"
  cp -p "$DST" "$dir/.credentials.yaml"
  echo "backup: $dir/.credentials.yaml"
}

if [ "$DRY" = 0 ]; then backup; fi

python3 - "$SRC" "$DST" "$DRY" "$OVERWRITE" <<'PY'
import json, os, sys

src_path, dst_path, dry, overwrite = sys.argv[1], sys.argv[2], sys.argv[3] == '1', sys.argv[4] == '1'

try:
    import yaml
except ImportError:
    sys.exit('error: PyYAML is required (python3 -m pip install --user pyyaml)')


def load(path):
    if not os.path.exists(path):
        return {'version': 1, 'refs': {}, 'records': {}}
    with open(path, encoding='utf-8') as fh:
        doc = yaml.safe_load(fh) or {}
    if 'version' not in doc:
        sys.exit('error: %s is the pre-release flat layout, not version 1' % path)
    if doc['version'] != 1:
        sys.exit('error: %s declares version %r; this script handles version 1' % (path, doc['version']))
    doc.setdefault('refs', {})
    doc.setdefault('records', {})
    return doc


src = load(src_path)
dst = load(dst_path)

added_refs, kept_refs, conflicted_refs = [], [], []
for key, value in (src.get('refs') or {}).items():
    if key not in dst['refs']:
        dst['refs'][key] = value
        added_refs.append(key)
    elif dst['refs'][key] == value:
        kept_refs.append(key)
    elif overwrite:
        dst['refs'][key] = value
        added_refs.append(key)
    else:
        conflicted_refs.append(key)

added_recs, kept_recs, conflicted_recs = [], [], []
for key, value in (src.get('records') or {}).items():
    if key not in dst['records']:
        dst['records'][key] = value
        added_recs.append(key)
    elif dst['records'][key] == value:
        kept_recs.append(key)
    elif overwrite:
        dst['records'][key] = value
        added_recs.append(key)
    else:
        conflicted_recs.append(key)

dst_only_refs = sorted(set(dst['refs']) - set(src.get('refs') or {}))

print('refs   : source %d, added %d, identical %d, conflict %d' % (len(src.get('refs') or {}), len(added_refs), len(kept_refs), len(conflicted_refs)))
print('records: source %d, added %d, identical %d, conflict %d' % (len(src.get('records') or {}), len(added_recs), len(kept_recs), len(conflicted_recs)))
if added_refs:
    print('added    :', ', '.join(sorted(added_refs)))
if conflicted_refs or conflicted_recs:
    print('conflict :', ', '.join(sorted(conflicted_refs + conflicted_recs)), '(kept destination; pass --overwrite to take the source)')
if dst_only_refs:
    print('kept only in MyGo:', ', '.join(dst_only_refs))

if dry:
    print('dry run: nothing written')
    sys.exit(0)

if not (added_refs or added_recs):
    print('nothing to write')
    sys.exit(0)

os.makedirs(os.path.dirname(dst_path), exist_ok=True)
tmp = dst_path + '.tmp'
with open(tmp, 'w', encoding='utf-8') as fh:
    yaml.safe_dump(dst, fh, default_flow_style=False, allow_unicode=True, sort_keys=False)
os.chmod(tmp, 0o600)
os.replace(tmp, dst_path)
print('wrote', dst_path)
PY

echo "refs present: $(python3 -c "import yaml,sys;print(len(yaml.safe_load(open(sys.argv[1])).get('refs') or {}))" "$DST" 2>/dev/null || echo '?')"

if [ "$DRY" = 1 ]; then echo "dry run only; skipped restart"; exit 0; fi
if [ "$RESTART" = 1 ]; then
  echo "== restarting DSH-MyGo so the provider reloads the store =="
  pkill -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 || true
  pkill -f 'DSH-MyGo/data/.*bridge.mjs' >/dev/null 2>&1 || true
  for _ in $(seq 1 40); do
    pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 || break
    sleep 0.25
  done
  ( setsid nohup "$APP/run-dsh-mygo.sh" >/dev/null 2>&1 & )
  for _ in $(seq 1 60); do
    pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 && break
    sleep 0.5
  done
  pgrep -f 'Applications/DSH-MyGo/dsh-mygo' >/dev/null 2>&1 \
    && echo "running: pid $(pgrep -f 'Applications/DSH-MyGo/dsh-mygo' | head -1)" \
    || echo "warning: not running; check $APP/data/logs" >&2
fi
