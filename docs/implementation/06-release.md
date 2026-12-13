# 6. MVP release

[Arena](05-arena.md) · [Gate rules](../quality/README.md) · [Optional expansion](07-expansion.md)

**Entry.** All earlier exits have evidence. Freeze a candidate with pinned images, migrations, prompt and scoring versions, a named reference environment and a documented retention policy. Exercise M01–M25 and M26 core accessibility. Use fresh volumes for the clean install and a separate copy of the preceding schema for the upgrade.

| Step | Implementation and rehearsal | Passing gate |
| --- | --- | --- |
| 6.1 Finish progress reports | Show comparable cohorts, sample sizes, assistance, confidence, evidence links, delayed recall and due reviews. Separate time controls and hide unsupported trends. Let the learner inspect each included event, its local time, assistance and result. Link available game and match evidence to the exact decision. | Recompute displayed totals from the ledger using [learner checks](../quality/learner.md). All counts agree. No held-out position appears in practice before assessment. Removing an observation updates the aggregate. |
| 6.2 Complete privacy controls | Deliver scoped export, correction, deletion, retention jobs, admin audit and revocation. Test during analysis and generation. | [Operations checks](../quality/operations.md) pass. Export contains only the owner. Deletion invalidates derived data, cached context and queued work. Retried jobs and restore cannot republish deleted data. |
| 6.3 Qualify the deployment | Assemble production Nginx, TLS, Compose overrides, health probes, monitoring and release inventory. Document startup, upgrades, certificate renewal, provider disablement, backups and recovery. | [Deployment checks](../quality/deployment.md) pass for both installs. Only web is public. Scan and license reports pass. Operators can identify a provider outage, engine fault and queue backlog from redacted signals. |
| 6.4 Run the full journey | Execute the scenario below through the public gateway on desktop and a narrow viewport. Exercise approved hosted instruction and the deterministic degraded path. | Every step has a trace and matching persisted evidence. Keyboard checks pass. Zero unexpected errors, unusable screens or ungrounded board actions. |
| 6.5 Test capacity and recovery | Run [reference and mixed loads](../quality/README.md), [teaching evaluation](../quality/ai.md), worker interruption, engine replacement, API restart and a database restore into an isolated stack. | All budgets pass. No lost committed changes on restart, missing checkpoint records on restore, duplicate job effects or exposed data. Record observed recovery time and checkpoint age against declared targets. |
| 6.6 Decide release | Collect the [gate record](../quality/evidence.md), artifact digests, rights review, known limitations, deployment order and rollback rehearsal. | All MVP gates pass on this candidate. Reviewer, operator and chess reviewer sign off. A changed artifact requires rerunning its gates and the full journey before promotion. |

## Acceptance journey

1. Register two test learners. Import the phase 2 manifest for one. Start the other with no games. Confirm independent dashboards and an authorized source record.
2. Follow a critical decision to its engine evidence. Ask the instructor for a walkthrough, predict a move and open the verified alternative. Check that the source game stayed immutable.
3. Build a course, complete a board lesson, solve a personal exercise with a hint and check the due date. Reopen saved material with provider access disabled.
4. Branch a mistake, play a practice match and complete an unaided test on a fresh position. Verify denial of assistance, post-match processing and a traceable profile update.
5. Restart, resume and export. Delete one learner, replay queued jobs and rehearse restore with deletion records applied. The remaining learner's history and next review must be unchanged.

**Rollback.** On integrity, privacy or exam failure, stop affected traffic and workers. Preserve sanitized diagnostics. Use the last verified compatible images with the expanded schema. If incompatible, follow the rehearsed recovery plan and reconcile later writes and deletions before reopening. Repeat the failed gate and journey.

## Development evidence

The [rehearsal record](../quality/rehearsal.md) tracks the work and open gates. Phase 3 latency, expert review and approval of the held-out set prevent entry into final qualification.

The [release decision and candidate inventory](../quality/rehearsal.md#66-decision-on-2026-12-13) record an explicit hold. The [operator runbook](../quality/runbook.md) covers the isolated HTTPS stack, health checks and recovery drill.
