FROM golang:1.27-trixie AS agent

WORKDIR /source
COPY go.mod go.sum ./
COPY internal/agent internal/agent
COPY internal/api internal/api
COPY cmd/miko-computer-agent cmd/miko-computer-agent
RUN CGO_ENABLED=0 go build -trimpath -o /miko-computer-agent ./cmd/miko-computer-agent

FROM debian:trixie-slim

LABEL org.opencontainers.image.description="The computer miko bots work in"

RUN apt-get update \
 && apt-get install --yes --no-install-recommends \
    bash ca-certificates curl git less nano openssh-client procps sudo unzip xz-utils \
    tigervnc-standalone-server fluxbox x11-xserver-utils xterm chromium websockify xdotool scrot \
    fonts-liberation fonts-noto-core fonts-noto-color-emoji dbus-x11 xdg-utils feh \
    build-essential python3 python3-venv python3-pip nodejs npm jq ripgrep wget zip \
 && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --shell /bin/bash --uid 1000 miko \
 && echo "miko ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/miko \
 && chmod 0440 /etc/sudoers.d/miko

ARG TARGETARCH
ARG AGENT_BROWSER_VERSION=0.45.0
RUN case "$TARGETARCH" in \
      arm64) file=agent-browser-linux-arm64; sum=dcdab91ae7ce8ee3bd6a189e3e5ce41b8f713e4b07c25cb18506b984960cd224 ;; \
      *) file=agent-browser-linux-x64; sum=5eff2baaabb337ec728e4571ccfb228ad1fb6babce529fcaf7a6062fcdec6087 ;; \
    esac \
 && curl -fsSL -o /usr/local/bin/agent-browser "https://github.com/vercel-labs/agent-browser/releases/download/v$AGENT_BROWSER_VERSION/$file" \
 && echo "$sum  /usr/local/bin/agent-browser" | sha256sum --check - \
 && chmod 0755 /usr/local/bin/agent-browser

COPY --from=agent --chmod=0755 /miko-computer-agent /usr/local/bin/miko-computer-agent
COPY --chmod=0755 internal/computer/image/miko-computer-init internal/computer/image/miko-desktop internal/computer/image/miko-screen internal/computer/image/browser internal/computer/image/miko-git-credential /usr/local/bin/
COPY --chmod=0755 internal/computer/image/fbsetbg /usr/bin/fbsetbg
COPY --chmod=0644 internal/computer/image/fluxbox-init /etc/miko/fluxbox/init
COPY --chmod=0644 internal/computer/image/fluxbox-apps /etc/miko/fluxbox/apps
COPY --chmod=0644 internal/computer/image/fluxbox-menu /etc/miko/fluxbox/menu
COPY --chmod=0644 internal/computer/image/fluxbox-keys /etc/miko/fluxbox/keys
COPY --chmod=0644 internal/computer/image/fluxbox-overlay /etc/miko/fluxbox/overlay
COPY --chmod=0644 internal/computer/image/wallpaper.png /usr/share/miko/wallpaper.png
RUN chmod 0755 /etc/miko /etc/miko/fluxbox /usr/share/miko \
 && git config --system credential.https://github.com.helper /usr/local/bin/miko-git-credential

ARG MIKO_IMAGE_TAG=dev
ENV MIKO_IMAGE_TAG=$MIKO_IMAGE_TAG
ENV PATH=/home/miko/.local/bin:$PATH
USER miko
WORKDIR /home/miko
RUN mkdir -p /home/miko/bots
CMD ["miko-computer-init"]
