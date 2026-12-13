# Security, observability and recovery

[Gate rules](README.md) · [MVP release](../implementation/06-release.md)

## Access and data review

Keep session identity and authorization in Go. Use a reviewed Argon2id implementation or approved OIDC configuration, rotated sessions, secure HttpOnly cookies in production, an explicit SameSite policy, CSRF checks and rate limits. Keep private engine, job and admin functions protected in single-user deployments too.

Run the matrix below against every applicable route, stream, job and tool with synthetic identities. Check responses, persistence, caches, audit and outbound request counts. All expected denials must have zero unauthorized data, actions or provider calls.

| Actor or condition | Expected behavior |
| --- | --- |
| Anonymous, expired or revoked session | No private access. Close existing streams on revocation. |
| Learner accessing another learner's object | No data, private existence signal or observable side effect on the object. |
| Owner in practice | Only permitted training actions on the current revision. Record assistance. |
| Owner in an independent test | Block hints, evaluations, answers and indirect assistance across tabs. Allow submitting moves and retrieving authorized state. |
| Learner and administrator | Learner cannot use admin functions. Admin actions require the correct role and an audit record. Operational access does not imply access to private conversations. |
| Revoked consent or deleted source | Cancel pending work, invalidate retrieval and prevent subsequent generation. Apply documented provider deletion procedures where supported. |
| External games | Accept only completed games with processing rights. Refuse live feeds and outbound move submission. Keep online imports off when the deployment disables them. |

Document retention, export, correction, erasure and backup expiry per data class. Test export completeness and ownership with two accounts. Delete source data and verify dependent summaries, search entries, personal evidence, sessions and caches against the deletion policy. Recompute affected estimates. Record any retained audit fields and their expiration.

## Operational evidence

- Use structured `slog` and OpenTelemetry across request, queue, engine and provider boundaries. Include correlation ID, operation, status, duration and bounded error category. Avoid user IDs in metric labels. Restrict access to traces, admin CLI and optional Prometheus/Grafana.
- Track latency and failures by route, queue age and retries, engine pool saturation and restarts, CPU and memory, provider usage and spend, denials, validation errors and backup age. Set numeric alert thresholds and an owner in deployment configuration.
- Inject a provider timeout, stalled job and engine failure. Require an observable signal and linked recovery procedure for each within two configured collection intervals after the alert threshold. Scan logs, traces, metrics and build outputs for seeded secret and personal-data markers. Require zero matches.
- Run secret, dependency and image scans on the candidate. Keep an inventory of versions, sources, licenses and permissions including engine redistribution, board art and lesson content. Block on exposed credentials, unresolved critical or high severity findings in shipped components or missing distribution rights.

## Recovery gate

Declare the maximum acceptable data loss interval and maximum time to restore service before the drill. Record backup frequency and location, encryption, key access, operator and rollback sequence. Keep deletion records needed for recovery available independently of the restored snapshot.

1. Save a checkpoint manifest of games, histories, evidence, course progress, scheduled reviews and pending jobs. Back up PostgreSQL and any required file volumes.
2. Commit more test data and a deletion. Interrupt services. First test normal restart with intact volumes and require all committed transitions to survive.
3. Separately restore the backup into an isolated environment with workers and external calls paused. Verify checkpoint checksums and reconcile later deletions before enabling reads or jobs.
4. Resume work and replay the access matrix. Require zero resurrected data, duplicate effects or missing checkpoint records except reconciled deletions. Compare actual checkpoint age at failure and elapsed recovery time with both declared limits. Save the redacted drill report.
