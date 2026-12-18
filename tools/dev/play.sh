#!/usr/bin/env bash
# Spielt Drift automatisch durch: startet Godot in einem virtuellen Bildschirm (Xvfb),
# arbeitet einen Ablauf aus game/dev/scenarios/ (oder einer eigenen Datei) ab und legt die
# Screenshots im Ausgabeordner ab. Gedacht für Agenten in der Cloud, läuft aber überall,
# wo es godot und (unter Linux ohne Bildschirm) xvfb-run gibt.
#
#   tools/dev/play.sh [ablauf.txt] [ausgabeordner]
#
# Welt-API und Shell müssen laufen (docker compose up -d), sonst zeigt das Spiel „getrennt“.
# Umgebung: GODOT (Pfad zu Godot, Standard: godot), PLAY_SIZE (Standard: 1280x720).
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
scenario=${1:-$root/game/dev/scenarios/tour.txt}
scenario=$(cd "$(dirname "$scenario")" && pwd)/$(basename "$scenario")
out=${2:-$root/.play}
godot=${GODOT:-godot}
size=${PLAY_SIZE:-1280x720}

mkdir -p "$out"
out=$(cd "$out" && pwd)
# Erst importieren: Neue Skripte mit class_name kennt Godot sonst nicht (der Editor täte das
# beim Öffnen). Godot stürzt beim Beenden des Imports ab (Exit 134), der Import ist trotzdem fertig.
"$godot" --headless --path "$root/game" --import >/dev/null 2>&1 || true
cmd=("$godot" --path "$root/game" --rendering-method gl_compatibility --resolution "$size"
  -s res://dev/drive.gd -- "$scenario" "$out")
if [ -z "${DISPLAY:-}" ] && [ "$(uname)" = Linux ]; then
  cmd=(xvfb-run -a -s "-screen 0 ${size}x24" "${cmd[@]}")
fi
"${cmd[@]}" 2>&1 | tee "$out/godot.log" | grep -v -E '^\s*$' | grep -E 'drive:|ERROR|WARNING|SCRIPT' || true
echo "Screenshots und Log: $out"
