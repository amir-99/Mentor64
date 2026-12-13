# Analysis evidence

[Phase 2](../implementation/02-analysis.md) · [Gate rules](README.md) · [Engine](engine.md)

## 2.2 Import

Run `sqlc generate`, `npm --prefix web run generate`, `npm --prefix web run typecheck` and the [Go gate](../../scripts/check-go.sh) with Docker and the verified binary. [Parser fixtures](../../internal/ingest/pgn_test.go) matched 36 manifest rows. The [PostgreSQL test](../../integration/import_test.go) saw 30 games and jobs after the first pass, the same totals after a receipt replay and a fresh import, and zero after denial or forced enqueue failure. It replayed all 30 boards and checked original text, missing clocks and owner isolation.

The endpoint accepts UTF-8 PGN up to 1 MiB in a 2 MiB JSON body, 50 games and 512 plies per game. Multi-game records start with an Event tag. Enter the learner's White or Black tag value. The rights attestation covers processing completed games. Chess.com markers, variants, custom starts, mismatched results and ambiguous learner assignments are excluded. The digest covers normalized moves, outcome and learner color within an owner's PGN source. Repeated identical games with different metadata collapse into the first game. Clock annotations are optional and preserved separately from comments.

[Migration 2](../../db/migrations/00002_imports.sql) adds an owner key to games and new source and status tables with a five-second lock timeout. Index creation scales with existing game count. Preserve the volume on failure, clear lock contention and rerun migration. Stop new imports before rolling back services and retain the expanded schema.

## 2.3 Evidence

[Migration 3](../../db/migrations/00003_analysis.sql) creates one run per imported game and backfills existing imports. Apply before enabling the analysis worker. Stop it to roll back and retain checkpoints. The [checkpoint query](../../db/queries/analysis.sql) advances progress and writes evidence in one statement conditional on owner, source rights, revision, profile, state and previous ply. New imports are limited to 100 pending games per learner.

The [recovery test](../../integration/analysis_test.go) interrupts both mating fixtures after two decisions. Resume rejects any repeated search for a committed ply. The completed runs have exactly four and seven decisions. Repeating each run produces zero engine calls. The White and Black mistakes have opposite signed mate scores from White's perspective, no centipawn loss and a restricted played line with the same root and node budget. [Scoring tests](../../internal/analysis/analysis_test.go) check bounds, instability and both colors. The first policy deepens a different move when screening is uncertain or loss reaches 70 cp. This is a review heuristic.

## 2.4 Features

[Detector fixtures](../../internal/features/features_test.go) cover six positive and six near-miss boards per detector, with colors reversed, and a pinned attacker with no legal capture. Check and absolute pin describe observed geometry. Fork means an attack on at least two non-pawn targets. Hanging requires a legal capture with no geometric defender after the attacker leaves its square. Both are tentative, since counterplay can prevent a gain. Each result references its decision, pieces and squares. A verified alternative requires a stable, complete, exact deep candidate or a verified escape from immediate mate. In the latter case Go checks all legal replies to both moves and keeps any uncertain score marked as such. Independent chess review remains open.

## 2.5 Reports

The [authenticated routes](../../internal/transport/reports.go) project saved evidence into [reports](../../internal/analysis/report.go). Each [progress event](../../api/events/progress.v1.json) replaces the entire previous status. The event ID tracks the run sequence. The job resource ID equals the game ID for this single analysis profile. Clients fetch the committed report after a newer event or interrupted connection. Go rechecks the session and source between events.

Go integration tests deny foreign reports, library entries and streams, reject invalid cursors and hostile origins, and flush the final snapshot after a reconnect. The [upgrade test](../../integration/upgrade_test.go) migrates a seeded phase 1 game twice, checks ownership and FEN and requires zero changes on repeat.
