#!/usr/bin/env bash
# Baut den Shell-Container, startet ihn auf Testports und prüft ihn mit test_console.py.
# Läuft lokal und in der Cloud-Session (dort mit Proxy und CA-Bundle).
set -euo pipefail
cd "$(dirname "$0")"
args=()
if [ -s /root/.ccr/ca-bundle.crt ]; then
  args+=(--network host --secret id=extra_ca,src=/root/.ccr/ca-bundle.crt)
  args+=(--build-arg "HTTPS_PROXY=${HTTPS_PROXY:-}" --build-arg "https_proxy=${HTTPS_PROXY:-}")
fi
docker build -q "${args[@]}" --build-context provider-src=../provider -t drift-shell . >/dev/null
docker rm -f drift-shell-test >/dev/null 2>&1 || true
docker run -d --name drift-shell-test -p 127.0.0.1:17681:7681 -p 127.0.0.1:17682:7682 drift-shell >/dev/null
trap 'docker rm -f drift-shell-test >/dev/null' EXIT
sleep 1
python3 test_console.py 127.0.0.1 17681
