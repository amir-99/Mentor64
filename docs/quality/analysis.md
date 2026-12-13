# Analysis evidence

[Phase 2](../implementation/02-analysis.md) · [Gate rules](README.md) · [Engine](engine.md)

## 2.2 Import

Run `sqlc generate`, `npm --prefix web run generate`, `npm --prefix web run typecheck` and the [Go gate](../../scripts/check-go.sh) with Docker and the verified binary. [Parser fixtures](../../internal/ingest/pgn_test.go) matched 36 manifest rows. The [PostgreSQL test](../../integration/import_test.go) saw 30 games and jobs after the first pass, the same totals after a receipt replay and a fresh import, and zero after denial or forced enqueue failure. It replayed all 30 boards and checked original text, missing clocks and owner isolation.

The endpoint accepts UTF-8 PGN up to 1 MiB in a 2 MiB JSON body, 50 games and 512 plies per game. Multi-game records start with an Event tag. Enter the learner's White or Black tag value. The rights attestation covers processing completed games. Chess.com markers, variants, custom starts, mismatched results and ambiguous learner assignments are excluded. The digest covers normalized moves, outcome and learner color within an owner's PGN source. Repeated identical games with different metadata collapse into the first game. Clock annotations are optional and preserved separately from comments.

[Migration 2](../../db/migrations/00002_imports.sql) adds an owner key to games and new source and status tables with a five-second lock timeout. Index creation scales with existing game count. Preserve the volume on failure, clear lock contention and rerun migration. Stop new imports before rolling back services and retain the expanded schema.
