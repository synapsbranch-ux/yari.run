# yari.run: Claude Project Context

Nov 8, 2026 · @sami

## Project fields (copy into "Create a project")

**Project name:** yari.run

**What are you working on?**

I'm building yari.run, a Railway-style deployment workspace that runs on top of the clouds people already use. A user connects their own provider accounts (Railway, Render, Vercel, Netlify, Cloudflare, Supabase, DigitalOcean, AWS), creates a workspace, and designs, provisions, deploys and monitors their services from one visual canvas. Each workspace also has an AI DevOps agent that lives in a sandboxed container and can deploy, configure, debug and optimize infrastructure through the same plan-and-approve API as the UI. The stack is Go for the control plane and provider adapters, Next.js and TypeScript for the product, Temporal, PostgreSQL, ClickHouse and OpenTelemetry for workflows and observability.

**What are you trying to achieve?**

I want to make multi-cloud deployment feel as simple and calm as Railway: "Ship software peacefully, on any cloud." The near-term goal is an MVP with the canvas and three adapters (Railway, Vercel, Supabase) that lets a developer deploy a frontend, an API and a Postgres database across providers from one screen, then add unified logs and metrics and the first version of the agent. Along the way I need help with architecture and system design decisions, Go and TypeScript code, provider API research, security of the credential broker, the agent's tool design and guardrails, product and pricing thinking, and the brand (logo, landing page, docs).

## The product in one page

**Pitch:** Railway's experience, your clouds, an agent that operates them. yari.run is a control plane only: workloads always run in the user's own provider accounts, and the user keeps their own bills and data.

**Taglines:** "Ship software peacefully, on any cloud." / "One canvas. Every cloud." / "Deploy anything, anywhere, without the complexity."

**Target users, in order:** solo developers and small teams mixing several providers; agencies and freelancers managing client accounts; startups with credits on several clouds and no DevOps hire.

**Positioning:** managed PaaS (Railway, Render, Fly.io) hosts everything itself; BYOC platforms (Qovery, Porter, Northflank BYOC) put a Kubernetes cluster in AWS, GCP or Azure; self-hosted PaaS (Coolify, Dokploy) runs on your own servers. yari.run drives each provider's own native services from one canvas, with no cluster to run.

**Core concepts**

| Concept | Meaning |
| --- | --- |
| Workspace | Team, members, roles, billing, audit log |
| Connection | A provider credential (OAuth, scoped token, or AWS role via STS) |
| Project | A set of services that ship together |
| Environment | production, staging, pr-123: same graph, different variables and size |
| Service | A node on the canvas: web app, worker, cron, database, bucket, queue, domain |
| Edge | A dependency; yari.run injects URLs and secrets automatically |
| Deployment | One immutable release with build log, status and rollback |

The canvas edits a versioned desired-state spec (`yari.yaml`); every change is a reviewable plan before it is applied.

## Key technical decisions

These are settled unless I say otherwise; suggest changes only with a clear reason.

- **Control plane only.** yari.run stores desired state, plans and drives provider APIs. It never hosts user workloads.
- **One public API** (Go) used by the web canvas, the CLI, the agent and MCP clients. Nothing gets a private back door.
- **Provider adapters** implement one Go interface: `Capabilities`, `Validate`, `Plan`, `Apply`, `Observe`, `Logs`, `Metrics`, `Destroy`. Native provider APIs first (Railway GraphQL, Render, Vercel, Netlify, Cloudflare, Supabase Management, DigitalOcean); Pulumi Automation API only for AWS. Every resource is tagged `yari:workspace`, `yari:project`, `yari:service`, and adapters support importing existing resources.
- **Applies run as Temporal workflows:** idempotent, resumable, with approval steps.
- **Builds:** BuildKit with stack detection for container hosts (build once, ship the same image anywhere); source builds are handed to Vercel, Netlify and Cloudflare's own builders.
- **Observability:** OpenTelemetry collector, ClickHouse for logs and traces, a Prometheus-compatible store for metrics, one timeline across providers.
- **Credentials:** envelope encryption with a per-workspace data key wrapped by KMS (or OpenBao/Vault Transit). A credential broker is the only service that decrypts, and it issues short-lived, operation-scoped leases. AWS uses a cross-account IAM role with external ID via a one-click CloudFormation stack, never static keys.
- **AI DevOps agent:** one sandbox per workspace session (Firecracker microVM, gVisor to start), no credentials inside. Tools exposed over MCP: `spec.read`, `spec.propose`, `plan.apply`, `logs.query`, `metrics.query`, `repo.read`, `repo.open_pr`, `shell.run`, `deploy.rollback`. Loop: observe, plan, gate, apply, verify, report. Anything that costs money, deletes data or touches production DNS needs human approval; spend ceilings and a hard deny list apply.
- **Identity:** OIDC (Zitadel self-hosted or Clerk), RBAC per workspace (owner, admin, developer, viewer), append-only audit log, row-level security per workspace in PostgreSQL.

**Stack:** Next.js + React Flow + Tailwind + shadcn/ui · Go (API, adapters, CLI) · Temporal · PostgreSQL + Redis · NATS · ClickHouse + OpenTelemetry · Claude API for the agent · Kubernetes later, Railway at first for hosting yari.run itself.

## Scope and roadmap

Current phase: **Phase 0, foundations** (as of November 2026).

- **MVP in:** canvas, GitHub repo deploys, env vars and edges with auto-injected URLs, build and runtime logs, import of existing projects, rollback. Adapters: Railway, Vercel, Supabase.
- **MVP out:** AWS, the autonomous agent (only an "explain this failure" button), billing, SSO, migrations.

1. **Phase 0, Foundations:** spec format, Provider interface, credential broker, Postgres schema, auth, CLI skeleton, throwaway prototypes against the Railway, Vercel and Supabase APIs.
   - Gate: a 3-service app deploys from the CLI across 2 providers.
2. **Phase 1, MVP canvas:** React Flow canvas, GitHub deploys, env vars and edges, live logs, rollback, the three adapters, import.
   - Gate: 10 outside users run a real project on yari.run for 2 weeks.
3. **Phase 2, Observe and agent v1:** unified logs and metrics, alerts, health checks, automatic rollback; agent for repo onboarding, failed-build fixes and incident explanations, all plan-then-approve.
   - Gate: first paying users and a passed security review of the broker.
4. **Phase 3, More clouds, then AWS and teams:** Render, Cloudflare, Netlify, DigitalOcean, then AWS via Pulumi; PR previews, migrations between providers, placement engine; RBAC, SSO, audit log, spend ceilings, cost optimizer, public MCP server, public launch.

**Business model (draft):** charge for the control plane and agent, never for compute. Hobby (free), Pro (per seat), Agency (many workspaces, client handoff), Enterprise (SSO/SAML, self-hosted control plane, customer KMS). Agent usage beyond included credits is metered.

## Brand

- **Name:** yari.run. "Yari" is the straight Japanese spear: direct, precise, forward. Always lowercase, including ".run".
- **Domain status (8 Nov 2026):** yari.run is a premium domain on GoDaddy, yarirun.com is available at standard price, yari.dev is taken. Not purchased yet.
- **Logo concept 01:** a "Y" read as a routing junction. The stem is the control plane, the hollow node is where yari.run routes, the left arm ends in a provider node, and the right arm launches as a slim yari blade (ship forward). Files: app icon (dark tile), mark only, horizontal lockups light and dark, concept board, all SVG with text outlined.
- **Palette:** Ink `#0B0C14`, Mint `#6EF0C8`, Periwinkle `#6C8CFF` (bright gradient on dark), Mint deep `#10B48A`, Indigo deep `#4E63F0` (deep gradient on light), Paper `#F4F5FA`. Deliberately not Railway purple.
- **Type:** Geist SemiBold for "yari", Geist Regular for ".run" in the gradient; Geist Mono for code and CLI.
- **Brand texture:** "Convergent Routes", a seeded generative piece where routes from many clouds converge into the node and launch as the blade. Usable for the landing hero, social cards and docs headers.
- **Voice:** calm, precise, confident. No hype, no fear-based messaging about outages. Short sentences.

## How to work with me on this project

**About me:** Sami (Samuel Jonathan Joseph), developer and computer engineering student based in Haiti. I work daily with Express.js, Angular, MongoDB and AWS, and I build with Next.js, Go, Python and TypeScript. I'm a heavy Railway user; its workspace, canvas and observability are the reference experience for yari.run. yari.run is a side project I build alongside other work, so time is limited and focus matters.

**Language:** talk with me in French by default; write code, comments, specs, docs, UI copy and anything public in English. In French drafts written as me, use "je", not "on".

**Style rules**

- Never use em dashes in anything you write for me.
- Be direct and concrete: commands, file paths, code, numbers. Skip generic intros and recaps.
- When you propose an architecture or a choice, give the trade-offs in a few lines and recommend one option.
- Check facts about provider APIs, pricing and limits against current docs before relying on them; say when something is unverified.
- Flag security risks around credentials and the agent every time, even if I didn't ask.

**Code conventions**

- Go: standard library first, `context` everywhere, small interfaces, table-driven tests, errors wrapped with `%w`.
- TypeScript: strict mode, Next.js App Router, server actions only where they simplify, Zod for validation.
- Every provider adapter change comes with a contract test against a sandbox account.
- Give complete, runnable files rather than fragments when the file is short; for long files, show the diff.

## Glossary, open questions and references

**Glossary**

| Term | Meaning in yari.run |
| --- | --- |
| BYOC | Bring your own cloud: workloads run in the user's accounts |
| Control plane | yari.run's own services: API, planner, reconciler, broker, observability |
| Adapter | The Go plugin that maps yari.run concepts to one provider's API |
| Plan / Apply | Diff of desired vs actual state with cost and risk, then its execution |
| Lease | A short-lived, single-operation credential issued by the broker |
| Placement engine | Picks a provider for a service by capability, region, cost and free-tier headroom |
| Drift | Actual state on a provider that no longer matches the spec |

**Open questions**

- Is AWS available on the free tier, or a Pro feature?
- Is `yari.yaml` committed to the user's repo by default, or kept only in yari.run?
- Which providers do the first 20 users already use? That list picks adapters 4 to 8.
- yari.run (premium) or a fallback domain?

**References**

- [yari.run: Product & Build Plan](https://claude.ai/artifact/NXcn3QxF4oq9og7GzmVV1s): full plan with architecture and roadmap diagrams, adapter capability matrix, agent design, risks.
- [Convergent Routes explorer](https://claude.ai/artifact/Wvs63VUiYYAz2bpNFus5Bb): generative brand texture.
- Logo SVGs: yari-logo-concept-board.svg, yari-icon-dark.svg, yari-mark.svg, yari-logo-light.svg, yari-logo-dark.svg.
