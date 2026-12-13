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

[Socket v1](../../api/events/match.v1.json) sends a full authoritative snapshot with sequence equal to board revision plus one. The client can reconnect after a missing event. A bounded command channel, 2 KiB frames, two-second sends, 15-second heartbeats and a session check at each refresh limit resource use. [The handler](../../internal/transport/socket.go) requires a session, CSRF proof, ownership and the exact configured `WEB_ORIGIN`. The development default is the loopback address and the selected port.

The process uses a monotonic elapsed-time anchor with persisted millisecond stamps. Clocks run during disconnects. Recovery subtracts elapsed time once on the next committed transition. A backward jump or more than 24 hours of unverifiable time suspends scoring. Clocks require synchronized server hosts. A terminal result closes the socket.

[Integration tests](../../integration/socket_test.go) cover hostile origins, invalid CSRF, a foreign match ID, competing submissions, repeated IDs, reconnect, opponent play, resignation and revoked access. Go checks passed with 83.03% overall coverage. The event schema compiled. TypeScript, lint, production build and eight component tests passed with 87.08% statement and 76.06% branch coverage.

All eight browser journeys passed through Nginx including a branch match, legal engine reply, reload and terminal resignation.

## 5.4 Independent play

Starting an independent match from the standard setup sets the server-side restriction in the same transaction. Branch starts are guided only. [Private middleware](../../internal/transport/http.go) permits only the active match, session lookup and sign-out until terminal commit. Socket, stream and job paths recheck authorization. The private opponent search remains available. The [browser](../../web/src/App.tsx) refreshes access on focus and assessment broadcasts and removes prior learning queries. Browser state alone cannot authorize a request.

[Denial checks](../../integration/exam_test.go) cover 17 reads and nine writes in each of two sessions, private match payloads and access restoration after resignation. The existing provider and tool tests also exercised independent mode. Go passed at 83.11% coverage. TypeScript, OpenAPI lint, production build, ESLint and eight component tests passed. Web statement and branch coverage measured 86.00% and 75.63%.

All 12 Playwright journeys passed through Nginx. Each of four browser projects observed the academy disappear in the second tab, a direct request fail with 403, an exam reconnect and a restored 200 after resignation.
