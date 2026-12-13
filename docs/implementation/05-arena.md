# 5. Simulation and arena

[Academy](04-academy.md) · [Gate rules](../quality/README.md) · [Next phase](06-release.md)

**Entry.** Use an immutable game, an approved lesson position, a held-out test set and a verified opponent pool. Cover M17–M19 and the independent assessment path of M21. Use a controllable clock for transitions and a real clock for latency.

**Proposed clock policy.** Timed games continue during browser disconnects. Measure elapsed time monotonically while running. Persist remaining time, server timestamp, active side and revision on each transition. On server recovery deduct verifiable downtime once. If clock continuity cannot be established, suspend the game and exclude it from independent scoring. Show this policy before play.

| Step | Implementation | Passing gate |
| --- | --- | --- |
| 5.1 Branch a position | Add `POST /api/v1/simulations`, parent-linked variation nodes, undo, reset, comparison and entry from lessons or a finished match report. Label hypothetical play. | Create two sibling branches and reset one. The other branch, parent history, repetition state and original PGN are unchanged. Reject stale revisions, active matches, unreported moves and cross-owner sources. |
| 5.2 Start a match | Create matches from standard setup or authorized branches. Freeze color, mode, time control and difficulty. Confirm instructor-proposed starts. Use full-strength analysis separately from bounded opponent settings. | Every opponent reply in the [engine suite](../quality/engine.md) is legal. Switching difficulty leaves evaluation options unchanged. Failed or late replies cannot advance the wrong turn. |
| 5.3 Commit play | Authorize WebSocket commands, check revision and command ID, debit time and commit move, clock, outcome and event atomically. Support resignation, draws, timeout and reconnect snapshots. If a socket drops, allow an authenticated terminal snapshot to end retries. Only a live socket can enable moves. | Race two commands, retry an accepted ID and disconnect during each side's turn. No double move or double debit. Boundary-time, checkmate, draw and restart cases match the clock fixtures. |
| 5.4 Enforce assessment | In Go, deny hints, analysis, comparison, instructor and solution access during independent play. Gate related routes, other tabs, tools, caches and replay. Permit only the private opponent search needed for the match. | [Access matrix](../quality/operations.md) shows zero assistance across REST, SSE, socket, job and tool paths. No answer or evaluation enters the student payload before completion. Guided play remains marked assisted. |
| 5.5 Reassess | On terminal commit enqueue post-game analysis once. List the owner's latest 50 finished matches in Games immediately. Show the terminal result while the report is pending. Open a selected decision after analysis. Link move evidence to held-out results, update skills and propose the next course version. | Leaving the board immediately after resignation keeps the match visible and denies replay until a report exists. Duplicate terminal events and worker retries produce one result and one contribution per observation. Assisted or previously exposed questions never count as independent transfer. Mixed-load [timing gates](../quality/README.md) pass. |

## Exit demonstration

Continue a branch as guided practice, then finish a distinct exam match after reconnecting. Compare the original game checksum, final clocks, event sequence and skill evidence. Attach the denial tests, timing report and post-game analysis. Phase 6 must reproduce this on the release build through Nginx.

Apply [contracts](../quality/contracts.md), [Go](../quality/go.md), [data](../quality/data.md) and [learning](../quality/learning.md) standards.

## Implementation evidence

See [learner checks](../quality/learner.md) and [5.1 variation checks](../quality/arena.md#51-variations).

See [5.2 match and opponent tests](../quality/arena.md#52-match-setup-and-opponent).

See [5.3 committed play and socket checks](../quality/arena.md#53-committed-play) and [browser connection tracing](../quality/arena.md#browser-connections). Verify both local HTTP hostnames, a stalled connection, correlation across reconnects and redaction on denied upgrades.

See [5.4 independent access checks](../quality/arena.md#54-independent-play).

See [5.5 grading, replay and load checks](../quality/arena.md#55-post-game-evidence).
