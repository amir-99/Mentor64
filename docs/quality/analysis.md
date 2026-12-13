# Analysis evidence

[Phase 2](../implementation/02-analysis.md) · [Gate rules](README.md) · [Engine](engine.md)

## 2.2 Import

Run `sqlc generate`, `npm --prefix web run generate`, `npm --prefix web run typecheck` and the [Go gate](../../scripts/check-go.sh) with Docker and the verified binary. [Parser fixtures](../../internal/ingest/pgn_test.go) matched 36 manifest rows. The [PostgreSQL test](../../integration/import_test.go) saw 30 games and jobs after the first pass, the same totals after a receipt replay and a fresh import, and zero after denial or forced enqueue failure. It replayed all 30 boards and checked original text, missing clocks and owner isolation.

The endpoint accepts UTF-8 PGN up to 1 MiB in a 2 MiB JSON body, 50 games and 512 plies per game. Multi-game records start with an Event tag. Enter the learner's White or Black tag value. The rights attestation covers processing completed games. Variants, custom starts, mismatched results and ambiguous learner assignments are excluded. The digest covers normalized moves, outcome and learner color within an owner's PGN source. Repeated identical games with different metadata collapse into the first game. Clock annotations are optional and preserved separately from comments.

[Migration 2](../../db/migrations/00002_imports.sql) adds an owner key to games and new source and status tables with a five-second lock timeout. Index creation scales with existing game count. Preserve the volume on failure, clear lock contention and rerun migration. Stop new imports before rolling back services and retain the expanded schema.

### Online imports

Steps 1.5, 2.2 and 7.2 use the [online endpoint](../../api/openapi.yaml), [Go adapters](../../internal/ingest/online.go) and [Games form](../../web/src/Library.tsx). Local Compose enables on-demand imports. The production rehearsal keeps the API isolated. Set `ONLINE_IMPORTS=false` before starting local Compose to hide the selector and deny remote requests. The local API has a separate outbound network. On deployments that allow external access, restrict HTTPS destinations at the host as well as in Go.

| Source | Request and limits |
| --- | --- |
| [Lichess](https://lichess.org/api#tag/Games/operation/apiGamesUser) | Send the username to `lichess.org` for the latest 1–50 completed standard games. Preserve available PGN clocks and opening tags. |
| [Classic Chess](https://classicchess.com/api/docs/public/) | Send a public import's `username/game-slug` to `classicchess.com`. Match the player name locally against the single returned PGN. |
| [Chess.com](https://www.chess.com/news/view/published-data-api) | Send a username, archive month and page number to `api.chess.com`. The monthly adapter has a 16 MiB JSON ceiling and selects pages of 50 records in ascending order. |

Chess.com online imports and pasted or uploaded Chess.com PGNs use the same completed-game, standard-chess, size and deduplication checks as other sources. The monthly adapter stores the provider game ID so repeated pages link to the existing review.

The API requires a session, CSRF token and explicit permission. It accepts identifiers only, rejects redirects, permits one simultaneous request per service and sets a six-second HTTP timeout. After HTTP 429 the process pauses requests for at least one minute, or 15 minutes for Classic Chess. Retry manually. No password, private note or session cookie is forwarded. Each selected PGN batch still has a 1 MiB limit. Replaying a committed command returns its receipt without fetching again. A new command checks the owner's provider game ID and normalized PGN digest. A duplicate retains the original saved record.

[Migration 19](../../db/migrations/00019_online_games.sql) adds a partial unique index on owner and external ID in the metadata. It scans existing imports, with a five-second lock timeout. If blocked, clear contention and repeat the migration. Retain the index and metadata when rolling back to PGN-only operation.

**Local verification on 13 December 2026.** The [Go gate](../../scripts/check-go.sh) passed including race, PostgreSQL, upgrade, worker recovery and Stockfish 19 checks. Coverage was 2,968/3,572 statements (83.09%). After enabling Chess.com imports, `CGO_ENABLED=0 go test ./...` and the online PostgreSQL integration subtest passed. [Provider fixtures](../../internal/ingest/online_test.go) and [integration tests](../../integration/import_test.go) covered zero outbound calls on denial, redirect refusal, limits, throttle, disabled online imports, overlapping games, replay after restart and cross-source duplicates. [Exam checks](../../integration/exam_test.go) denied the online endpoint in both sessions. No live provider accounts were queried. Live provider behavior remains unverified.

Redocly minimal lint, TypeScript, ESLint, production build and all 17 component tests passed. Web coverage measured 85.82% statements and 80.29% branches. Docker exhausted its default network pool, so the isolated project used explicit test subnets and loopback port 18086. Both Compose configurations rendered. Nginx validation, gateway restart, owner isolation and upstream recreation passed. The manifest produced 30 imports, three duplicates and three rejections. Reimport returned 33 duplicates. All 30 reports replayed. All 16 Chromium and Firefox journeys passed with keyboard at 1440 × 900 and touch at 360 × 800. The [browser checks](../../web/tests/analysis.spec.ts) verified the fingerprinted SVG favicon, source controls, accessibility and PGN flow. An additional Chromium keyboard run with `ONLINE_IMPORTS=false` confirmed that the selector disappeared and PGN review still worked.

SQL and TypeScript regeneration produced identical files. The OpenAPI comparison against the preceding checkout found only additive changes. The first offline image scan stopped on a stale engine image ID after a rebuild. Recreating the isolated containers from the final tags let all six images pass the high and critical vulnerability and secret checks. The browser bundle contained none of the tested password, private key, hosted API key or internal URL markers. No live HTTPS deployment, load test or phase 7 rollout was attempted.

## 2.3 Evidence

[Migration 3](../../db/migrations/00003_analysis.sql) creates one run per imported game and backfills existing imports. Apply before enabling the analysis worker. Stop it to roll back and retain checkpoints. The [checkpoint query](../../db/queries/analysis.sql) advances progress and writes evidence in one statement conditional on owner, source rights, revision, profile, state and previous ply. New imports are limited to 100 pending games per learner.

The [recovery test](../../integration/analysis_test.go) interrupts both mating fixtures after two decisions. Resume rejects any repeated search for a committed ply. The completed runs have exactly four and seven decisions. Repeating each run produces zero engine calls. The White and Black mistakes have opposite signed mate scores from White's perspective, no centipawn loss and a restricted played line with the same root and node budget. [Scoring tests](../../internal/analysis/analysis_test.go) check bounds, instability and both colors. The first policy deepens a different move when screening is uncertain or loss reaches 70 cp. This is a review heuristic.

## 2.4 Features

[Detector fixtures](../../internal/features/features_test.go) cover six positive and six near-miss boards per detector, with colors reversed, and a pinned attacker with no legal capture. Check and absolute pin describe observed geometry. Fork means an attack on at least two non-pawn targets. Hanging requires a legal capture with no geometric defender after the attacker leaves its square. Both are tentative, since counterplay can prevent a gain. Each result references its decision, pieces and squares. A verified alternative requires a stable, complete, exact deep candidate or a verified escape from immediate mate. In the latter case Go checks all legal replies to both moves and keeps any uncertain score marked as such. Independent chess review remains open.

## 2.5 Reports

The [authenticated routes](../../internal/transport/reports.go) project saved evidence into [reports](../../internal/analysis/report.go). Each [progress event](../../api/events/progress.v1.json) replaces the entire previous status. The event ID tracks the run sequence. The job resource ID equals the game ID for this single analysis profile. Clients fetch the committed report after a newer event or interrupted connection. Go rechecks the session and source between events.

Go integration tests deny foreign reports, library entries and streams, reject invalid cursors and hostile origins, and flush the final snapshot after a reconnect. The [upgrade test](../../integration/upgrade_test.go) migrates a seeded phase 1 game twice, checks ownership and FEN and requires zero changes on repeat.

## Local exit exercise

Use an isolated Compose project and the [startup instructions](../../README.md#run-locally). Set `COMPOSE_PROJECT_NAME` and optionally `WEB_PORT` before startup. The following commands restart those containers and create disposable test users.

```sh
docker compose config --quiet
docker compose up --build -d
docker compose exec -T web nginx -t
node scripts/restart.mjs
node scripts/analysis.mjs --load
npm --prefix web run test:e2e
```

The [gateway exercise](../../scripts/analysis.mjs) checked 30 accepted games, three duplicates, one malformed, one unfinished and one variant. Reimport yielded 33 duplicates and no extra games. The final run took 4,818 ms through all 30 reports, including reconnect from sequence 1 to 2. Every report matched its game history. The [browser journey](../../web/tests/analysis.spec.ts) covers file and paste paths, critical links, the position before g4, mate, next and previous, reload, orientation and library access.

Evidence chain for the first game is revision 2 after `f2f3 e7e5`, decision 3, played `g2g4 d8h4` with White mate score −1 and candidate `e2e4`. Decision 6 of the second game has `g8f6 h5f7` with White mate score +1 and candidate `g7g6`. Both candidate scores were unstable. Go verified avoidance of immediate mate independently. Neither result claims a unique best move.

The first stream harness aborted the response twice. Returning from the async iterator now closes it once. The first browser test matched a heading and a consent label. It now targets the heading by role. A TypeScript error in a test selector was corrected by resolving the PGN field by label. The first mobile screenshot exposed a wrapping table heading, corrected with a non-wrapping header rule.

Measured locally on 2026-12-13 with the services at `b06f8d9`, Linux AMD64, 16 logical CPUs, 15 GiB RAM, loopback Nginx, a 15 MiB PostgreSQL database during seeding and the [Compose limits](../../compose.yaml). After a 60-second warmup, ten concurrent learners with 50 short synthetic games each made 1,000 game detail reads with zero errors. Nearest-rank p95 was **4.56 ms** against the 300 ms target. The earlier build measured 5.00 ms. Long real games and mixed match traffic remain unmeasured.

The full Go gate passed with 1,118/1,317 statements (84.89%). Each of the three chess fuzz targets passed 60 seconds. Migration, replay, process replacement and restart checks passed. sqlc and OpenAPI regeneration were clean. Redocly minimal lint found zero problems and Ajv compiled the event schema and validated a running event. Clean offline npm install, lint, type checking and production build passed. Five component tests covered 278/306 statements and 214/255 branches. All eight Chromium and Firefox practice and analysis journeys passed with keyboard and touch at 1440 × 900 and 360 × 800. No serious or critical axe findings appeared on tested screens.

This is local implementation evidence. Hosted CI, independent domain review, production scans and release qualification are separate. No connector or hosted instructor was active. The match command load, production restore and operational sign-offs are future gates.

[Step 5.5](arena.md#55-post-game-evidence) records the mixed workload and scheduling change for single-game imports discovered during concurrent browser tests.
