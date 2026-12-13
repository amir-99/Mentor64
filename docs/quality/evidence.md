# Gate evidence record

Copy this into the change review or release report. Use one row per assertion. Attach sanitized reports to the reviewed revision. Keep keys, learner data and raw prompts out of evidence.

| Field | Record |
| --- | --- |
| Scope | Phase, step IDs, module IDs, affected stacks and previous passing handoff |
| Candidate | Commit, image digests, migration and schema versions, engine build, prompt and provider model IDs where applicable |
| Reproduction | Command or manual procedure, fixture revision, seed, environment, load and cache state |
| Risk | Failure impact, deployment order, rollback trigger and recovery procedure |
| Review | Author, reviewers, run date, decision and follow-up owner |

| Step / check | Expected threshold | Actual value and sample size | Artifact link | Pass / fail / blocked |
| --- | --- | --- | --- | --- |
| | | | | |

For each failure record the first failing input, observed effect, issue, correction and rerun. Explain any inapplicable stack. Include domain sign-off for new teaching material and operator sign-off for recovery. Apply the [decision rules](README.md) before recording the final outcome.
