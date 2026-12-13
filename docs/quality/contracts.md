# HTTP, OpenAPI, SSE and WebSockets

[Gate rules](README.md) · [Nginx checks](deployment.md)

## Contract design

Keep the REST contract in `api/openapi.yaml` and version stream schemas in `api/events/`. Generate TypeScript types and the client with pinned tools. Validate representative Go requests and responses against the same schemas. Version breaking changes and preserve existing consumers during migration.

Use `net/http` and chi for thin adapters. Limit bodies and frame sizes, validate content types, bound pagination and reject unknown command fields. Return stable machine codes and correlation IDs. Keep internal errors private. Use 401 for a missing session, 403 for a forbidden mode, 404 for inaccessible private objects, 409 for conflicting revisions, 413 for oversized requests and 429 for rate limits.

For a mutation accept a unique command ID and expected revision. Bind the ID to actor, resource and payload. Replaying the same accepted command returns its result. Reusing the ID with a different payload fails. Compare the revision and persist the event in the same commit.

## Event protocol

Include schema version, resource ID, sequence, type, payload and board revision where applicable. Keep sequence numbers per stream independent of the chess revision. A comment or clock tick need not change the board. A proposed highlight event carries its own evidence reference.

```json
{"version":1,"resource_id":"review-7","sequence":42,"type":"highlight_squares","board_revision":12,"payload":{"squares":["f2","h4"],"evidence_id":"analysis-9"}}
```

- **SSE** uses an authenticated GET after the message POST. Emit event IDs and flush complete events. Resume from the last ID. If replay has expired, require a fresh authorized snapshot. Stop delivery on revocation.
- **WebSockets** use an explicit allowed Origin list, session and match membership at upgrade. Recheck authorization and mode per command. Use bounded send queues, heartbeats, read deadlines and a reconnect snapshot for slow clients. Follow the [OWASP WebSocket guidance](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
- **Clients** discard repeats, recover gaps and reject actions for another board revision. Never interpret text as commands. Do not send hints or answers in an event the UI is expected to hide.

## Passing gate

1. Lint OpenAPI and event schemas, compare against the previous release, regenerate from a clean checkout and build both consumers. Require zero lint errors, unversioned breaks, generated differences and invalid examples.
2. Run success, missing-session, foreign-owner, wrong-mode, malformed, oversized and stale-revision cases for every applicable operation. Check status and absence of side effects, including external calls.
3. Through Nginx, replay sequence 41, 42, 42, 44 after disconnect. Apply 42 once and recover 43 or replace with the authoritative snapshot before advancing. Compare final server and client state.
4. Test hostile origin, expired session, slow receiver, cancellation and repeated command IDs. Require zero unauthorized upgrades, events after revocation or duplicate commits. Retain the sanitized transcript.
