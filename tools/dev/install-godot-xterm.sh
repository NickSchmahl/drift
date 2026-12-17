#!/usr/bin/env bash
# Installiert das Terminal-Addon GodotXterm nach game/addons/godot_xterm (einmalig nach dem Klonen).
# Die Binärdateien liegen nicht im Repo; dieses Skript holt das offizielle Release von GitHub.
# Alternativ: GODOT_XTERM_ZIP=/pfad/zu/godot-xterm-v4.0.3.zip tools/dev/install-godot-xterm.sh
set -euo pipefail
VERSION=4.0.3
cd "$(git rev-parse --show-toplevel)/game"

if grep -qs "version=\"$VERSION\"" addons/godot_xterm/plugin.cfg; then
  echo "GodotXterm $VERSION ist schon installiert."
  exit 0
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
if [ -n "${GODOT_XTERM_ZIP:-}" ]; then
  cp "$GODOT_XTERM_ZIP" "$tmp/godot-xterm.zip"   # bereits heruntergeladenes Archiv verwenden
else
  curl -fL --progress-bar -o "$tmp/godot-xterm.zip" \
    "https://github.com/lihop/godot-xterm/releases/download/v$VERSION/godot-xterm-v$VERSION.zip"
fi
unzip -q "$tmp/godot-xterm.zip" -d "$tmp/x"

src=$(dirname "$(find "$tmp/x" -path '*addons/godot_xterm/plugin.cfg' | head -1)")
if [ ! -f "$src/plugin.cfg" ]; then
  echo "Unerwarteter Aufbau des Archivs, addons/godot_xterm nicht gefunden." >&2
  exit 1
fi
rm -rf addons/godot_xterm
mkdir -p addons
cp -R "$src" addons/godot_xterm
echo "GodotXterm $VERSION installiert nach game/addons/godot_xterm."
