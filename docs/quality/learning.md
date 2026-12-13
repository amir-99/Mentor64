# Learning logic, chess features and curated content

[Gate rules](README.md) · [Academy](../implementation/04-academy.md) · [Assessment](../implementation/05-arena.md)

## Authoring and review

Store reviewed Markdown with typed JSON metadata in `content/`. Give each concept a stable ID, version, objective, level, prerequisites, source, rights, reviewer and publication state. Give every example an initial position, required history, moves, teaching point and acceptable outcomes. Sanitize Markdown. Keep generated drafts separate until reviewed.

Separate observable features from strategic judgments. Store motif, pieces, squares, source position and confidence. Require legal counterplay checks before calling a tactic forced. Define an explicit objective and acceptable alternatives for each exercise. Publish ambiguous material as discussion or hold it for review.

Version the score function, assistance categories, uncertainty policy, mastery threshold and review intervals. Use a fixed clock in tests. Keep self-reports, hints, independent results and generated observations distinguishable. Use exposure history and normalized position identity to exclude previously seen assessment material, including transpositions.

## Required fixtures and checks

| Area | Test design | Pass condition |
| --- | --- | --- |
| Catalog | Validate the entire corpus on every content change. Inject duplicate IDs, missing prerequisites, cycles and missing rights into negative fixtures. | Every published item resolves, has review and rights evidence and replays legally. Every injected defect fails validation. |
| Detectors | Per motif use at least five reviewed positives, five close negatives and a counterplay case. Include both colors. | All expected labels, pieces and squares match. No false forced claim on a refuted line. |
| Exercises | Recheck every published line and plausible alternative under a pinned [verification profile](engine.md). Include two sound moves, a tempting refutation and an inconclusive position. | Accept every reviewed solution. Reject the refutation. No unresolved exercise is published with a unique answer. |
| Skills | Replay no data, one observation, conflicting results, assisted success, independent success, duplicate event and deletion. | Exact expected sample counts, confidence and mastery decisions. Reordering delivery preserves the result when replayed by event time and stable ID. |
| Planning | Run novice, sparse-history and repeated-mistake cases against a fixed time budget. Replay after a goal change. | Zero missing prerequisites or time overruns. Every selected target has an evidence or starter rationale. Prior versions remain reproducible. |
| Scheduling | Compare miss, hint, unaided success, retry, clock shift and restored queue. | Exact due dates match the versioned policy. One attempt causes one schedule update. |
| Assessment | Check practice and held-out sets for overlap including equivalent positions. Recompute reports from evidence. | Zero overlapping scored tasks. Every score links to an eligible attempt, cohort and policy version. |

## Educational measures

Report unaided accuracy as correct first unaided attempts divided by eligible unseen tasks attempted. Report delayed recall at a declared interval and recurring error rate per comparable opportunity. Include sample counts, time control, starting skill and uncertainty. Show insufficient evidence for an empty denominator. Keep training engagement separate from mastery.

At release require a chess review of the core lessons and exact metric reproduction on fixtures. Claims of improvement require the [separate comparison study](../implementation/07-expansion.md).
