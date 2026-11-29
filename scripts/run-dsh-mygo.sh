#!/bin/bash
# ============================================================
# DSH-MyGo（自建 Linux 版）启动器
#
# 这个版本没有打包 DSH SDK 与 Node，运行时靠 DSH_MYGO_RUNTIME_ROOT 指定。
# 脚本负责三件在 GNOME 会话里不做就会出问题的事：
#   1. 找到一份可用的 DSH SDK（环境变量 / 常见安装位置）
#   2. 把 TMPDIR、XDG_CACHE_HOME 指到可写位置（GTK 图标加载失败会直接 abort）
#   3. 启动失败写日志，而不是静默退出
# ============================================================

set -uo pipefail

APP_DIR="$HOME/AIWORK/Applications/DSH-MyGo"
BIN="$APP_DIR/dsh-mygo"
STATE_DIR="$APP_DIR/data"
LOG_DIR="$STATE_DIR/logs"
mkdir -p "$STATE_DIR" "$LOG_DIR" "$APP_DIR/tmp" "$APP_DIR/cache"
chmod 700 "$APP_DIR/tmp" 2>/dev/null || true

export TMPDIR="$APP_DIR/tmp"
export XDG_CACHE_HOME="$APP_DIR/cache"
export GDK_BACKEND="${GDK_BACKEND:-wayland,x11}"

# ---------- 找 DSH SDK ----------
find_runtime() {
  local candidate
  for candidate in \
    "${DSH_MYGO_RUNTIME_ROOT:-}" \
    "$HOME/AIWORK/DSH-SDK" \
    "/opt/DSH NEXT/resources/app" \
    "$HOME/.local/share/dsh/runtime"; do
    if [ -n "$candidate" ] && [ -f "$candidate/node_modules/@deepseek-ai/dsh/lib/profile-boot.js" ]; then
      printf "%s\n" "$candidate"
      return 0
    fi
  done
  return 1
}

RUNTIME="$(find_runtime || true)"
if [ -z "$RUNTIME" ]; then
  MSG="找不到 DSH 运行时。请设置 DSH_MYGO_RUNTIME_ROOT 指向已安装的 DSH SDK（目录内需有 node_modules/@deepseek-ai/dsh/lib/profile-boot.js）。"
  echo "$MSG" >&2
  echo "$(date -Is) $MSG" >> "$LOG_DIR/launcher.log"
  if command -v zenity >/dev/null 2>&1; then zenity --error --text "$MSG" --title "DSH-MyGo" 2>/dev/null; fi
  exit 1
fi

exec "$BIN" -runtime "$RUNTIME" -state "$STATE_DIR" "$@" >>"$LOG_DIR/app.log" 2>&1
