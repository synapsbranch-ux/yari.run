# Decisions

Judgment calls made while building yari.run. Newest at the bottom. Each entry: date, decision, reason, who can overturn it.

## D-001 (2026-12-13): source docs copied into `docs/` under the names the brief uses

`project-instructions.md`, `scaffold-spec.md` (from `yari-scaffold-prompt.md`), `design-prompt.md` (from `yari-design-prompt.md`), `product-plan.md` (from `yari.run Product & Build Plan.md`), plus `project-context.md` (from `yari.run Claude Project Context.md`, context only). The 21 screenshots from `ship.zip` are `docs/references/ref-01.png` to `ref-21.png`, in file date order: `ref-01` to `ref-05` are the Railway references and `ref-06` to `ref-21` the Devopness references described in design-prompt section 2b.

## D-002 (2026-12-13): M1 closes gaps in the existing scaffold instead of rebuilding it

Pull request #1 already delivered scaffold phases 1 to 9 and the README; `go build`, `go vet` and `go test` pass. Rebuilding would waste weeks. M1 adds what is missing (CI workflow, forbidden-content check, security scans), applies the brief's overrides (fake-data mode out of app code) and re-checks pinned versions.

## D-003 (2026-12-13): branch naming

The brief asks for one branch per milestone (`m0/plan`, `m1/foundation`, ...). This work environment only allows pushing to `claude/project-thread-76flzs`. Each milestone is developed on that branch, its pull request is titled with the milestone name (for example `m0/plan: plan and prerequisites`), and after a merge the branch restarts from `main` for the next milestone. One pull request per milestone still holds. Sami can overturn this by allowing pushes to `mN/...` branches.

## D-004 (2026-12-13): source conflicts resolved by authority order

- Product plan says the MVP agent is only an "explain this failure" button; project instructions and the brief put the full agent (Ops and Code mode) in scope. The brief wins: full agent in M4.
- Product plan lists "import of existing projects" in the MVP; project instructions list it as an open question. Not in M0 to M7 unless Sami asks; out of scope means absent from the UI.
- Product plan's "canvas prototype in Next.js + React Flow" is superseded by the decided stack (Svelte 5, `@xyflow/svelte`).

## D-005 (2026-12-13): Go toolchain

`go.mod` pins Go 1.27.3 through its `toolchain` line; machines with an older Go download it automatically. Kept.

## D-006 (2026-12-13): recommendations pending Sami's choice (not final)

- P10 key management: recommend **AWS KMS** (one managed key, no extra service to operate and back up) over self-hosted OpenBao, provided Sami accepts an AWS account and its small monthly key cost.
- P8 email: recommend **Resend** (simple API, already in the Provider Catalog).
- P7 sandbox host: recommend a **Hetzner** dedicated or cloud server that supports gVisor, for cost.

## D-007 (2026-12-13): production domain is yari.run

Sami already owns yari.run. Production runs on `yari.run`, previews on `*.preview.yari.run`, staging on `staging.yari.run`. DNS access is still to be shared before M4 previews and M6.

## D-008 (2026-12-13): keep building while prerequisites arrive

Sami cannot provide every prerequisite now. M1 needs none and goes ahead. Tasks that need a missing item stay blocked and are listed in `PROGRESS.md`; none is replaced by a simulation.

## D-009 (2026-12-13): the HTML `placeholder` attribute is allowed

The brief forbids the word "placeholder" in shipped code. It targets stand-in content, not the standard HTML input attribute or Tailwind's `placeholder:` variant, which have no other name. `scripts/check-forbidden.sh` strips those two forms and fails on any other use.

## D-010 (2026-12-13): `design/` is reference material, outside the em dash check

`design/prototype` is the clickable prototype from an earlier session (48 artboards, generated HTML). It is a visual reference, never shipped, and contains em dashes in generated markup. It is excluded from the em dash check; every other tracked file, docs included, is checked.

## D-011 (2026-12-13): `AccessService.ListPrincipals` added in M1

Removing the fake data left the Members page with nothing to show, because the API could not list members. A small read-only call lists the Principals of an Organization (needs `organization.read`); emails are returned only to callers who also hold `member.manage`. Invitations remain M3.

## D-012 (2026-12-13): desktop tray counts come from the web UI

Rust never calls the API (scaffold rule). The web UI polls approvals and agent sessions every 30 seconds and calls the `set_tray_counts` command, which has its own `allow-set-tray-counts` permission. Until the first report the tray shows labels without numbers. New approvals raise a native notification from the web layer.

## D-013 (2026-12-13): development identity until sign-in exists

Until Zitadel sign-in lands (M3), development builds send `PUBLIC_DEV_SUBJECT` as `X-Yari-Dev-Subject`. Production builds compile it to an empty string and the API ignores the header outside `YARI_ENV=dev`.

## D-014 (2026-12-13): gitleaks allowlist for redaction tests

Two tests feed the fake AWS-style key `AKIAABCDEFGHIJKLMNOP` through the sandbox env filter and the step log to prove secrets never come out. `.gitleaks.toml` allows that exact string in `_test.go` files only.

## D-015 (2026-12-13): local verification environment

Docker Hub rate-limited this work environment, so local database tests ran against PostgreSQL 16 instead of the pinned 18.6 image. CI runs the pinned `postgres:18.6`. `vuln.go.dev` is not reachable from this environment, so `govulncheck` runs only in CI.

## D-016 (2026-12-13): version refresh in M1 (minor and patch only)

Checked every direct dependency against npm and the Go module proxy on 2026-12-13 and moved to the newest minor or patch release (Svelte, SvelteKit, Vite, TanStack Query, bits-ui, Connect-ES, pgx, River, go-oidc, MCP Go SDK, Docker SDK, goose and others). Two rules held:

- **pnpm's minimum release age policy is never bypassed.** Svelte 5.61.0 was published hours earlier and is refused by that policy, so 5.60.2 is used.
- **Major upgrades wait for the milestone that tests them:** `@xyflow/svelte` 2.x moves with the canvas work in M5, Capacitor 9 with the mobile work in M5. `google.golang.org/protobuf` stays on the snapshot `buf` needs; the only newer release is a release candidate.

## D-017 (2026-12-13): push directly to `main`

Sami asked to stop waiting on pull request merges and push directly to `main`. This replaces D-003 and the brief's one pull request per milestone. Each milestone still gets dated entries in `PROGRESS.md`, Conventional Commits, and CI must stay green on `main`; a red run is fixed before new work lands.

## D-018 (2026-12-13): Go 1.27.5

The first CI run of `govulncheck` found five reachable standard library vulnerabilities in Go 1.27.3 (GO-2026-7052, 7051, 7049, 7038, 6859), all fixed in 1.27.5. `go.mod` and CI move to Go 1.27.5 (supersedes the version in D-005).

## D-019 (2026-12-13): how the worker gets a Connection through the broker

- **Leases never carry a token.** `provider.Lease` exposes an `http.RoundTripper` instead of `Token()`. The transport sends each provider request to the broker, which adds the credential (threat model section 3).
- **Which Connection a lease uses:** the broker resolves it, not the caller. A workspace has at most one Connection per provider and the organization at most one organization-wide Connection per provider; the workspace one wins. The caller only names the provider and the Plan (apply) or the workspace and principal (read operations).
- **Lease secrets travel in a header,** not in the URL as the first draft of the threat model said, so proxies and access logs never record them. Only their SHA-256 is stored.
- **Leases are bound to the calling service** (from its broker token), capped at 15 minutes, and an apply lease stops working as soon as its Plan leaves `applying`.

## D-020 (2026-12-13): the worker stops applying plans to in-memory providers

The scaffold worker applied every plan to an in-memory provider, which would show users a deploy that never happened. The worker now uses the real adapter registry and broker leases, and refuses to start without `YARI_BROKER_URL` and `YARI_BROKER_WORKER_TOKEN`. The in-memory provider stays for tests only. Until the adapters exist, an apply to Railway, Vercel or Supabase fails with an explicit error; that is the honest state while P1 to P3 are missing.

## D-021 (2026-12-13): providers without an adapter

Only providers with a working adapter can be connected or picked on the canvas: Railway, Vercel and Supabase. The Connections screen still lists the rest of the Provider Catalog as read-only reference (which kinds each provider can run, with its documentation link), with no button and no "coming soon" label. The forbidden-content check fails on "coming soon" in shipped code.

## D-022 (2026-12-13): OpenBao Transit protects Connection secrets

Sami chose self-hosted OpenBao over AWS KMS. The broker keeps using the OpenBao Transit wrapper in `internal/broker/keys`; no AWS account or long-lived AWS key is needed. Production (M6) runs a sealed, persistent OpenBao next to the broker on the private network, with a broker token limited to `datakey/plaintext`, `decrypt` and `rewrap` on one key. This supersedes the KMS recommendation in D-006 and settles P10.

## D-023 (2026-12-13): OpenCode is the agent harness, shown to users

Sami chose OpenCode over OpenHands as the agent harness, and the product says so: users see that the agent runs on OpenCode. This replaces the OpenHands choice in `project-instructions.md` (principle 6 and the stack table, where OpenCode was the fallback). Everything around the harness stays: one hardened sandbox per Agent Session, the budgeted LiteLLM virtual key, yari tools over MCP, the tamper-evident step log, the deny list, Plans and approvals, and no long-lived credential in a sandbox. The OpenCode server runs inside the sandbox and the Go worker drives it behind the existing `agent.Runtime` interface; the OpenHands runtime is removed when the OpenCode one lands in M4.

## D-024 (2026-12-13): the agent UI is OpenCode's own terminal UI

Sami does not want a custom agent UI. The console embeds OpenCode's own terminal UI as is: a terminal (xterm.js) in the workbench panel, attached through a websocket to the `opencode` TUI running in the session's sandbox. yari.run adds no chat, step list or agent controls of its own on top; Plans the agent proposes still go through the normal plan review and approvals, which are yari.run screens. The websocket is authenticated per session, only reaches that session's sandbox PTY, and is closed when the session stops. This needs the sandbox host prerequisite and lands with the OpenCode runtime in M4, which also removes the current custom `AgentPanel`.

## D-025 (2026-12-13): the console is a workbench, graphite with one orange accent

Sami picked concept A (VS Code style workbench) out of three mockups. The organization area becomes one workbench: title bar with a centered Go to (Ctrl or Cmd P), activity bar, a resizable explorer tree (workspaces, projects, environments), editor tabs for open pages and canvases, a resizable bottom panel (OpenCode sessions, approvals, activity) and a status bar. Below 1024 px the explorer moves into a drawer; below 768 px a bottom bar replaces the activity bar and the panel and status bar hide. Colors are neutral graphite with a single orange accent: no purple and no decorative gradients (Sami's rule). Mockups are in project files under `design/ui-concepts/`.

## D-026 (2026-12-13): live notifications are a Connect stream over the audit log

In-app notifications (M3-08) use a Connect server stream, `NotificationService.WatchNotifications`, not a separate WebSocket or push service, so they stay on the one public API with the same authentication. The stream reads the audit log, which every plan and session change already writes in the same transaction, so nothing is announced that did not commit. The server decides per event who hears it: approval requests go to principals who can approve that plan (never its author), decisions and apply results go to the plan's author or the person who started the agent session that wrote it, and ended sessions go to the person who started them. A short look-back below the cursor catches events whose transaction committed after a newer one; a resumed stream can repeat a recent id, which clients drop. Email copies wait for the email provider (P8).

Approving a plan now also starts its apply, in the same transaction: a plan only waits for approval after its author asked to apply it, so asking the author to apply a second time added a step without adding a check. The audit log records `plan.approve` then `plan.apply` with `after_approval`.

## D-027 (2026-12-13): no GitHub Actions, the quality gate runs locally

Sami asked not to use GitHub Actions. `.github/workflows/ci.yml` is removed and no workflow, Actions secret or Actions runner is used. Every check it ran moves unchanged into `scripts/check.sh` (`make check`): forbidden content, gitleaks over the full history, migrations, `go vet`, `go test -race` against real PostgreSQL and OpenBao, `buf lint`, generated code up to date, govulncheck, web lint, type check, unit tests, build and `pnpm audit`, mobile type check and desktop `cargo check`. `make hooks` installs a pre-push hook that runs it, and every push to `main` from an agent session runs it first. A step can only be left out by naming it in `YARI_CHECK_SKIP`, and the script prints every skipped step. This replaces M1-03 and M1-08 as written and changes M2-34 (contract tests run with `make contract`, not a nightly workflow) and M6-06 (deploys to staging and production use the hosting platform's own deploy from `main` or a `make` target, decided in M6).

## D-028 (2026-12-13): a progress demo before the keynote

Sami asked for a demo video now, before the live app exists. `demo/progress/` records one on the real local stack from an empty database (Playwright, 1536x864 scaled to 1080p with ffmpeg), with captions and a cursor drawn by an overlay script, and the rendered MP4 is committed under `demo/out/`. It shows only what works today: creating the organization and project, the workbench, sketching services, plan review, the Connections dialog, a CI account's request reaching an approver live, roles and the audit log. It never applies a plan, because no provider adapter can run until the test accounts exist, and it says so on its closing card. Remotion or Motion Canvas (M7-01) is still decided for the keynote.

## D-029 (2026-12-20): calmer workbench, themes, green on neutral dark

Sami keeps the workbench (D-025) but found it crowded and did not like orange on black. The default theme is now a neutral dark with a green accent, and themes are a registry (`apps/client/src/lib/themes.ts` plus one CSS block per theme in `app.css`): Dark (default), Midnight and Light, picked from the Manage menu or the command palette, stored per browser. The workbench shows less by default: no Open editors pane or view title row, sentence case pane headers, 28 px tree rows and a 14 px base size, a status bar that only shows plans to review and running sessions when there are some, the canvas header row replaced by floating controls (an environment switch, Add service, OpenCode, Deploy), and the list of providers without an adapter folded away on Connections.

## D-030 (2026-12-20): a real terminal per session, and a choice of harness

Sami asked for the sandbox to be the real terminal-based one and for people to bring their favorite harness, not only OpenCode. This extends D-023 and D-024:

- **Terminal**: each sandbox runs `yari-term` (`cmd/yari-term`), a small Go server that starts the harness once in a PTY and serves it over a websocket. The browser never reaches a sandbox: `OpenTerminal` gives the person who started the session (with `agent.run`, while it runs) a single-use ticket valid for 60 seconds, and the API relays the websocket to the sandbox with a per-session sandbox key. Opens and attaches are audited. Keys and tickets derive from `YARI_TERMINAL_SECRET` with HMAC (`internal/termauth`); the sandbox key is the only secret in the container environment, and yari-term removes it from the harness environment.
- **Harnesses**: OpenCode stays the default; Claude Code, Codex and Gemini CLI are built in, installed in the agent image from a committed npm lockfile. `internal/agent/harness` writes each one's own configuration (gateway, yari MCP server, rules) with secrets referenced from the environment, so no file holds them. Codex runs with its own sandbox off (`danger-full-access`) because bubblewrap cannot start in an unprivileged container; the container is the boundary, and Codex still asks before acting.
- **Organization harnesses**: admins with `agent.manage` add any image with a non-root user and `/bin/sh`, a command and the model API it speaks (OpenAI compatible, Anthropic or Gemini). The worker copies yari-term into the container, so the image needs nothing from yari. Same sandbox, gateway, MCP, deny list and approvals as built-ins.
- **Removed**: the OpenHands runtime, the scripted `fake` agent runtime, follow-up messages and iteration limits (the person types into the harness directly), `YARI_AGENT_RUNTIME` and `make demo`. The step log keeps the session lifecycle, proposed plans and guardrail refusals; the agent's work reaches the outside world only through yari tools and the API, which are audited.
- **First instruction** is optional and given to the harness the way it accepts one (an argument or flag; `YARI_PROMPT` for organization harnesses).
- **Logos**: every provider and harness shows its official logo from its owner or a CC0 mirror of it (`apps/client/src/lib/brand/README.md`), never a generated monogram. Five provider logos (Aiven, Confluent, Tigris, Northflank, CloudAMQP) cannot be fetched from this environment and show their name only until the official files are added.


## D-031 (2026-12-20): Training, a simulated game mode inside the console

Sami asked for a game mode to practise DevOps work: deploy, manage and safeguard, with many scenarios including crashes, and a guide character in the spirit of Balatro's joker. Training lives in the workbench (`/o/<org>/training`, Gamepad icon in the activity bar and Organization view). It reuses the real canvas (`Board`), the Plan view (`PlanChanges`), the risk, cost and status components and the provider logos, so practice looks and feels like the product. The guide is Rolly, an original on-call rubber duck drawn in SVG.

Every service, metric, log line and incident in Training is generated by a client-side simulation (`apps/client/src/lib/training/`). This is not fake data in the sense of the kickoff brief: it never stands in for a real API response, it is never mixed with real records, and every Training screen carries a "Training" or "Simulated" label. Nothing in Training calls the API, the broker or a provider; progress is kept in the browser's local storage. The simulation models load per replica, CDN offload, memory leaks and OOM restarts, disks filling, Postgres connection limits and poolers, bad builds and rollbacks, leaked credentials and rotation, region outages and standbys, Plans, protected environments and Plans proposed by agents or CI. Each scenario has an error budget; the score is points times a multiplier earned by good habits (approvals, backups, reading the logs, rolling back, rotating fast). Every scenario has a test that a sound strategy wins it and doing nothing loses it.

## D-032 (2026-12-20): ten built-in harnesses, and the rule for adding one

Sami asked for more harnesses: commercial ones such as Grok, Chinese ones, and the other open source ones. Added: Grok Build (xAI), GitHub Copilot CLI, Qwen Code (Alibaba), CodeBuddy Code (Tencent), Kilo Code and Crush, next to OpenCode, Claude Code, Codex and Gemini CLI.

A harness is built in only if it passes three checks, because the sandbox has no internet and no long-lived credential: it runs without its vendor's account, it sends model requests to the yari gateway with a key read from the environment, and it speaks MCP so it gets the yari tools. `TestEveryBuiltInHarnessReachesTheGatewayAndTools` proves all three for every built-in harness in a real sandbox. Copilot CLI passes through its offline mode with a custom provider. The agents that fail a check today (Cline, Aider, Pi, Cursor CLI, Amp, Droid, Kimi Code, Mistral Vibe, Goose and others) are listed with the reason in `agent/image/README.md`; an organization can still add them as its own harness.

`agent_sessions.runtime` now accepts any harness id (migration 00010), so a new built-in harness is a code change only. Crush cannot take a first instruction at start, so `Harness.accepts_prompt` tells the client to hide that field.

Finding for M4-01: a container on the internal sandbox network can still reach services the Docker host binds on the bridge address. The test uses this on purpose. The production sandbox host must firewall the bridge address so only the gateway and the MCP server are reachable.

## D-033 (2026-12-20): Mistral Vibe, OpenHands and Kimi Code built in; Python 3.12 added to the agent image

Sami asked for the three harnesses D-032 had left out for needing a newer Python. All three pass the D-032 rule (no vendor account, gateway key read from the environment, MCP), so they are built in: thirteen in all.

The base image does not move. D-032 said these needed a newer base image, and that was wrong on two points. Kimi Code is now a Node package (`@moonshot-ai/kimi-code`; the Python `kimi-cli` is archived), so it installs like the others. And the OpenHands CLI needs exactly Python 3.12, which Debian trixie (3.13) would not give either. So the image stays on `node:24-bookworm` and gets `python3.12` copied from the official `python:3.12-slim-bookworm` image, pinned by digest, next to the system `python3`.

Mistral Vibe and the OpenHands CLI are installed by `make agent-image` into one virtual environment each from committed requirement files with every hash checked (`agent/image/pyharnesses`). `openhands` 1.16.0 (2026-05-08) is the latest release on PyPI and does not start with dependencies resolved today, so its requirement file holds the versions of the `uv.lock` OpenHands published with that release. Its dependencies are therefore seven months old; this is accepted because the sandbox has no internet and no long-lived credential, and it is revisited when OpenHands publishes a new release.

Kimi Code, like Crush, cannot take a first instruction at start. The sandbox test's stand-in for the tools now answers as an MCP server with no tools, because OpenHands stops when its tools fail.
