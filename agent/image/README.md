# yari agent sandbox image

Every Agent Session runs in its own hardened container built from this image. The session's coding
agent (its harness) runs there **as it ships, in its own terminal UI**, inside a real PTY served by
`yari-term`. The person who started the session sees that terminal in the workbench and types into
it directly (D-024, D-030). yari.run has no agent loop, chat UI or model client of its own.

Build: `make agent-image` (add `AGENT_BASE_IMAGE=<mirror>@<same digest>` and
`AGENT_PYTHON_IMAGE=<mirror>@<same digest>` when Docker Hub is rate limited, and
`AGENT_STAGE_DOCKER_ARGS` when the step that installs the Python harnesses needs docker run options,
for a proxy for example).

## What is in the image

| | |
| --- | --- |
| Base | `docker.io/library/node:24-bookworm`, pinned by digest in `Dockerfile` (git, curl, python3, gcc, make) |
| User | `node` (uid 1000), never root |
| Harnesses | from `harnesses/package-lock.json` with `npm ci` (integrity checked): `opencode-ai` 1.19.6, `@anthropic-ai/claude-code` 2.1.346, `@openai/codex` 0.177.4, `@google/gemini-cli` 0.73.0, `@xai-official/grok` 1.0.112, `@github/copilot` 1.0.125, `@qwen-code/qwen-code` 0.29.10, `@tencent-ai/codebuddy-code` 2.191.0, `@kilocode/cli` 7.8.44, `@moonshot-ai/kimi-code` 2.10.0, `@charmland/crush` 1.0.0 |
| Python harnesses | from `pyharnesses/*.txt` with `pip install --require-hashes`, one virtual environment each under `/opt/pyharnesses`: `mistral-vibe` 3.2.3, `openhands` 1.16.0 |
| Python | `python3.12` from `docker.io/library/python:3.12-slim-bookworm`, pinned by digest, next to the system `python3` (3.11) |
| `rg` | ripgrep from Codex's vendored copy, used by several harnesses |
| Entrypoint | `/usr/local/bin/yari-term -addr :8000` |

Nothing is downloaded while the image builds, and the sandbox has no internet at run time.
Auto-update, telemetry and update notices are off through environment variables in the
`Dockerfile`. To bump a harness, change its version in `harnesses/package.json`, run
`npm install --package-lock-only` there, pick versions at least a week old, rebuild and run the
Docker tests below. `make agent-image` removes the platform packages a harness has already copied
its binary from, so the image holds each binary once.

### Python harnesses

Mistral Vibe needs Python 3.12 or newer and the OpenHands CLI needs exactly 3.12. The base image
stays on Debian bookworm, and the interpreter is copied from the official Python image of the same
Debian release. `make agent-image` creates one virtual environment per harness inside that Python
image, at the path it has in the agent image, and installs from the committed requirement files.
Every package is pinned with its hashes.

To bump Mistral Vibe, change `pyharnesses/vibe.in` (a version at least a week old) and run, with
the date a week back:

```sh
uv pip compile agent/image/pyharnesses/vibe.in --generate-hashes --python-version 3.12 \
  --python-platform x86_64-manylinux_2_36 --exclude-newer <date> --no-header --no-annotate \
  -o agent/image/pyharnesses/vibe.txt
```

OpenHands publishes a `uv.lock` with each CLI release, and its older dependencies do not all work
with what a fresh resolution picks today. So `openhands.txt` holds the versions of that lock. To
bump it, change `pyharnesses/openhands.in`, download `pyproject.toml` and `uv.lock` of the same
tag from `OpenHands/OpenHands-CLI` into an empty folder and run:

```sh
uv export --frozen --no-dev --no-emit-project --format requirements-txt -o constraints.txt
uv pip compile agent/image/pyharnesses/openhands.in --constraint constraints.txt --generate-hashes \
  --python-version 3.12 --python-platform x86_64-manylinux_2_36 --no-header --no-annotate \
  -o agent/image/pyharnesses/openhands.txt
```

Put the comment lines back at the top of the file after either command. `openhands` 1.16.0
(2026-05-08) is the latest release on PyPI, so its dependencies are from that date.

## yari-term

`cmd/yari-term` (package `internal/term`) is a small terminal server:

| Endpoint | |
| --- | --- |
| `GET /health` | no auth, for the worker to wait on |
| `POST /start` | once: argv, environment and working directory of the harness. The session secrets arrive here, in the request body, never as container environment |
| `GET /status`, `POST /wait`, `POST /stop` | state, long-poll for exit, stop (SIGTERM, then SIGKILL) |
| `GET /attach` | websocket. Binary frames carry terminal bytes both ways; text frames carry `{"type":"resize","cols":..,"rows":..}` and `{"type":"exit","code":..}`. A new client gets the last 512 KB of output first |

Every endpoint but `/health` needs `Authorization: Bearer <sandbox key>`. The sandbox key
(`ysk_...`) is derived per session from `YARI_TERMINAL_SECRET` with HMAC, given to the container
as `YARI_SANDBOX_KEY`, read and unset by yari-term at start, and never passed to the harness.

The browser never talks to the sandbox. `OpenTerminal` returns a single-use ticket valid for 60
seconds, only to the person who started the session, with `agent.run`, while it is running. The
API checks the ticket and the origin, dials the sandbox with the sandbox key and relays bytes. Each
open and attach is audited.

## How each harness is wired

`internal/agent/harness` writes each harness's own configuration into `HOME`
(`/workspace/home`), with secrets referenced from the environment so no file contains them:

| Harness | Model gateway | yari tools (MCP) | Rules file |
| --- | --- | --- | --- |
| OpenCode (default) | `yari` provider, OpenAI compatible, `{env:YARI_LLM_KEY}` | remote MCP with a bearer header | `~/.config/opencode/AGENTS.md` |
| Claude Code | `ANTHROPIC_BASE_URL` and `ANTHROPIC_AUTH_TOKEN`; onboarding and folder trust answered in `~/.claude.json` | `--mcp-config` file using `${YARI_MCP_TOKEN}` | `~/.claude/CLAUDE.md` |
| Codex | `yari` model provider (Responses API), `env_key = "YARI_LLM_KEY"` | `bearer_token_env_var` | `~/.codex/AGENTS.md` |
| Gemini CLI | `GOOGLE_GEMINI_BASE_URL` and `GEMINI_API_KEY` | `httpUrl` with `$YARI_MCP_TOKEN` | `~/.gemini/GEMINI.md` |
| Grok Build | custom model in `~/.grok/config.toml` with `env_key = "YARI_LLM_KEY"` (chat completions) | `[mcp_servers.yari]` with `${YARI_MCP_TOKEN}` | `~/.grok/AGENTS.md` |
| GitHub Copilot CLI | offline mode with a custom provider: `COPILOT_OFFLINE`, `COPILOT_PROVIDER_BASE_URL`, `COPILOT_PROVIDER_API_KEY`; no GitHub sign-in | `~/.copilot/mcp-config.json` with `${YARI_MCP_TOKEN}` | `~/.copilot/copilot-instructions.md` |
| Qwen Code | `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `OPENAI_MODEL` | `httpUrl` with `$YARI_MCP_TOKEN` | `~/.qwen/QWEN.md` |
| CodeBuddy Code | `CODEBUDDY_BASE_URL`, `CODEBUDDY_API_KEY`, `CODEBUDDY_MODEL` | `--mcp-config` file using `${YARI_MCP_TOKEN}` | `~/.codebuddy/CODEBUDDY.md` |
| Kilo Code | same configuration as OpenCode, in `~/.config/kilo/kilo.json` | same as OpenCode | `~/.config/kilo/AGENTS.md` |
| Mistral Vibe | `yari` provider in `~/.vibe/config.toml` with `api_key_env_var = "YARI_LLM_KEY"`; Mistral's model list, updates and telemetry off | `[[mcp_servers]]` with `api_key_env = "YARI_MCP_TOKEN"` | `~/.vibe/AGENTS.md` |
| OpenHands | `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` with `--override-with-envs`; no settings file, no OpenHands account | `~/.openhands/mcp.json` with `${YARI_MCP_TOKEN}` | `~/.openhands/skills/yari.md` |
| Kimi Code | `yari` provider in `~/.kimi-code/config.toml` with `api_key_env = "YARI_LLM_KEY"`; telemetry and folder trust question off | `~/.kimi-code/mcp.json` with `bearerTokenEnvVar` | `~/.kimi-code/AGENTS.md` |
| Crush | `yari` provider (chat completions) with `$YARI_LLM_KEY`, the only provider | `mcp.yari` with `$YARI_MCP_TOKEN` | `~/.yari/AGENTS.md` through `global_context_paths` |

Codex runs with `sandbox_mode = "danger-full-access"` and `approval_policy = "on-request"`: its own
bubblewrap sandbox cannot start in an unprivileged container, and the container is the isolation
boundary. It still asks before acting.

Crush and Kimi Code have no flag for a first instruction in their interactive mode, so the start
form does not offer one for them.

A harness is built in only if it can run without its vendor's account, send its model requests to
the gateway with a key taken from the environment, and use MCP for the yari tools. Checked on
2026-12-20 and left out for now:

| Agent | Why it is not built in |
| --- | --- |
| Cline CLI | reads the provider key only from its settings file; session keys stay out of files |
| Aider, Pi | no MCP client, so no yari tools |
| Cursor CLI, Amp, Factory Droid, Auggie, Qoder | work only against their vendor's service with its sign-in |
| Goose | released as binaries on GitHub only; not reachable from the build environment |
| Neovate, iFlow, Continue CLI, Forge | no release in the last five months, or crashed when started offline |

Any of them can still be added by an organization as its own harness when its image handles the
points above.

## Organization harnesses

An organization admin (`agent.manage`) can add any other harness in Settings: a name, an image, a
command and the model API it speaks (OpenAI compatible, Anthropic or Gemini). The image needs a
non-root user and `/bin/sh`; the Docker manager pulls it on first use. The worker copies yari-term
into `/tmp/yari/yari-term` and the container waits for it, so the image needs nothing from yari.
The harness gets the protocol's standard variables (`OPENAI_BASE_URL` and `OPENAI_API_KEY`,
`ANTHROPIC_BASE_URL` and `ANTHROPIC_AUTH_TOKEN`, or `GOOGLE_GEMINI_BASE_URL` and `GEMINI_API_KEY`)
plus `YARI_MODEL`, `YARI_MCP_URL`, `YARI_MCP_TOKEN`, `YARI_PROMPT` and `YARI_RULES_FILE`.

## Checks

- `go test ./internal/term ./internal/termauth ./internal/agent/harness`
- `YARI_TEST_DOCKER=1 YARI_SANDBOX_RUNTIME= go test ./internal/jobs -run 'InARealSandbox|EveryBuiltInHarness'`
  starts OpenCode in a real hardened sandbox, attaches through the API relay and reads its TUI,
  runs an organization harness from a plain base image (`YARI_TEST_BASE_IMAGE`), and then starts
  every built-in harness the way a session does and checks that it sends its model requests to the
  gateway address with the session key and connects to the yari tools with the session token.
- Real model answers need the gateway and a provider key (prerequisite P5).
