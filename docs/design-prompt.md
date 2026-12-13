# Design prompt: yari.run clickable prototype

Design a high-fidelity, clickable prototype of **yari.run**, a web app that lets teams deploy and operate software on the clouds they already pay for, from one calm visual canvas, with an AI agent that works for them. Twenty-one reference screenshots are attached with this prompt; section 2b explains what to take from each one. Use realistic fake data everywhere. Deliver desktop frames at 1440 px wide and mobile frames at 390 px wide, plus a small component library.

## 1. The product in one paragraph

yari.run is a control plane, not a host. Users connect their own provider accounts (Railway, Vercel, Supabase, Backblaze B2, Resend and many more), draw their architecture on a canvas, and press Deploy. Every change becomes a **Plan** (a reviewable diff with cost and risk) before anything is applied, and production changes need an approval. Each workspace has an **AI agent** that can operate infrastructure (Ops mode) or write and ship code for the user (Code mode), always inside its own isolated sandbox and always through the same Plan and approval flow as humans. Governance (organizations, teams, roles, per-environment permissions, audit log) is a first-class part of the product, not hidden in settings.

Tagline: **"Ship software peacefully, on any cloud."**

## 2. Personality and visual direction

- **Calm, precise, quiet confidence.** The opposite of a noisy cloud console. Think of a well-organized workshop at night: dark, soft light, everything in its place.
- Inspiration for the feel: Railway's canvas (dark, dotted grid, sober cards, command palette, side panels that open without leaving the canvas). Inspiration for the structure: an Organization-first app where Projects, Connections, Teams and Roles are main navigation.
- Name: always lowercase **yari.run**. "yari" is a Japanese spear: use a simple, slim mark (a single thin diagonal stroke or a narrow pointed shape next to the wordmark). Keep it minimal.

**Color (dark theme is the default):**
| Token | Value | Use |
| --- | --- | --- |
| `bg` | #0B0C10 | App background, canvas |
| `surface` | #121319 | Cards, panels, drawers |
| `surface-2` | #181A22 | Hover, nested surfaces |
| `border` | #24262F | 1 px borders and dividers |
| `text` | #E8E9EE | Primary text |
| `text-muted` | #8C8F9C | Secondary text, labels |
| `accent` | #7C8CFF | One accent only: primary buttons, focus, selection, links |
| `online` | #3DD68C | Status online, success |
| `deploying` | #E9B949 | Status deploying, pending approval |
| `failed` | #F26D6D | Status failed, destructive actions |
| `sleeping` | #6B6F7D | Status sleeping, inactive |

Also provide a light theme variant of the three hero screens (canvas, Plan review, Code mode).

**Type:** Inter (or Geist) for UI, JetBrains Mono (or Geist Mono) for code, logs, variable names and IDs. Base size 13 to 14 px, generous line height, headings small and medium weight, never shouty.

**Shape and space:** 4/8 px spacing grid, 8 to 10 px radius, 1 px borders, almost no shadows (only a soft one on floating elements), lots of empty space. Canvas uses a faint dotted grid.

**Icons:** thin line icons (Lucide style). Service kinds have their own icon (web, worker, cron, database, bucket, email, queue, domain).

**Provider badges:** small neutral text chips ("Railway", "Vercel", "Supabase", "Backblaze B2", "Resend"). No third-party logos.

## 2b. Visual references (attached screenshots)

Twenty-one screenshots are attached: five from **Railway** (for the feel) and sixteen from **Devopness** (for the structure). Use them as references for layout, density and interaction patterns. **Do not copy either product's branding, logo, colors or exact layouts**: yari.run has its own identity (section 2). Where a screenshot conflicts with this prompt, this prompt wins.

**Railway: take the calm and the canvas**

| Screenshot | What it shows | Take | Leave |
| --- | --- | --- | --- |
| `2026-11-02 22-09-44` | Canvas of a 4-service project | Dotted dark canvas, sober service cards (icon, name, domain, status dot), the volume shown as a strip attached under its database card, the thin icon rail on the left, zoom and undo controls bottom-left, "Add" top-right, the project / environment breadcrumb with dropdowns | Add the Organization and Workspace levels to the breadcrumb, a provider chip on every card, a lock on protected environments |
| `2026-11-02 22-16-32` | Canvas with 6 services and dashed edges, one "Sleeping" | Dashed edges, free placement, the "Sleeping" status with its own icon | Label each edge with the injected variable name |
| `2026-11-02 22-16-39` | Command palette "What would you like to create?" | Centered palette over a dimmed canvas, search field on top, short list with chevrons for sub-steps | Add our second step "Where?" with providers and "Let yari.run choose" |
| `2026-11-02 22-16-53` | Side panel of a database with tabs | Panel sliding over the canvas from the right without leaving it, top tabs, secondary sub-tabs, the calm checklist ("Deployment online", "Required variables") | Our tabs are Deployments, Variables, Logs, Metrics, **Access**, Settings |
| `2026-11-02 22-09-56` | Projects list | Project cards with a mini row of service icons and "production · 4/4 services online", search with ⌘K hint, grid/list toggle, left sidebar with workspace switcher at the top | Our sidebar adds Connections, Members & Teams, Roles and Audit log as first-class items |

**Devopness: take the structure, not the look**

| Screenshot | What it shows | Take | Leave |
| --- | --- | --- | --- |
| `2026-11-06 09-47-58` | Organizations list with an auto-created personal organization | Organization as the foundation; a personal organization exists from the first second | The light theme, the purple header bar and the big empty cards |
| `2026-11-06 09-48-10` | "Create an organization" form | One-paragraph explanation of what the object is, above a short form | Keep explanations shorter and calmer |
| `2026-11-06 09-48-26` | Projects page right after creating an organization, with a toast | Success toast after creation; Projects, Credentials, Teams, Roles in the main sidebar | The bright green toast; ours is subtle |
| `2026-11-06 09-48-34` | Organization home with 4 count cards (Projects, Credentials, Teams, Roles) | Governance objects visible on the home page with counts and quick "add" actions | The four multicolor icon tiles; use our neutral style |
| `2026-11-06 09-48-44`, `09-48-51`, `09-49-24` | Empty states for Credentials, Teams, Environments | Each empty state explains what the object is for and has one clear action | Large illustrations; use a small line icon |
| `2026-11-06 09-49-01` | Roles table with plain-language descriptions | Roles described in one human sentence each | Only two roles; we have Owner, Admin, Developer, Viewer, plus the environment matrix |
| `2026-11-06 09-49-11`, `09-49-38` | Create project and create environment forms | Short forms with a sentence explaining the concept (projects contain environments, environments hold resources) | Isometric illustrations |
| `2026-11-06 09-50-19` | Environment page with tabs Resources / Credentials / Teams | **Credentials and Teams visible at environment level**, which is exactly our per-environment permissions idea | The grid of raw resource types |
| `2026-11-06 09-50-23` | Same page scrolled (Cron Jobs, Network Rules, SSH Keys) | Nothing | **Never** show grids of infrastructure primitives; our unit is the Service on the canvas |
| `2026-11-06 09-50-30` | Settings dropdown with "Archive" | Destructive actions tucked behind a settings menu | |
| `2026-11-06 09-50-36` | "Archive environment" danger page with typed-name confirmation | **Typed-name confirmation** for destructive actions and a clear explanation of the consequences | The loud red block; use a calm bordered warning with the `failed` color only on the button |
| `2026-11-06 09-50-57`, `09-53-15` | Wizards with a stepper (Credential, Region, Details, Review) | **Steppers that end with a Review step** (we use this for onboarding and connecting a provider) | Network and subnet creation themselves; yari.run never asks users to build VPCs |

## 3. Global layout

- **Top bar:** yari.run mark, then the breadcrumb **Organization / Workspace / Project / Environment**, each segment a dropdown. Protected environments (production) show a small lock. On the right: an Approvals bell with a count, an **Agent** button, a primary **Deploy** button, and the user avatar.
- **Left icon rail inside a Project:** Canvas, Code, Agent sessions, Logs, Metrics, Activity, Settings, with tooltips.
- **Organization level sidebar:** Projects, Connections, Members & Teams, Roles, Audit log, Usage, Settings.
- Keyboard shortcuts are visible in tooltips and menus (⌘K, ⌘Enter, Esc).

## 4. Fake data to use

- Organization: **Kestrel Studio** (an agency). Workspaces: **Mango Market** (client), **Harbor Clinic** (client), **Internal**.
- Project in Mango Market: **mango-shop**, environments **production** (protected), **staging**, **pr-42** (preview).
- Services in mango-shop: `web` (Vercel, static/web, mango.shop), `api` (Railway, web, api.mango.shop), `worker` (Railway, worker), `postgres` (Supabase, database), `media` (Backblaze B2, bucket), `email` (Resend, email).
- Edges: web to api (`API_URL`), api to postgres (`DATABASE_URL`), worker to postgres (`DATABASE_URL`), api to media (`BUCKET_ENDPOINT`), api to email (`RESEND_API_KEY`, masked).
- Statuses: most Online, `worker` Sleeping, one failed deployment on `api` in staging.
- Members: Sami Joseph (owner), Lina Pierre (admin), Marc Etienne (developer), Ana Ruiz (viewer, client contact), plus the **Agent** as a member with a robot-free, simple "spark" avatar and a "developer" role.
- Agent models in the picker: `claude-sonnet-5-5`, `gpt-5.5`, `local-llama` (self-hosted).

## 5. Screens to design

### 5.1 Onboarding (wizard, 4 steps, ends with Review)
1. "Welcome to yari.run". A personal organization is already created; offer "Create a team organization" as a secondary option.
2. **Connect your first provider:** a grid of providers grouped by category (PaaS, Clouds, Databases, Storage, Email...). Railway, Vercel and Supabase are available; others show a "Planned" chip. Selecting one opens the connect step: auth method (OAuth or scoped token), what scopes will be requested, and a calm warning when a provider only offers account-wide tokens.
3. **Create a project:** start from a GitHub repo, a template, or "Describe what you want to build" (Code mode).
4. **Review:** summary of what will be created, then "Create project".

### 5.2 Organization home
Projects grid: each card has the project name, a short description, a mini row of service-kind icons, provider chips, and a footer like "production · 6/6 services online". Search, sort, grid/list toggle, "New project".

### 5.3 Connections (Provider Catalog)
List grouped by category with search and filters. Each row: provider name, kinds it supports, auth method, status chip (Connected, Available, Planned), and which workspaces use it. A connected provider shows its scope and "Last validated 2 h ago". Planned ones have a disabled "Connect" and "Notify me".

### 5.4 Members & Teams, Roles
- Members table: name, kind (Human, API key, CI, Agent), role, scope (Organization, Workspace, Project or Environment), last active.
- **Environment permissions matrix** for mango-shop: rows Owner, Admin, Developer, Viewer, Agent; columns Deploy, Read secrets, Approve, Run agent; per environment tabs (production, staging, pr-42). Production clearly stricter (developers and the agent need approval, cannot read secrets).
- Roles page: the four built-in roles with plain-language descriptions.

### 5.5 Canvas (hero screen)
- Dotted canvas with the six services and dashed edges labeled with the injected variable names.
- **Node card:** kind icon, service name, domain (if any), status dot with label, provider chip in the corner. A volume or storage attachment shows as a small strip under its card.
- One node (`api` on staging) shows a subtle **drift** badge: "Changed outside yari.run". Hover explains and offers "Review drift".
- Bottom-left: zoom, fit, undo/redo. Top-right of canvas: "Add" (opens the command palette).
- Environment switch keeps the same graph but changes statuses and variables.

### 5.6 Command palette (⌘K)
Step 1 "What would you like to create?": GitHub Repository, Database, Bucket, Email, Queue, Search, Template, Docker Image, Function, Volume, Empty Service.
Step 2 "Where?": providers that support that kind, connected ones first, planned ones with "Coming soon", plus **"Let yari.run choose"** with a one-line reason (for example "Supabase: fits the free tier, same region as api").

### 5.7 Service side panel
Opens from the right over the canvas. Header: icon, name, provider chip, status, environment. Tabs:
- **Deployments:** list with commit message, author (human or agent), time, status, and a "Rollback" action.
- **Variables:** table; injected values show "injected from postgres" with a link icon and masked value; "Reveal" requires permission and re-authentication.
- **Logs:** live monospace stream with level filters and search.
- **Metrics:** three small charts (requests, latency, memory).
- **Access:** who can deploy, read secrets and approve for this service in this environment.
- **Settings:** with a Danger zone; destructive actions require typing the service name.

### 5.8 Plan review drawer (hero screen)
Opened by **Deploy**. Shows:
- A summary line: "4 changes across 3 providers".
- Changes grouped by provider, each with an action chip (Create, Update, Delete, No change) and a one-line description.
- **Estimated monthly cost delta** (for example "+$7.00 / month") and a **risk** chip (Low, Medium, High).
- On production: "Requires approval from an admin" with the approvers listed.
- Buttons: Cancel, and either **Apply** or **Request approval**.
- Also design the following states: applying (progress per provider in dependency order, like "1. postgres, 2. api and worker, 3. web"), applied (calm success), and failed (what failed, and "Ask the agent to fix").

### 5.9 Approvals
Inbox listing pending plans: environment with lock, who requested it (human or Agent badge), changes count, cost, risk, time. Detail view mirrors the Plan review, with **Approve** and **Reject** behind a confirmation. Empty state: "Nothing waiting. Everything is calm."

### 5.10 Agent panel (Ops mode)
Opened by the **Agent** button from the canvas, as a right drawer:
- Header: model picker, **budget meter** ("$0.84 of $2.00"), sandbox status line ("Isolated sandbox · 2 vCPU · 2 GB · expires in 42 min · network: model gateway and yari only").
- Goal input with suggestions ("Why is api failing on staging?", "Add a staging copy of postgres").
- **Timeline** of steps: agent messages, actions with a location chip (**Sandbox** or **yari**), collapsible observations (logs, command output), **guardrail** refusals (for example "Blocked: agents cannot delete databases"), and **Plan cards** that open the Plan review drawer.
- Follow-up message box and a **Stop** button.
- Final state: "Waiting for approval on production" with a link to Approvals.

### 5.11 Code mode (hero screen)
Project → **Code** tab. For users who want to build their app with the agent and let it deploy for them.
- **Start state:** a large, calm prompt "Describe what you want to build" with example chips ("A shop with Stripe checkout", "An API with Postgres and email"), and a repo selector for existing projects.
- **Working state, three panes:**
  - Left: file tree, plus a **Changes** section listing modified files.
  - Center: read-only file viewer with syntax highlighting, switching to a **diff view** for changed files.
  - Right: agent chat and timeline (same components as the Agent panel), with the model, budget and sandbox status.
  - Bottom drawer: **Terminal output** of the agent's commands (read-only, monospace).
  - A toggle opens a **Preview** pane: a browser frame showing the running app at `mango-shop-7f3a.preview.yari.run` with a "Private" lock chip.
- Top bar of the tab: repo and branch (`yari/session-7f3a`), session status, and actions **Open PR**, **Deploy to preview (pr-42)**, **Promote to production** (which opens a Plan review with approval).
- Show a moment where the agent proposes adding a database: a Plan card "Add postgres on Supabase and connect it to api", which, once accepted, makes a new node appear on the canvas.

### 5.12 Audit log
Filterable table: time, actor (human, API key, CI or Agent, with icons), action, target, environment, linked Plan or Agent Session. Agent rows link to the session timeline. An "Export" button.

### 5.13 Usage
Agent credit spend per workspace and per model (simple bar chart), list of recent Agent Sessions with mode (Ops or Code), duration, cost and outcome.

### 5.14 Mobile (390 px)
Bottom tabs: **Projects**, **Approvals**, **Agent**, **Activity**, **Settings**.
- Projects: list with status summaries; tapping a project shows environments and a plain list of services (no canvas).
- Approvals: inbox and a detail sheet with Approve / Reject (confirmation sheet).
- Agent: list of sessions and a live timeline with Stop and a reply box.
- A lock-screen style notification mock: "Agent is waiting for approval on mango-shop production".

### 5.15 Desktop tray (small mock)
A menu bar dropdown: "Open yari.run", "Pending approvals: 2", "Agent sessions running: 1", "Quit".

## 6. Flows to make clickable

1. **Deploy to production with approval:** Canvas → Deploy → Plan review (production, Request approval) → mobile notification → mobile approval → back on desktop, applying → applied, node statuses update.
2. **Agent fixes a failed build:** failed `api` node on staging → "Ask the agent" → Agent panel timeline (reads logs in yari, edits build config in Sandbox, reruns) → Plan card → apply on staging (no approval needed) → Online.
3. **Build with Code mode:** Code tab start state → describe the app → agent works (files appear, terminal output, preview opens) → agent proposes adding postgres (Plan) → Deploy to preview → Promote to production → Plan review with approval.
4. **Onboarding:** sign up → connect Railway → create project from a repo → Review → canvas.

## 7. States to include

Empty states (no projects, no connections, nothing to approve), loading skeletons, an error state with a clear next step, drift, an agent **budget exhausted** state ("This session reached its $2.00 budget. Raise it or start a new session."), and a "provider planned, not supported yet" state with a docs link.

## 8. Microcopy tone

Short, calm and specific. Say what will happen and what it costs. Never alarming, never cute. Examples:
- "4 changes across 3 providers. About +$7.00 per month."
- "Production is protected. An admin needs to approve this."
- "The agent works in its own sandbox. It cannot see your provider keys."
- "Nothing waiting. Everything is calm."

## 9. Accessibility

WCAG AA contrast on the dark and light themes, visible focus rings in the accent color, status never shown by color alone (always a label or icon), keyboard reachable palette, drawers and tabs.

## 10. Do not

- Do not show grids of raw infrastructure primitives (subnets, SSH keys, VPC wizards).
- Do not use bright multicolor styling, gradients everywhere or heavy shadows.
- Do not use real company logos; use neutral text chips.
- Do not hide teams, roles or approvals in settings.
- Do not add marketing copy inside the app.

## 11. Deliverables

1. Desktop frames for every screen in section 5 and every state in section 7.
2. Mobile frames for section 5.14.
3. Clickable prototype links for the four flows in section 6.
4. A component library: Button (primary, secondary, ghost, destructive), Chip (status, provider, action, location), Status dot, Node card, Edge label, Breadcrumb with dropdowns, Tabs, Drawer, Side panel, Command palette, Timeline item (message, action, observation, guardrail, plan card), Plan change row, Budget meter, Table, Toast, Empty state, Confirmation dialog with typed name.
5. The color and type tokens from section 2, in dark and light.
