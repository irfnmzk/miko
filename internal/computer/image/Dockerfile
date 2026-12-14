FROM debian:trixie-slim

LABEL org.opencontainers.image.description="The computer miko bots work in"

RUN apt-get update \
 && apt-get install --yes --no-install-recommends \
    bash ca-certificates curl git less nano openssh-client procps sudo unzip xz-utils \
    tigervnc-standalone-server fluxbox x11-xserver-utils xterm chromium websockify xdotool scrot \
    fonts-liberation fonts-noto-core fonts-noto-color-emoji dbus-x11 xdg-utils \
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

COPY --chmod=0755 miko-computer-init miko-desktop miko-screen browser /usr/local/bin/
COPY --chmod=0755 fbsetbg /usr/bin/fbsetbg
COPY --chmod=0644 fluxbox-init /etc/miko/fluxbox/init
COPY --chmod=0644 fluxbox-apps /etc/miko/fluxbox/apps
COPY --chmod=0644 fluxbox-menu /etc/miko/fluxbox/menu
COPY --chmod=0644 fluxbox-keys /etc/miko/fluxbox/keys
COPY --chmod=0644 fluxbox-overlay /etc/miko/fluxbox/overlay
RUN chmod 0755 /etc/miko /etc/miko/fluxbox

ENV PATH=/home/miko/.local/bin:$PATH
USER miko
WORKDIR /home/miko
RUN mkdir -p /home/miko/bots
CMD ["miko-computer-init"]
