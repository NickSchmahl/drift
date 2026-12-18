#!/bin/bash
# Setup-Skript der Cloud-Umgebung "drift" (Kopie dessen, was in der Umgebung hinterlegt ist).
# Läuft als root, bevor Claude startet. Installiert die Werkzeuge der Bordkonsole.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
TOFU_VERSION=v1.13.12
KUBECTL_VERSION=v1.38.0
KIND_VERSION=v0.33.0
GDTOOLKIT_VERSION=4.8.0
GODOT_VERSION=4.8-stable
GODOT_SHA512=3b56f9fe8f0ea24c9af9ed820d6f7897664aef4aa0fba5fa8cfc2ed6022782bba1a7a1ca69b940e680b0e942b3e154c651db1609c9eb9c96f31f2fad8352193b

apt-get update -qq
apt-get install -y -qq socat sqlite3 xvfb xauth libgl1-mesa-dri >/dev/null

curl -fsSLo /usr/local/bin/kubectl "https://dl.k8s.io/release/$KUBECTL_VERSION/bin/linux/amd64/kubectl"
echo "$(curl -fsSL "https://dl.k8s.io/release/$KUBECTL_VERSION/bin/linux/amd64/kubectl.sha256")  /usr/local/bin/kubectl" | sha256sum -c -
chmod +x /usr/local/bin/kubectl

GOBIN=/usr/local/bin GOTOOLCHAIN=auto go install "sigs.k8s.io/kind@$KIND_VERSION"

tmp=$(mktemp -d)
git clone -q --depth 1 --branch "$TOFU_VERSION" https://github.com/opentofu/opentofu "$tmp/opentofu"
(cd "$tmp/opentofu" && GOTOOLCHAIN=auto CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X github.com/opentofu/opentofu/version.dev=no" -o /usr/local/bin/tofu ./cmd/tofu)
rm -rf "$tmp"

# GDScript-Parser und -Linter
python3 -m venv /opt/gdtoolkit
/opt/gdtoolkit/bin/pip install -q "gdtoolkit==$GDTOOLKIT_VERSION"
ln -sf /opt/gdtoolkit/bin/gdlint /opt/gdtoolkit/bin/gdformat /opt/gdtoolkit/bin/gdparse /usr/local/bin/

# Godot zum automatischen Durchspielen (tools/dev/play.sh, Xvfb und Software-Rendering)
curl -fsSLo /tmp/godot.zip "https://github.com/godotengine/godot-builds/releases/download/$GODOT_VERSION/Godot_v${GODOT_VERSION}_linux.x86_64.zip"
echo "$GODOT_SHA512  /tmp/godot.zip" | sha512sum -c -
mkdir -p /opt/godot && unzip -o -q /tmp/godot.zip -d /opt/godot && rm /tmp/godot.zip
ln -sf "/opt/godot/Godot_v${GODOT_VERSION}_linux.x86_64" /usr/local/bin/godot

# Terminal-Addon und Import, damit das Spiel sofort startet
if [ -d drift/game ]; then
  (cd drift && tools/dev/install-godot-xterm.sh && cd game && timeout 300 godot --headless --import >/dev/null 2>&1 || true)
fi

tofu version; kubectl version --client; kind version; socat -V | head -2 | tail -1; gdlint --version; godot --version
