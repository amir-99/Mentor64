# 4. Personalized academy

[Instructor](03-instructor.md) · [Gate rules](../quality/README.md) · [Next phase](05-arena.md)

**Entry.** Use phase 2 evidence and phase 3 assistance records. Cover M10, M12–M15, basic M20, diagnostic M21 and M22. Seed three learners with different evidence. One has recurring missed threats, one has little data and one starts without games. Freeze the [learning fixtures](../quality/learning.md) before tuning.

| Step | Implementation | Passing gate |
| --- | --- | --- |
| 4.1 Curate concepts | Ingest reviewed Markdown and JSON into concepts, prerequisites, examples and objectives. Include a threat lesson, basic opening recall for both colors and a fundamental endgame drill. Provide a resettable unscored example from a published starter outside the diagnostic. | All published entries have rights, review state and legal examples. Examples leave the learner profile and schedule unchanged. Reject a cycle, missing prerequisite, invalid FEN and unreviewed content. |
| 4.2 Compute a baseline | Add an optional diagnostic and deterministic weighted skill estimates. Store sample size, recency, confidence, time control, assistance, policy version and source IDs. Expose `GET /api/v1/profile/skills`. | Replay the three learners against expected scores. Repeated evidence counts once. Sparse evidence stays uncertain. Skipping the diagnostic still yields a starter path. Assisted success alone never grants mastery. |
| 4.3 Plan a course | Add `POST /api/v1/courses/generate`. Rank gaps by frequency, impact, confidence and goals. Accept an optional owner-scoped import decision after reveal. Fit prerequisites and objectives to available minutes. Persist immutable versions. Validate any hosted suggestions and confirm consequential changes. | All three plans fit their budgets and prerequisite order. The recurring weakness receives a linked task. Reject an ineligible or over-budget choice without changing the active version. A selected defense replays the chosen game even when several share a theme. The planner works with AI sharing off. |
| 4.4 Deliver lessons | Implement the Go step state machine and synchronized board, teacher panel, hints and completion conditions. Start with explanation, demonstration, prediction, move and comparison. Connect simulation in phase 5, including play from a reviewed opening or ending in the active course. | Reload after each step and recover the same cursor. Reject skipped requirements, invalid transitions and stale moves. Repeated submission yields a single completion event. |
| 4.5 Verify practice | Generate candidates from mistakes and curated positions. Store acceptable moves and replies from a dedicated engine verification profile. Implement graded hints, opening transpositions and endgame conversion attempts. | Accept all supported alternatives and reject known refutations. Ambiguous single-answer tasks cannot publish. No solution is present in the pre-answer payload. Each attempt records elapsed time and help used. |
| 4.6 Schedule review | Use time-zone-aware due dates, durable jobs and versioned interval rules. Serve eligible activities through `GET /api/v1/today?minutes=5`. Open a due exercise directly and show its local review time. Enable course, concept, exercise and observation tools only after validation. | With a fixed clock, a miss is due before an unaided success. Test midnight, time-zone changes, daylight-saving boundaries and restart. Exactly one due item appears per scheduled review. Changing the session budget preserves the plan. Independent play blocks suggestions and examples. |

## Exit demonstration

Complete one short course from the recurring mistake and a second through the no-games path. Show the evidence behind each recommendation, an alternate solution and the next due review. Archive the plan versions, scoring replay and scheduler trace. Reserve unseen positions for phase 5. Keep answer keys out of student context and provider requests during assessment.

Use [learning](../quality/learning.md), [hosted AI](../quality/ai.md), [data](../quality/data.md) and [browser](../quality/web.md) standards.

## Implementation evidence

See [learner checks](../quality/learner.md) and [4.1 catalog validation](../quality/academy.md#41-catalog). The user approved the four starters and [60 imported lessons](../quality/lesson-sources.md) for publication on 13 December 2026. Independent chess review remains open for release. For M12 and M20, match each imported position and answer to its source, preserve the license notice and verify that no draft reaches a learner. Step 4.5 checks the whole catalog with the native verification profile.

See [4.2 skill replay and diagnostic checks](../quality/academy.md#42-baseline).

See [4.3 course versions and budget checks](../quality/academy.md#43-planner).

See [4.4 lesson state and board checks](../quality/academy.md#44-lesson-player).

See [4.5 verified practice and retry checks](../quality/academy.md#45-practice).

See [4.6 scheduler, proposal checks and synthetic course replay](../quality/academy.md#46-review-queue).
