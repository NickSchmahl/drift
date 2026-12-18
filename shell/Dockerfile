# syntax=docker/dockerfile:1
# Shell der Bordkonsole: bash mit tofu, kubectl und git, per socat als PTY über TCP erreichbar.
ARG TOFU_VERSION=1.13.12
ARG PROVIDER_VERSION=0.1.0
FROM ghcr.io/opentofu/opentofu:${TOFU_VERSION}-minimal AS tofu

# Provider drift/station aus provider/ (benannter Build-Kontext "provider-src").
FROM golang:1.26 AS provider
ARG PROVIDER_VERSION
WORKDIR /src
COPY --from=provider-src go.mod go.sum ./
RUN go mod download
COPY --from=provider-src . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${PROVIDER_VERSION}" \
      -o /out/terraform-provider-station_v${PROVIDER_VERSION} .

FROM ubuntu:24.04
ARG KUBECTL_VERSION=v1.38.0
ARG PROVIDER_VERSION
ARG TARGETARCH

# Optional: zusätzliches CA-Bundle für Builds hinter einem TLS-Proxy (nur in der Cloud-Umgebung nötig).
RUN --mount=type=secret,id=extra_ca \
    set -eu; \
    if [ -s /run/secrets/extra_ca ]; then export CURL_CA_BUNDLE=/run/secrets/extra_ca; fi; \
    apt-get update; \
    DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash bash-completion ca-certificates curl git jq less ncurses-term nano procps socat vim; \
    rm -rf /var/lib/apt/lists/*; \
    curl -fsSLo /usr/local/bin/kubectl "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl"; \
    echo "$(curl -fsSL "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl.sha256")  /usr/local/bin/kubectl" | sha256sum -c -; \
    chmod +x /usr/local/bin/kubectl

COPY --from=tofu /usr/local/bin/tofu /usr/local/bin/tofu
# Lokaler Provider-Mirror: tofu init findet drift/station ohne Netz, inklusive Lockfile.
COPY --from=provider /out/ /usr/local/share/drift/providers/registry.opentofu.org/drift/station/${PROVIDER_VERSION}/linux_${TARGETARCH}/
COPY tofurc /etc/drift/tofurc
COPY bin/ /usr/local/bin/
COPY station-template/ /usr/local/share/drift/station-template/
COPY home/ /etc/skel/

RUN userdel -r ubuntu 2>/dev/null || true; \
    useradd --create-home --uid 1000 --shell /bin/bash crew; \
    mkdir -p /home/crew/station && chown crew:crew /home/crew/station

USER crew
WORKDIR /home/crew/station
ENV TERM=xterm-256color COLORTERM=truecolor LANG=C.UTF-8 EDITOR=vim TF_CLI_CONFIG_FILE=/etc/drift/tofurc
EXPOSE 7681 7682
CMD ["/usr/local/bin/console-server"]
