# Quality gates

[Delivery plan](../../README.md) · [Evidence record](evidence.md) · [MVP acceptance](../implementation/06-release.md)

The [phase 1 evidence](foundation.md) reports the implemented checks and their measured results. Unmeasured thresholds remain proposed acceptance criteria. The ordinary read target comes from product §14. The other numeric thresholds below and in the guides turn the product goals into initial test budgets. Review them against the first measured baseline. Change a threshold in a reviewed decision with before/after data before applying it to a new run.

## Which checks apply

Select every row touched by a change, including indirect consumers. For example, a new board action affects Go validation, event contracts, the browser and instructor policy. Run previously introduced regression tests in every subsequent phase.

| Standard | Applies to | Minimum evidence |
| --- | --- | --- |
| [Go and chess domain](go.md) | All Go binaries, rules, application services | Build, static analysis, coverage, race and fixture results |
| [PostgreSQL and River](data.md) | SQL, pgx, sqlc, goose, jobs, search and caches | Fresh install, upgrade, integrity and worker recovery traces |
| [HTTP and events](contracts.md) | chi, OpenAPI, generated clients, SSE and WebSockets | Schema diff, client build and transport replay tests |
| [React and TypeScript](web.md) | Vite SPA, state, styling, charts and accessibility | Type check, component coverage, browser and keyboard evidence |
| [Stockfish and UCI](engine.md) | Native engine artifact, Go adapter, analysis and opponent | Artifact identity, protocol fixtures and real engine report |
| [Hosted AI APIs](ai.md) | Adapters, prompts, tools, memory, background generation, future AI APIs | Policy tests, usage ledger and reviewed teaching samples |
| [Learning logic and content](learning.md) | Markdown/JSON, detectors, curriculum, exercises, scoring | Reviewed examples, solution replay and scoring audit |
| [Nginx and Docker Compose](deployment.md) | Images, networks, TLS, gateway, volumes and restart | Rendered topology, gateway probes and restart results |
| [Security and operations](operations.md) | Every service, identity, data lifecycle, slog and OpenTelemetry | Access matrix, redaction tests, alerts and restore report |

## Decision points

| When | Who decides | Pass condition |
| --- | --- | --- |
| Before implementation | Change author | Identify the step, prior handoff, affected modules, risks, input fixture, expected result and failure case. Resolve decisions that affect the test. |
| Pull request | CI and code reviewer | All applicable stack checks pass on the proposed revision. New behavior has success and rejection tests. Fixes include a regression test. Review schema, privacy, operational impact and rollback. |
| Step completion | Implementer and reviewer | Demonstrate every assertion in that step's gate column, including negative paths. Attach observed values and artifacts to the step ID. |
| Phase completion | Phase owner | All steps and the phase exit scenario pass together on one build. Repeat earlier phase scenarios. Include domain review where specified. |
| MVP release | Release owner | All phase 6 gates pass on the same candidate, with operator and chess reviewer evidence. Keep unapproved features disabled. |
| Optional rollout | Feature owner | Phase 7 common checks and the selected feature's gate pass. Verify the previous MVP path with the feature disabled. |

Run deterministic checks on every change. Run longer fuzzing, fault injection and load tests nightly and again for the relevant phase exit and release. Use isolated synthetic accounts and a pinned engine. Pull requests use deterministic HTTP fixtures with outbound calls blocked. Run approved hosted API checks in a protected environment at instructor acceptance, after provider, prompt or policy changes and before release.

**Failure policy.** Missing evidence, skipped required tests, empty suites and intermittent failures block the affected gate. Record the failure, fix its cause and rerun the affected checks plus downstream scenarios. Keep original results. A passing retry alone cannot close a failure. Mark a check inapplicable only when its stack or feature is outside the change and record why. A disabled future feature cannot waive an MVP requirement.

Always block on any accepted illegal move, lost committed state, unauthorized read or write, exam assistance, leaked secret, unapproved outbound data or unsupported executable teaching action. A coverage or latency score cannot override these outcomes.

## Measurement protocol

- **Correctness** uses counts of passing cases over the full versioned fixture set. Every enumerated case must pass. Save fixture revision, seed, build IDs and first divergent move or event. For probabilistic outputs, use the separate [teaching rubric](ai.md).
- **Coverage** uses executed statements or branches divided by instrumented totals as specified per stack. Exclude generated and vendored files, tests and fixtures only. Publish exclusions and raw reports. Inspect untested decision paths even when the percentage passes.
- **Latency** uses the nearest-rank p95, sorted observation number `ceil(0.95 × N)`. Measure through Nginx with a monotonic client timer. Count errors and timeouts separately. Any unexpected error or timeout fails the run. Never drop slow successes.
- **Reference run** records CPU architecture, cores, RAM, container limits, network region, DB size, version pins and cache state. Seed 50 completed games per learner. Warm up for 60 seconds. Use ten concurrent sessions and at least 1,000 reads per route for game detail and skill profile once available. Require p95 **<300 ms per route**. Exclude external work from ordinary reads.
- **Mixed load** repeats the read test with a 50-game import in progress. Collect at least 100 interactive searches and 100 legal match commands during batch work, replenishing the batch if needed. Require search p95 **≤2 s** from request to legal response and move acknowledgement p95 **≤250 ms** from send to committed event, excluding the opponent turn. Measure coach latency separately under the [API budget](ai.md).
- **Recovery** compares pre-fault and restored IDs, revisions, checksums and derived counts. Verify all committed records through the backup checkpoint and one durable effect per retried job. Report elapsed time and the age of the restored checkpoint separately.
