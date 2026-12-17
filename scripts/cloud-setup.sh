#!/bin/bash
# Setup-Skript der Cloud-Umgebung "drift" (Kopie dessen, was in der Umgebung hinterlegt ist).
# Läuft als root, bevor Claude startet. Installiert die Werkzeuge der Bordkonsole.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
TOFU_VERSION=v1.13.12
KUBECTL_VERSION=v1.38.0
KIND_VERSION=v0.33.0
GDTOOLKIT_VERSION=4.8.0

apt-get update -qq
apt-get install -y -qq socat sqlite3 >/dev/null

curl -fsSLo /usr/local/bin/kubectl "https://dl.k8s.io/release/$KUBECTL_VERSION/bin/linux/amd64/kubectl"
echo "$(curl -fsSL "https://dl.k8s.io/release/$KUBECTL_VERSION/bin/linux/amd64/kubectl.sha256")  /usr/local/bin/kubectl" | sha256sum -c -
chmod +x /usr/local/bin/kubectl

GOBIN=/usr/local/bin GOTOOLCHAIN=auto go install "sigs.k8s.io/kind@$KIND_VERSION"

tmp=$(mktemp -d)
git clone -q --depth 1 --branch "$TOFU_VERSION" https://github.com/opentofu/opentofu "$tmp/opentofu"
(cd "$tmp/opentofu" && GOTOOLCHAIN=auto CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X github.com/opentofu/opentofu/version.dev=no" -o /usr/local/bin/tofu ./cmd/tofu)
rm -rf "$tmp"

# GDScript-Parser und -Linter (Godot selbst ist in der Cloud nicht verfügbar)
python3 -m venv /opt/gdtoolkit
/opt/gdtoolkit/bin/pip install -q "gdtoolkit==$GDTOOLKIT_VERSION"
ln -sf /opt/gdtoolkit/bin/gdlint /opt/gdtoolkit/bin/gdformat /opt/gdtoolkit/bin/gdparse /usr/local/bin/

tofu version; kubectl version --client; kind version; socat -V | head -2 | tail -1; gdlint --version
