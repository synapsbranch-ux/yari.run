# Progress

## Open questions for Sami (blocking)

Asked 2026-12-13. See `PREREQUISITES.md` for details and how to provide secrets safely.

1. Provide P1 to P4 and P10 (Railway, Vercel, Supabase test accounts, GitHub test org, AWS KMS or OpenBao): they block M2.
2. Set budgets B1 to B5 (Railway plan, monthly model spend cap, sandbox VM, domain, Apple fee).
3. P5, P7, P8, P9 are needed later (M3 to M5) and can come after the M2 items.

M1 does not depend on any of these and proceeds now.

## Log

### 2026-12-13
- M0 started. Read the source docs, the existing repository (scaffold PR #1, prototype) and the earlier planning thread (it only asked questions, no plan to merge).
- Baseline: `go build ./...`, `go vet ./...`, `go test ./...` pass. No CI workflow exists. 37 forbidden markers in non-test code (mostly adapter stubs).
- Wrote `PLAN.md`, `PREREQUISITES.md`, `DECISIONS.md`, this file. Copied source docs and references into `docs/`.
- All prerequisites missing; asked Sami.
- Sami owns yari.run (D-007) and will send the other prerequisites over time (D-008). M1 starts.

## Milestones

| Milestone | Status | Pull request |
| --- | --- | --- |
| M0 plan and prerequisites | In review | see below |
| M1 foundation | Not started | |
| M2 integrations | Blocked on P1 to P4, P10 | |
| M3 governance | Not started | |
| M4 agent | Not started | |
| M5 clients | Not started | |
| M6 production | Not started | |
| M7 film | Not started | |

## Screens checked (M5)

Filled in during M5, one row per screen and state of design-prompt section 5 and 7, ticked only after the screenshot has been reviewed.
