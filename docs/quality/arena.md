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
