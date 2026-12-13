# 7. Optional expansion

[MVP release](06-release.md) · [Gate rules](../quality/README.md)

**Entry.** Start from a passing MVP. Each row is an independent feature. Choose only the rows being shipped. Keep others disabled. No expansion is required to pass phase 6.

| Step | Implementation | Passing gate |
| --- | --- | --- |
| 7.1 Approve an experiment | Name the owner, eligible cohort, baseline, primary outcome, minimum improvement, sample size, cost ceiling, retention period and stop conditions. Record provider and data rights. | Reviewers can reproduce the baseline. With the flag off, the MVP journey passes and there are zero feature requests or background calls. |
| 7.2 Add a game source (M07) | Require written authorization for the intended automated educational and AI processing before enabling Chess.com. Implement bounded sequential sync, cursors, backoff and revocation. | No permission or revoked access causes zero outbound requests. With approved fixtures, overlapping pages, throttling and restarts yield every eligible completed game exactly once and zero live games. |
| 7.3 Expand chess instruction (M09, M20) | Add reviewed motifs, opening transpositions and endgame drills. Record tablebase coverage and applicable draw assumptions if used. | All [content and engine checks](../quality/learning.md) pass. Out-of-coverage positions never receive a tablebase verdict. Equivalent opening paths produce the same repertoire choices where rights and state match. |
| 7.4 Calibrate opponents (M19) | Compare a proposed policy to existing difficulty bands. If using a prediction model, call an approved hosted API through Go. Keep Stockfish available for fallback. | Zero illegal replies or exam leaks. Provider timeout selects the tested base policy within the turn budget. Independent match results meet the preregistered calibration target. |
| 7.5 Improve assessment (M21) | Evaluate a new scoring version on held-out positions and delayed tests, controlling for starting skill and time spent. | No training/test overlap. Publish comparison counts, uncertainty and preregistered outcome. Old results reproduce under their original version. |
| 7.6 Add speech (M26) | Obtain microphone and processing consent. Route speech recognition and synthesis through approved hosted APIs. Provide captions, interruption and text controls. | Denial sends zero audio. Cancellation stops capture and playback. Retention expiry removes test audio. Text-only completion passes. A transcript cannot directly execute a move or bypass exam rules. |
| 7.7 Roll out or revert | Run the selected feature against its baseline. Monitor cost, latency, failures and the learning outcome. Rehearse disabling it with jobs in flight. | Meet the declared improvement and cost limits plus all relevant MVP gates. Otherwise disable the feature, stop its jobs and verify the prior journey without data loss. |

Attach the experiment report, rights evidence, [API review](../quality/ai.md) where applicable and the [operational rollback record](../quality/operations.md). Inconclusive results do not support a learning improvement claim.
