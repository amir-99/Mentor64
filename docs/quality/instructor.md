# Instructor implementation evidence

[Phase 3](../implementation/03-instructor.md) · [Hosted checks](ai.md)

## 3.1 Hosted boundary

The development stack has no hosted credentials or outbound provider network. [The shared Go adapter](../../internal/llm/client.go) implements a single [Chat Completions](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create) request with a [versioned prompt](../../prompts/review-v1.txt). Selecting this wire protocol does not authorize any provider. Only scripted transports were used. No live evaluation has run. Local credentials stay outside the build and repository.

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
