# PostgreSQL, pgx, sqlc, goose and River

[Gate rules](README.md) · [Analysis pipeline](../implementation/02-analysis.md)

## Storage rules

- Commit ordered, immutable goose migrations and generated sqlc queries. Prefer typed columns, foreign keys, checks and unique constraints. Version JSONB payloads. Validate migrations against the actual pinned PostgreSQL major, including River's schema.
- Scope all private reads, joins, writes, full-text queries and caches by owner. Where children store an owner ID, use composite foreign keys to prevent cross-owner links. Use pgx parameters, fixed sort choices and bounded pagination with a stable tie breaker.
- Store original games separately from derivative evidence. Index owner and lookup keys, parent/ply, due dates and active work. Preserve timestamps in UTC and the learner's named time zone for calendar calculations.
- Include engine identity, history, options and search profile in analysis cache keys. Default to private caches. Invalidate affected results when context changes or the source is removed.
- Introduce columns compatibly, backfill in bounded batches, switch readers and remove old fields only after rollback compatibility expires. Document lock timeout, expected duration and recovery for each data migration.

## Durable work

Use [River transactional enqueueing](https://riverqueue.com/docs/transactional-enqueueing) with the business change. Put IDs and schema version in the job. Reauthorize at execution. Bound queues by priority, concurrency and learner quota. Use a unique durable effect key such as `(game_id, analysis_profile_version, engine_build, position_id)` for a fixed immutable input. Include the input revision for mutable work.

Read the input and release the transaction before engine or provider I/O. Commit the result only if authorization, source revision and job state still match. Retry transient errors with capped backoff and jitter. Keep permanent failures inspectable. A repeated provider request can cost money even if the database accepts one result. Apply the [API retry rules](ai.md).

## Passing gate

Use testcontainers-go with real PostgreSQL and a worker. Run `sqlc generate` from the root, require a clean generated tree including untracked files and compile the result. Run `go test -count=1 -tags=integration ./...` with the database suite enabled. Missing infrastructure blocks the integration gate.

| Exercise | Pass condition |
| --- | --- |
| Fresh, repeat and upgrade | Empty database and previous supported schema converge to the same schema. Repeat applies zero changes. Seeded records and ownership survive. A failed migration blocks startup. |
| Isolation | Foreign-owner IDs return zero private rows across reads, writes, search and caches. Duplicate imports and attempts yield one logical record each. |
| Worker recovery | Roll back before enqueue commit, interrupt after commit and interrupt after the handler effect. Observe zero, one and one durable effects respectively. Cancellation and deletion prevent late writes. |
| Query behavior | Save `EXPLAIN (ANALYZE, BUFFERS)` for hot reads on representative fixture data. A 50-item list uses a bounded query count independent of item count and meets [read latency](README.md). |
| Restore | Restore to a new volume, compare normalized row checksums and verify pending work, ownership and deletion handling using the [recovery drill](operations.md). |
