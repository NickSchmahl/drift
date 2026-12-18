#!/usr/bin/env bash
# Startet Welt-API und Shell in der Cloud-Session (Docker starten, Images durch den Proxy
# bauen, docker compose up). Lokal reicht: docker compose up -d --build
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
scripts/start-docker.sh
args=(--network host --secret id=extra_ca,src=/root/.ccr/ca-bundle.crt
  --build-arg "HTTPS_PROXY=${HTTPS_PROXY:-}" --build-arg "https_proxy=${HTTPS_PROXY:-}")
docker build -q "${args[@]}" -t drift-world-api world-api >/dev/null
docker build -q "${args[@]}" --build-context provider-src=provider -t drift-shell shell >/dev/null
docker compose up -d --no-build
