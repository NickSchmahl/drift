#!/usr/bin/env bash
# Startet den Docker-Dienst in der Cloud-Session, falls er nicht läuft.
set -euo pipefail
if docker info >/dev/null 2>&1; then echo "Docker läuft bereits."; exit 0; fi
log="${TMPDIR:-/tmp}/dockerd.log"
nohup dockerd >"$log" 2>&1 &
for _ in $(seq 30); do
  if docker info >/dev/null 2>&1; then echo "Docker läuft (Log: $log)."; exit 0; fi
  sleep 1
done
echo "Docker startet nicht, siehe $log" >&2; exit 1
