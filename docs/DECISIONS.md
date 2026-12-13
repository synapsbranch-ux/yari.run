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
