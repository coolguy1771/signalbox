# OWASP cheat sheets

How the code follows the [cheat sheets](https://cheatsheetseries.owasp.org/), and
what is still missing.

| Cheat sheet | What the code does | Where |
|---|---|---|
| REST Security | Fixed token algorithms; issuer, audience and expiry checks; `415` for a wrong content type; response headers; health and profiling on separate listeners | core `internal/auth`, `internal/httpapi`; sdk `diag` |
| Authorization | Denies by default. The permission comes from the specification, and a handler checks the resource again. A condition that cannot be evaluated grants nothing | core `internal/authz` |
| Multi-Tenant Security | Row-level security. Tenant and principal are set per transaction. A hidden object and a missing one get the same `404` | core `internal/postgres`, migrations |
| Input Validation | Every request is validated against its specification before a handler runs | core `internal/httpapi` |
| Error Handling | RFC 9457 problems with stable codes. Internal and provider messages go to the log only | core `internal/httpapi` |
| Logging | JSON with trace IDs. Sensitive keys are redacted. Query strings and headers are not logged | sdk `telemetry` |
| SSRF Prevention | A client reaches one origin, follows no redirect and checks the address after DNS resolution | sdk `egress` |
| Database Security | Separate login per service with no rights until it switches role; parameterized queries | core `internal/postgres` |
| Secrets Management | Secrets come from files or variables that are cleared after reading. A `Secret` does not print | sdk `credential`; core `internal/config` |
| Denial of Service | Body limit, timeouts, page limits, rate limit per caller | core `internal/httpapi` |
| Microservices Security | Workers have their own identity and zone. Core signs each decision, and the worker verifies it before it uses a credential | core `internal/decision`; sdk `decision` |
| Docker Security | Distroless image, non-root user, pinned digests | `Dockerfile` |
| CI/CD Security, Software Supply Chain Security | Actions pinned by commit, read-only token by default, vulnerability check, 7-day update cooldown. Releases have signed checksums, SBOMs and provenance | `.github`, `.goreleaser.yaml`, `default.json` |

## Not done yet

The design requires each of these in milestone 1 (`docs/design.md`, section 14). The
code does not do them yet.

| Requirement | Design section | Current state |
|---|---|---|
| Credential vault | 2, 7 | Workers read credentials from files, which suits `SERVICE` mode and development only. `credential.Source` is the place for a vault client |
| Decision signer with a key in an HSM or KMS | 6, "Decision signing and user intent" | Core signs decisions itself |
| Vault checks of intent tokens and approval assertions | 6, "Decision signing and user intent" | Not started; needs the vault |
| Mutual TLS between zones, with worker session tokens bound to the certificate | 2, "Workload authentication" | Listeners support TLS with a server certificate only |
| Account binding at enrollment: PKCE, bound `state`, one principal per provider account | 7, "Enrollment" | Not started |
| `allowed_refs` and constrained inputs for pipeline runs | 6, "Pipeline refs and inputs" | Not started |
| No credentials in URLs; 15-minute user tokens | 9 | Query strings are not logged. Rejecting tokens in them and the lifetime limit are not started |
| Authenticated or single-use log downloads with safe response headers | 9, "Logs" | Not started |
| Audit records for denied requests | 6, "Decisions and review" | Only allowed requests are recorded |
| Append-only, hash-chained audit with an external write-once copy | 13, "Reference database" | Not started |
| Forced row-level security and transaction-scoped tenant settings | 13, "Reference database" | Row-level security is in place; to be checked against the new rules |
| Installation-wide rate limits | 13, "Operations" | Counted per process. An installation limit belongs in the gateway |
