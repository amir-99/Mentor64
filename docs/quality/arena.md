# Arena implementation evidence

[Phase 5](../implementation/05-arena.md) · [Go checks](go.md) · [Access matrix](operations.md)

## 5.1 Variations

[Migration 13](../../db/migrations/00013_variations.sql) adds private nodes linked to an immutable parent and a game or course. Keep the table during rollback. [Simulation](../../internal/simulation/branch.go) validates the source revision, copies the legal history up to a selected ply, and appends hypothetical continuations. Undo and reset navigate back to existing nodes. Branching again preserves siblings. The UI distinguishes the historical move from a possible engine line.

[Integration checks](../../integration/arena_test.go) cover two siblings, a repetition claim after two knight cycles, original PGN checksum, lesson entry, invalid and stale moves, duplicate commands and cross-owner denial. The complete Go gate passed at 83.21%. OpenAPI lint, TypeScript, web lint, production build and seven component tests passed. Web coverage measured 86.88% of statements and 77.52% of branches.

The eight browser journeys passed in 58.6 seconds with a hypothetical move, interactive Stockfish call and navigation back to the saved child.
