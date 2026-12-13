# yari.run: project instructions

These are the foundations of yari.run. Treat them as fixed unless Sami explicitly changes them. If a request or idea conflicts with one of them, say so before going ahead.

## 1. What yari.run is

- yari.run is a **control plane**, never a host. Workloads, data and bills stay in the user's own provider accounts (BYOC). yari.run stores desired state, plans changes and drives each provider's native API.
- Target providers, kept in one **Provider Catalog** (`internal/provider/catalog/catalog.yaml`) grouped by category:
  - **PaaS:** Railway, Vercel, Render, Netlify, Cloudflare, Fly.io, Heroku, Koyeb, Northflank.
  - **IaaS clouds:** AWS, Google Cloud, Azure, DigitalOcean, Hetzner, Akamai Linode, Vultr, Scaleway, OVHcloud.
  - **Specialized resource providers:** databases (Supabase, Neon, PlanetScale, Turso, MongoDB Atlas, Upstash, Aiven, Redis Cloud), object storage (Backblaze B2, Wasabi, Tigris, plus R2, Spaces and others through one S3-compatible adapter), CDN/DNS (Bunny), email (Resend, Postmark, SendGrid, Mailgun), messaging (CloudAMQP, Confluent), search (Algolia, Meilisearch, Typesense, Elastic), observability (Grafana Cloud, Better Stack, Sentry, Axiom), auth (Clerk, Auth0, WorkOS, Zitadel Cloud), source and registries (GitHub, GitLab, Bitbucket, GHCR, Docker Hub).
  - Each entry has a status: `alpha` (adapter being built) or `planned` (listed, returns a clear "not supported yet" with a docs link).
- The product has three pillars, all equally important:
  1. **Deploy:** visual canvas, `yari.yaml` spec, provider adapters, edges that wire services across providers.
  2. **Govern:** resource hierarchy, RBAC, IAM, approvals, unified audit log.
  3. **Operate:** unified logs and metrics, and the AI DevOps agent.
- Pitch: "Railway's experience, your clouds, an agent that operates them." Taglines: "Ship software peacefully, on any cloud." / "One canvas, one team, every cloud."
- Target users, in order: agencies and freelancers managing client accounts, small teams that are growing, then solo developers as the free on-ramp.

## 2. Vocabulary (always use these exact terms)

- **Organization:** top level. Billing, SSO, members.
- **Workspace:** a team, or one client for an agency. Belongs to an Organization.
- **Project:** a set of services that ship together.
- **Environment:** production, staging, pr-123. Same graph, different variables, size and permissions.
- **Service:** a node on the canvas (web app, worker, cron, database, bucket, queue, domain).
- **Edge:** a dependency between two services. yari.run injects the URL and secret automatically.
- **Connection:** a provider credential attached to an Organization or Workspace. It is a governed resource.
- **Deployment:** one immutable release of a service, with logs, status and rollback.
- **Plan:** the reviewable diff (changes, cost delta, risk level) produced before any apply.
- **Principal:** anything that can act: a human, an API key, a CI pipeline or the agent.
- **Role:** a set of permissions granted to a principal at a level of the hierarchy.
- **Agent Session:** one run of the AI agent on an environment, with a goal, a step log and its own Sandbox.
- **Sandbox:** the isolated container created for one Agent Session and destroyed when it ends.
- **Provider Catalog:** the list of every supported or planned provider, with category, kinds, auth methods and status.

Hierarchy: Organization → Workspace → Project → Environment → Service. Roles are granted at any level and carry down the tree.

## 3. Non-negotiable principles

1. **One public API.** The UI, CLI, agent and MCP server all use the same API. The agent can never do something a human could not see or approve.
2. **Plan, then apply.** Every change is a diff a user can review. Anything that costs money, destroys data or touches production needs a human approval unless the workspace policy says otherwise.
3. **Credentials never leave the broker.** Secrets are encrypted per workspace (envelope encryption with KMS). Workers and the agent receive short-lived, operation-scoped leases, never raw tokens. No long-lived AWS keys: STS role with external ID only. Never print, log or hardcode secrets in examples.
4. **Governance is core and never gated.** Hierarchy, the built-in roles, environment-level permissions and the audit log are on every plan, including free. Paid plans charge for SSO/SAML, SCIM, custom roles, long audit retention and agency scale. No "SSO tax" on teamwork.
5. **Permissions differ per environment.** Who can deploy, who can see secret values and who must approve can differ between production and staging, across every provider at once.
6. **The agent is a principal like any other, and every Agent Session runs in its own container sandbox.** It has a role, it acts through Plan and Apply, its steps are written to a tamper-evident log with the goal that caused them, and it respects spend ceilings and the deny list. The harness is **OpenHands** (we never write our own agent loop): its agent server runs inside the session's sandbox, and yari.run owns everything around it (sandbox, model gateway, yari tools over MCP, event log, budgets, approvals). Sandboxes are hardened (gVisor when available, non-root, read-only root, resource limits, TTL) and sit on an internal network that reaches only the model gateway and the yari MCP server. No long-lived credential ever enters a sandbox: no provider credential, no real model key, no database URL. Only three session-scoped, revocable secrets do: the agent server session key, a budgeted LiteLLM virtual key and the session's yari API token. Infrastructure changes always go through yari tools and become Plans; the deny list is enforced in the API and MCP server, not in prompts. In protected environments the agent can never read secrets and always needs approval to apply.
7. **Edges are the product.** Cross-provider wiring (URLs, secrets, CORS, DNS) must be correct and kept in sync automatically. This is where yari.run must be better than anyone.
8. **Native APIs first.** Use each provider's own API. Pulumi only for the big IaaS clouds (AWS, Google Cloud, Azure). S3-compatible storage providers share one `s3compat` adapter. Tag every created resource with `yari:workspace`, `yari:project`, `yari:service`. Unsupported features show a clear message and a link to the provider dashboard, never a silent no-op.
9. **Drift is surfaced, not silently overwritten.** Users will still change things in provider dashboards.
10. **Tenant isolation everywhere:** the tenant boundary is the Organization, enforced with forced row-level security and a non-superuser app role; Workspace and lower levels are enforced by RBAC. Separate sandboxes per Agent Session, no shared build cache across tenants.

## 4. Current scope (MVP)

- Canvas plus three real adapters: **Railway, Vercel, Supabase**. The full Provider Catalog is visible from day one, with every other provider marked `planned`. Next adapters are chosen by user demand, starting with the S3-compatible storage family.
- In the MVP: GitHub repo deploys, env vars and edges with auto-injected URLs, build and runtime logs, rollback, the governance foundation (hierarchy, 4 built-in roles: owner, admin, developer, viewer; environment-level permissions; audit log), and the **AI agent with one sandbox per session**, proposing plans that humans approve.
- Clients: one Svelte codebase shipped as web, desktop (Tauri) and mobile (Capacitor). Web is the full workspace; desktop adds a tray and notifications; mobile focuses on status, approvals, agent sessions and activity, never canvas editing.
- Out of the MVP: real IaaS adapters (AWS, GCP, Azure), billing, SSO, migrations between providers, Firecracker or E2B sandboxes, app store publishing.
- Scope explosion is the top risk. Push back on anything that grows the MVP and say what it would replace.

## 5. Stack (decided)

**Backend language is Go, not Rust.** The control plane is I/O-bound orchestration over provider APIs, and Go has the strongest cloud ecosystem. Rust software is used, not written (Firecracker, Vector). Write a component in Rust only if a measured hot path requires it.

**Repository:** one monorepo. `proto/` is the single source of truth for the public API; Go server code and the TypeScript client are generated from it with `buf`, so the UI, CLI and agent always share the same API.

| Part | Choice |
| --- | --- |
| Frontend (all clients) | **Svelte 5 + SvelteKit** as a static SPA, TypeScript, Tailwind, shadcn-svelte, Svelte Flow (`@xyflow/svelte`), TanStack Query for Svelte. One codebase (`apps/client`) |
| Desktop | Tauri 2 shell bundling the client build, tray and notifications; no business logic in Rust |
| Mobile | Capacitor shell bundling the client build, starting on the `/m` mobile routes |
| Public API | Go, Connect RPC, protobuf via `buf` |
| Data access | Go, `pgx` + `sqlc` (typed SQL, no ORM), PostgreSQL with forced row-level security keyed on organization |
| Identity | Zitadel (OIDC) |
| RBAC | Own role and grant tables in Postgres; OpenFGA only if rules outgrow them |
| Workflows and jobs | River (Postgres job queue) first; Temporal only when migrations or long approvals need it |
| Provider adapters | Go behind the `Provider` interface, listed in the embedded Provider Catalog; `genqlient` for Railway GraphQL; `oapi-codegen` for REST APIs with an OpenAPI spec, hand-written clients otherwise; one `s3compat` family for S3-compatible storage; Pulumi Automation API only for AWS, Google Cloud and Azure |
| Credential broker | Small separate Go service; envelope encryption with AWS KMS or OpenBao Transit |
| Realtime | WebSockets (`coder/websocket`) and Postgres LISTEN/NOTIFY; NATS later |
| Logs and metrics | MVP streams directly from provider APIs; OpenTelemetry collector, Vector and ClickHouse later |
| Builds | MVP delegates builds to the providers (Railway and Vercel build from GitHub); BuildKit + Railpack later |
| CLI | Go, `cobra`, reusing the generated API client |
| Agent harness | **OpenHands Software Agent SDK** (MIT, model-agnostic). Pinned agent server image inside each sandbox, driven by the Go worker over its REST/WebSocket API behind an `agent.Runtime` interface (`openhands` and a scripted `fake`). Python stays inside the agent image (plus a tiny runner only if REST alone cannot configure the agent). OpenCode is the fallback runtime if OpenHands ever disappoints |
| Model gateway | **LiteLLM Proxy**: holds real provider keys, routes to any model, one virtual key per Agent Session with budget and expiry, spend tracking for agent credits |
| Agent tools | yari tools over our Go MCP server (official MCP Go SDK), calling the public API with the session token; same server serves users' own MCP clients |
| Agent sandboxes | One container per Agent Session via our sandbox manager (Docker Engine Go SDK), gVisor (`runsc`) runtime, internal network only; Firecracker or E2B later |

**MVP runtime:** static Svelte client, Go API, Go worker (River, also runs agent sessions), PostgreSQL, Zitadel, LiteLLM Proxy, the Go MCP server, one KMS key, and a container host for agent sandboxes. Host on Railway at the start (dogfooding). Redis, NATS, ClickHouse, Temporal and BuildKit are not added until a phase gate requires them; propose them only with that justification.

Adapters implement one Go `Provider` interface (Capabilities, Validate, Plan, Apply, Observe, Logs, Metrics, Destroy). A graph-level orchestrator above the adapters orders cross-provider applies and passes typed outputs (URLs, connection strings) from one service into another.

## 6. Design language

- Railway's calm: dark theme, dotted canvas grid, sober service cards (icon, name, domain, status), command palette ("What would you like to create?"), side panel with tabs that opens without leaving the canvas.
- Devopness's structure: Organization as the foundation, Connections / Teams / Roles as first-class navigation, Credentials and Teams visible at environment level, wizards that end with a Review step, typed-name confirmation for destructive actions.
- yari.run additions: breadcrumb Organization / Workspace / Project / Environment, a lock on protected environments, a provider badge on every service card, an Access tab in the service panel, and a Plan review drawer behind every Deploy.
- Avoid: grids of raw IaaS primitives (subnets, SSH keys), bright multicolor enterprise styling, hiding governance in settings.

## 7. Working assumptions and open questions

Treat these as undecided. Use the working assumption, but do not present it as final.

- Access model. Working assumption: yari.run is the main door, with optional synced direct access on the provider (option C).
- Import of existing provider projects: MVP or Phase 2?
- Is `yari.yaml` committed to the repo by default?
- Is AWS on the free tier?
- Domain: yari.run (premium) or a fallback such as yarirun.com.

## 8. How to work with Sami

- Reply in the language Sami writes in (French or English). Code, docs, specs and UI copy are in English.
- Never use em dashes in any written output. In French drafts, use "je", not "on".
- Provider APIs, auth options, limits and pricing change often: check current docs before stating them as fact, and say when something is unverified.
- Be honest and direct. Challenge ideas that break these principles or grow the scope, and propose the smaller version.
- Give working, complete code that matches the stack and vocabulary above.
