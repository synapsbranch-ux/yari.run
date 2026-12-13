# Threat model: credential broker

Status: draft for Sami's review, 2026-12-13. No real provider token is stored before this document is reviewed (PLAN M2-01).

## 1. What the broker protects

| Asset | Where it lives | Worst case if exposed |
| --- | --- | --- |
| Provider credentials in Connections (Railway, Vercel, Supabase tokens, OAuth refresh tokens) | `connections.ciphertext`, encrypted with a per-Connection data key | An attacker controls customer infrastructure and data on that provider |
| GitHub App private key | Broker secret store, never in the database in plain text | An attacker mints installation tokens for every installed repository |
| Data keys, one per Connection | Only wrapped (`connections.wrapped_data_key`); unwrapped in broker memory for the length of one operation | That one Connection can be decrypted |
| Key encryption key (KEK) | AWS KMS key or OpenBao Transit key; never leaves the KMS | Every Connection of every tenant can be decrypted |
| Broker service credentials (KMS role, database role, caller tokens) | Production secret store, broker process environment | Depends on which; see section 5 |

## 2. Design rules (from project-instructions.md, principle 3)

1. **Credentials never leave the broker.** The broker is the only process that can decrypt a Connection. The API, the worker, the MCP server, the client and the agent never hold a decrypted provider token.
2. **Envelope encryption with a KMS.** Each Connection secret has its own data key (AES-256-GCM), which limits the blast radius of one unwrapped key to one Connection and fits the existing `connections` columns. The data key is wrapped by the KEK in AWS KMS or OpenBao Transit. The broker unwraps it per operation and drops it after.
3. **Operation-scoped leases.** A lease binds one Connection to one Plan apply (or one read operation such as Validate, Observe or Logs), one provider and a short TTL. Every lease and every use is audited.
4. **No long-lived AWS keys.** The broker reaches KMS with an IAM role (STS, external ID); no access key pair is stored anywhere.
5. **Never printed, logged or returned.** No API returns a secret value of a Connection after it is created; logs and errors are redacted.

## 3. How the worker uses a credential without holding it

Railway, Vercel and Supabase tokens cannot be down-scoped per request, so a classic "give the worker a short-lived token" lease would still hand the raw token to the worker. Instead:

- **The broker is a credential-injecting reverse proxy.** An adapter in the worker sends its provider HTTP request to the broker's forward endpoint, with the lease secret in a header (never in the URL, D-019), the provider path and body, and without any credential. The broker checks the lease, checks that the destination host is on that provider's allowlist (for example `backboard.railway.com`, `api.vercel.com`, `api.supabase.com`), adds the `Authorization` header from the decrypted Connection, forwards the request over TLS and streams the response back.
- The worker sees responses, never the token. The adapters keep using normal HTTP clients; only their `http.RoundTripper` changes.
- Where a provider can mint short-lived credentials (GitHub App installation tokens, OAuth access tokens from a refresh token), the broker mints them, still keeps them inside the proxy path when possible, and never stores them.
- **Exception, documented:** a database connection string that an Edge injects into a consumer service (for example `DATABASE_URL` from Supabase into Railway) must reach the consumer provider as a variable value. The broker performs that write itself through the same proxy path, so the value travels broker to provider and never through the worker.

## 4. Trust boundaries and data flow

```mermaid
flowchart LR
  C["Client / CLI / MCP"] -->|"create Connection (token once, TLS)"| API
  API -->|"store request (plaintext in memory only)"| B["Broker"]
  B -->|"wrap / unwrap data key"| K["KMS or OpenBao Transit"]
  B -->|"ciphertext only"| DB[("Postgres: connections")]
  W["Worker (plan apply)"] -->|"lease request: plan id, connection id"| B
  W -->|"provider request without credential"| B
  B -->|"request + Authorization"| P["Provider API"]
  A["Agent sandbox"] -.->|"no route"| B
```

Boundaries: (1) internet to API; (2) API and worker to broker, on the private network only; (3) broker to KMS; (4) broker to provider APIs. Agent sandboxes sit on an internal network that reaches only LiteLLM and the MCP server, so they have no route to the broker at all.

## 5. Threats (STRIDE) and mitigations

| # | Threat | Mitigation | Residual risk |
| --- | --- | --- | --- |
| S1 | Something pretends to be the worker and requests a lease | Broker accepts calls only on the private network, from callers that present a per-service token (worker, API) stored in the secret store; lease requests must name a Plan that is `applying` (or an allowed read operation) and whose organization owns the Connection, checked in the database by the broker itself | A fully compromised worker can request leases for plans that are really applying; it still never sees the token |
| S2 | Attacker reuses a stolen lease id | Lease ids are random 256-bit values, bound to the caller service, expire after the operation TTL (default 15 minutes) and are revoked when the plan finishes | A lease is usable by its holder until it expires |
| T1 | Ciphertext or wrapped keys are modified in the database | AES-GCM authentication with the connection id, organization id and workspace id as associated data; a moved or edited row fails to decrypt | None known |
| T2 | Lease scope widened (other provider host, other connection) | Destination host allowlist per provider; the lease carries connection id and provider; the broker re-checks both on every forwarded request | Allowlists must be kept current when providers change hosts |
| R1 | A decrypt cannot be traced to an actor | Every lease grant, forwarded request (method, host, path, status, never bodies) and revocation is written to the append-only audit log with the plan id and principal | Volume of audit rows; summarized per lease |
| I1 | Token leaks through logs or errors | Broker never logs headers or bodies; errors from providers are passed through with the `Authorization` header stripped; a redaction test runs on every log line in CI | A provider echoing a token in a response body; mitigated by response redaction of the known token value |
| I2 | API or worker database role reads ciphertext and wrapped keys | Separate `yari_broker` database role; the app role loses `SELECT` on `ciphertext` and `wrapped_data_key` (column privileges) | Ciphertext alone is useless without the KEK |
| I3 | Agent obtains a provider token | No network route from sandboxes to the broker; no Connection secret is ever an MCP tool output; deny list in API and MCP | None known |
| I4 | Memory disclosure in the broker host | Data keys and tokens are kept for one operation and zeroed after use where Go allows; broker runs as its own service with no shell access in production | Go cannot guarantee memory wiping; host compromise is total compromise of that host's in-flight secrets |
| D1 | Broker down blocks all applies | Broker is stateless apart from Postgres and KMS; health checks and restarts; applies fail clearly and can be retried | Short outages delay deploys |
| E1 | Broker compromise | Smallest possible code base, separate binary, no inbound internet, KMS access only through its role, dependency scanning, external review before public launch | A compromised broker can decrypt any Connection while it runs; KMS audit logs (CloudTrail or OpenBao audit) show it |
| E2 | KMS credential stolen | IAM role assumable only by the broker's runtime identity with an external ID; key policy allows only `Encrypt`, `Decrypt`, `GenerateDataKey` for that role; CloudTrail alarms on unusual use | Depends on the hosting provider's identity features (see open question 1) |

## 6. Key lifecycle

- **Data key per Connection**, created with `GenerateDataKey` (KMS) or `datakey/plaintext` (OpenBao Transit) each time a secret is stored or rotated.
- **Rotation of the KEK:** KMS automatic yearly rotation, or `rotate` on the Transit key; old versions still decrypt. A job rewraps data keys with the newest version.
- **Rotation of a Connection:** the user pastes a new token or re-runs OAuth; the broker validates it with a read-only call before replacing the ciphertext. The old ciphertext is overwritten, not kept.
- **Revocation:** deleting a Connection deletes its row and revokes outstanding leases immediately; where the provider supports it, the UI links to revoking the token on the provider side too.

## 7. Implementation checklist (M2-02 to M2-06)

- [x] `cmd/broker`: separate binary, its own database role and service tokens (`internal/broker/server`)
- [x] API, worker, MCP server and CLI do not link the key code (test on `go list -deps`)
- [x] `yari_broker` database role and column privileges migration (00006), with a test that the app role is denied
- [x] Envelope encryption with associated data (`internal/broker/keys`), integration test against a real OpenBao Transit 2.7.3 (local container, and in CI)
- [x] Lease store with plan checks, TTL, caller binding, revocation, audit rows (`internal/broker/store`)
- [x] Lease HTTP API in `cmd/broker`, leases bound to the calling service
- [x] Forwarding proxy with per-provider host allowlist, HTTPS only, no redirects followed, streaming response redaction
- [x] `provider.Lease` exposes only a broker `RoundTripper`; the worker gets per-plan leases from the broker and revokes them when the apply ends
- [x] Redaction test over broker logs and responses (`internal/broker/server`)
- [x] Data key rewrap job (`broker rewrap`, tested across a real Transit key rotation)

## 8. Open questions for Sami

1. **KMS choice (P10):** AWS KMS with an IAM role needs the broker to run where it can assume a role without a stored key (for example through OIDC workload identity). Railway does not offer that today as far as I know (unverified), so on Railway the broker would need either an access key pair (forbidden by principle 3) or **OpenBao Transit self-hosted next to it**. Recommendation updated from D-006: **OpenBao Transit**, self-hosted, unless the broker runs on AWS.
2. External security review before public launch: who and when.
