# 2. Engine and analysis

[Foundation](01-foundation.md) · [Gate rules](../quality/README.md) · [Next phase](03-instructor.md)

**Entry.** Use the phase 1 game replay and worker tests. Cover M04, M07–M09 and extend M01, M23–M25. Prepare a manifest of 30 distinct, authorized standard games, three repeats and separate malformed, unfinished and variant samples. Mark learner color, expected outcomes and known critical positions. Include a game without clock data.

| Step | Implementation | Passing gate |
| --- | --- | --- |
| 2.1 Supervise Stockfish | Package the verified Stockfish 19 build with `cmd/engine`. Implement private bounded analysis and opponent operations, readiness, UCI adapter, pool and cancellation. Connect API and worker. | Pass the [engine matrix](../quality/engine.md) against transcripts and the binary. Kill a search process. Its request fails explicitly and the replacement answers a legal search. Pool size never exceeds the limit. |
| 2.2 Ingest completed games | Add upload and paste to `POST /api/v1/imports`. Limit bytes and game count, record processing rights and original PGN, replay main lines and deduplicate by owner, source and normalized content. Persist per-record status and enqueue valid games. | Manifest produces 30 games, three duplicates and one rejection for each invalid category. Reimport adds zero games or duplicate work. Unauthorized input causes zero analysis jobs. Missing clocks remain unknown. |
| 2.3 Generate evidence | Screen decisions cheaply. Deepen critical roots, constrain the played move when absent from candidate lines and compare the same perspective and budget. Store profile, history, bounds and stability with each run. | Replay every returned line. Matched roots and perspectives agree for both colors. Mate and uncertain scores never become fabricated centipawn losses. Interrupt and resume midway with no duplicate final reports. |
| 2.4 Explain the board | Implement pure detectors for checks, hanging pieces, forks and pins. Store squares, pieces, confidence and evidence IDs. Link verified alternatives to critical moments. | Each enabled detector passes positive, counterplay and near-miss [fixtures](../quality/learning.md). Incomplete evidence leaves a tentative or absent label. Every displayed conclusion resolves to its source. |
| 2.5 Publish reports | Expose job progress by SSE and `GET /api/v1/games/{id}/analysis`. Build the library, evaluation chart, move timeline and critical-position navigation. | Reconnect during analysis. Progress converges to the persisted status. Every critical link opens the expected ply. Unauthorized history and stream requests return zero records. Game reads meet the [reference target](../quality/README.md). |

## Exit demonstration

Run the manifest twice through Nginx with the external connector disabled. Open a known mistake and compare played and candidate lines. Attach import counts, replay results, engine identity, evidence graph and timings. The instructor receives an authorized position ID, revision, exact history and evidence IDs. It never needs a raw UCI channel.

Also apply [data](../quality/data.md), [contracts](../quality/contracts.md) and [browser](../quality/web.md) standards. External account sync must pass [source qualification](07-expansion.md).

## Entry fixtures

The [PGN corpus](../../integration/testdata/games.pgn) and [expected rows](../../integration/testdata/manifest.csv) are original synthetic test data authorized for this project. The short draws model agreement. The learner is named `Learner`. Critical plies are one-based decisions, so ply 3 opens the board after two moves. Only record 3 and its repeat include a clock reading.

### 2.1

See [engine checks](../quality/engine.md#local-evidence-for-21). The API and worker probe the private gateway on startup. A failed probe leaves saved practice available.

### 2.2

[Import checks](../quality/analysis.md) cover the [JSON endpoint](../../api/openapi.yaml), normalized PGNs and transactional analysis queue. File upload and paste share the same PGN text field. For [online batches](07-expansion.md#on-demand-imports-72), apply the same completion, learner, legality, quota and replay checks. Import one game through both paths and require one analysis job and the same game ID.

### 2.3

The [analysis worker](../../internal/analysis/analysis.go) resumes from the latest committed decision. See [checkpoint and scoring checks](../quality/analysis.md#23-evidence).

### 2.4

[Feature evidence](../quality/analysis.md#24-features) records the cases and limitations of each enabled detector.

### 2.5

See the [report and stream checks](../quality/analysis.md#25-reports). Each decision is identified by game, engine profile version and one-based ply. The board immediately before that move has revision `ply - 1`.

### Learner flow (2.2, 2.5)

Keep player and permission errors actionable. Filter the latest 50 games by side, result and private note topic. In Practice, group identical move orders in the first five moves of the latest 50 completed reports. Show up to five decisions reached at least twice as the same side. Check that the selected move stays hidden until reveal and that an unrelated learner receives no lines. Offer guided review before displaying lines. On failure, retry the same game at its current progress sequence. Verify that a stale or foreign retry queues nothing and an identical retry queues one replacement in total. Check [redesign evidence](../quality/learner.md).
