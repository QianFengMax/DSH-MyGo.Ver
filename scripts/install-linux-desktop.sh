#!/usr/bin/env bash
# Install this Linux build as a per-user GNOME application entry.
#
#   bash scripts/install-linux-desktop.sh [/path/to/extracted/package]
#
# Writes only inside the user's own directories:
#   ~/AIWORK/Applications/DSH-MyGo          binary, launcher, icons
#   ~/.local/share/applications/dsh-mygo.desktop
#   ~/.local/share/icons/hicolor/<size>/apps/dsh-mygo.png
set -euo pipefail

SRC="${1:-}"
APP_DIR="$HOME/AIWORK/Applications/DSH-MyGo"
DATA_HOME="$HOME/.local/share"
DESKTOP_DIR="$DATA_HOME/applications"
ICON_DIR="$DATA_HOME/icons/hicolor"

if [ -n "$SRC" ] && [ -f "$SRC/dsh-mygo" ]; then
  mkdir -p "$APP_DIR"
  install -m755 "$SRC/dsh-mygo" "$APP_DIR/dsh-mygo"
  [ -f "$SRC/RUN.txt" ] && install -m644 "$SRC/RUN.txt" "$APP_DIR/RUN.txt"
elif [ ! -x "$APP_DIR/dsh-mygo" ]; then
  echo "no binary: pass the extracted package directory" >&2
  exit 1
fi

install -m755 "$(dirname "$0")/run-dsh-mygo.sh" "$APP_DIR/run-dsh-mygo.sh"
mkdir -p "$DESKTOP_DIR" "$ICON_DIR"
for size in 512 256 128 64 48 32; do
  mkdir -p "$ICON_DIR/${size}x${size}/apps"
  src="$APP_DIR/share/icons/hicolor/${size}x${size}/apps/dsh-mygo.png"
  [ -f "$src" ] && install -m644 "$src" "$ICON_DIR/${size}x${size}/apps/dsh-mygo.png"
done
# The entry must name absolute paths: a .desktop file has no shell to resolve
# $HOME, so the template is expanded here at install time.
sed "s|@APP_DIR@|$APP_DIR|g" "$(dirname "$0")/dsh-mygo.desktop.in" > "$DESKTOP_DIR/dsh-mygo.desktop"
chmod 755 "$DESKTOP_DIR/dsh-mygo.desktop"

command -v desktop-file-validate >/dev/null 2>&1 && desktop-file-validate "$DESKTOP_DIR/dsh-mygo.desktop" || true
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$DESKTOP_DIR" || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t "$ICON_DIR" || true

echo "installed: $DESKTOP_DIR/dsh-mygo.desktop"
echo "binary:    $APP_DIR/dsh-mygo"
