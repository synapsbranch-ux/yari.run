# Task: scaffold the yari.run monorepo

You are working in an empty GitHub repository that has already been created and cloned. Build the initial scaffold of **yari.run** exactly as specified below, including a complete `README.md`. Read this whole prompt before writing anything. If any instruction conflicts with another, or something cannot be done as written, stop and report it instead of improvising.

## 0. Context in one paragraph

yari.run is a Railway-style control plane that deploys to the clouds users already pay for (Railway, Vercel, Supabase first; Render, Netlify, Cloudflare, DigitalOcean, AWS later). It never hosts workloads. Users draw services on a canvas, yari.run produces a reviewable **Plan**, and on approval it drives each provider's native API. It has three equal pillars: **Deploy** (canvas, spec, adapters, edges), **Govern** (hierarchy, RBAC, IAM, approvals, audit log) and **Operate** (logs, metrics, AI agent). Tagline: "Ship software peacefully, on any cloud."

## 1. Ground rules

1. Everything in English: code, comments, docs, UI copy. Never use em dashes in any file.
2. Use the **current stable version** of every tool and library. Check the official docs or registry before pinning a version; do not rely on memory. Record the versions you used in the README.
3. **No secrets anywhere.** No real tokens, no real passwords. `.env.example` uses `change-me` placeholders. Fake provider outputs must be obviously fake (for example `postgres://fake:fake@fake.invalid/fake`). Never log a value marked secret.
4. Do not add services or infrastructure beyond what is listed here. Explicitly **not** in this scaffold: Redis, NATS, Temporal, ClickHouse, BuildKit, Kubernetes, any real provider API call, app store publishing, code signing, a real push notification backend.
5. Derive the Go module path from the git remote: run `git remote get-url origin` and convert it to `github.com/<owner>/<repo>`. Use that path everywhere below where `<module>` appears.
6. Work on a branch named `scaffold/initial`. Make one commit per phase (section 4) using Conventional Commits (`chore:`, `feat:`, `docs:`, `ci:`). At the end, push the branch and open a pull request against the default branch. Do not push to the default branch directly.
7. Every phase ends with its verification commands passing. Do not move to the next phase with a failing build or test.
8. Use these exact domain terms in code and docs: Organization, Workspace, Project, Environment, Service, Edge, Connection, Deployment, Plan, Principal, Role, Grant.
9. There are three clients (web, mobile, desktop) and they all talk to the **same Connect API** through the same generated TypeScript client in `packages/api-client`. No client may call a provider or the database directly.

## 2. Stack (decided, do not change)

| Part | Choice |
| --- | --- |
| Backend language | Go (single Go module at the repo root) |
| Public API | Connect RPC (`connectrpc.com/connect`), protobuf managed with `buf` |
| Database | PostgreSQL, migrations with `goose`, queries with `sqlc` on `pgx/v5` (no ORM) |
| Jobs | River (`github.com/riverqueue/river`, `riverpgxv5` driver, `rivermigrate`) |
| Identity | Zitadel (OIDC). The API verifies tokens with `github.com/coreos/go-oidc/v3` |
| CLI | Go, `cobra` |
| Web | Next.js (App Router, TypeScript), Tailwind, shadcn/ui, React Flow (`@xyflow/react`), TanStack Query |
| TS API client | `@bufbuild/protobuf` + `@connectrpc/connect` + `@connectrpc/connect-web`, generated with `protoc-gen-es` via buf (check current Connect-ES docs for the right plugin set), published inside the repo as the workspace package `@yari/api-client` |
| Mobile | Expo (React Native, TypeScript, Expo Router). Focus: monitoring and approvals, not canvas editing |
| Desktop | Tauri 2 shell around the web app, plus a native tray. Only the Rust that Tauri's template and the tray need; no business logic in Rust |
| TS workspace | pnpm workspaces (`apps/*`, `packages/*`) |
| Local infra | docker compose |
| CI | GitHub Actions |

## 3. Target repository layout

```
.
├── README.md
├── Makefile
├── .gitignore
├── .editorconfig
├── .env.example
├── docker-compose.yml
├── go.mod / go.sum
├── buf.yaml
├── buf.gen.yaml
├── sqlc.yaml
├── proto/yari/v1/
│   ├── common.proto
│   ├── identity.proto
│   ├── hierarchy.proto
│   ├── access.proto
│   ├── plan.proto
│   └── audit.proto
├── gen/                       # generated Go code from proto (committed)
├── cmd/
│   ├── api/main.go            # Connect API server
│   ├── worker/main.go         # River worker
│   ├── migrate/main.go        # runs goose migrations, then River migrations
│   └── yari/main.go           # CLI (cobra)
├── internal/
│   ├── config/                # env-based config
│   ├── db/                    # pgx pool, tx helper that sets the tenant, sqlc output in db/sqlc
│   ├── authn/                 # caller identity: OIDC verification + dev header
│   ├── authz/                 # roles, permissions, Can()
│   ├── audit/                 # append-only audit writer
│   ├── api/                   # Connect handlers, one file per service
│   ├── jobs/                  # River job args and workers
│   ├── provider/              # Provider interface and shared types
│   │   ├── fake/              # in-memory provider used in tests and demos
│   │   ├── railway/           # stub
│   │   ├── vercel/            # stub
│   │   └── supabase/          # stub
│   └── orchestrator/          # graph ordering and cross-provider apply
├── db/
│   ├── init/01-roles.sql      # creates the non-superuser app role (local dev only)
│   ├── migrations/            # goose SQL migrations
│   └── queries/               # sqlc query files
├── package.json               # pnpm workspace root (scripts only)
├── pnpm-workspace.yaml
├── apps/
│   ├── web/                   # Next.js app (canvas, organization pages)
│   ├── mobile/                # Expo app (status, approvals, activity)
│   └── desktop/               # Tauri 2 shell (window + tray)
├── packages/
│   ├── api-client/            # generated TS from proto + a createClient() helper
│   └── fixtures/              # shared fake data for web and mobile
└── .github/workflows/ci.yml
```

## 4. Phases

### Phase 1: repository skeleton and tooling

- `go.mod` with the derived module path and current stable Go. If the Go version supports `tool` directives in `go.mod`, use them for `buf`, `sqlc`, `goose`, `protoc-gen-go` and `protoc-gen-connect-go`; otherwise document `go install` commands in the README.
- `.gitignore` (Go, Node, Next.js, `.env`, OS files), `.editorconfig`.
- `.env.example`:
  ```
  YARI_ENV=dev
  YARI_API_ADDR=:8080
  DATABASE_URL=postgres://yari_app:change-me@localhost:5432/yari?sslmode=disable
  MIGRATIONS_DATABASE_URL=postgres://yari:change-me@localhost:5432/yari?sslmode=disable
  ZITADEL_ISSUER=http://localhost:8081
  ZITADEL_CLIENT_ID=change-me
  NEXT_PUBLIC_API_URL=http://localhost:8080
  NEXT_PUBLIC_USE_FAKE_DATA=true
  ```
- `docker-compose.yml`:
  - `postgres`: current stable Postgres image, credentials read from env with the placeholders above, a named volume, a healthcheck, and `./db/init` mounted to `/docker-entrypoint-initdb.d`.
  - `zitadel`: under the compose **profile `auth`** so `docker compose up` works without it. Follow ZITADEL's official docker compose documentation, using a separate `zitadel` database on the same Postgres. Expose it on port 8081.
- `db/init/01-roles.sql`: creates role `yari_app` (LOGIN, NOSUPERUSER, NOBYPASSRLS) with a password taken from the compose environment. Add a comment that this file is for local development only.
- `Makefile` targets: `setup`, `up`, `down`, `migrate`, `gen` (buf generate + sqlc generate), `lint`, `test`, `build`, `api`, `worker`, `web`, `mobile`, `desktop`. Each target prints what it does.
- Root `package.json` and `pnpm-workspace.yaml` covering `apps/*` and `packages/*`.
- Verify: `make up` starts Postgres and it becomes healthy.
- Commit: `chore: repository skeleton and local infra`.

### Phase 2: database schema

Create goose migrations in `db/migrations/`. Tenancy and security rules:

- The **tenant boundary is the Organization**. Every tenant table has a non-null `organization_id` column (denormalized on purpose) and row-level security.
- Enable **and force** RLS on every tenant table. Policy: `organization_id = current_setting('yari.organization_id', true)::uuid`. On `organizations` itself the policy compares `id`.
- The app connects as `yari_app` (not the owner, not a superuser), so RLS always applies. Migrations run as the owner via `MIGRATIONS_DATABASE_URL`. Grant `yari_app` only what it needs.
- All ids are `uuid` generated by the application (UUIDv7 preferred). Timestamps are `timestamptz` with `default now()`.

Tables (tenant tables marked with T):

| Table | Columns and constraints |
| --- | --- |
| `users` (global, no RLS) | `id`, `external_subject text unique not null` (Zitadel `sub`), `email`, `display_name`, `created_at` |
| `organizations` T | `id`, `slug unique`, `name`, `created_at` |
| `principals` T | `id`, `organization_id`, `kind text check in ('human','api_key','ci','agent')`, `user_id uuid null references users` (required when kind = human), `display_name`, `created_at`; unique (`organization_id`, `user_id`) |
| `workspaces` T | `id`, `organization_id`, `slug`, `name`, `created_at`; unique (`organization_id`, `slug`) |
| `projects` T | `id`, `organization_id`, `workspace_id`, `slug`, `name`, `created_at`; unique (`workspace_id`, `slug`) |
| `environments` T | `id`, `organization_id`, `project_id`, `slug`, `name`, `protected bool not null default false`, `require_second_approver bool not null default false`, `created_at`; unique (`project_id`, `slug`) |
| `services` T | `id`, `organization_id`, `project_id`, `name`, `kind text` (web, worker, cron, postgres, redis, bucket, static, domain), `created_at`; unique (`project_id`, `name`) |
| `service_instances` T | `id`, `organization_id`, `service_id`, `environment_id`, `provider text`, `external_ref text null`, `status text`, `updated_at`; unique (`service_id`, `environment_id`) |
| `edges` T | `id`, `organization_id`, `project_id`, `from_service_id` (consumer), `to_service_id` (dependency), `created_at`; unique pair; check from != to |
| `grants` T | `id`, `organization_id`, `principal_id`, `role text check in ('owner','admin','developer','viewer')`, `scope_type text check in ('organization','workspace','project','environment')`, `scope_id uuid`, `created_by uuid`, `created_at`; unique (`principal_id`, `role`, `scope_type`, `scope_id`) |
| `connections` T | `id`, `organization_id`, `workspace_id uuid null`, `provider text`, `name`, `ciphertext bytea`, `wrapped_data_key bytea`, `kms_key_ref text`, `created_at`. Add a comment: plaintext credentials are never stored and only the credential broker (not in this scaffold) may decrypt. |
| `plans` T | `id`, `organization_id`, `environment_id`, `created_by` (principal), `status text check in ('draft','pending_approval','approved','applying','applied','failed','cancelled')`, `changes jsonb`, `cost_delta_cents bigint`, `risk text check in ('low','medium','high')`, `approved_by uuid null`, `created_at`, `updated_at` |
| `audit_events` T | `id bigserial`, `organization_id`, `occurred_at`, `principal_id`, `action text`, `scope_type`, `scope_id`, `target text`, `plan_id uuid null`, `metadata jsonb` |

- `audit_events` is **append-only**: revoke UPDATE and DELETE from `yari_app` and add a trigger that raises an exception on UPDATE or DELETE.
- Add a `SECURITY DEFINER` function `organizations_for_user(user_id uuid) returns setof uuid` (owned by the migration owner, `search_path` pinned) so the API can list a user's organizations across tenants. Grant EXECUTE to `yari_app`.
- `internal/db`: a pgx pool plus `WithTenant(ctx, pool, orgID, fn)` that opens a transaction, runs `SELECT set_config('yari.organization_id', $1, true)` and calls `fn` with the tx.
- sqlc queries in `db/queries/` for: create and list each hierarchy level, load the ancestor chain of any scope (environment -> project -> workspace -> organization in one query), list grants of a principal for a set of scopes, create and update plans, insert and list audit events.
- `cmd/migrate`: runs goose up, then River's migrations with `rivermigrate`.
- Tests (in `internal/db`, skipped when `YARI_TEST_DATABASE_URL` is unset): RLS isolation (rows of org A invisible inside a tenant tx for org B), audit UPDATE and DELETE rejected, `organizations_for_user` works.
- Verify: `make migrate`, `make gen`, `go test ./...`.
- Commit: `feat: governance schema with row-level security`.

### Phase 3: authorization

`internal/authz` holds built-in roles **in Go code** (not in the database). Permissions are string constants:

| Permission | viewer | developer | admin | owner |
| --- | --- | --- | --- | --- |
| `organization.read`, `workspace.read`, `project.read`, `environment.read`, `service.read`, `plan.read`, `logs.read` | yes | yes | yes | yes |
| `service.write`, `plan.create`, `connection.use` | | yes | yes | yes |
| `plan.apply` | | yes (see rules) | yes | yes |
| `secret.read` | | yes, except protected envs | yes | yes |
| `plan.approve`, `connection.manage`, `member.manage`, `environment.manage`, `audit.read` | | | yes | yes |
| `organization.manage` | | | | yes |

API:

```go
type Decision struct {
    Allowed          bool
    RequiresApproval bool
    Reason           string
}

// Can resolves the scope's ancestor chain, collects every grant the principal
// holds on any ancestor (grants carry down the hierarchy), and evaluates the
// permission with the environment rules below.
func (a *Authorizer) Can(ctx context.Context, p Principal, perm Permission, scope Scope) (Decision, error)
```

Rules for a **protected** environment:
1. `secret.read`: only admin and owner.
2. `plan.apply` by a developer: `Allowed: true, RequiresApproval: true` (needs an admin or owner approval).
3. `plan.apply` by admin or owner: allowed without extra approval, unless `require_second_approver` is true, in which case another principal with `plan.approve` must approve.
4. A principal of kind `agent` always gets `RequiresApproval: true` for `plan.apply` in a protected environment, whatever its role.

The highest role found on the chain wins. No grant means deny with a clear `Reason`.

- Table-driven unit tests for the permission matrix and every protected-environment rule, plus one DB-backed test for grant inheritance (grant on workspace applies to an environment below it).
- Commit: `feat: role-based authorization with environment rules`.

### Phase 4: API (proto + Connect)

- `buf.yaml` with the STANDARD lint rules. `buf.gen.yaml` (v2) with managed mode and a `go_package_prefix` override of `<module>/gen`, generating Go messages, Connect Go handlers, and TypeScript into `packages/api-client/src/gen`. `packages/api-client` exports the generated services plus `createClient(baseUrl, getAuthHeaders)` built on a fetch-based Connect transport, so web, mobile and desktop share one client.
- Proto files in package `yari.v1`:
  - `common.proto`: `enum ScopeType` (SCOPE_TYPE_UNSPECIFIED, SCOPE_TYPE_ORGANIZATION, SCOPE_TYPE_WORKSPACE, SCOPE_TYPE_PROJECT, SCOPE_TYPE_ENVIRONMENT), `message Scope { ScopeType type = 1; string id = 2; }`.
  - `identity.proto`: `IdentityService.WhoAmI` returning the user and their principals.
  - `hierarchy.proto`: messages `Organization`, `Workspace`, `Project`, `Environment` (with `protected` and `require_second_approver`). `HierarchyService` with Create and List RPCs for each level.
  - `access.proto`: `enum Role`, `Grant`, `Decision`. `AccessService` with `CheckPermission`, `GrantRole`, `RevokeGrant`, `ListGrants`.
  - `plan.proto`: `enum PlanStatus`, `enum Risk`, `PlanChange { service_name, action (CREATE/UPDATE/DELETE/NOOP enum), provider, description }`, `Plan`. `PlanService` with `CreatePlan`, `GetPlan`, `ListPendingApprovals` (plans in `pending_approval` the caller is allowed to approve, across the caller's organizations), `ApprovePlan`, `CancelPlan`, `ApplyPlan`. Approving or cancelling requires `plan.approve` and writes an audit event.
  - `audit.proto`: `AuditService.ListAuditEvents` with scope and page token.
- `internal/authn`: resolve the caller. In `YARI_ENV=dev` only, accept header `X-Yari-Dev-Subject` to impersonate a user (log a warning at startup that dev auth is on). Otherwise verify the bearer token against `ZITADEL_ISSUER` with go-oidc. Map `sub` to `users`, creating the user on first sight.
- Handlers in `internal/api`, one file per service. Every handler: authenticate, call `authz.Can`, run inside `WithTenant`, and for every mutation write an audit event **in the same transaction**. `CreateOrganization` makes the caller a human principal with an `owner` grant on the new organization. `CreateEnvironment` sets `protected = true` by default when the slug is `production`.
- `CreatePlan` builds a plan from the project's services with the fake provider (section Phase 5). `ApplyPlan` checks `plan.apply`; if `RequiresApproval` and the plan is not approved, it moves the plan to `pending_approval` and returns. Otherwise it inserts a River `ApplyPlanJob` **with `InsertTx` in the same transaction** that marks the plan `applying`.
- `cmd/api`: HTTP server with Connect handlers, CORS for `http://localhost:3000`, `/healthz`, graceful shutdown.
- Tests: handler tests for create organization (owner grant + audit event created), permission denied path, and apply on a protected environment by a developer (goes to `pending_approval`, no job inserted).
- Verify: `buf lint`, `make gen`, `go test ./...`, `make api` serves and `curl` to a Connect endpoint with the dev header works.
- Commit: `feat: connect API for hierarchy, access, plans and audit`.

### Phase 5: provider interface, fake provider, orchestrator, worker

`internal/provider/provider.go` must define exactly this shape (add doc comments, keep names):

```go
type Kind string // "web", "worker", "cron", "postgres", "redis", "bucket", "static", "domain"

type CapabilitySet map[Kind]bool

// Lease is a short-lived, operation-scoped credential issued by the broker.
// Providers never receive raw stored tokens.
type Lease interface {
    Token(ctx context.Context) (string, error)
    Scope() string
}

type OutputRef struct{ Service, Key string }

type EnvValue struct {
    Value      string
    FromOutput *OutputRef // resolved by the orchestrator from another service's outputs
    Secret     bool
}

type ServiceSpec struct {
    Name     string
    Kind     Kind
    Provider string
    Config   map[string]string
    Env      map[string]EnvValue
}

type Output struct {
    Value  string
    Secret bool // String() and logs must redact secret outputs
}
type Outputs map[string]Output

type Action string // "create", "update", "delete", "noop"
type Risk string   // "low", "medium", "high"

type Change struct {
    Service        string
    Action         Action
    After          *ServiceSpec
    Risk           Risk
    CostDeltaCents int64
    Description    string
}

type Ref struct {
    Provider   string
    ExternalID string
    Tags       map[string]string // always includes yari:workspace, yari:project, yari:service
}

type ObservedService struct {
    Ref    Ref
    Status string
    Spec   *ServiceSpec
}

type Provider interface {
    Name() string
    Capabilities() CapabilitySet
    Validate(ctx context.Context, lease Lease) error
    Plan(ctx context.Context, lease Lease, desired []ServiceSpec, observed []ObservedService) ([]Change, error)
    Apply(ctx context.Context, lease Lease, change Change) (Ref, Outputs, error)
    Observe(ctx context.Context, lease Lease, ref Ref) (ObservedService, error)
    Logs(ctx context.Context, lease Lease, ref Ref, q LogQuery) (<-chan LogLine, error)
    Metrics(ctx context.Context, lease Lease, ref Ref, q MetricQuery) ([]Point, error)
    Destroy(ctx context.Context, lease Lease, ref Ref) error
}

var ErrNotImplemented = errors.New("provider: not implemented")
```

Define `LogQuery`, `LogLine`, `MetricQuery`, `Point` minimally, plus a `Registry` mapping provider names to implementations.

- `provider/fake`: an in-memory provider supporting every Kind. `Apply` returns deterministic fake outputs: `URL` for web and static, `DATABASE_URL` (Secret: true) for postgres, using obviously fake values.
- `provider/railway`, `provider/vercel`, `provider/supabase`: stubs. `Name()` and `Capabilities()` return the real intended capabilities from the table below; every other method returns `ErrNotImplemented`. Add a TODO comment at the top of each file pointing to that provider's official API docs (find the current URL). **No network calls.**

  | Provider | Capabilities |
  | --- | --- |
  | railway | web, worker, cron, postgres, redis |
  | vercel | web, static, cron |
  | supabase | postgres, bucket |

- `internal/orchestrator`:
  - `Order(specs []ServiceSpec) ([][]string, error)`: layers of service names so that every service comes after the services its `FromOutput` refs point to. Returns a clear error on cycles and on refs to unknown services.
  - `Run(ctx, registry, leases, changes, specs)`: applies layer by layer, resolves each `FromOutput` into the consumer's env from earlier outputs before calling `Apply`, and returns all outputs. Secret values must never appear in errors or logs.
  - Tests: ordering, cycle detection, unknown ref, output passing from a fake postgres into a fake web service, and redaction.
- `internal/jobs`: `ApplyPlanJob` worker that loads the plan, runs the orchestrator with the fake provider registry, sets the plan to `applied` or `failed`, and writes an audit event. `cmd/worker` starts the River client with this worker.
- Verify: `go test ./...`; with API and worker running, create org, workspace, project, environment, then create and apply a plan through the API and see it reach `applied`.
- Commit: `feat: provider interface, fake provider, orchestrator and worker`.

### Phase 6: CLI

`cmd/yari` with cobra: `yari whoami`, `yari orgs list`, `yari orgs create <slug>`, `yari plan apply <plan-id>`. It uses the generated Connect Go client and reads `YARI_API_URL` and `YARI_DEV_SUBJECT` from the env. Commit: `feat: yari cli skeleton`.

### Phase 7: web app

Create `apps/web` with Next.js (App Router, TypeScript, ESLint), Tailwind and shadcn/ui (init with the CLI). It depends on the workspace packages `@yari/api-client` and `@yari/fixtures`. Create `packages/fixtures` first: typed fake organizations, projects, environments, services, edges, plans (including one `pending_approval` plan on production) and audit events, using the generated proto types. Design language: **calm, dark by default**, neutral grays, one accent color, generous spacing, small type. No bright multicolor styling. Use plain text provider badges ("Railway", "Vercel", "Supabase"); do not download or embed third-party logos.

Routes:

- `/` redirects to the demo canvas.
- `/o/[org]`: Organization home. Left sidebar: Projects, Connections, Members & Teams, Roles, Audit log, Usage, Settings. Only Projects has content (a grid of project cards with a mini row of service icons and "production · 4/4 services online"); the others are tidy placeholder pages that explain what will live there.
- `/approvals`: pending plans the caller can approve (same data as mobile), each with plan detail and Approve / Reject. The desktop tray links here.
- `/o/[org]/w/[ws]/p/[project]/e/[env]`: the **canvas**.
  - Top bar breadcrumb: Organization / Workspace / Project / Environment, each with a dropdown. A lock icon next to protected environments. Buttons on the right: "Agent" (disabled, tooltip "Coming soon") and "Deploy".
  - React Flow canvas with a dotted background, zoom controls bottom-left, and these fake services: `web` (Vercel, static/web), `api` (Railway, web), `worker` (Railway, worker), `postgres` (Supabase, postgres). Edges: web -> api, api -> postgres, worker -> postgres, drawn dashed.
  - Custom node card: kind icon, name, domain if any, status dot with label (Online, Sleeping, Deploying, Failed), provider badge in a corner.
  - Clicking a node opens a right side panel with tabs: Deployments, Variables, Logs, Metrics, **Access**, Settings. Variables shows `DATABASE_URL` as "injected from postgres" with the value masked. Access shows which roles can deploy and read secrets in this environment. Other tabs are placeholders.
  - `Cmd/Ctrl+K` opens a shadcn Command palette titled "What would you like to create?" with: GitHub Repository, Database, Template, Docker Image, Function, Bucket, Volume, Empty Service. Selecting an item shows a second step "Where?" listing providers that support that kind, plus "Let yari.run choose".
  - "Deploy" opens a **Plan review** drawer: list of changes (create/update/noop), estimated monthly cost delta, risk badge, and on protected environments a notice "Requires approval from an admin". Buttons: Cancel, Request approval or Apply (fake, no API call in fake mode).
- Data: when `NEXT_PUBLIC_USE_FAKE_DATA=true`, use `@yari/fixtures`. Otherwise call the API through `@yari/api-client` with TanStack Query (wire at least `ListOrganizations` and `ListProjects`).
- Verify: `pnpm --filter web lint`, `typecheck` (add the script), `build`.
- Commit: `feat: web app with canvas, plan review and organization pages`.

### Phase 8: mobile app

Purpose: **operate and govern on the go**. The phone is where people check status and approve production deploys; it is not a canvas editor. Do not port React Flow to mobile.

- Create `apps/mobile` with Expo (TypeScript, Expo Router). Dark theme matching the web palette. It depends on `@yari/api-client` and `@yari/fixtures`. Make sure Metro resolves pnpm workspace packages (follow Expo's current monorepo guide).
- Check the current Connect-ES documentation for React Native and add whatever it requires (for example polyfills). If the Connect client cannot work in React Native as documented, stop and report instead of writing a custom HTTP client.
- Tabs and screens:
  - **Projects**: organizations and their projects with an environment status summary ("production · 4/4 services online"). Tapping a project shows its environments and a plain list of services with status dot and provider badge.
  - **Approvals**: the inbox from `ListPendingApprovals`. Plan detail shows changes, cost delta, risk, environment (with lock if protected) and who requested it. Buttons **Approve** and **Reject** (calls `CancelPlan`), each behind a confirmation sheet.
  - **Activity**: audit feed for the selected organization.
  - **Settings**: API URL, dev subject (dev builds only), sign out.
- Auth: in dev, the dev subject header only. Add a typed `auth` module with a TODO for Zitadel OIDC with PKCE, and store any future token with `expo-secure-store`, never AsyncStorage.
- Notifications: a `notifications` module with an interface (`registerDevice`, `onApprovalRequested`) and a no-op implementation. No push service is configured in this scaffold.
- Fake data by default via `EXPO_PUBLIC_USE_FAKE_DATA=true`.
- Verify: `pnpm --filter mobile lint`, `typecheck`, and `npx expo export --platform android` (or the current equivalent bundle check) succeed. Running on a device or simulator is not required in CI.
- Commit: `feat: mobile app for status, approvals and activity`.

### Phase 9: desktop app

Purpose: a native window and a **tray** so yari.run is always one click away and approval requests surface as system notifications. The UI itself is the web app; do not build a second UI.

- Create `apps/desktop` with Tauri 2 (current stable). The main window loads the web app: `http://localhost:3000` in dev, a configurable URL for production builds (`YARI_WEB_URL` at build time).
- Security: restrict navigation to the configured web origin and open any other link in the system browser. Grant the remote web content **no** Tauri IPC capabilities in this scaffold. Keep the default content security settings strict.
- Tray menu (native side): "Open yari.run", "Pending approvals: N" (N from fake data for now, with a TODO to poll `ListPendingApprovals` through the API), "Quit". Clicking a pending item opens the window on the approvals route.
- A native notification is shown at startup when fake pending approvals exist, to prove the notification path works.
- Keep Rust to what the template and tray require. No business logic, no credential handling, no direct provider calls in Rust.
- Verify: `cargo check` in the Tauri crate and `pnpm --filter desktop tauri build --debug` on the agent's machine if its system dependencies are available (document the Linux, macOS and Windows prerequisites from the Tauri docs in the README). Code signing and installers are out of scope.
- Commit: `feat: desktop shell with tray and notifications`.

### Phase 10: CI and README

- `.github/workflows/ci.yml` on pull requests and pushes:
  - Go job: Postgres service container, run migrations, `go vet`, `go test ./...`, `buf lint`, check that `make gen` produces no diff.
  - Web job: pnpm install, lint, typecheck, build for `apps/web` and `packages/*`.
  - Mobile job: lint and typecheck for `apps/mobile`.
  - Desktop job: on Ubuntu, install Tauri's documented Linux dependencies and run `cargo check` for `apps/desktop`. Full bundles stay manual for now.
  - Cache Go modules, the pnpm store and the Cargo registry.
- Write `README.md` (section 5). Commit: `docs: readme` and `ci: github actions`.
- Push `scaffold/initial` and open a pull request titled `Initial scaffold` with a summary of what each phase delivered and how to run it.

## 5. README.md requirements

Write it for a developer seeing the repo for the first time. Sections, in order:

1. **yari.run** title and the tagline "Ship software peacefully, on any cloud."
2. **What it is**: one short paragraph (control plane, BYOC, never hosts workloads) and the three pillars as a short list.
3. **Status**: pre-alpha. This is the MVP scaffold; real provider adapters are not implemented yet (Railway, Vercel, Supabase come first).
4. **Architecture**: a Mermaid diagram showing the web app, mobile app, desktop app, CLI and (future) agent all calling the one Connect API through the shared client; API and worker sharing Postgres; worker -> orchestrator -> provider adapters -> provider APIs; Zitadel for identity; the credential broker drawn as a future component. One sentence on why everything goes through one API.
5. **Core concepts**: the hierarchy (Organization -> Workspace -> Project -> Environment -> Service) and a short glossary of every domain term in section 1.8.
6. **Repository layout**: the tree from section 3 with one line per folder.
7. **Prerequisites**: Go, Node, pnpm, Docker, plus Rust and the Tauri system dependencies for desktop, and Expo tooling for mobile, with the versions you used.
8. **Quickstart**: copy `.env.example` to `.env`, `make up`, `make migrate`, `make gen`, `make api`, `make worker`, `make web`, then open `http://localhost:3000`. Include a curl or CLI example using the dev subject header. Explain the optional `auth` profile for Zitadel. Then a short subsection each for **Mobile** (`make mobile`, Expo Go or a simulator, fake data by default) and **Desktop** (`make desktop`, Tauri prerequisites per OS).
9. **Clients**: one short paragraph per client stating its purpose: web is the full workspace (canvas, governance), mobile is status, approvals and activity, desktop is the web app in a native window with a tray and notifications.
10. **Make targets**: a table.
11. **Code generation**: proto is the single source of truth; how buf and sqlc are run; generated code is committed and CI checks it is up to date.
12. **Security model**: tenant isolation by Organization with forced RLS, the non-superuser app role, append-only audit log, roles and protected-environment rules (summarize the table from Phase 3), credentials only as ciphertext and leases, and "never commit secrets".
13. **Roadmap**: MVP (canvas, Railway, Vercel, Supabase adapters, edges with injected variables, logs, rollback, governance), then unified logs and metrics, real push notifications and OIDC sign-in on mobile and desktop, then the AI agent.
14. **Contributing**: branch naming, Conventional Commits, run `make lint test` before a PR.
15. **License**: "To be decided." Do not add a LICENSE file.

Keep it clear and concrete. No marketing fluff, no em dashes.

## 6. Definition of done

- [ ] All ten phases committed on `scaffold/initial`, pull request opened.
- [ ] `make up && make migrate && make gen && make test && make build` succeeds from a fresh clone.
- [ ] `pnpm install` at the root, then lint, typecheck and build succeed for `apps/web` and `packages/*`; lint and typecheck succeed for `apps/mobile`; `cargo check` succeeds for `apps/desktop`.
- [ ] Web, mobile and desktop all use `@yari/api-client`; none of them calls a provider or the database directly, and the desktop shell grants no IPC capabilities to remote content.
- [ ] `buf lint` passes and `make gen` leaves no diff.
- [ ] RLS, audit append-only, authz matrix, protected-environment rules and orchestrator tests exist and pass.
- [ ] No real secrets, no third-party logos, no network calls to providers, no services outside section 2.
- [ ] README covers every section in section 5.

When finished, reply with: the PR link, the tool versions used, anything you could not do as specified and why, and any decision you had to make that this prompt did not cover.
