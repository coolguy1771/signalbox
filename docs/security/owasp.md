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

- The credential vault. Workers read credentials from files, which suits `SERVICE`
  mode and development only. `credential.Source` is the place for a vault client.
- Mutual TLS between services. Listeners support TLS with a server certificate.
- Rate limits are counted per process. An installation limit belongs in the gateway.
- Audit records for denied requests.
