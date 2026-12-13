FROM debian:trixie-slim

LABEL org.opencontainers.image.source="https://github.com/irfnmzk/miko"
LABEL org.opencontainers.image.description="The computer miko bots work in"

RUN apt-get update \
 && apt-get install --yes --no-install-recommends \
    bash ca-certificates curl git less nano openssh-client procps sudo unzip xz-utils \
 && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --shell /bin/bash --uid 1000 miko \
 && echo "miko ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/miko \
 && chmod 0440 /etc/sudoers.d/miko

ENV PATH=/home/miko/.local/bin:$PATH
USER miko
WORKDIR /home/miko
RUN mkdir -p /home/miko/bots
