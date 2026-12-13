# Instructor implementation evidence

[Phase 3](../implementation/03-instructor.md) · [Hosted checks](ai.md)

## 3.1 Hosted boundary

The development stack has no hosted credentials or outbound provider network. [The shared Go adapter](../../internal/llm/client.go) implements a single [Chat Completions](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create) request with a [versioned prompt](../../prompts/review-v1.txt). Selecting this wire protocol does not authorize any provider. Only scripted transports were used. No live model, policy, key or spend has been approved.

A future protected deployment requires an operator-controlled `LLM_APPROVAL_FILE` with `base`, `model`, `dataPolicy`, positive integer `input` and `output` price ceilings in USD microdollars per token, and cumulative `learner` and `deployment` ceilings in microdollars. The host must match the pinned HTTPS API base and the model must match the operator's selection. Environment variables `LLM_API_BASE_URL`, `LLM_MODEL` and a private `LLM_API_KEY_FILE` are required. No redirects, speculative retries or provider fallback. Requests contain a fixed objective, experience level and one decision. No raw PGN or identity is sent.

[Migration 4](../../db/migrations/00004_instructor.sql) adds a default-off independent mode and persistent usage ledger. Apply before enabling callers. Keep the ledger during rollback. The five-second lock timeout bounds lock acquisition. Each call reserves 4,096 input and 512 output tokens at the configured ceilings under a transaction lock. Ambiguous failures retain the reservation. A process crash cannot free a potentially billed reservation. No transaction spans provider I/O.

Run the [Go gate](../../scripts/check-go.sh) with the verified engine. [HTTP fixtures](../../internal/llm/client_test.go) cover disabled and mismatched configuration, redirects, authorization and rate errors, server failures, timeouts, malformed, truncated and oversized replies. [Ledger fixtures](../../integration/provider_test.go) exercise API and worker consent, mode, owner, cancellation, revocation, redaction and a concurrent budget boundary. Protected evaluation and reviewer sign-off are outstanding.

## 3.2 Tools

[The registry](../../internal/llm/tools.go) exposes seven reads and two displays. Analyze and compare use the saved evidence for the scoped position. There is no model-selected search budget or owner. The [matrix](../../integration/tools_test.go) checks every registered name against an allowed request, a different owner, stale revision, independent mode, invented evidence, extra fields and missing fields. Variation moves must reproduce one stored line and replay legally. Highlights are limited to the referenced move endpoints or feature squares. No state-changing tools are registered.
