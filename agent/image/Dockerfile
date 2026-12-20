# syntax=docker/dockerfile:1
#
# yari agent sandbox image.
#
# One image carries every built-in harness (OpenCode, Claude Code, Codex, Gemini CLI, Grok Build,
# GitHub Copilot CLI, CodeBuddy Code, Qwen Code, Kilo Code, Mistral Vibe, OpenHands, Kimi Code,
# Crush) exactly as they ship, plus yari-term, the terminal server that runs the harness chosen for
# a session in a real PTY. Nothing is downloaded while this image builds: `make agent-image` stages
# the harnesses (npm ci from the committed lockfile and pip from the committed requirement files,
# every integrity hash checked) and the static yari-term binary into build/ first. The sandbox has
# no internet at run time either.
#
# Base: the official Node image (Debian bookworm with git, curl, python3, gcc and make), pinned by
# tag and digest. To bump: pick a tag at least a week old, update both, then re-run the checks in
# README.md. BASE_IMAGE can point at a registry mirror that serves the same digest.
#
# Python: Mistral Vibe needs Python 3.12 or newer and OpenHands needs exactly 3.12, while bookworm
# has 3.11. The interpreter comes from the official Python image of the same Debian release, also
# pinned by tag and digest, and is added as python3.12 next to the system python3.
ARG BASE_IMAGE=docker.io/library/node:24-bookworm@sha256:94e2ee3f505eff24c7ce2b866a6df9285f9652c42c9beefd1070ec3effc13e1f
ARG PYTHON_IMAGE=docker.io/library/python:3.12-slim-bookworm@sha256:632b142d1919e68b62ff253ce73cec78dc0ea7ae7809f096f50e36311ac3d0b2
FROM ${PYTHON_IMAGE} AS python
FROM ${BASE_IMAGE}

USER root
COPY --from=python /usr/local/bin/python3.12 /usr/local/bin/python3.12
COPY --from=python /usr/local/lib/python3.12 /usr/local/lib/python3.12
COPY --from=python /usr/local/lib/libpython3.12.so.1.0 /usr/local/lib/libpython3.12.so.1.0
COPY build/harnesses/node_modules /opt/harnesses/node_modules
COPY build/pyharnesses /opt/pyharnesses
COPY build/yari-term /usr/local/bin/yari-term
RUN set -eux; \
    ldconfig; python3.12 --version; \
    for bin in opencode claude codex gemini grok copilot codebuddy qwen crush kilo kimi; do ln -s /opt/harnesses/node_modules/.bin/$bin /usr/local/bin/$bin; done; \
    ln -s /opt/pyharnesses/vibe/bin/vibe /usr/local/bin/vibe; \
    ln -s /opt/pyharnesses/openhands/bin/openhands /usr/local/bin/openhands; \
    ln -s "$(find /opt/harnesses/node_modules/@openai -path '*x86_64-unknown-linux-musl*' -name rg -type f | head -n1)" /usr/local/bin/rg; \
    rg --version; \
    for bin in opencode claude codex gemini grok copilot codebuddy qwen crush kilo kimi vibe; do $bin --version; done; \
    LITELLM_LOCAL_MODEL_COST_MAP=True OPENHANDS_SUPPRESS_BANNER=1 HOME=/tmp openhands --version; \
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
    KIMI_CODE_NO_AUTO_UPDATE=1 \
    KIMI_DISABLE_TELEMETRY=1 \
    OPENHANDS_SUPPRESS_BANNER=1 \
    LITELLM_LOCAL_MODEL_COST_MAP=True \
    NO_UPDATE_NOTIFIER=1 \
    NPM_CONFIG_UPDATE_NOTIFIER=false

USER node
WORKDIR /workspace/project
EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/yari-term", "-addr", ":8000"]
