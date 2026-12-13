# Isolated deployment and recovery

[Phase 6](../implementation/06-release.md) · [Measured checks](rehearsal.md) · [Operations](operations.md)

## 6.3 HTTPS installation

Use the [override](../../compose.production.yaml) only on an isolated host until release approval. The following example keeps both listeners on loopback. Use Compose with support for `!override`. The rehearsal used Compose 5.8.1. Use a new project and empty volume for a fresh installation. Supply a dedicated directory outside the checkout with mode 0700. Put three independently generated long random passwords in files named `bootstrap`, `migration` and `runtime`. Keep only a matching certificate chain and key in `tls/fullchain.pem` and `tls/key.pem`. Grant read access to the relevant container identities through restrictive ACLs or through file mounts under a private parent directory. PostgreSQL uses UID 70 after startup, Go uses 65532 and Nginx uses 101. Do not mount the parent directory.

```sh
export COMPOSE_PROJECT_NAME=mentor64tls
export COMPOSE_FILE=compose.yaml:compose.production.yaml
export RELEASE_SECRETS=/path/to/private/rehearsal
export HTTP_PORT=18091 HTTPS_PORT=18443
export WEB_ORIGIN=https://127.0.0.1:18443
docker compose config --quiet
docker compose up --build -d
docker compose ps -a
docker compose exec -T web nginx -t
NODE_EXTRA_CA_CERTS="$RELEASE_SECRETS/tls/fullchain.pem" node scripts/staging.mjs
```

[The staging probe](../../scripts/staging.mjs) creates and erases one synthetic user. Trust the test CA through NODE_EXTRA_CA_CERTS when using a private CA. Include the IP in the test certificate's subject alternative names. Follow the [routing contract](deployment.md). The web image writes caches and a redirect file under tmpfs at /tmp. The Go and engine filesystems are read-only. PostgreSQL owns the persistent data directory. The ingress network has no direct route to the engine. The production rehearsal override disables [online game imports](analysis.md#online-imports) and removes the API's outbound network. All service networks except web ingress are internal. No hosted key is provisioned. Keep evaluation overrides separate. To disable a separately approved provider, stop external work, remove its override, secrets and outbound access and recreate the API and worker. Retain the usage ledger. Check saved review and practice before reopening access.

[Role bootstrap](../../deploy/roles.sh) runs once on empty storage. The bootstrap user initializes PostgreSQL. Only the migration service receives the schema owner credential. The runtime role can read and modify application data and use sequences. It lacks schema creation and role administration. Never apply the override directly to a development volume. For upgrades take a verified checkpoint first, stop web, API and worker, run migrations with the schema owner and require exit zero. Start engine and application services, then web. Require readiness within 60 seconds. Keep prior compatible images and the expanded schema until the rollback window closes.

Renew before 30 days remain. Verify the replacement hostname, chain, expiry and key match offline. Retain the old pair privately, replace the files inside the mounted directory and run `docker compose exec -T web nginx -t` before `docker compose exec -T web nginx -s reload`. Verify the served serial through a new connection and repeat the probes. On failure restore the previous pair and reload. Never redirect to the incoming Host header.

## Recovery targets for the drill

Use a 15-minute checkpoint interval and a 10-minute service recovery deadline. Timestamp the checkpoint before dumping. The on-call operator keeps encrypted checkpoints off-host for 30 days with keys managed independently. Replicate deletion records separately through the last acknowledged deletion. Stop traffic, workers and external calls during restore. Reconcile all later deletions, consent changes, outstanding provider reservations and later writes before reopening. If the journal is incomplete, keep reads and jobs disabled. The rehearsal uses only disposable synthetic fixtures. A live backup location, encryption keys, replication and operator sign-off are outstanding.

## Monitoring

Run `CHECKPOINT_FILE=/private/path/to/last-verified-backup node scripts/health.mjs` on the restricted Compose host every 30 seconds. Supply the timestamp of a successfully completed, verified checkpoint. The on-call operator investigates any nonzero exit. The probe checks the database, running services, oldest queued job, stuck jobs, retries, provider uncertainty, usage and checkpoint age. Treat unreadable metrics as failures. Keep Docker access private. Use `docker compose stats --no-stream` for CPU and memory. Investigate sustained utilization above 85% of each container limit over five minutes. Never include request bodies or raw provider errors in incident reports.

- A provider warning indicates an uncertain charge or a reservation older than 90 seconds. Disable outbound generation and reconcile the ledger before resuming. Never retry a possibly billed call.
- On engine failure, inspect health, saturation and discard counts. Recreate only the engine, wait for the UCI handshake and check a known legal fixture. Saved practice stays available.
- On queue age above 60 seconds, five retries or work running for 16 minutes, check worker, engine and database health. Recover the dependency before restarting a worker. Compare durable effect IDs before replay.
- On an unreadable or stale checkpoint, pause promotion and verify storage, journal replication and a fresh restore.

The Go services emit structured request summaries and local OpenTelemetry operation spans with elapsed time, random trace ID and bounded status. Engine clients share the parent trace. Queued work starts a separate trace. The exporter omits payloads, job arguments, span events and arbitrary attributes. No external collector is enabled.

## Candidate inventory

Use a private empty directory outside Git with enough space for the six image archives and the vulnerability database. Run `SCAN_CACHE=/absolute/private/path sh scripts/scan.sh` against the running project. The [scanner](../../scripts/scan.sh) refreshes the database and inspects exported images offline without giving the scanner a Docker socket. Save the IDs, JSON findings and CycloneDX reports with the private deployment evidence. Confirm zero high and critical issues. Also review production npm dependencies, reachable Go vulnerabilities, Stockfish source distribution, chess assets and the content catalog. A component list does not confer redistribution rights.

## 6.5 Isolated fault drill

Use a disposable project with the private HTTPS configuration above. Set `COMPOSE_PROJECT_NAME=mentor64fresh`, `HTTPS_PORT=18444`, `HTTP_PORT=18092` and `WEB_ORIGIN=https://127.0.0.1:18444` before starting it. Keep ports 18093 and 18445 free. Use the same images as the candidate. Confirm all data is synthetic, disable outside access and other clients, and set NODE_EXTRA_CA_CERTS to the test CA. Run `node scripts/restore.mjs` separately from load tests.

[This drill](../../scripts/restore.mjs) stops the worker, creates a pending job and synthetic archived study rows, captures a custom pg_dump and stable row checksums, commits another move and erases a synthetic learner. It keeps authenticated encrypted copies of the dump and later erasure journal in a private temporary directory with an in-memory key. Losing the process loses that key. The temporary directory and database volumes are test artifacts. This harness cannot serve as a live backup service.

The drill stops the source, replaces the engine, resumes on its existing volume, then boots a random second project with PostgreSQL alone on a new volume. It restores in a transaction, checks 29 table manifests, reapplies the journal and verifies erasure before bringing up any API or worker. It replays the later move twice on the isolated endpoint, checks foreign access, due dates, saved history and one durable analysis, and stops the second project. Keep the restricted project and its volume for inspection. Use the [recovery gate](operations.md#recovery-gate) for independent operator review.
