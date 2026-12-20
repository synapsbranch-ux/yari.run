# syntax=docker/dockerfile:1
#
# yari agent sandbox image.
#
# One image carries every built-in harness (OpenCode, Claude Code, Codex, Gemini CLI, Grok Build,
# GitHub Copilot CLI, CodeBuddy Code, Qwen Code, Crush, Kilo Code) exactly as they ship, plus
# yari-term, the terminal server that runs the harness chosen for a session in a real PTY. Nothing
# is downloaded while this image builds: `make agent-image` stages the harnesses (npm ci from the
# committed lockfile, integrity checked) and the static yari-term binary into build/ first. The
# sandbox has no internet at run time either.
#
# Base: the official Node image (Debian bookworm with git, curl, python3, gcc and make), pinned by
# tag and digest. To bump: pick a tag at least a week old, update both, then re-run the checks in
# README.md. BASE_IMAGE can point at a registry mirror that serves the same digest.
ARG BASE_IMAGE=docker.io/library/node:24-bookworm@sha256:94e2ee3f505eff24c7ce2b866a6df9285f9652c42c9beefd1070ec3effc13e1f
FROM ${BASE_IMAGE}

USER root
COPY build/harnesses/node_modules /opt/harnesses/node_modules
COPY build/yari-term /usr/local/bin/yari-term
RUN set -eux; \
    for bin in opencode claude codex gemini grok copilot codebuddy qwen crush kilo; do ln -s /opt/harnesses/node_modules/.bin/$bin /usr/local/bin/$bin; done; \
    ln -s "$(find /opt/harnesses/node_modules/@openai -path '*x86_64-unknown-linux-musl*' -name rg -type f | head -n1)" /usr/local/bin/rg; \
    rg --version; for bin in opencode claude codex gemini grok copilot codebuddy qwen crush kilo; do $bin --version; done; \
    install -d -o node -g node -m 0755 /workspace /workspace/project /workspace/home

# Not secrets. HOME lives on the /workspace tmpfs because the root filesystem is read-only.
# The harness gets the session model key and yari token from yari-term at start, never from here.
ENV HOME=/workspace/home \
    DISABLE_AUTOUPDATER=1 \
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 \
    DISABLE_TELEMETRY=1 \
    OPENCODE_DISABLE_AUTOUPDATE=true \
    OPENCODE_DISABLE_LSP_DOWNLOAD=true \
    GROK_DISABLE_AUTOUPDATER=1 \
    COPILOT_AUTO_UPDATE=false \
    NO_UPDATE_NOTIFIER=1 \
    NPM_CONFIG_UPDATE_NOTIFIER=false

USER node
WORKDIR /workspace/project
EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/yari-term", "-addr", ":8000"]
