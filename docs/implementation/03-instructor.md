# 3. Instructor and guided review

[Analysis](02-analysis.md) · [Gate rules](../quality/README.md) · [Next phase](04-academy.md)

**Entry.** Start with phase 2 reports for both colors and one position with inconclusive evidence. Cover M05, M06, M11 and M16. Choose a hosted provider, approved model, data policy and spending ceiling before live evaluation. Develop with scripted HTTP responses. The initial instructor uses learner settings and verified game facts until phase 4 adds skill estimates.

| Step | Implementation | Passing gate |
| --- | --- | --- |
| 3.1 Connect the provider | Share a Go client between API and worker. Apply consent, endpoint checks, context minimization, timeouts, quotas, usage accounting and cancellation to every request. Version prompts in `prompts/`. | Pass the [hosted API fault tests](../quality/ai.md) for both callers. Declined sharing and exhausted budgets generate zero requests. The browser bundle and logs contain zero credentials. |
| 3.2 Register tools | Implement the read and display tools in product §6 for available services. Resolve actor, ownership, mode and revision in Go. Validate schemas, line legality and evidence. Keep later tools unavailable until their services pass. | Every registered tool has allowed, invalid, foreign-owner and denied-mode cases. Reject invented evidence, stale revisions and unauthorized writes. No rejected call changes state or emits an action. |
| 3.3 Stream instruction | Persist message IDs and stream status, teaching text, validated board events and terminal state using the §8 SSE route. Separate generated prose from actions. | Reconnect after each event type. A repeated event moves the cursor at most once. A changed board invalidates pending actions. An interrupted message is marked incomplete. |
| 3.4 Add memory | Store typed, source-linked observations and summaries separately. Retrieve by owner and relevance, support inspection, correction and deletion, and recheck consent in queued work. | Delete or correct a memory, rebuild context and inspect the captured request. Zero deleted, superseded or other-user records appear. Summaries cannot update mastery. |
| 3.5 Build walkthroughs | Add prediction, annotation, reveal, comparison and guided questioning. Keep the original game immutable and persist a separate cursor, preview line and hint history. | Predict, reveal and compare a variation, then resume after reload. Original game checksum stays unchanged. Reveals and hints are recorded. The [teaching rubric and timing gate](../quality/ai.md) pass. |

## Exit demonstration

Discuss a critical move, show the verified alternative and request an unsupported claim. The instructor either obtains evidence or expresses uncertainty. Interrupt the provider and repeat the review using saved evidence and the board. Attach redacted tool traces, SSE replay, usage totals, latency samples and coach ratings. Phase 4 consumes source-linked observations and assistance flags.

Apply [contracts](../quality/contracts.md), [web](../quality/web.md), [deployment](../quality/deployment.md) and [operations](../quality/operations.md) checks to the full stream path.

## Implementation evidence

See [3.1 provider checks](../quality/instructor.md#31-hosted-boundary). The initial checks used scripted responses. The protected test override requires separate approval.

See [3.2 tool scope and fixtures](../quality/instructor.md#32-tools).

See [3.3 message and stream checks](../quality/instructor.md#33-messages).

See [3.4 learner memory checks](../quality/instructor.md#34-learner-memory).

See [3.5 guided review](../quality/instructor.md#35-guided-review) for the deterministic exit exercise and the open hosted evaluation gate.

See the [protected Hermes evaluation](../quality/instructor.md#protected-hermes-evaluation) for the later synthetic-only approval, prompt and observed token usage.

The [40 live cases](../quality/instructor.md#live-results) completed. The latency gate failed and the review rubric remains open.

### Selecting a decision (3.5)

Test both colors. Open a different move from analysis with `?ply=`, confirm no earlier solution is returned and return to the same decision. Only a submitted action moves the saved cursor. Show the recorded reply on reveal and label engine continuations separately. Verify a fresh prompt and fully visible Hint and Show what happened controls at 360 × 800 and 1440 × 900. Save a private summary, reload, reopen the saved type and clear it. See [redesign evidence](../quality/learner.md).
