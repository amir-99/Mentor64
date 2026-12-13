# Academy implementation evidence

[Phase 4](../implementation/04-academy.md) · [Learning checks](learning.md)

## 4.1 Catalog

The [catalog](../../content/catalog.json) contains four original starters and [60 imported lessons](lesson-sources.md) from three collections. The import adds 47 recall tasks, one defense and 12 mates in one. [Validation](../../internal/knowledge/catalog.go) checks Markdown, rights, the full dependency graph and every example. Only published entries with a recorded reviewer and published prerequisites are returned.

Run `go test -cover ./internal/knowledge`. The [suite](../../internal/knowledge/catalog_test.go) checked all 64 entries and rejected invalid examples, bad histories, missing rights, missing reviews, unsafe text, dangling or cyclic prerequisites, duplicate IDs and a refuted defense. Local coverage was 94.6%. The suite also hides a draft in a mixed catalog and rejects a published lesson with a draft prerequisite.

On 13 December 2026 the user explicitly approved publication of all 64 version 1 lessons. The catalog records this decision as `User approval (2026-12-13)`. Only the reviewer and state fields changed. This approval covers the current versions only. Independent expert review of the objectives, explanations, examples and alternatives remains outstanding for the [release decision](rehearsal.md#66-decision-on-2026-12-13).

The publication run passed `sh scripts/check-go.sh` with 2,967 of 3,572 statements covered (83.06%), including Stockfish 19 verification, race checks and PostgreSQL integration. The starter example accepted a legal defense before independent play and was blocked in both sessions during the match. The diagnostic and prerequisite-dependent lessons stayed outside the unscored examples.

## 4.2 Baseline

[Migration 8](../../db/migrations/00008_skills.sql) adds an owner-scoped event ledger with unique source IDs. Stop writers before rollback and retain the additive table. [The read model](../../db/queries/academy.sql) also draws from completed authorized analyses, using the learner's color and only verified missed defenses against immediate mate. Recency for imports uses ingestion time. A removed game drops out on replay. The estimate describes recorded learning opportunities. Imported errors alone cannot estimate overall game accuracy.

[Policy skills-v1](../../internal/student/skill.go) groups by skill and time control. Each recent observation weighs eight, halved after 30 days and quartered with help. Percentages round down. Confidence stays low below three unassisted observations. High confidence requires five independent attempts. Mastery requires high confidence and at least 80% both independently and overall. Only the server may classify events. The optional queen diagnostic accepts every legal mate in one from the published position and never confers independent credit. Omission leaves the starter route available.

[Replay fixtures](../../internal/student/skill_test.go) cover no observations, sparse and recurring misses, deletion, duplicate delivery, conflicting results, recency, assisted-only practice and five independent successes. [Integration fixtures](../../integration/academy_test.go) select the four published starters for a fixed test course, reject illegal and repeated attempts, and check owner, session and mode restrictions. A draft diagnostic stays hidden.

The full Go check passed with 84.44% total and 95.35% student coverage. OpenAPI lint, TypeScript generation and type checking passed.

## 4.3 Planner

[Course policy v1](../../internal/curriculum/course.go) scores recorded gaps by miss count, weighted score deficit and confidence. Avoiding immediate mate carries triple weight. An objective that matches a goal keyword gets 250 additional points. Ties use stable concept IDs. This is a starting heuristic. No learning benefit has been measured. Prerequisites and the requested objective must fit together. An empty approved catalog or insufficient time prevents activation.

[Migration 9](../../db/migrations/00009_courses.sql) stores the ordered objectives, minutes, evidence, scoring snapshot, goal and policy in each immutable version. Keep rows for rollback. The active plan is the latest committed version. Go requires confirmation, command identity and the expected active revision. There is no model proposal path.

The [fixture suite](../../integration/academy_test.go) checks three learner histories for budgets of 1–15 minutes, including budgets too short for a lesson. It replays the original command after a goal change and rejects missing confirmation, stale revisions and foreign reads. AI sharing was disabled for generation. In a separate local Nginx run, a synthetic account with a 156-minute budget received all 64 published lessons exactly once, with prerequisites in order. The budget equals the sum of the estimates.

Full Go gate passed with 84.47% coverage. OpenAPI lint, TypeScript generation and type checking passed.

## 4.4 Lesson player

[Migration 10](../../db/migrations/00010_lessons.sql) stores a versioned cursor after each accepted step. Completion is unique by owner, course version and concept. Rollback retains history and disables writes. [Go](../../internal/lesson/player.go) requires an explanation, demonstration, legal prediction, successful move and comparison. A failed legal move stays at the same requirement. Two hint levels persist across reloads. Every lesson completion is assisted because an example was shown.

[The integration test](../../integration/academy_test.go) reads back every cursor, retries every command, checks stale and invalid actions, and counts the four unique completions in its test course. The [React test](../../web/src/App.test.tsx) covers skipping and taking a diagnostic, generating a course, hints and completing a lesson. A full-catalog replay through Nginx checked each lesson’s text and move history, submitted 320 transitions and read back a completed course. [Browser coverage](../../web/tests/analysis.spec.ts) exercises the published examples, practice link, optional diagnostic, plan generation and cursor recovery after reload.

The first publication browser run had three failures because Today now offers two starter examples before the import fallback. The test now checks both suggestions and the newly available practice link. All 16 Chromium and Firefox keyboard and touch journeys passed on the full rerun. Web lint, type checking, production build and 17 component tests passed with 85.94% statement and 80.54% branch coverage.

The complete Go check passed at 84.32%. OpenAPI lint, TypeScript, ESLint, production build and seven component tests passed. Web coverage measured 90.11% of statements and 81.64% of branches.

All eight Playwright journeys passed through the isolated stack in 53.6 seconds across Chromium and Firefox keyboard and touch projects.

## 4.5 Practice

The [catalog practice test](../../internal/exercise/verify_test.go) uses `STOCKFISH_TEST_BINARY` to check every entry, including drafts, without publishing any of them. All 64 passed with the pinned Stockfish 19 binary. The 60 imports use standard starts with replayable histories. The new [f7 defense](../../content/defend-f7.md) has eight legal answers that survive the next turn. Each of the 12 imported mate positions has one immediate mate. The four-starter integration course stays fixed for budget and progress comparisons.

On 13 December 2026, `sh scripts/check-go.sh` passed for the import, including static checks, race tests, native searches and PostgreSQL integration. Coverage after exclusions was 2,969 of 3,572 statements (83.12%). The setup and example moves in the review guide matched Go replay for all 60 imports. Browser checks were outside this content change. Independent chess review is outstanding.

[Verification](../../internal/exercise/verify.go) enumerates legal moves against the precise objective, then runs the pinned 60,000-node verification profile for each accepted root before saving a key. The only custom start admitted by the gateway is the fixed queen ending, restricted to verification. A personal defense uses an owned, completed analysis and the full history before the missed defense. Opening recall compares repetition identities including legal en passant rights. Endgame conversion here covers mate in one.

The first live binary fixture returned an upper bound for a2a4 after 1.f3 e5. The objective is survival of the next move. Go now proves that property exhaustively. An engine bound cannot establish a solution or numeric claim. The legal continuation is retained with the original bound. Missing root lines, wrong engine identities, illegal replies and ambiguous single-answer keys fail validation.

[Migration 11](../../db/migrations/00011_exercises.sql) separates the private answer key from the attempt display. Keep both tables when rolling back and disable exercise writes first. [Native checks](../../internal/exercise/verify_test.go) cover two successful defenses, one refutation, a queen mate, transpositions and inconclusive verification. [Database checks](../../integration/academy_test.go) exercise duplicate commands, elapsed time, two hint levels, one miss and two unassisted retry successes. None count as independent. The component suite, lint, type checking, OpenAPI and production build passed. Web coverage measured 90.35% of statements and 82.02% of branches.

The complete Go gate passed with 1,943/2,317 statements (83.86%), including the pinned binary and PostgreSQL.

## 4.6 Review queue

[Migration 12](../../db/migrations/00012_reviews.sql) adds an immutable due date per graded attempt. A River reminder and the attempt commit together. Stop the review worker before rolling back and retain rows. [Interval v1](../../internal/revision/schedule.go) schedules misses ten minutes later, assisted success at 09:00 the next local day and unaided success at 09:00 three local days later. The instant is stored in UTC and displayed in the current learner zone. A change of zone affects future calculations. The latest attempt per concept supersedes older reminders. The dashboard reads due dates from PostgreSQL even if the worker has been down.

[Calendar fixtures](../../internal/revision/interval_test.go) cover midnight and both New York daylight-saving changes. The [database fixture](../../integration/academy_test.go) submits each attempt twice, checks three durable jobs for three attempts, reconstructs the queue after changing zone and delivers stale and duplicate reminders to fresh worker instances. Only the current reminder activates. The [tool matrix](../../integration/tools_test.go) exercises 14 tools including progress, reviewed concepts and three proposals. Proposals cannot mutate mastery or start training. Live provider execution remains disabled.

### Synthetic course replay

| History | Saved version | Minutes | Objective | Accepted alternative | Next review |
| --- | --- | --- | --- | --- | --- |
| Three missed defenses | 1 | 5 | Prevent immediate mate | e2e4 | Third local day at 09:00 |
| No games or diagnostic | 1 | 3 | Recall a central opening | d2d4 | Third local day at 09:00 |

Both paths use the four published starters, with a saved cursor at each lesson transition. Exercise attempts are separate from guided lesson completion. Instructor proposals use scripted validation only. A passing fixture run cannot qualify published chess instruction.

The full Go check passed at 83.72% coverage. OpenAPI lint, TypeScript, web lint, production build and seven component tests passed with 90.47% statement and 81.89% branch coverage. All eight Chromium and Firefox journeys passed on the updated development stack in 55.3 seconds.
