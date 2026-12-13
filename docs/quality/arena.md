# Arena implementation evidence

[Phase 5](../implementation/05-arena.md) · [Go checks](go.md) · [Access matrix](operations.md)

## 5.1 Variations

[Migration 13](../../db/migrations/00013_variations.sql) adds private nodes linked to an immutable parent and a game or course. Keep the table during rollback. [Simulation](../../internal/simulation/branch.go) validates the source revision, copies the legal history up to a selected ply, and appends hypothetical continuations. Undo and reset navigate back to existing nodes. Branching again preserves siblings. The UI distinguishes the historical move from a possible engine line.

[Integration checks](../../integration/arena_test.go) cover two siblings, a repetition claim after two knight cycles, original PGN checksum, lesson entry, invalid and stale moves, duplicate commands and cross-owner denial. The complete Go gate passed at 83.21%. OpenAPI lint, TypeScript, web lint, production build and seven component tests passed. Web coverage measured 86.88% of statements and 77.52% of branches.

The eight browser journeys passed in 58.6 seconds with a hypothetical move, interactive Stockfish call and navigation back to the saved child.

## 5.2 Match setup and opponent

[Migration 14](../../db/migrations/00014_matches.sql) stores immutable match configuration and an append-only sequence of board and clock snapshots. One active game is allowed per learner. Drain active games before rolling back and retain history. [The service](../../internal/arena/service.go) requires explicit confirmation. It accepts a standard start or an authorized branch and queues a clock expiry and any necessary opponent work in the same transaction. An outdated worker cannot overwrite the current turn. [Strength settings](../../internal/opponent/search.go) are engine parameters only. Analysis continues at full strength.

[Clock fixtures](../../internal/match/game_test.go) cover one millisecond before timeout, equality and one millisecond after, mate, invalid history and clock discontinuity. [Database tests](../../integration/arena_test.go) cover three native settings, playing both colors, an authorized branch, foreign access, failure, replay and delayed jobs. The fixed queen start is now allowed in opponent mode as well as verification.

The full Go check passed at 83.06% overall and 97.62% in the match package. OpenAPI generation, lint and TypeScript checks passed.

## 5.3 Committed play

[Socket v1](../../api/events/match.v1.json) sends a full authoritative snapshot with sequence equal to board revision plus one. The client can reconnect after a missing event. A bounded command channel, 2 KiB frames, two-second sends, 15-second heartbeats and a session check at each refresh limit resource use. [The handler](../../internal/transport/socket.go) requires a session, CSRF proof, ownership and one origin matching the request host and port. It requires the exact configured `WEB_ORIGIN` except for HTTP development on `127.0.0.1` or `localhost`, which accepts either name on the configured port.

The process uses a monotonic elapsed-time anchor with persisted millisecond stamps. Clocks run during disconnects. Recovery subtracts elapsed time once on the next committed transition. A backward jump or more than 24 hours of unverifiable time suspends scoring. Clocks require synchronized server hosts. A terminal result closes the socket.

[Integration tests](../../integration/socket_test.go) cover hostile origins, invalid CSRF, a foreign match ID, competing submissions, repeated IDs, reconnect, opponent play, resignation and revoked access. Go checks passed with 83.03% overall coverage. The event schema compiled. TypeScript, lint, production build and eight component tests passed with 87.08% statement and 76.06% branch coverage.

All eight browser journeys passed through Nginx including a branch match, legal engine reply, reload and terminal resignation.

### Browser connections

Open the browser console, enable **Preserve log** and filter for `arena.`. Start this command in the project directory.

```sh
docker compose logs --since 10m -f web api worker engine | grep --line-buffered 'arena\.'
```

1. For start, resume or review requests, match the browser's `requestId` to API `request_id`. A 404 on `arena.resume` for the current match means there is no active match.
2. Find the **Connection ID** shown during retries or the `attempt` in `arena.connect`. Each connection gets a fresh ID. Look for API `arena.connected` or `arena.denied` and its reason. Nginx writes `arena.gateway` when the request ends, including the upgrade status (101 on success), upgrade time and lifetime in seconds.
3. Use the API's `match_ref` to follow revisions, command outcomes, snapshots, heartbeats, retries, timer jobs and post-game reviews across connections. Follow the worker's `arena.opponent_reply` field `trace` to `arena.engine` for Stockfish timing. Application durations are in milliseconds. The trace events omit credentials, raw match IDs, positions and moves.
4. If the first board or a command response takes 10 seconds, the browser reconnects for a fresh snapshot. It never automatically resends the command. Retries back off from 1.5 to 10 seconds. **Reconnect now** reloads immediately. The clock keeps running.

Chromium reproduced repeated 403 responses on `localhost` with the numeric development origin. Both hosts then returned 101. [Origin tests](../../internal/transport/socket_test.go) cover scheme, port, duplicate headers, invalid attempts and exact HTTPS origins. Synthetic session, origin and CSRF failures returned 401, 403 and 403 with matching API and gateway IDs. The logs contained none of the test secrets, private path or query markers. [Component tests](../../web/src/App.test.tsx) cover a silent socket and an explicit close.

The Go gate passed with 2,634/3,178 statements (82.88%), including race and integration checks. Web lint, TypeScript, production build and ten component tests passed with 84.50% statement and 76.36% branch coverage. The [browser regression](../../web/tests/arena.spec.ts) plays Black, receives the opening reply, reloads with a new connection ID, resigns and opens the report.

All 16 Chromium and Firefox keyboard and touch journeys passed. Eight synthetic matches had matching gateway, API, worker and engine events across connections through report retrieval. Nginx validation, gateway restart, owner isolation, upstream recreation and analysis replay passed on the isolated stack. Regenerating the TypeScript and SQL clients produced no changes.

## 5.4 Independent play

Starting an independent match from the standard setup sets the server-side restriction in the same transaction. Branch starts are guided only. [Private middleware](../../internal/transport/http.go) permits only the active match, session lookup and sign-out until terminal commit. Socket, stream and job paths recheck authorization. The private opponent search remains available. The [browser](../../web/src/App.tsx) refreshes access on focus and assessment broadcasts and removes prior learning queries. Browser state alone cannot authorize a request.

[Denial checks](../../integration/exam_test.go) cover 17 reads and nine writes in each of two sessions, private match payloads and access restoration after resignation. The existing provider and tool tests also exercised independent mode. Go passed at 83.11% coverage. TypeScript, OpenAPI lint, production build, ESLint and eight component tests passed. Web statement and branch coverage measured 86.00% and 75.63%.

All 12 Playwright journeys passed through Nginx. Each of four browser projects observed the academy disappear in the second tab, a direct request fail with 403, an exam reconnect and a restored 200 after resignation.

## 5.5 Post-game evidence

[Migration 16](../../db/migrations/00016_reassessment.sql) stores private reports and unique reserved-position identities. The terminal transaction inserts a River review. The [analyst](../../internal/arena/review.go) replays the original history, skips any pre-match plies and checks a full-strength candidate for each learner move. [Grading](../../internal/assessment/grade.go) only records proved mate opportunities and missed immediate defenses. A miss can suggest a concept. Changing the course still requires confirmation. No scoring is inferred from resignation or timeout alone. Drain review work and keep both tables for rollback.

Independent credit requires a reserved, unseen position. Guided play remains assisted. The exposure query conservatively excludes positions with matching placement and turn even if rights differ. [Synthetic fixtures](../../integration/reassessment_test.go) cover one held-out mate, the same position again, a guided miss, duplicate delivery, one result per source and a linked course suggestion. No production held-out set is approved. Exam results outside a reserved cohort remain practice evidence.

The Go gate passed with 82.87% overall coverage, 97.62% in match and 95.65% in assessment. OpenAPI, TypeScript, web lint, production build and eight component checks passed. Web statement and branch coverage measured 86.27% and 75.94%.

The first mixed run passed the numerical budgets, but two concurrent Chromium journeys timed out waiting 30 seconds for an individual import behind the 500-game seed batch. River now gives individual imports and finished-match reviews priority 1 and bulk imports priority 3. Tests assert the persisted priority. The complete Go rerun passed with 2,438/2,940 statements (82.93%). All 12 browser journeys passed concurrently with the rerun in 1.3 minutes at the unchanged timeout.

Run `node scripts/analysis.mjs --load --mixed` against the isolated development project on loopback. On the [Phase 2 host](analysis.md) with a 24 MiB database, ten learners with 50 synthetic games each warmed the read paths for 60 seconds. Each route received 1,000 reads in each phase. Game and skill p95 measured 10.66 and 12.73 ms respectively, then 10.34 and 19.15 ms during bulk import. The 100 interactive searches reached 58.79 ms p95.

The 100 legal match commands reached 16.20 ms p95 from send to committed event. Zero unexpected errors occurred during the rerun. The synthetic held-out set and draft courses still require chess review for release.
