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
    build-essential python3 python3-venv python3-pip jq ripgrep wget zip \
    fd-find tree file rsync sqlite3 poppler-utils postgresql-client \
    bind9-dnsutils iputils-ping netcat-openbsd 7zip unrar-free tint2 pcmanfm \
 && ln -s /usr/bin/fdfind /usr/local/bin/fd \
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

ARG NODE_VERSION=26.15.0
RUN case "$TARGETARCH" in \
      arm64) arch=arm64; sum=9e5b85bcf94d014fa1790a3215f9d72974ad5832fa9f9b9459fa01d415fd30af ;; \
      *) arch=x64; sum=8cca2e7a67e8e7d21ba7929638b18c5ad1c77a3229c1105b687dd1522b7c3fc6 ;; \
    esac \
 && curl -fsSL -o /tmp/node.tar.xz "https://nodejs.org/dist/v$NODE_VERSION/node-v$NODE_VERSION-linux-$arch.tar.xz" \
 && echo "$sum  /tmp/node.tar.xz" | sha256sum --check - \
 && tar -xJf /tmp/node.tar.xz -C /usr/local --strip-components 1 --exclude CHANGELOG.md --exclude README.md --exclude LICENSE \
 && rm /tmp/node.tar.xz

ARG PNPM_VERSION=12.29.0
RUN npm install --global "pnpm@$PNPM_VERSION" && npm cache clean --force

ARG GH_VERSION=2.107.0
RUN case "$TARGETARCH" in \
      arm64) arch=arm64; sum=2aa49071b5cc4665ae6f3af7d513f874fa9a648daf0aa4107f0630444ffbca1f ;; \
      *) arch=amd64; sum=3ff57ee1d323cf8ccb836f8fa4e59b9490aec0ebf596478e90f2ddd796bbb270 ;; \
    esac \
 && curl -fsSL -o /tmp/gh.tar.gz "https://github.com/cli/cli/releases/download/v$GH_VERSION/gh_${GH_VERSION}_linux_$arch.tar.gz" \
 && echo "$sum  /tmp/gh.tar.gz" | sha256sum --check - \
 && tar -xzf /tmp/gh.tar.gz -C /usr/local --strip-components 1 "gh_${GH_VERSION}_linux_$arch/bin/gh" \
 && rm /tmp/gh.tar.gz

ARG UV_VERSION=0.13.16
RUN case "$TARGETARCH" in \
      arm64) arch=aarch64; sum=749fd234af76f25cbcce0d2d2e9be86e3c0d66fbfe41d8154f29f29b9face1fe ;; \
      *) arch=x86_64; sum=26978cb79bfc8ce241cbe9d991003bd83a261c4e585d54c8a02901ee4783f806 ;; \
    esac \
 && curl -fsSL -o /tmp/uv.tar.gz "https://github.com/astral-sh/uv/releases/download/$UV_VERSION/uv-$arch-unknown-linux-gnu.tar.gz" \
 && echo "$sum  /tmp/uv.tar.gz" | sha256sum --check - \
 && tar -xzf /tmp/uv.tar.gz -C /usr/local/bin --strip-components 1 \
 && rm /tmp/uv.tar.gz

ARG YQ_VERSION=4.55.1
RUN case "$TARGETARCH" in \
      arm64) arch=arm64; sum=69d0349df0e6b6bcedc7261d4672c09169505fbbbce277e4a20dcec8ee7580e9 ;; \
      *) arch=amd64; sum=6e92be74575f4a03255b0aff9f7fcba37071a26c955387d4f62ca21ed4e190e9 ;; \
    esac \
 && curl -fsSL -o /usr/local/bin/yq "https://github.com/mikefarah/yq/releases/download/v$YQ_VERSION/yq_linux_$arch" \
 && echo "$sum  /usr/local/bin/yq" | sha256sum --check - \
 && chmod 0755 /usr/local/bin/yq

COPY --from=agent --chmod=0755 /miko-computer-agent /usr/local/bin/miko-computer-agent
COPY --chmod=0755 internal/computer/image/miko-computer-init internal/computer/image/miko-desktop internal/computer/image/miko-screen internal/computer/image/browser internal/computer/image/miko-git-credential internal/computer/image/miko-open internal/computer/image/miko-unsaved /usr/local/bin/
COPY --chmod=0755 internal/computer/image/fbsetbg /usr/bin/fbsetbg
COPY --chmod=0644 internal/computer/image/fluxbox-init /etc/miko/fluxbox/init
COPY --chmod=0644 internal/computer/image/fluxbox-apps /etc/miko/fluxbox/apps
COPY --chmod=0644 internal/computer/image/fluxbox-menu /etc/miko/fluxbox/menu
COPY --chmod=0644 internal/computer/image/fluxbox-keys /etc/miko/fluxbox/keys
COPY --chmod=0644 internal/computer/image/fluxbox-overlay /etc/miko/fluxbox/overlay
COPY --chmod=0644 internal/computer/image/tint2rc /etc/miko/panel/tint2rc
COPY --chmod=0644 internal/computer/image/launcher-chromium.desktop /etc/miko/panel/chromium.desktop
COPY --chmod=0644 internal/computer/image/launcher-terminal.desktop /etc/miko/panel/terminal.desktop
COPY --chmod=0644 internal/computer/image/launcher-files.desktop /etc/miko/panel/files.desktop
COPY --chmod=0644 internal/computer/image/wallpaper.png /usr/share/miko/wallpaper.png
RUN chmod 0755 /etc/miko /etc/miko/fluxbox /etc/miko/panel /usr/share/miko \
 && git config --system credential.https://github.com.helper /usr/local/bin/miko-git-credential

ARG MIKO_IMAGE_TAG=dev
ENV MIKO_IMAGE_TAG=$MIKO_IMAGE_TAG
ENV PATH=/home/miko/.local/bin:$PATH
USER miko
WORKDIR /home/miko
RUN mkdir -p /home/miko/bots
CMD ["miko-computer-init"]
