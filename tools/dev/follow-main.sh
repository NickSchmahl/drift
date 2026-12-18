#!/usr/bin/env bash
# Zieht main laufend nach, damit Godot neue Commits aus den Cloud-Sessions sofort sieht.
# Aufruf aus dem Repo: tools/dev/follow-main.sh [Sekunden]   (Standard: 20)
# Bricht ab, statt etwas zu überschreiben, wenn es lokale Änderungen gibt.
set -euo pipefail
interval="${1:-20}"
cd "$(git rev-parse --show-toplevel)"

if [ "$(git rev-parse --abbrev-ref HEAD)" != "main" ]; then
  echo "Bitte zuerst auf main wechseln: git switch main" >&2
  exit 1
fi

echo "Folge origin/main alle ${interval}s. Beenden mit Strg+C."
while true; do
  if ! git diff --quiet || ! git diff --cached --quiet; then
    echo "$(date +%H:%M:%S) Lokale Änderungen vorhanden, warte. (git stash oder committen)"
  elif git fetch -q origin main; then
    if [ "$(git rev-parse HEAD)" != "$(git rev-parse origin/main)" ]; then
      echo "$(date +%H:%M:%S) Neue Commits:"
      git log --oneline HEAD..origin/main
      old="$(git rev-parse HEAD)"
      if git merge -q --ff-only origin/main; then
        if grep -qE '^(shell|provider|world-api)/|^compose\.yaml$' <<<"$(git diff --name-only "$old" HEAD)"; then
          echo "  Container betroffen, bitte neu bauen: docker compose up -d --build"
        fi
      else
        echo "Kein Fast-Forward möglich, bitte von Hand lösen."
      fi
    fi
  else
    echo "$(date +%H:%M:%S) fetch fehlgeschlagen, neuer Versuch gleich."
  fi
  sleep "$interval"
done
