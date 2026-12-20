# yari.run build plan (M0 to M7)

Status: draft for Sami's review. Written 2026-12-13.

This plan turns the kickoff brief into one-day tasks, each with an acceptance check. It follows `docs/project-instructions.md` (highest authority), `docs/scaffold-spec.md`, `docs/design-prompt.md` and `docs/product-plan.md`, with the overrides of the kickoff brief (section 2.3: stubs and fakes are scaffolding, real providers and a real model are used outside unit tests).

## 1. Starting point

The repository is not empty. Pull request #1 (merged 2026-11-08) delivered scaffold phases 1 to 9 and the README:

| Area | What exists today | Verified on 2026-12-13 |
| --- | --- | --- |
| Go backend | Connect API, River worker, MCP server, CLI, migrations with forced RLS, authz, append-only audit, hash-chained step log, orchestrator, Provider Catalog (53 entries, 3 `alpha`) | `go build ./...`, `go vet ./...` and `go test ./...` pass (toolchain 1.27.3 from `go.mod`) |
| Providers | `fake` provider applies plans; Railway, Vercel, Supabase are stubs returning `ErrNotImplemented` | 37 matches for `TODO`, `FIXME`, `XXX`, `placeholder` or `ErrNotImplemented` in non-test code |
| Agent | OpenHands runtime over the agent server API, pinned hardened image, LiteLLM gateway with per-session keys, `fake` runtime, Docker sandbox manager (gVisor path untested) | unit tests pass; no real model call made yet |
| Client | SvelteKit SPA with canvas, catalog, approvals, agent panel, `/m` mobile routes, fake-data mode on by default | not rebuilt in this session |
| Shells | Tauri 2 desktop (tray counts are fake), Capacitor Android project | not rebuilt in this session |
| Design | 48-artboard clickable prototype under `design/prototype` | reference only |
| CI | **missing**: no `.github/workflows` | scaffold phase 10 is only half done. Since D-027 the gate is `make check`, run locally; no GitHub Actions |

So M1 is "close the gaps in the existing foundation", not "scaffold from zero". See D-002 in `DECISIONS.md`.

## 2. Milestone overview

| Milestone | Goal | Tasks (days) | Blocking prerequisites (see `PREREQUISITES.md`) |
| --- | --- | --- | --- |
| M0 | Plan and prerequisites | 1 | none |
| M1 | Foundation complete: CI, forbidden-content check, real data layer in the client | 8 | none |
| M2 | Broker, Railway, Vercel, Supabase, GitHub App, deploy flow, edges, drift | 40 | P1 Railway, P2 Vercel, P3 Supabase, P4 GitHub org, P10 KMS |
| M3 | Identity and governance complete | 14 | P8 email provider |
| M4 | Real agent: Ops mode and Code mode v1 | 22 | P5 model key, P7 sandbox VM, P6 domain (previews) |
| M5 | Every screen on real data, desktop and Android complete | 23 | P9 Firebase (Apple optional) |
| M6 | Production on the real domain | 14 | P6 domain, hosting budget |
| M7 | Keynote film and teaser of the live app | 15 | the live app, a real phone |
| | **Total** | **137 working days** | |

Honest reading of that total: this is about six months of focused work for one engineer. Tasks are sized so each ends with something checkable, and each milestone ships in its own pull request.

## 3. Dependency graph

```mermaid
flowchart TD
  M0["M0 plan + prerequisites"] --> M1["M1 foundation gaps"]
  M1 --> TM["M2 threat model"] --> BR["M2 credential broker + KMS"]
  BR --> CONN["M2 Connections UI"]
  BR --> RW["M2 Railway adapter"]
  BR --> VC["M2 Vercel adapter"]
  BR --> SB["M2 Supabase adapter"]
  M1 --> GH["M2 GitHub App"]
  GH --> RW
  GH --> VC
  RW --> DF["M2 deploy flow: deployments, logs, rollback"]
  VC --> DF
  SB --> EDGE["M2 edges across providers"]
  DF --> EDGE
  EDGE --> DRIFT["M2 drift"]
  RW --> CT["M2 nightly contract tests"]
  VC --> CT
  SB --> CT
  M1 --> IDP["M3 Zitadel sign-in"]
  IDP --> ORG["M3 orgs, invitations, roles, matrix"]
  ORG --> APPR["M3 approvals + notifications"]
  ORG --> AUD["M3 audit filters, CSV, API tokens, usage"]
  DRIFT --> M3END(("M3 done: no stub left"))
  APPR --> M3END
  AUD --> M3END
  M3END --> HOST["M4 sandbox host with gVisor"]
  HOST --> OPS["M4 Ops mode, real model"]
  OPS --> CODE["M4 Code mode v1"]
  CODE --> PREV["M4 preview proxy + egress proxy"]
  PREV --> M5W["M5 every screen and state"]
  M5W --> DESK["M5 desktop tray + notifications"]
  M5W --> MOB["M5 Android app + FCM push"]
  DESK --> PROD["M6 production on Railway + domain"]
  MOB --> PROD
  PROD --> SEC["M6 security pass + runbook"]
  SEC --> FILM["M7 keynote film + teaser"]
```

## 4. Tasks

Each task is one working day unless marked otherwise. "AC" is the acceptance check that must be true before the task is ticked in `PROGRESS.md`.

### M0: plan and prerequisites (branch for PR `m0/plan`)

| ID | Task | AC |
| --- | --- | --- |
| M0-01 | Copy the source docs into `docs/`, write `PLAN.md`, `PREREQUISITES.md`, `DECISIONS.md`, `PROGRESS.md` | Files exist, no em dash anywhere (checked with grep for the U+2014 character), Mermaid graph renders on GitHub, PR open |

### M1: foundation gaps (PR `m1/foundation`)

| ID | Task | AC |
| --- | --- | --- |
| M1-01 | Fresh-clone audit against the scaffold spec definition of done: `make up migrate gen test build`, pnpm lint, typecheck and build, `cargo check` for desktop | Result table in `PROGRESS.md`; every failure has a follow-up task |
| M1-02 | Re-check every pinned version against official docs and registries; bump where a newer stable exists | Version table in README updated, all tests still pass |
| M1-03 | (Replaced by D-027: the same steps run in `scripts/check.sh` with `make check`, no GitHub Actions.) Originally `.github/workflows/ci.yml`: Go job with a Postgres service (migrate, vet, test, `buf lint`, `make gen` has no diff), web job, mobile job, desktop `cargo check`, caches | CI green on the PR |
| M1-04 | `scripts/check-forbidden.sh` and CI step: fails on `TODO`, `FIXME`, `XXX`, `placeholder`, em dashes, and any import of `packages/fixtures` or `PUBLIC_USE_FAKE_DATA` from app code. Allow-listed paths: tests, `testdata/`, `test/`, `docs/` | A seeded violation in a scratch commit fails CI; the real tree passes |
| M1-05 | Remove the 37 existing marker hits: rewrite comments, keep `ErrNotImplemented` only inside the three adapter stubs, which M2 replaces | `check-forbidden.sh` passes |
| M1-06 | Client: make the real API the only data source; move `fake.ts` and fixture imports under test code; delete the fake-data switch from `.env.example` and the client | App code has no fixture import; `make client` against `make api` shows real (empty) state |
| M1-07 | Client: empty, loading and error states for every route that the fake data used to fill (design-prompt section 7) | Playwright screenshots of each route with an empty database, reviewed |
| M1-08 | Gitleaks secret scan and `govulncheck` plus `pnpm audit` in CI | Both run on the PR and pass |

### M2: real integrations (PR `m2/integrations`)

Credential broker

| ID | Task | AC |
| --- | --- | --- |
| M2-01 | `docs/threat-model-broker.md`: assets, actors, trust boundaries, STRIDE table, lease model, key rotation, what an attacker with the API or worker gets | Reviewed by Sami before M2-03 stores a real token |
| M2-02 | `cmd/broker` service: separate process, separate DB role, the only code that can call KMS `Decrypt` | API and worker binaries do not link the KMS client (checked by a test on `go list -deps`) |
| M2-03 | Envelope encryption: per-workspace data key from AWS KMS (or OpenBao Transit), AES-256-GCM, key ids stored with ciphertext | Integration test against the real KMS key encrypts, decrypts and fails after key disable |
| M2-04 | Operation-scoped leases: worker asks for a lease bound to a plan id, provider, and TTL; broker returns a short-lived handle or a provider-scoped token, audited | Unit tests: expired, wrong plan, wrong provider all refused; audit rows written |
| M2-05 | Connections API and UI: create, validate (real read-only call), rotate, revoke; scopes explained per provider | Real Railway token added, validated, rotated and revoked from the UI; audit shows each step |
| M2-06 | Broker rotation of the KMS data key and re-encryption job | Test rotates and old ciphertext still decrypts |

GitHub App

| ID | Task | AC |
| --- | --- | --- |
| M2-07 | Register the GitHub App (manifest flow), store its private key in the broker | App visible in the GitHub org settings; key never on disk outside the secret store |
| M2-08 | Installation flow from the UI and webhook endpoint with signature check | Installing on the test org creates a Connection row; bad signatures are rejected |
| M2-09 | Repo and branch picker backed by the installation; installation tokens minted only by the worker through the broker | Picker lists real repos; tokens never reach the API or the client |

Railway adapter (GraphQL with `genqlient`)

| ID | Task | AC |
| --- | --- | --- |
| M2-10 | Read the current Railway public API docs, pull the schema, set up `genqlient`, `Capabilities` and `Validate` | `Validate` against the real test team token returns the team |
| M2-11 | `Plan` for project, service from repo, environment, variables, domain | Plan for a sample graph matches a recorded fixture; no API writes |
| M2-12, M2-13 | `Apply` (2 days): create project and service from a GitHub repo, set variables, generate domain, tag resources | Contract test creates a real service that serves HTTP 200, then cleans up |
| M2-14 | `Observe`, `Logs` (build and runtime, streamed), `Metrics` where offered | Contract test reads logs from the deployment above |
| M2-15 | `Destroy` and rollback to a previous deployment | Contract test rolls back and destroys; nothing left in the test team |

Vercel adapter (REST)

| ID | Task | AC |
| --- | --- | --- |
| M2-16 | Current Vercel REST docs, client (oapi-codegen if an OpenAPI spec is published, hand-written otherwise), `Validate` | `Validate` returns the test account or team |
| M2-17 | `Plan` for project from a GitHub repo, env vars per target, domains | Fixture test |
| M2-18, M2-19 | `Apply` (2 days): project, git link, env vars, deployment trigger, tags (Vercel has no resource tags: record the naming convention used instead in `DECISIONS.md`) | Contract test deploys a real Next.js sample that serves 200 |
| M2-20 | `Observe`, build and runtime logs, `Destroy`, rollback (promote previous deployment) | Contract test |

Supabase adapter (Management API)

| ID | Task | AC |
| --- | --- | --- |
| M2-21 | Management API client, `Validate`, organization listing | Real test org returned |
| M2-22 | `Plan` and `Apply` for a project (Postgres), region, outputs: connection string kept only in the broker | Contract test creates a real project and connects with `pgx` |
| M2-23 | Storage bucket and Edge Function kinds where the API allows; unsupported options return a clear message with a dashboard link | Contract test |
| M2-24 | `Observe`, logs, `Destroy`, pause rules on the free tier documented | Contract test leaves the org clean |

Deploy flow, edges, drift

| ID | Task | AC |
| --- | --- | --- |
| M2-25, M2-26 | Deployments list and detail, live build and runtime logs over WebSockets with Postgres LISTEN/NOTIFY | Logs from a real Railway build appear in the client within 2 s |
| M2-27 | Rollback from the UI as a Plan | Real rollback on Railway and Vercel |
| M2-28 | Environment variables UI per environment, secret values hidden by permission | Developer cannot read production secrets (authz test) |
| M2-29, M2-30, M2-31 | Edges (3 days): typed outputs, injection of URLs and secrets across providers through the orchestrator, re-sync when an output changes, CORS origins on the consumer | Contract test: Supabase `DATABASE_URL` reaches a Railway service and a Vercel app; changing the Supabase password re-syncs both |
| M2-32 | Drift: periodic `Observe` job, drift record and badge | A change made in the Railway dashboard shows a drift badge within one cycle |
| M2-33 | "Review drift": accept (update desired state) or revert (Plan) | Both paths tested against Railway |
| M2-34 | `make contract` runs the contract tests against the test accounts (no hosted CI, D-027) | Green on three separate days |
| M2-35 to M2-40 | Buffer for provider surprises (6 days, used only if needed and logged in `PROGRESS.md`) | |

### M3: governance and identity (PR `m3/governance`)

| ID | Task | AC |
| --- | --- | --- |
| M3-01 | Zitadel instance (self-hosted on Railway or Zitadel Cloud, see D-008), OIDC app with PKCE, API verification | Real sign-in on web, token kept in memory only |
| M3-02 | Desktop sign-in through the system browser and a loopback or deep-link redirect; token in OS secure storage | Tauri build signs in and survives restart |
| M3-03 | Mobile sign-in with Capacitor and secure storage | Android build signs in |
| M3-04 | Sign-up creates the personal Organization; Workspaces, Projects, Environments CRUD in the UI | Playwright flow on a real account |
| M3-05, M3-06 | Invitations by real email through the email provider, accept flow, expiry | An invite reaches a real inbox and joins the org |
| M3-07 | Roles at every level and the environment permissions matrix UI | Authz tests plus screenshot review |
| M3-08, M3-09 | Approvals inbox, in-app notifications (Connect stream, D-026), approval emails | A production plan by a developer emails the admin; approving applies it |
| M3-10 | Audit log filters and CSV export | CSV of a real session matches the table |
| M3-11 | API tokens for users and CI, scoped and revocable | CLI works with a token; revoked token gets 401 |
| M3-12 | Usage page: agent spend from LiteLLM, sessions, deployments | Numbers match LiteLLM spend logs |
| M3-13 | Replace notification and broker stubs left; `ErrNotImplemented` check added to the forbidden list | `check-forbidden.sh` now also fails on `ErrNotImplemented` outside tests |
| M3-14 | Buffer | |

### M4: the real agent (PR `m4/agent`)

Done ahead of the prerequisites, 2026-12-20 (D-030): every session runs its harness in a real PTY in the sandbox (`yari-term`), shown in the workbench as a terminal through an authenticated API relay. People pick OpenCode (default), Claude Code, Codex or Gemini CLI per session, and organizations can add their own harness image. This replaces the OpenHands runtime and the scripted `fake` runtime. M4-04 and later still need P5 and P7 for real model runs.

| ID | Task | AC |
| --- | --- | --- |
| M4-01 | Provision the sandbox host VM, Docker, gVisor `runsc`, firewall, worker connectivity | `docker run --runtime=runsc` works; `dmesg` inside shows gVisor |
| M4-02 | Sandbox escape checklist run against the hardened image (mounts, capabilities, network, metadata endpoint, Docker socket) | Checklist in `docs/sandbox-checklist.md`, every item passes |
| M4-03 | LiteLLM with the real model key, per-session virtual keys, budgets, expiry | A session key with a 0.05 USD budget is refused after spend |
| M4-04, M4-05 | Ops mode end to end on a real model: reads logs, proposes a Plan, deny list blocks a database delete | Recorded real session on staging ends with an applied Plan |
| M4-06 | "Ask the agent" from a failed deployment | Starting from a real failed Railway build opens a session with its logs |
| M4-07 | Code mode: session branch, how the repo reaches the sandbox without a long-lived credential (see R-04) | Design note in `DECISIONS.md`, test proves no installation token enters the sandbox |
| M4-08, M4-09, M4-10 | Code mode UI: file tree, viewer, diff, Changes list, terminal drawer, agent timeline | Screenshots match design-prompt 5.11 |
| M4-11, M4-12 | Preview: wildcard domain, authenticated preview proxy, private by default | `*.preview.<domain>` serves a session app only to signed-in members |
| M4-13, M4-14 | Egress proxy for Code sessions allowing only package registries; Ops sessions get no internet | `curl` to a non-registry host fails from a Code sandbox; `npm install` works |
| M4-15 | Open PR from a session | Real PR on the test repo |
| M4-16, M4-17 | Deploy to a preview Environment and Promote to production through an approved Plan | Real preview env on Railway and Vercel, promotion needs approval |
| M4-18 | Nightly real-model integration test with a small budget | Green three nights in a row, spend under the agreed cap |
| M4-19 to M4-22 | Buffer | |

### M5: clients complete (PR `m5/clients`)

| ID | Task | AC |
| --- | --- | --- |
| M5-01 to M5-12 | One task per screen group of design-prompt section 5: onboarding, org home, connections, members and roles, canvas, palette, service panel, plan drawer, approvals, agent panel, audit, usage | Playwright screenshot per screen and state, reviewed, ticked in `PROGRESS.md` |
| M5-13, M5-14 | Section 7 states everywhere (empty, loading, error, drift, budget exhausted, provider planned) | Screenshot per state |
| M5-15, M5-16 | Accessibility pass: AA contrast on both themes, focus rings, keyboard paths, labels, axe in Playwright | axe reports zero serious issues |
| M5-17, M5-18 | Desktop: tray counts from the API, native notifications for approvals and sessions, auto-update channel | Real approval triggers a native notification on Linux; updater manifest served |
| M5-19, M5-20 | Mobile: tabs on real data, FCM push for approvals and sessions | A real approval request pushes to an Android device |
| M5-21 | Installable signed Android build (APK or AAB) | Installs on a device and signs in |
| M5-22 | iOS: APNs and build if the Apple account exists, otherwise recorded as a known gap | Status in `PREREQUISITES.md` |
| M5-23 | Major upgrades deferred from M1 (D-016): `@xyflow/svelte` 2.x and Capacitor 9 | Canvas and Android screenshots unchanged, all checks green |

### M6: production (PR `m6/production`)

| ID | Task | AC |
| --- | --- | --- |
| M6-01, M6-02, M6-03 | Deploy client, API, worker, MCP, Postgres, Zitadel, LiteLLM on Railway through yari.run's own adapter where possible | All health checks green on staging |
| M6-04 | Sandbox host in production, broker with KMS in production | A production agent session runs |
| M6-05 | Domain, TLS, wildcard preview domain, DNS | `https://<domain>` and `*.preview.<domain>` serve valid certificates |
| M6-06, M6-07 | Deploys without GitHub Actions (D-027): `main` to staging automatically through the hosting platform, manual promotion to production | A merge reaches staging, a promotion reaches production |
| M6-08 | Backups and a tested restore into a scratch database | Restore drill documented with timings |
| M6-09 | Error tracking, uptime alerts, health checks | A forced error and a forced downtime both alert |
| M6-10, M6-11 | Security pass: rate limits, CORS and CSP verified in production, broker threat model reviewed, dependency audit | Checklist in `docs/security-pass.md` |
| M6-12 | `docs/RUNBOOK.md`: deploy, rollback, restore, rotate keys, incidents | Each procedure executed once |
| M6-13, M6-14 | Buffer | |

### M7: keynote film (PR `m7/film`)

| ID | Task | AC |
| --- | --- | --- |
| M7-01 | Check Remotion's license for Sami's situation, choose Remotion or Motion Canvas, record it | Decision in `DECISIONS.md` |
| M7-02, M7-03 | Create "Kestrel Studio" and "mango-shop" through the product, deploy the real sample app to the three providers | Live URLs respond |
| M7-04 to M7-07 | Playwright recording scripts per chapter (1920x1080, scale 2, eased cursor), real operations recorded fully, time-lapse marked | Raw takes in `demo/raw/` (gitignored), scripts committed |
| M7-08 | Android screen recording of the real approval, desktop tray recording | Takes reviewed |
| M7-09 to M7-12 | Composition: cards, captions, lower thirds, zooms, split screen, masking | Draft render reviewed |
| M7-13 | Voiceover with a local open-source TTS engine (or captions only), SRT, chapters | Captions within 200 ms |
| M7-14 | Teaser cut, cover image | Files in `demo/out/` |
| M7-15 | Still every 5 seconds reviewed: typos, em dashes, secrets, personal data, logos, dev tools | Review log in `demo/REVIEW.md` |

## 5. Top 10 risks

| # | Risk | Impact | Mitigation |
| --- | --- | --- | --- |
| R-01 | Prerequisites (accounts, keys, domain, VM) arrive late | Milestones stall | M1 needs none; ask for everything now; work on unblocked tasks first |
| R-02 | Credential broker flaw leaks a customer token | Fatal to trust | Threat model before the first real token, broker as a separate process and DB role, KMS only reachable from the broker, leases, audit on every decrypt, external review before public launch |
| R-03 | Provider API changes, rate limits or free-tier limits (Supabase pauses idle free projects, Railway trial credits) | Broken deploys, flaky contract tests | Nightly contract tests, recorded fixtures for unit tests, retries with backoff, test resources cleaned after each run |
| R-04 | Code mode needs repo access inside the sandbox, which conflicts with "no long-lived credential in a sandbox" | Principle broken or Code mode blocked | Worker clones and pushes outside the sandbox and syncs the workspace in; if not workable, a per-session, repo-scoped installation token with a 1 hour expiry, decided with Sami before M4-07 |
| R-05 | gVisor unavailable or incompatible with the agent server image on the chosen VM | No safe sandboxes in production | Pick a provider with nested virtualization or a dedicated host; test `runsc` on day 1 of M4; the worker already refuses to start without it outside dev |
| R-06 | Agent spend runs away (nightly tests, film takes) | Unexpected bills | LiteLLM budgets per session and a global monthly cap, agreed with Sami |
| R-07 | Scope explosion: the brief covers 136 days of work | Never ships | Strict MVP; out-of-scope features stay absent; buffers are explicit and logged |
| R-08 | Edge sync across providers is subtle (ordering, partial failure, secret rotation) | Broken apps after a change | Orchestrator orders by the graph, applies are idempotent, outputs are versioned, contract test for re-sync |
| R-09 | Mobile push and signing need accounts (Firebase, Apple) and store rules | No push in the film, no iOS | Android first; iOS recorded as a known gap if no Apple account |
| R-10 | The film shows a secret or personal data | Leak in a public video | Dedicated test accounts only, masking in post, still-by-still review, no real customer data ever |

## 6. Working rules

- Push to `main` directly (D-017), Conventional Commits, `make check` green before every push (D-027).
- Every judgment call goes to `DECISIONS.md` with a date. Progress and questions go to `PROGRESS.md`, questions at the top.
- Nothing in shipped code is simulated. A blocked task waits for its prerequisite; it is never replaced by a fake.
