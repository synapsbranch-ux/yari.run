# Prerequisites

Last checked: 2026-12-13. Sami owns the yari.run domain (P6). No credential has been provided yet, so nothing could be verified with an API call. Sami said on 2026-12-13 that the rest cannot all come right away; work continues on everything that does not need them.

Rule: a missing prerequisite blocks the tasks that need it. It is never replaced by a simulation. M1 needs none of these and goes ahead now.

## How to provide secrets

Never paste a token, key or password into a chat, an issue, a commit or a file in this repository.

1. **For agent work sessions** (verification, contract tests run by hand): add each value as an environment variable of a cloud environment for this project (Project settings, Cloud environment, Add cloud environment). New sessions pick them up. The variable names are in the table below.
2. **For contract tests and the real-model test** (`make contract`): the same cloud environment variables. The project uses no hosted CI and no GitHub Actions secrets (D-027).
3. **For production** (M6): the values go into the production secret store (Railway variables for the services, the broker's KMS for Connection secrets). Locally they live only in the gitignored `.env`. Secrets yari.run generates itself, such as `YARI_TERMINAL_SECRET` (the key the sandbox terminal keys and tickets are derived from, at least 32 characters, `make setup` creates one), need nothing from Sami and go to the same store.

Use dedicated **test** accounts, teams or organizations for P1 to P3: contract tests create and destroy real resources there.

## Status

| ID | Item | Used for | Blocking for | Env var names | Read-only verification call | Status |
| --- | --- | --- | --- | --- | --- | --- |
| P1 | Railway account and a team (workspace) token for a test team | Railway adapter, contract tests, the film | M2 | `RAILWAY_TEST_TOKEN`, `RAILWAY_TEST_TEAM_ID` | GraphQL query on `https://backboard.railway.com/graphql/v2` listing the team's projects | Missing |
| P2 | Vercel account and access token scoped to a test team; OAuth integration later (M3) | Vercel adapter | M2 | `VERCEL_TEST_TOKEN`, `VERCEL_TEST_TEAM_ID` | `GET https://api.vercel.com/v2/user` and list projects of the team | Missing |
| P3 | Supabase account, personal access token, a test organization | Supabase adapter | M2 | `SUPABASE_TEST_ACCESS_TOKEN`, `SUPABASE_TEST_ORG_ID` | `GET https://api.supabase.com/v1/organizations` | Missing |
| P4 | A GitHub organization for tests, and permission to register a GitHub App on it; a small test repo | Repo deploys, Code mode, PRs | M2 | `GITHUB_TEST_ORG`; the App id and private key are created in M2-07 and stored in the secret store | `GET /orgs/{org}` with the session's GitHub access | Missing |
| P5 | Model provider key (Anthropic and/or OpenAI, Google for Gemini CLI), set only in LiteLLM's environment | Agent sessions with every harness (D-030) | M4 | `ANTHROPIC_API_KEY`, `OPENAI_API_KEY` (LiteLLM container only) | List models on the provider API | Missing |
| P6 | Domain with DNS control, including a wildcard for previews: **yari.run, owned by Sami (2026-12-13)** | Production, preview URLs | M6 (M4 previews can use a staging subdomain once the domain exists) | `YARI_DOMAIN`, DNS provider token if DNS is automated | DNS lookup of a test record Sami creates | Domain owned; DNS access not yet shared (needed by M4 previews and M6) |
| P7 | Linux VM with nested container support where gVisor `runsc` installs (for example Hetzner or DigitalOcean), SSH access for setup | Agent sandboxes in production | M4 | `SANDBOX_HOST`, SSH key added as a secret | `runsc --version` and `docker run --runtime=runsc hello-world` on the host | Missing |
| P8 | Email sending provider (for example Resend) with a verified sender domain | Invitations, approval emails | M3 | `RESEND_API_KEY`, `YARI_EMAIL_FROM` | List domains, check the sender domain is verified | Missing |
| P9 | Firebase project (FCM) for Android push; Apple Developer account for iOS push and builds | Mobile push | M5 (iOS can be a recorded gap) | `FCM_SERVICE_ACCOUNT_JSON` (secret store only), `APPLE_TEAM_ID` | FCM dry-run send | Missing |
| P10 | AWS account for KMS (one symmetric key, an IAM role for the broker), **or** approval to self-host OpenBao Transit | Credential broker key management | M2 | AWS: `YARI_KMS_KEY_ARN` plus a role for the broker (no long-lived keys in production). OpenBao: none from Sami | Broker key tests against OpenBao 2.7.3 | Done 2026-12-13: Sami chose self-hosted OpenBao (D-022) |

## Budgets to agree (not credentials, but they block spending)

The brief says to stop before spending money beyond free or agreed tiers. These need a number from Sami:

| ID | Budget | Why | Needed by |
| --- | --- | --- | --- |
| B1 | Railway plan for the test team and for hosting yari.run itself | Contract tests and production run real services | M2 (tests), M6 (production) |
| B2 | Monthly cap on model spend (nightly agent test, development, film) | Real-model sessions cost money | M4 |
| B3 | Sandbox VM monthly cost | Always-on host | M4 |
| B4 | Domain purchase | Not needed: Sami owns yari.run | |
| B5 | Apple Developer Program fee, if iOS is wanted now | iOS push and builds | M5 |
