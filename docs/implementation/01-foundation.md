# 1. Foundation

[Delivery plan](../../README.md) · [Gate rules](../quality/README.md) · [Next phase](02-analysis.md)

**Entry.** Use product §§3, 8–12 and modules M01–M03, M23–M25 and the core accessibility requirements of M26. No previous software is required. Start with two test learners and one administrator. Choose and record supported host architectures, dependency pins, session lifetime and authentication method before the corresponding step.

| Step | Implementation | Passing gate |
| --- | --- | --- |
| 1.1 Build the skeleton | Create the root Go module, API, worker and migrate commands, React/Vite shell, OpenAPI source, pinned tools and CI jobs. Serve the built shell with Nginx. Use the §11 blueprint without the engine dependency until 2.1. | A clean checkout builds with lockfiles. Nginx serves a nested SPA route, forwards a readiness request and preserves an API 404. Only web publishes a port. |
| 1.2 Establish storage | Add goose migrations for accounts, sessions, learner settings, consent, games, positions, plies, audit and River. Generate pgx queries with sqlc. Implement transaction and job boundaries with a test job. | Install twice on the same database. The second run applies zero migrations. Forced rollback leaves zero jobs. Terminate a worker after its durable effect and verify one effect after redelivery. |
| 1.3 Protect accounts | Add registration, login, logout, preferences and role checks. Capture goals, experience, time budget, language and time zone. Keep AI sharing off until the student opts in. | Two learners can save and reload distinct settings. Expired and revoked sessions, missing CSRF tokens, cross-owner access and learner access to admin routes all fail without writes. |
| 1.4 Implement chess state | Wrap the candidate rules library in `internal/chess`. Store starting position, ordered moves, history and revision. Add legal move, outcome, draw claim and notation operations. | Pass the [rules suite](../quality/go.md). A replay matches every saved position and outcome. Two different commands at one revision produce one transition and one conflict. |
| 1.5 Connect the board | Add authenticated practice creation, snapshot and move endpoints. Generate the client. Render orientation, accessible move list, promotion and revision recovery using keyboard, pointer and touch. | Complete a game by keyboard and on a narrow touch viewport. Reject an illegal move, restore after a stale move and reload after logout/login. FEN, legal moves and revision match the server in every case. |

## Learner navigation (1.5, 6.1)

Verify the [knight favicon](../../web/src/favicon.svg) builds to a fingerprinted asset and Nginx serves it as SVG on a fresh page load. From Today open Games, Practice and Progress with the keyboard and touch. Check that the practice link fits the first narrow viewport. Open the latest board in one action after login, find older boards under Practice and verify that Progress separates practice, recall and unseen results. An independent match must remove study navigation and cached evidence. See [redesign checks](../quality/learner.md).

## Implementation and local checks

See [foundation evidence](../quality/foundation.md) for reproduction, measurements, limitations and the recovery exercise. The [development stack](../../compose.yaml) targets Linux AMD64. [Account logic](../../internal/account/account.go) uses Argon2id and rotating 24-hour sessions. The [OpenAPI contract](../../api/openapi.yaml) supplies the TypeScript types used by the browser. Practice actions carry a command ID and expected revision. Go serializes writes per owner, records committed commands and rebuilds the board from its ordered history.

## Exit demonstration

Play `1. f3 e5 2. g4 Qh4#` on a fresh deployment. Attempt another move. Restart the stack with its volume intact and reload the game as each learner. The owner sees four plies and a Black win, the other learner gets no game data. Attach the browser trace, database replay comparison, role matrix and CI reports. Phase 2 consumes this history and the job transaction boundary.

Apply [Go](../quality/go.md), [data](../quality/data.md), [contracts](../quality/contracts.md), [web](../quality/web.md), [deployment](../quality/deployment.md) and [operations](../quality/operations.md) standards.
