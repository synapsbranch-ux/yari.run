# yari.run: Product & Build Plan

Nov 8, 2026 · @sami

## Vision

yari.run is a Railway-style workspace that deploys to the clouds you already pay for. The user connects credentials once, draws the architecture on a canvas, and yari.run provisions, deploys and observes it on Railway, Render, Vercel, Netlify, Cloudflare, Supabase, DigitalOcean or AWS.

**Tagline options**

- Ship software peacefully, on any cloud.
- One canvas. Every cloud.
- Deploy anything, anywhere, without the complexity.

**What makes it different**

1. **Bring your own cloud (BYOC).** yari.run never hosts the workload. The user's bill and data stay with their provider; yari.run is the control plane on top.
2. **One mental model.** A Postgres on Supabase, a worker on Railway and a frontend on Vercel all appear as nodes on the same canvas, with the same variables, logs and metrics panels.
3. **An AI DevOps agent that does the work.** Each workspace gets an agent running in its own sandboxed container. It reads the repo, proposes a plan, provisions, wires variables, fixes failed builds and watches health, with the user approving anything that costs money or destroys data.

## Problem and positioning

The gap: today's "bring your own cloud" platforms deploy Kubernetes into AWS, GCP or Azure, and today's PaaS products host everything themselves. Nobody gives one Railway-grade canvas across the PaaS providers people actually mix.

**The pain today**

- A typical indie or agency stack already spans 3 to 5 providers: Vercel for the frontend, Railway or Render for the API, Supabase or Neon for Postgres, Cloudflare for DNS and R2, AWS for S3 or SES.
- Each has its own dashboard, env var system, log format, billing page and CLI. Wiring them together (URLs, secrets, CORS, DNS) is manual and breaks silently.
- Moving a service from Render to Railway, or from Vercel to Cloudflare Pages, means redoing the setup by hand.

**Target users, in order**

1. Solo developers and small teams running side projects or client work across several providers.
2. Agencies and freelancers who manage many client accounts and want one place to see and operate them.
3. Startups with cloud credits on several providers who want to spend them without a DevOps hire.

**Where yari.run sits**

| Category | Examples | Who hosts the workload | Gap yari.run fills |
| --- | --- | --- | --- |
| Managed PaaS | Railway, Render, Fly.io, Heroku | The vendor | Locked to one vendor's compute |
| BYOC Kubernetes platforms | Qovery, Porter, Northflank BYOC | Your AWS/GCP/Azure account, on a K8s cluster | Needs a cluster; ignores PaaS providers |
| Self-hosted PaaS | Coolify, Dokploy | Your own servers | You run and patch the servers |
| **yari.run** |  | **Each provider's own native service, under your accounts** | One canvas and agent over all of them |

The one-line pitch: **Railway's experience, your clouds, an agent that operates them.** See [Qovery's category breakdown](https://www.qovery.com/blog/northflank-alternatives-worth-considering) and [Encore's comparison](https://encore.dev/articles/northflank-alternatives) for how the BYOC field is framed today.

## Core concepts

Everything a user touches is one of seven objects, and each maps to a native object on the provider underneath.

| Concept | What it is | Example mapping on a provider |
| --- | --- | --- |
| Workspace | Team, members, roles, billing, audit log | Railway team, Vercel team, AWS account group |
| Connection | A provider credential (OAuth or scoped API token) attached to a workspace | Railway token, Vercel OAuth, AWS IAM role via STS |
| Project | A set of services that ship together | Railway project, Render blueprint, Vercel project group |
| Environment | production, staging, pr-123: same graph, different variables and size | Railway environment, Vercel preview, separate AWS stack |
| Service | A node on the canvas: web app, worker, cron, database, bucket, queue, domain | Render web service, Supabase project, S3 bucket, Cloudflare Worker |
| Edge | A dependency between two services; yari.run injects the URL and secret automatically | DATABASE\_URL from Supabase into a Railway service |
| Deployment | One immutable release of a service, with build log, status and rollback | Vercel deployment, Railway deploy, ECS task revision |

**The canvas** is the main screen, like Railway's: drag a repo, a template or a database onto it, draw an edge, pick a provider per node (or let yari.run pick), press Deploy. A provider badge on each node shows where it lives; dragging the badge to another provider is a migration.

**The spec** behind the canvas is a versioned `yari.yaml` (or JSON) desired-state file. The canvas edits the spec, the spec can live in the repo, and every change is a diff the user can review before it is applied.

## Architecture

yari.run is a control plane only: it stores the desired state, plans changes and drives each provider's own API, while the workloads stay in the user's accounts.

&#91;embedded content: yari.run architecture · clients, control plane, adapters, providers\]

Every client (canvas, CLI, agent, MCP) goes through the same public API, so the agent can never do something a human could not see or approve. Applies run as Temporal workflows, which makes multi-provider changes resumable when one provider times out halfway.

## Provider adapters

Every provider is a plugin that implements one Go interface; the rest of yari.run never calls a provider API directly.

```go
type Provider interface {
    Capabilities() CapabilitySet            // what service kinds it can host
    Validate(ctx, conn Connection) error     // token scopes, quotas, region
    Plan(ctx, desired, observed State) Plan  // diff, cost estimate, risk flags
    Apply(ctx, plan Plan) (Operation, error) // idempotent, resumable
    Observe(ctx, ref Ref) (State, error)     // actual state, for drift
    Logs(ctx, ref Ref, q LogQuery) Stream    // normalized log lines
    Metrics(ctx, ref Ref, q MetricQuery) Series
    Destroy(ctx, ref Ref) (Operation, error)
}
```

**Rules for adapters**

- Use the provider's native API first (Railway GraphQL, Render REST, Vercel REST, Cloudflare API, Supabase Management API, DigitalOcean API). Use Terraform or Pulumi only for IaaS (AWS) where hand-written API calls would explode in size.
- Every resource yari.run creates is tagged `yari:workspace`, `yari:project`, `yari:service` so it can be found, adopted or cleaned up.
- Adapters must support **import**: point at an existing Vercel project or Railway service and yari.run adopts it onto the canvas without redeploying.
- Unsupported features fall back to a clear message plus a link to the provider dashboard, never a silent no-op.

**Capability matrix (initial targets, to verify against each provider's API before build)**

| Provider | Web service | Worker | Cron | Postgres | Redis / KV | Object storage | Static / edge |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Railway | Yes | Yes | Yes | Yes (template) | Yes | Volumes | Via service |
| Render | Yes | Yes | Yes | Yes | Key Value | Disks | Static sites |
| Vercel | Functions | No | Yes | Marketplace | Marketplace | Blob | Yes |
| Netlify | Functions | No | Scheduled functions | No | Blobs | Blobs | Yes |
| Cloudflare | Workers | Queues consumers | Cron triggers | D1 (SQLite), Hyperdrive | KV | R2 | Pages, Workers |
| Supabase | Edge functions | No | pg\_cron | Yes | No | Storage | No |
| DigitalOcean | App Platform | Yes | Jobs | Managed DB | Managed DB | Spaces | Static sites |
| AWS | ECS Fargate, App Runner | ECS | EventBridge | RDS, Aurora | ElastiCache | S3 | CloudFront + S3 |

**Placement engine.** When the user drops a service without choosing a provider, yari.run scores the connected providers by capability fit, region, estimated monthly cost and free-tier headroom, then proposes one. The user can always override.

## Connecting a provider

The onboarding promise is "paste nothing you would be scared to lose": OAuth where the provider offers it, narrowly scoped tokens elsewhere, and no long-lived AWS keys at all.

| Provider | Preferred auth | Scope to request |
| --- | --- | --- |
| AWS | IAM role assumed through STS with an external ID, created by a one-click CloudFormation stack | Only the services yari.run manages; deny IAM user creation |
| Cloudflare | Scoped API token | Workers, Pages, R2, DNS for selected zones |
| Vercel | OAuth integration | Selected team and projects |
| Supabase | OAuth app for the Management API | Selected organization |
| Netlify | OAuth app | Sites in the selected team |
| DigitalOcean | OAuth or scoped token | App Platform, Databases, Spaces |
| Railway | Team or project token | One team or project |
| Render | API key | Account-wide today, so warn the user and isolate it |

After connecting, yari.run runs `Validate()`: it checks scopes, lists regions and quotas, detects free-tier limits, and offers to import existing resources onto the canvas. Auth options above are the targets; confirm each against the provider's current docs during Phase 1.

## The AI DevOps agent

The agent is an operator, not a chatbot: it works through the same Plan and Apply API as the canvas, so everything it does is a reviewable diff with an audit trail.

**Where it lives.** One sandbox per workspace session: a Firecracker microVM (or gVisor container to start) with the repo cloned, the yari CLI installed, and no provider credentials inside. When it needs to act on a provider it asks the credential broker for a short-lived, single-operation token.

**What it can do**

- **Onboard a repo:** detect framework, runtime, ports, env vars and dependencies (Postgres, Redis, S3) and draft the whole canvas.
- **Fix failed builds:** read the build log, patch the Dockerfile or build command, open a PR or redeploy.
- **Wire services:** create the database, inject `DATABASE_URL`, set CORS origins, add the custom domain and DNS records on Cloudflare.
- **Watch and respond:** on an alert (5xx spike, crash loop, memory ceiling) it gathers logs and metrics, explains the likely cause and proposes a fix or rollback.
- **Optimize cost:** spot idle services, oversized instances and duplicate databases across providers; propose moves to a cheaper provider.
- **Migrate:** move a service from Render to Railway (or Vercel to Cloudflare) by planning create, data copy, cutover and teardown.

**The loop**

1. Observe: read spec, live state, logs and metrics through tools.
2. Plan: produce a yari plan with a cost delta and a risk level.
3. Gate: low-risk plans run automatically if the workspace allows it; anything that costs money, deletes data or touches production DNS waits for a human click.
4. Apply: through the normal reconciler, never with raw API calls.
5. Verify: health checks and smoke tests; roll back automatically on failure.
6. Report: a short summary in the activity feed and, optionally, Slack or email.

**Agent tools (exposed as an MCP server)**

| Tool | Purpose | Approval needed |
| --- | --- | --- |
| `spec.read` / `spec.propose` | Read and diff the desired state | No / plan only |
| `plan.apply` | Apply an approved plan | Yes for prod, cost or destroy |
| `logs.query`, `metrics.query` | Investigate | No |
| `repo.read`, `repo.open_pr` | Read code, propose code fixes | No / PR is the review |
| `shell.run` | Run builds and tests inside the sandbox | No (sandboxed, no creds) |
| `deploy.rollback` | Return to the last healthy deployment | Auto allowed in prod |

**Guardrails:** monthly spend ceiling per workspace, a hard deny list (delete production database, rotate root credentials), rate limits on applies, and every agent action signed and logged with the prompt that caused it. Exposing the tools over MCP also lets users drive yari.run from Claude Code or any MCP client.

## Security and credentials

yari.run holds the keys to other people's clouds, so a single leaked token is the business-ending risk; the design keeps credentials out of every component except one small broker.

- **Envelope encryption:** each connection secret is encrypted with a per-workspace data key, which is itself wrapped by a KMS key (AWS KMS, or OpenBao/Vault Transit when self-hosted). Plaintext exists only in the broker's memory for the length of one call.
- **Credential broker:** the only service that can decrypt. Workers and the agent request an operation-scoped lease ("apply plan 8f2c on Vercel project X"), never the raw token.
- **AWS without keys:** cross-account role, external ID, session duration of 1 hour or less, permission boundary that blocks IAM escalation.
- **Secrets for apps** (env vars) are stored the same way and pushed to each provider's native secret store at deploy; yari.run keeps a version history and diff, never shows values after save unless re-authenticated.
- **Identity:** SSO through an OIDC IdP (Zitadel or Logto self-hosted, Clerk or WorkOS managed), RBAC per workspace (owner, admin, developer, viewer), and required approval for production applies.
- **Audit:** append-only log of who or what (human, agent, API key) changed what, with the plan diff attached.
- **Tenant isolation:** row-level security in Postgres keyed on workspace, separate build sandboxes per workspace, no shared build cache across tenants.
- **Later:** SOC 2 readiness, customer-managed KMS keys, and a self-hosted control plane option for agencies and regulated teams.

## Tech stack

Go for the control plane and adapters, TypeScript for the product, Python only where the agent ecosystem needs it, in line with the Go/Python/TypeScript split already planned for this project.

| Layer | Choice | Why |
| --- | --- | --- |
| Web app | Next.js, React Flow for the canvas, Tailwind, shadcn/ui | Canvas-first UI with fast iteration |
| Realtime | WebSockets via the API gateway, NATS for internal events | Live deploy status and log tailing |
| API | Go (Connect RPC or REST + OpenAPI), one public API used by UI, CLI, agent | One surface to secure and document |
| Workflows | Temporal | Long, resumable applies, retries, migrations, approvals |
| Adapters | Go plugins behind the Provider interface; Pulumi Automation API for AWS | Native APIs for PaaS, IaC where IaaS needs it |
| Builds | BuildKit with Railpack or Nixpacks-style detection, images pushed to a registry per workspace | Build once, deploy to any container host |
| Data | PostgreSQL (state, specs, audit), Redis (locks, rate limits) | Simple and boring |
| Logs and metrics | OpenTelemetry collector, ClickHouse for logs and traces, Prometheus-compatible store for metrics | Cheap, fast search across providers |
| Agent | Python or TypeScript agent on the Claude API, tools served over MCP, sandboxes on Firecracker (E2B-style) | Strong tool use, isolated execution |
| Auth | Zitadel (self-hosted) or Clerk | OIDC, orgs, SSO |
| CLI | Go, `yari up`, `yari logs`, `yari env pull` | Same API as the UI |
| Hosting of yari.run itself | Kubernetes (or Railway at the start, dogfooding) | Start cheap, move when needed |

A build for providers that only accept source (Vercel, Netlify, Cloudflare Pages) is delegated to the provider's own builder; for container hosts (Railway, Render, DigitalOcean, AWS) yari.run can build once and ship the same image everywhere.

## MVP and roadmap

The MVP is the canvas plus three adapters (Railway, Vercel, Supabase): enough to deploy the most common indie stack, a Next.js frontend, an API and Postgres, across three providers from one screen.

- **In the MVP:** canvas, GitHub repo deploys, env vars and edges with auto-injected URLs, build and runtime logs, import of existing projects, rollback.
- **Out of the MVP:** AWS, the autonomous agent (only an "explain this failure" button), billing, SSO, migrations.

&#91;embedded content: yari.run roadmap · 4 phases, 3 gates\]

Each gate must pass before the next phase starts. The agent arrives after the canvas on purpose: it acts through an API that already works for humans.

## Business model, risks and next steps

yari.run charges for the control plane and the agent, never for compute, so the price stays small next to the user's cloud bills.

**Pricing sketch (to test, not final)**

| Plan | For | Includes |
| --- | --- | --- |
| Hobby (free) | Solo devs | 1 workspace, 2 connections, 5 services, 7-day logs, limited agent runs |
| Pro (per seat, monthly) | Freelancers, small teams | Unlimited connections, 30-day logs, preview environments, agent credits |
| Agency | Teams managing client accounts | Many workspaces, client handoff, white-label status pages |
| Enterprise | Regulated teams | SSO/SAML, self-hosted control plane, customer KMS, SLA |

Agent usage beyond the included credits is metered, since model tokens and sandbox minutes are the main variable cost.

**Risks**

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Credential breach | Fatal to trust | Broker design, short leases, external security review before public launch |
| Provider API changes or limits | Broken deploys | Contract tests per adapter run nightly against real sandbox accounts |
| Lowest common denominator | Users miss provider features | Native settings panel per provider, escape hatch to raw config |
| Agent makes a costly mistake | Money or data lost | Plan-then-approve, spend ceilings, deny list, automatic rollback |
| Providers ship their own multi-cloud or BYOC | Narrower wedge | Stay neutral across all of them; the cross-provider canvas is the moat |
| Scope explosion (8 providers) | Never ships | Three adapters in the MVP, others by demand |

**Open questions**

- Does the free tier allow AWS, or is AWS a Pro feature because of its support cost?
- Is the spec file (`yari.yaml`) committed to the repo by default, or kept only in yari.run?
- Which providers do your first 20 users already use? That list should pick adapters 4 to 8.

**Domain check (GoDaddy, 8 Nov 2026):** yari.run is listed as a premium domain, yarirun.com is available at standard price, yari.dev is taken.

**Next steps**

- [ ] Decide on yari.run (premium) or a fallback, and lock the handle on GitHub and X
- [ ] Validate the Railway, Vercel and Supabase APIs against the adapter interface with a throwaway prototype
- [ ] Build the canvas prototype in Next.js + React Flow with fake data
- [ ] Write the threat model for the credential broker before any real token is stored
- [ ] Pick 10 to 20 early users and interview them about their current provider mix
