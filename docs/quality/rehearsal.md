# MVP rehearsal

[Phase 6](../implementation/06-release.md) · [Decision rules](README.md) · [Operations](operations.md)

## 6.1 Progress

The [ledger query](../../db/queries/academy.sql) computes delayed recall only when an unaided exercise starts at least 24 hours after the immediately preceding answer for the same learner, course and concept. A slow answer on an immediate retry cannot qualify. This reporting interval is a development assumption. The [replay](../../internal/student/skill.go) keeps comparable controls separate and counts correct independent decisions separately from assisted practice. The academy links to game plies and match reports, shows due reviews and suppresses accuracy when evidence is absent. The weights and mastery threshold of skills-v1 are unchanged.

[Database fixtures](../../integration/academy_test.go) cover one assisted miss, two unaided successes, immediate retries, a 25-hour gap and removal of the delayed observation. [Web tests](../../web/src/App.test.tsx) cover the links and denominators. Type checking, OpenAPI lint, production build, ESLint and eight web tests passed with 86.50% statement and 76.01% branch coverage. No improvement claim or population estimate is supported.

The complete Go gate passed with 2,441/2,944 statements (82.91%), including the real database replay and observation removal checks.

## 6.2 Privacy

[Migration 17](../../db/migrations/00017_erasure.sql) adds random recovery keys and deletion records. Schedule a maintenance window for an existing database because the random default requires a table rewrite and a unique index. Lock acquisition stops after five seconds. Retain the trigger and journal on application rollback. Never restore a pre-17 snapshot into service without a separately verified mapping of subsequent erasures.

The [account endpoints](../../internal/account/privacy.go) require an active session outside assessments. Export returns one versioned JSON snapshot. It includes preferences, consent, owned study records, original imports, game and match histories, decisions, saved coaching, review dates and usage. It omits credentials, session tokens, command receipts, private answer keys, system logs and recovery identifiers. Export runs one at a time per API process and currently buffers a complete archive. Large histories need capacity testing. Edit preferences in Settings and review notes in the walkthrough. Withdrawing sharing interrupts pending instruction and current permissions are checked again before publication. There is no remote erasure integration for hosted providers. Operator review of provider retention and deletion procedures is required before accepting personal data.

Deletion requires CSRF, a fresh command ID, current settings revision, password and explicit confirmation. It is account-wide. The same transaction removes sessions, job payloads, commands, originals and derived data. A retry loses authentication. Prior downloads are outside the server's control. The [database checks](../../integration/privacy_test.go) cover isolation from a second account with admin status, revoked consent, stale and duplicate commands, audit failure, export during assessment, deletion during search and fixture generation, and late worker replay.

### Proposed retention for rehearsal

Keep personal learning data until correction or account deletion. Sessions expire after 24 hours. Hourly worker cleanup removes expired sessions, audit events older than 90 days and random deletion markers older than 60 days. Account erasure removes owner and job links from audit events. Retain detached aggregate billing inputs for the lifetime of the deployment budget, replacing request IDs and clearing game references. Never recycle an uncertain reservation. Expire encrypted backups after 30 days. Replicate the journal independently, restrict both copies to recovery operators and keep the service closed if a deletion interval is missing. This policy still needs operator approval.

Account coverage initially measured 88.57% against the 90% gate. Added audit and revocation rollback tests, a stale assessment authorization check and overlapping generation and search during erasure. The complete Go rerun passed with 2,502/3,022 statements (82.79%) and 96/105 in account (91.43%). OpenAPI lint, TypeScript, ESLint, production build and eight web tests passed with 84.90% statement and 76.00% branch coverage. All 12 browser journeys passed, including downloads, permanent deletion of synthetic accounts, accessibility and session denial on both viewports.

## 6.3 Deployment

The [runbook](runbook.md) defines the isolated setup and drill targets. Fresh HTTPS installation reached readiness on loopback. Migration exited zero. Only web published ports. The [staging probes](../../scripts/staging.mjs) passed before and after certificate rotation with a different served serial. A forged Host could not alter the redirect. Secure cookies, admin denial, 401/404/413, role separation, synthetic registration and erasure passed. The test certificate verifies loopback only. Public DNS, external trust and automated renewal remain operator tasks.

The initial `govulncheck ./cmd/...` run with scanner v1.8.0 found seven reachable standard library advisories on Go 1.27.3. Upgraded the module and pinned builder to 1.27.5. The same scan found zero vulnerabilities. The rebuilt services passed the staging probes. The production-only npm audit found zero vulnerabilities.

[Monitoring](runbook.md#monitoring) reported a 63-second queue delay, an uncertain fixture reservation and a stopped engine in the first collection. Queue and provider alerts cleared on fixture removal. A missing checkpoint also raised the expected warning. These checks used isolated state and no outbound model request. The [span test](../../internal/observe/observe_test.go) verified shared correlation, failure status and omission of a seeded marker from names, attributes and errors. The full Go gate passed on 1.27.5 with 2,539/3,059 statements (83.00%).

Initial Trivy 0.69.3 scans found 85 high or critical package findings in web, 25 in engine and 40 in PostgreSQL including 26 in gosu. Switched to pinned slim Nginx with corrected BusyBox packages and a distroless glibc engine runtime. The updated database starts directly as the postgres user and omits the root transition helper. Both a new volume and the existing rehearsal database passed the staging probes. The full Go check with the updated PostgreSQL pin passed at 2,538/3,059 statements (82.97%).

[Image scanning](../../scripts/scan.sh) with the 2026-12-13 database found zero high or critical vulnerability or secret findings on all six replacement images. CycloneDX reports identified 40 components in API, 26 in engine, 34 in migrate, 46 in PostgreSQL, 22 in web and 37 in worker. Browser dependencies and native engine rights require separate review.

## 6.4 Gateway journey

Use the [HTTPS environment](runbook.md#63-https-installation) with disposable learners. Export `REHEARSAL_HTTPS_PORT=$HTTPS_PORT` and set NODE_EXTRA_CA_CERTS to the private test CA. Run `node scripts/staging.mjs`, `node scripts/analysis.mjs`, `npm --prefix web run test:e2e` and `node scripts/restart.mjs` sequentially. The staging and Node probes verify the test chain. Playwright accepts the local test certificate in this loopback mode and stores sensitive traces under the ignored test results directory. Never publish those traces.

The first HTTPS replay received a heartbeat before a resumed snapshot. The test harness parsed that comment as JSON. It now decodes streamed UTF-8, separates whole frames and skips comment heartbeats. The rerun verified 30 accepted games, three duplicates, three rejections, 33 repeats, 30 complete reports, two signed mate cases, 16 reconnects and unchanged game state. Restart and API/worker recreation preserved the five board positions and denied a foreign account. All 12 initial HTTPS journeys passed on desktop and narrow viewports. Production build, web lint, type checking and eight component tests passed with 84.74% statement and 75.68% branch coverage.

The browser checks exercise the saved instructor, simulations and matches with no live model. No reviewed course is available. The [academy integration scenarios](../../integration/academy_test.go) use a private fixture catalog. No draft was promoted or presented as a verified release lesson. The complete hosted and approved-course journey and independent transfer sign-off remain blocked.

Extended the exam path to play a legal move, receive the opponent reply, refresh, resign and open the post-game report. Chromium kept a single socket across 32 idle seconds. All 12 extended journeys passed in 2.4 minutes on the new HTTPS volume and produced 12 private traces. All three 60-second fuzz targets passed again. FEN ran 2,247,495 inputs, PGN 754,476 and UCI 695,671.

## 6.5 Capacity and recovery

The 2026-12-13 HTTPS rerun used Linux AMD64 with 16 logical CPUs, 15 GiB RAM, the [Compose limits](../../compose.yaml), a 13 MiB database after seeding, ten sessions and 50 short synthetic games per learner. Run `node scripts/analysis.mjs --load --mixed` with the HTTPS environment in 6.4. The 60-second warmup preceded 1,000 observations per route in each phase. All measurements used nearest-rank p95 through loopback Nginx with zero unexpected errors.

| Check | Reference | Mixed | Target |
| --- | ---: | ---: | ---: |
| Game detail | 8.45 ms | 10.73 ms | <300 ms |
| Skills | 18.46 ms | 11.91 ms | <300 ms |
| 100 interactive searches | — | 58.34 ms | ≤2,000 ms |
| 100 committed moves | — | 15.30 ms | ≤250 ms |

[Recovery rehearsal](runbook.md#65-isolated-fault-drill) passed. The checkpoint was 1.07 seconds old against a 900-second target. Intact restart with engine replacement took 12.70 seconds. New-volume restore and verification took 12.32 seconds against a 600-second target. The manifest matched all 29 tables. Later deletion was applied before serving, a move replayed twice committed once, the remaining account retained its next review and the pending job completed once. The drill used synthetic course storage fixtures and an ephemeral local key. Independent off-host replication and operator validation remain outstanding. [Hosted latency](instructor.md) failed on the earlier protected run and has no passing candidate evidence.

Single warm EXPLAIN ANALYZE runs with BUFFERS on a 50-game learner took 1.217 ms for LearningHistory and 0.363 ms for History. These are SQL execution samples only. The client latency table above includes network and handler time.

## 6.6 Decision on 2026-12-13

**Hold release.** This is development evidence for M01–M25 and the core accessibility path of M26. The source at `5204733` built the application. The gateway and recovery checks are at `f9766ea` and `9875c36`. No later documentation commit changes the tested images. The release owner, operator and chess reviewer have not signed off. Keep optional extensions and all unapproved hosted or external connectors disabled.

| Gate | Decision | Evidence or open issue |
| --- | --- | --- |
| 6.1 | Partial | Ledger replay, cohort separation and removal passed. Real held-out material is unapproved. |
| 6.2 | Partial | Account export, erasure and revocation tests passed. Operator retention and provider deletion procedures remain open. |
| 6.3 | Partial | Both volumes, TLS renewal, topology and scans passed locally. Distribution review, external alert delivery, off-host backups and live certificates remain open. |
| 6.4 | Blocked | All 12 HTTPS and 12 development browser journeys passed. No approved course or complete hosted journey was available on the candidate. |
| 6.5 | Failed | Local load and recovery passed. The protected teaching run measured 12.265 s p95 against 3 s. The 40 responses still require chess review. No subsequent model call was made for release. |
| 6.6 | Hold | Rollback tested locally. Rehearse all gates on the same approved build and obtain the missing reviews before any deployment. |

### Inventory

Go 1.27.5, Node 24.22.3, Nginx 1.31.11, PostgreSQL 17.12 and Stockfish 19 on Linux AMD64. Application schema through [migration 17](../../db/migrations/00017_erasure.sql). REST v1 and versioned [events](../../api/events). Analysis sf19-v1, skills-v1, match-v1, course-v1 and interval-v1. [Prompt v2](../../prompts/review-v2.txt) and hermes-agent were used only in the separate [synthetic evaluation](instructor.md). Use the deployment, scan and recovery procedures in the [runbook](runbook.md).

These local image IDs identify the tested artifacts. No registry publication was performed.

| Service | SHA-256 |
| --- | --- |
| api | `73032ab87fc55ac7fc4068210d57c329d18c3e04141375e6cff1729108ece196` |
| engine | `7e40f16201d46d98301a5fc336c2412816785eab0ca90eb56cd232cf81fa22eb` |
| web | `a8811786c75f136ba2dcb8a561eaed88f5e0836816b94d511c2c27cb975be090` |
| postgres | `d106fbbfa89e2c003dd668277414f2879d5319d6dc21d8eb1a724dcb0b18ddef` |
| migrate | `659d2d674a9e10e5e49c9ceb33ae39ecd5f2b3fe59621e58eb974d4fd225407d` |
| worker | `124eed25af376de8086b9ec89fd4993736dda7d506b90d4c22655fb870581bd8` |

A repeat Go dependency scan and the production npm audit found zero vulnerabilities. The source secret scan returned zero findings. Checks of a synthetic registration and deletion found no seeded username, password, cookie, CSRF token or provider credential in web, API, worker and engine diagnostics. The 34 Go dependencies used by service commands had license files and all 14 production npm packages listed MIT. See [module pins](../../go.mod) and [browser pins](../../web/package-lock.json). The board uses [original paths](../../web/src/Piece.tsx). The [draft catalog](../../content/catalog.json) records provenance. The engine archive includes GPLv3 license text, authors and source. Verify corresponding source and redistribution obligations separately before distribution. These checks are an inventory only.

### Deployment and rollback

Prepare a checkpoint, verify the journal and inventory, stop writes, migrate, verify engine readiness and then bring up the API, worker and Nginx. Use the existing expanded schema for a compatible rollback. Stop traffic and workers on any privacy, integrity or assessment failure. During the isolated rehearsal the API and worker were rebuilt from `952a662`, started on migration 17 and then returned to the scanned candidate. Both transitions passed the HTTPS staging probe and preserved a combined checksum of games, positions, match events, learning events and scheduled reviews. For incompatible changes follow the new-volume restore procedure. Reconcile later writes and deletions before restoring access. Rerun the failed checks and the entire journey after any candidate change.
