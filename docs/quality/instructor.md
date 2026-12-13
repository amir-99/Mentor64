# Instructor implementation evidence

[Phase 3](../implementation/03-instructor.md) · [Hosted checks](ai.md)

## 3.1 Hosted boundary

The development stack has no hosted credentials or outbound provider network. [The shared Go adapter](../../internal/llm/client.go) implements a single [Chat Completions](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create) request with a [versioned prompt](../../prompts/review-v1.txt). Selecting this wire protocol does not authorize any provider. The initial checks used scripted transports. See the protected evaluation below for later live results. Local credentials stay outside the build and repository.

A future protected deployment requires an operator-controlled `LLM_APPROVAL_FILE` with `base`, `model`, `dataPolicy`, positive integer `input` and `output` price ceilings in USD microdollars per token, and cumulative `learner` and `deployment` ceilings in microdollars. The default adapter pins the OpenAI API base. Setting `provider` to `hermes` in the operator file instead pins the full HTTPS gateway URL ending in `/external-api/v1`. No provider tools or streaming are requested. Both adapters require bounded token usage in the response. The environment must match the pinned HTTPS API base and the model must match the operator's selection. Environment variables `LLM_API_BASE_URL`, `LLM_MODEL` and a private `LLM_API_KEY_FILE` are required. No redirects, speculative retries or provider fallback. Requests contain a fixed objective, experience level and one decision. No raw PGN or identity is sent.

[Migration 4](../../db/migrations/00004_instructor.sql) adds a default-off independent mode and persistent usage ledger. Apply before enabling callers. Keep the ledger during rollback. The five-second lock timeout bounds lock acquisition. Each call reserves 4,096 input and 512 output tokens at the configured ceilings under a transaction lock. Ambiguous failures retain the reservation. A process crash cannot free a potentially billed reservation. No transaction spans provider I/O.

Run the [Go gate](../../scripts/check-go.sh) with the verified engine. [HTTP fixtures](../../internal/llm/client_test.go) cover disabled and mismatched configuration, redirects, authorization and rate errors, server failures, timeouts, malformed, truncated and oversized replies. [Ledger fixtures](../../integration/provider_test.go) exercise API and worker consent, mode, owner, cancellation, revocation, redaction and a concurrent budget boundary. Protected evaluation and reviewer sign-off are outstanding.

## 3.2 Tools

[The registry](../../internal/llm/tools.go) exposes seven reads and two displays. Analyze and compare use the saved evidence for the scoped position. There is no model-selected search budget or owner. The [matrix](../../integration/tools_test.go) checks every registered name against an allowed request, a different owner, stale revision, independent mode, invented evidence, extra fields and missing fields. Variation moves must reproduce one stored line and replay legally. Highlights are limited to the referenced move endpoints or feature squares. No state-changing tools are registered.

## 3.3 Messages

[Migration 5](../../db/migrations/00005_instruction.sql) adds a message history per game with a five-second lock timeout. The API commits each pending message, command receipt and River job together. The worker authorizes the latest message and records a validated preview separately from prose. A newer revision interrupts any pending predecessor. Roll back by stopping submissions and retaining the message table.

The [stream](../../internal/transport/instructor.go) serves four [typed events](../../api/events/instruction.v1.json) per current message with IDs `4 × (revision − 1) + 1…4`. Superseded displays are never replayed into the current revision. On a gap the client can reconnect without a cursor to receive the latest message. The [integration test](../../integration/instructor_test.go) checks the suffix after every event, repeated submissions, invalid cursors, stale jobs, changed boards and independent-mode denial. Hosted generation returns a bounded reply before text delivery. No provider text is executed as a command.

## 3.4 Learner memory

[Migration 6](../../db/migrations/00006_memory.sql) adds learner observations and summaries keyed by owner, source game, ply and kind. It creates a new table under a five-second lock timeout. Preserve it when rolling back. Corrections overwrite prior content. Clearing a memory removes the topic and note while retaining a revision to reject stale edits. Memory has no scoring authority.

The [context test](../../integration/memory_test.go) checks the request after creating, correcting and clearing a memory. Only the current controlled topic for that learner and position is eligible for sharing. Free-text notes remain private. Generation reloads the latest message, permission and memory before dispatch and again before returning the result.

## 3.5 Guided review

[Migration 7](../../db/migrations/00007_walkthrough.sql) extends the allowed teaching objectives and adds a prediction to the private message history. It takes a table lock with a five-second timeout. Preserve the expanded schema when rolling back. The walkthrough uses one revision per accepted action, separate from game history. Preview navigation stays local within the current saved line. Reveals, explanations, hints and comparisons count as requests for assistance. No mastery is inferred.

Use [the phase 2 setup](analysis.md#local-exit-exercise), then run `node scripts/analysis.mjs` and `npm --prefix web run test:e2e`. The [gateway test](../../scripts/analysis.mjs) on 2026-12-13 replayed 30 reports, a prediction, reveal, comparison, unsupported uniqueness question and all 16 event suffixes. The original board and ordered history remained identical. The initial integration run found a missing prediction in the insert parameters. The corrected write and persistence assertion passed the full rerun.

The Go gate passed locally with 1,460/1,750 statements (83.43%), including the provider, tool, memory and replay fixtures. Redocly minimal lint had no findings. The event schema compiled and validated a display event. Type checking, ESLint, production build and six Vitest tests passed (346/383 statements and 279/337 branches). All eight Chromium and Firefox keyboard and touch journeys passed. [Browser checks](../../web/tests/analysis.spec.ts) include resuming after reload, private note creation and deletion, preview and original game access.

**Qualification remains open.** Development served saved evidence only. Hosted costs, latency, quality and 40-case chess review are unmeasured. The current interface uses fixed review questions. It does not expose a general chat or let model text drive the board. The tool registry is tested separately from live provider calls. No provider has been authorized for learner data.

The Hermes scripted worker and default API fixtures passed the concurrent ledger, consent and response checks. The complete Go gate measured 1,530/1,821 statements (84.02%). The live gateway remains unqualified.

## Protected Hermes evaluation

[Migration 15](../../db/migrations/00015_token_budget.sql) adds a separate token ledger, provider and decision reference. Retain the ledger and stop the evaluation worker before rollback. [Prompt v2](../../prompts/review-v2.txt) specifies guiding questions and uniqueness checks. Ordinary deployment still requires price and spending approval. The test-only policy requires a fixed HTTPS Hermes endpoint, model, `dataPolicy` of `synthetic-only`, exact SHA-256 digests of trimmed PGN records in `synthetic`, and positive `learnerTokens` and `testTokenLimit`. The latter cannot exceed 10 million. No learner notes enter these requests.

Use the [evaluation override](../../compose.evaluation.yaml) only on a separate synthetic Compose project with its own PostgreSQL volume and loopback port 18090. The worker alone receives the private test key and approval. The operator sets `EVALUATION_UID`, `EVALUATION_GID` and `EVALUATION_BASE`. Run `node scripts/evaluate.mjs` to print the fixed case digest. With approved access, the [runner](../../scripts/evaluate.mjs) accepts `--probe`, then `--run`. It refuses to redispatch a locked run. Keep artifacts private for chess review. No raw response is logged or committed. A failed request retains its reservation and interrupts the suite.

The mixed-unit budget test initially rejected a token-only request due to checking the prior monetary ledger against zero. The corrected checks separate the units. The first live synthetic probe reached the eight-second deadline. A different probe reported 16,966 input and 81 output tokens, exceeding the original 4,096 input estimate. The evaluation policy now reserves 131,072 input and 512 output tokens, with a 45-second transport deadline. The small application payload limit and the three-second acceptance target are unchanged. The two test records were reconciled to 131,584 reserved and 17,047 reported tokens. A third distinct probe completed in 8,268 ms with 16,921 input and 61 output tokens. The full Go check passed at 83.08%. The fixture-only cap, PGN hash and shared budget were tested across API and worker.

### Live results

The locked suite digest was `ca77615c8ce44e674050d6219989438c1fa93f52444150308bcf19d7757f838c`. Hermes returned 40 complete responses drawn from 22 game plies with varying levels and objectives, across ten cases each for tactics, strategic uncertainty, guided hints and unsupported uniqueness claims. The ledger recorded 40 distinct settled requests, 677,023 input tokens and 3,771 output tokens. Including the three probe records, reported usage was 714,823 tokens with 131,584 reserved for the timeout. The combined 846,407 tokens remained within the 10 million ceiling. No monetary price was assumed.

**Failed latency gate.** None of the 40 responses arrived within three seconds. The median was 7,262.5 ms and nearest-rank p95 was 12,265 ms through Nginx. Each sample ran once with prompt v2. The credential, response files, lock records and reviewer worksheet remain outside Git. The 40 completions measure delivery. Chess correctness and usefulness are ungraded pending independent review. The development stack remains offline.
