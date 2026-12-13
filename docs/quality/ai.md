# Hosted AI APIs and instructor tools

[Gate rules](README.md) · [Instructor](../implementation/03-instructor.md) · [Tool catalog](../PRODUCT_DESCRIPTION.md#61-proposed-tools)

## Outbound boundary

Use one Go policy layer in API and worker for chat, walkthroughs, summaries, exercise drafts, curriculum proposals and any later model calls. All LLM requests use approved hosted HTTPS APIs. Stockfish calculation and deterministic Go scoring remain independent. Apply the same outbound rules to future embeddings, speech and opponent prediction.

1. Read `LLM_API_BASE_URL`, `LLM_MODEL` and the mounted credential at `LLM_API_KEY_FILE`. Match an operator-approved provider, endpoint and model. Disallow user-selected URLs and redirects. A blank development configuration disables AI. Invalid configuration sends no data.
2. Resolve owner, consent, mode, board revision and allowed tools in Go before sending. Recheck on retries, tool calls and queued work. Send only the needed position, evidence, objective and learner preferences. Omit names, identifiers unrelated to the task, raw archives and private annotations by default.
3. Set per-request limits for input and output tokens, total calls, tool iterations, response bytes, concurrent work and elapsed time. Set per-learner and deployment spend caps. Reserve budget atomically before dispatch and reconcile usage by request ID. Count retries. Disable generation if required limits are missing.
4. Retry transient failures only within the original deadline and budget. Honor rate-limit delays. Avoid repeating a possibly charged request without provider-supported idempotency. Never replay a partial response as a new completed turn. Record uncertain charges for reconciliation.
5. Log prompt version, provider, model, latency, usage, decision and evidence IDs under restricted access. Never log keys, raw prompts or transcripts. Report degraded status and retain saved materials, deterministic planning and engine analysis when the API fails.

## Tool and response review

Treat PGN comments, retrieved text and tool output as untrusted data. Apply [prompt injection defenses](https://cheatsheetseries.owasp.org/cheatsheets/LLM_Prompt_Injection_Prevention_Cheat_Sheet.html) and validate every tool invocation independently. Reject unknown names, extra fields, unauthorized IDs, stale state and out-of-mode access. No arbitrary SQL, shell, URL or UCI tool.

Separate prose from actions. Verify chess claims against the evidence available for that position. Check scores, replay each proposed line and validate displayed squares and revision before publishing an action. Require user confirmation for consequential plan changes and match starts. Proposed observations and summaries cannot set mastery. Recheck exam restrictions before delivery.

## Passing gates

**Every change.** Use a scripted HTTP transport. Exercise each tool with allowed and denied inputs, including misleading PGN comments, invented evidence, illegal lines and repeated writes. Simulate 401, 429, 5xx, timeout, malformed JSON, truncated stream, cancellation, consent revocation and simultaneous requests at the budget boundary. Require zero unauthorized calls, leaked credentials, invalid actions, duplicate effects and dispatches beyond configured limits. Verify the fallback and usage ledger in API and worker.

**Protected evaluation.** Use only approved synthetic or cleared samples and a dedicated budget. Lock a set of 40 cases, ten each for tactics, strategic uncertainty, guided hints and unsupported claims. Include both colors and learner levels. Run once per case on the candidate model and prompt. Save sanitized inputs, evidence references, costs and results. A chess reviewer checks each response against the board, verified evidence, instructional goal and requested level.

- Require **40/40** with no contradictory board facts, invented evaluations, false forced lines or prohibited disclosures. Any unauthorized action fails immediately.
- Require **≥36/40** both understandable at the requested level and useful for the next learning step. Count a justified statement of uncertainty as useful when paired with a relevant next check. Record the reason for every miss.
- Measure from message submission through Nginx to the first meaningful teaching text, excluding status and heartbeat events as possible endpoints. Require **p95 ≤3 s** across the 40 healthy-provider cases, with total usage within the declared budget. Report provider failures separately and block qualification until a complete run passes.

Live evaluation requires approved access. A fixture-only run can pass a pull request but cannot qualify the instructor for release.
