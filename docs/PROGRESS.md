# Progress

## Open questions for Sami (blocking)

Asked 2026-12-13. See `PREREQUISITES.md` for details and how to provide secrets safely.

1. Provide P1 to P4 (Railway, Vercel, Supabase test accounts, GitHub test org): they block the rest of M2. P10 is settled: self-hosted OpenBao (D-022).
2. Set budgets B1, B2, B3, B5 (Railway plan, monthly model spend cap, sandbox VM, Apple fee).
3. P5, P7, P8, P9 are needed later (M3 to M5) and can come after the M2 items.

M1 does not depend on any of these and proceeds now.

## Log

### 2026-12-13
- M0 started. Read the source docs, the existing repository (scaffold PR #1, prototype) and the earlier planning thread (it only asked questions, no plan to merge).
- Baseline: `go build ./...`, `go vet ./...`, `go test ./...` pass. No CI workflow exists. 37 forbidden markers in non-test code (mostly adapter stubs).
- Wrote `PLAN.md`, `PREREQUISITES.md`, `DECISIONS.md`, this file. Copied source docs and references into `docs/`.
- All prerequisites missing; asked Sami.
- Sami owns yari.run (D-007) and will send the other prerequisites over time (D-008). M1 starts.

### 2026-12-13 (M1)
- Fresh-clone audit: `go build`, `go vet`, `go test` (with database tests on PostgreSQL), `buf lint`, `make gen` without diff, client lint, type check and build, mobile type check, desktop `cargo check`: all pass.
- Client fake-data mode removed. The client reads only the real API; fixtures are a test-only dependency.
- New real flows: create organization, create project (with workspace, protected production and staging), member list, staged service deletes.
- Desktop tray counts come from the API; fake counters removed.
- `scripts/check-forbidden.sh` added and proven against seeded violations; gitleaks clean on full history; `pnpm audit --prod` clean.
- CI workflow written: forbidden content, secret scan, Go with PostgreSQL 18.6, web, mobile, desktop.
- Screens checked by screenshot: create organization, new project dialog, empty canvas with hint, command palette, members, audit log with readable names, usage empty state.

### 2026-12-13 (M2, unblocked parts)
- Pushing directly to `main` from now on (D-017). Go 1.27.5 after govulncheck findings (D-018); CI green on `main`.
- Broker threat model written (`docs/threat-model-broker.md`).
- `internal/broker/keys`: envelope encryption, one AES-256-GCM data key per Connection wrapped by OpenBao Transit; tested against a real OpenBao 2.7.3 locally and in CI.
- Migration 00006: `yari_broker` role, column privileges (the app role can no longer read ciphertext or wrapped keys), `credential_leases` table.
- `internal/broker/store`: create and rotate Connections, issue, redeem and revoke operation-scoped leases, audit rows for each step. Integration tests prove the app role is denied, a moved ciphertext fails to open, leases die with their plan, expire, and are bound to the calling service.
- `provider.Lease` no longer exposes a token: adapters get an `http.RoundTripper` that goes through the broker (D-019).
- `cmd/broker` and `internal/broker/server`: Connections, leases and the forward endpoint over HTTP, one token per calling service. End to end tests against real Postgres, real OpenBao and a TLS provider stand-in: the provider receives the credential, the worker never does, echoed tokens are redacted, redirects are not followed, other hosts are refused, nothing secret is logged.
- The worker now applies plans through the real adapters and broker leases (D-020). The in-memory provider is test-only and a test fails if any service binary links it. Until the Railway, Vercel and Supabase adapters land (blocked on P1 to P3), applies to those providers fail with a clear error instead of pretending to deploy.
- Connections API (`ConnectionService`) and Connections screen: connect Railway, Vercel or Supabase for the organization or one workspace, replace a token, remove a Connection. The token goes from the browser to the API to the broker and is never returned. Checked in a browser against a real API, broker, Postgres and OpenBao: no console errors, the token never appears in the page or any log, every step is in the audit log.
- `scripts/check-forbidden.sh` now also fails on "coming soon". It found two: the old Connections page (a disabled Connect button with a "Coming soon" tooltip) and the canvas palette. Providers without an adapter are now absent from the palette and cannot be connected (D-021).
- `broker rewrap` moves every wrapped data key to the newest Transit key version after a rotation, without decrypting anything (migration 00007 adds the lookup it needs). Tested across a real key rotation. The broker threat model checklist is complete.
- The worker still offers the scripted `fake` agent runtime; M4 replaces it.
- Console redesign (D-025): Sami picked the VS Code style workbench out of three mockups. The organization area is now one workbench: title bar with Go to (Ctrl or Cmd P) and command palette (Ctrl or Cmd Shift P), an activity bar that switches side bar views (Explorer, Connections, Approvals, Organization), collapsible panes, resizable sashes that snap closed, draggable and restored editor tabs, a resizable bottom panel (OpenCode sessions, approvals, activity) and a status bar. The canvas opens inside the workbench. Tablet uses a drawer, phone a bottom bar. Palette is graphite with one orange accent (no purple, no decorative gradients). Provider logos come from Simple Icons. Fixed drafts getting an invalid position on an empty canvas.
- D-024: the agent UI will be OpenCode's own terminal UI embedded as is (M4).
- M3-10: audit log filters (action area, actor type, actor, date range) in `ListAuditEvents`, with paging, and CSV export from the Audit log page (formula cells defused). Checked in the browser: the CSV rows match the filtered table.
- M3-11: API tokens page. `ListApiTokens` (own tokens, or all with member.manage), `CreateServiceAccount` for CI principals scoped by an ordinary grant, and `last_used_at` recorded at most once a minute (migration 00008). Checked end to end: a CI account with a project role gets a token, the CLI `whoami` works with it, and after revoking it the CLI gets unauthenticated.
- M3-07: Members & Teams grants and removes roles at every level (organization, workspace, project, environment), and shows an environment access matrix per project with the effective role and where it comes from. The server now refuses removing a role above your own and removing the last organization owner. Checked in the browser: a cell grant shows "set here", removing it falls back to the inherited role.

### 2026-12-13 (no hosted CI)
- GitHub Actions removed at Sami's request (D-027). `make check` runs every former CI step locally, `make hooks` runs it before each push.
- M3-08: live in-app notifications (D-026). A bell in the status bar, toasts and a notification center tell approvers when a plan waits for them, authors when their plan is approved, rejected, applied or failed, and people when their OpenCode session ends. Every notification refreshes the approvals inbox and the affected canvas. The approvals inbox moved into the workbench (`/o/<org>/approvals`, `?plan=` selects a plan) and shows CI and API key authors as such. Checked in a browser: a CI account's request on protected Production shows a toast within a second, Review opens the plan, approving it empties the inbox. Approval emails wait for P8.

### 2026-12-13 (progress demo)
- Progress demo video (D-028): `demo/out/yari-progress-2026-12-13.mp4`, about 1 minute 50, recorded on the real stack from an empty database. Recording it found a bug: Go to only listed one environment per project, so Staging could not be found. Fixed: Go to lists every environment.

### 2026-12-20
- Sami's review: keep the workbench, make it easier and less crowded, replace orange on black with a dark theme like Supabase's, allow more themes (D-029). Done: theme registry with Dark (default, green accent), Midnight and Light; quieter side bar, status bar and canvas.
- Next, from the same review: the agent sandbox as a real terminal with a choice of harness (OpenCode by default, Claude Code, Codex and others), and more provider integrations.
- Agent sessions now run in a real terminal with a choice of harness (D-030). OpenCode (default), Claude Code, Codex and Gemini CLI ship in the agent image; organizations add their own in Settings. The workbench Agent panel shows the harness's own TUI over an audited API relay. Checked: each built-in harness starts offline in a hardened sandbox; in the browser, OpenCode's TUI runs in the panel and takes typing, in dark and light themes; `YARI_TEST_DOCKER` tests attach through the relay. Real model runs wait for P5 and P7.
- Six more built-in harnesses (D-032): Grok Build, GitHub Copilot CLI, Qwen Code, CodeBuddy Code, Kilo Code and Crush, ten in all, each with its official logo. A new Docker test starts every built-in harness in a real sandbox and checks it calls the gateway with the session key and the yari tools with the session token; all ten pass.
- Three more built-in harnesses (D-033): Mistral Vibe, OpenHands and Kimi Code, thirteen in all, each with its official logo. The agent image keeps its base and gains Python 3.12 for the two Python ones. The sandbox test passes for all thirteen.
- Official logos for providers and harnesses (48 of 53 providers; Aiven, Confluent, Tigris, Northflank and CloudAMQP still missing because their sites are blocked here).
- Training game mode (D-031): 12 simulated scenarios in four chapters (Deploy, Safeguard, Manage, Incidents), from a first deploy to a 2 AM cascade, guided by Rolly, an on-call rubber duck. Built on the real canvas and Plan view. Checked: unit tests play every scenario both ways; in the browser, Hello production, Friday 5 PM deploy and Black Friday played through to the end screen, on desktop and phone widths.

## Milestones

| Milestone | Status | Pull request |
| --- | --- | --- |
| M0 plan and prerequisites | Merged 2026-12-13 | [#2](https://github.com/synapsbranch-ux/yari.run/pull/2) |
| M1 foundation | Merged 2026-12-13 | [#3](https://github.com/synapsbranch-ux/yari.run/pull/3) |
| M2 integrations | Broker in progress on `main`; adapters blocked on P1 to P4, P10 | |
| M3 governance | Not started | |
| M4 agent | Not started | |
| M5 clients | Not started | |
| M6 production | Not started | |
| M7 film | Not started | |

## Screens checked (M5)

Filled in during M5, one row per screen and state of design-prompt section 5 and 7, ticked only after the screenshot has been reviewed.
