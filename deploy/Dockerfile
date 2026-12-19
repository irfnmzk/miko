FROM debian:trixie-slim AS kiro
ARG KIRO_CLI_VERSION=3.13.0
RUN apt-get update \
    && apt-get install -y --no-install-recommends bash ca-certificates curl unzip \
    && rm -rf /var/lib/apt/lists/*
RUN curl -fsSL https://cli.kiro.dev/install -o /tmp/install-kiro.sh \
    && Q_INSTALL_GLOBAL=1 bash /tmp/install-kiro.sh --version "$KIRO_CLI_VERSION" --force --no-modify-path \
    && /usr/local/bin/kiro-cli --version

FROM debian:trixie-slim
ARG TARGETARCH
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 1000 --home-dir /data --create-home --shell /usr/sbin/nologin miko
COPY --from=kiro /usr/local/bin/kiro-cli /usr/local/bin/kiro-cli
COPY --chmod=0755 miko-linux-${TARGETARCH}/miko /usr/local/bin/miko
USER miko
WORKDIR /data
ENV MIKO_LISTEN=0.0.0.0:7420
VOLUME /data
EXPOSE 7420
ENTRYPOINT ["miko"]
