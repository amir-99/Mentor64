# Implementation map

[Product specification](PRODUCT_DESCRIPTION.md) · [Phase order](../README.md) · [Passing gates](quality/README.md) · [Evidence template](quality/evidence.md)

For the learner experience, see the [comparison research](learner-research.md), [redesign and implementation status](implementation/learner-redesign.md) and [test results](quality/learner.md).

Use the product module ID to find the work that implements it. Start with the linked phase and read the gate for each numbered step. The code locations below are proposed paths under `internal/` unless shown from the repository root.

| Module | Primary location | First delivery and later checks | Key invariant |
| --- | --- | --- | --- |
| M01 Browser | `/web/src/` | [1.5](implementation/01-foundation.md), [6.4](implementation/06-release.md) | Every view agrees with the server revision. |
| M02 Accounts | `account/` | [1.3](implementation/01-foundation.md), [6.2](implementation/06-release.md) | Sessions, preferences and consent belong to one learner. |
| M03 Rules | `chess/` | [1.4](implementation/01-foundation.md) | History reproduces legal moves and outcomes. |
| M04 Stockfish | `engine/` | [2.1, 2.3](implementation/02-analysis.md) | Every accepted line replays legally. |
| M05 Instructor | `instructor/` | [3.1, 3.3](implementation/03-instructor.md) | Hosted instruction respects consent and budget. |
| M06 Tools | `llm/` | [3.2](implementation/03-instructor.md), [5.4](implementation/05-arena.md) | Go authorizes every action. |
| M07 Ingestion | `ingest/` | [2.2](implementation/02-analysis.md), [7.2](implementation/07-expansion.md) | Only authorized completed games enter analysis. |
| M08 Analysis | `analysis/` | [2.3, 2.5](implementation/02-analysis.md) | Played and candidate scores share a root and perspective. |
| M09 Features | `features/` | [2.4](implementation/02-analysis.md), [7.3](implementation/07-expansion.md) | Motifs cite observable evidence. |
| M10 Skills | `student/` | [4.2](implementation/04-academy.md), [6.1](implementation/06-release.md) | Estimates expose confidence and sample size. |
| M11 Memory | `memory/` | [3.4](implementation/03-instructor.md) | Corrected and deleted memories stay out of context. |
| M12 Knowledge | `knowledge/`, `/content/` | [4.1](implementation/04-academy.md) | Publication requires review and documented rights. |
| M13 Curriculum | `curriculum/` | [4.3](implementation/04-academy.md) | Plans preserve prerequisites, time limits and versions. |
| M14 Lessons | `lesson/` | [4.4](implementation/04-academy.md), [5.1](implementation/05-arena.md) | Only valid step transitions advance progress. |
| M15 Exercises | `exercise/` | [4.5](implementation/04-academy.md) | Verified alternative solutions receive credit. |
| M16 Walkthroughs | `walkthrough/` | [3.5](implementation/03-instructor.md) | Reveals are recorded and the game stays immutable. |
| M17 Simulations | `simulation/` | [5.1](implementation/05-arena.md) | Branch edits preserve parent and sibling history. |
| M18 Arena | `match/` | [5.2–5.4](implementation/05-arena.md) | Move, clock and event commit together. |
| M19 Opponents | `opponent/` | [5.2](implementation/05-arena.md), [7.4](implementation/07-expansion.md) | Strength settings cannot affect analysis. |
| M20 Opening and endgame | `academy/` | [4.1, 4.5](implementation/04-academy.md), [7.3](implementation/07-expansion.md) | Repertoire and technique drills use legal examples. |
| M21 Assessment | `assessment/` | [4.2](implementation/04-academy.md), [5.4–5.5](implementation/05-arena.md), [6.1](implementation/06-release.md), [7.5](implementation/07-expansion.md) | Assisted practice stays separate from independent results. |
| M22 Revision | `revision/` | [4.6](implementation/04-academy.md) | A retried attempt schedules one review. |
| M23 Storage | `store/`, `/db/` | [1.2](implementation/01-foundation.md), [6.5](implementation/06-release.md) | Committed data survives restart and recovery checks. |
| M24 Jobs | `jobs/` | [1.2](implementation/01-foundation.md), [2.2–2.5](implementation/02-analysis.md) | Retried work has one durable effect. |
| M25 Administration | `admin/`, `platform/` | [1.1–1.3](implementation/01-foundation.md), [6.2–6.5](implementation/06-release.md) | Operations remain auditable without exposing student content. |
| M26 Accessibility and voice | `/web/src/`, `instructor/` | [1.5](implementation/01-foundation.md), [7.6](implementation/07-expansion.md) | Every core task works with the keyboard and without audio. |

## One fixture across the phases

Use this synthetic game for a short integration check with the learner playing White. Include it once among the 30 distinct import fixtures. A complete test suite also needs the other positions and fault cases in the phase guides.

```pgn
[Event "Training fixture"]
[Site "?"]
[Date "????.??.??"]
[Round "-"]
[White "Learner"]
[Black "Opponent"]
[Result "0-1"]

1. f3 e5 2. g4 Qh4# 0-1
```

1. Replay four plies. After `2. g4` Black is to move. The final move is `d8h4` and ends the game.
2. Review White's second move from the position **after** `1... e5`. Verify the played line leads to mate and compare a legal alternative from that same root. Keep the mate score distinct from centipawns.
3. Ask the learner to predict the threat before revealing the queen move. Link the explanation to the analysis run and mark the reveal as assistance.
4. Branch with `2. g3`. Check that the pawn on g3 blocks the h4–g3–f2–e1 diagonal. Preserve the original four plies and result. This illustrates one way to avoid immediate mate without asserting a unique best move.
5. Link practice to king safety. Use another unseen position for independent testing. The original observation and assisted attempt alone cannot establish mastery.
