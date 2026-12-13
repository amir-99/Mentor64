# Go services and chess domain

[Gate rules](README.md) · [Foundation](../implementation/01-foundation.md)

## Code review

- Keep one Go module. Put wiring, signal handling and configuration in `cmd/`. Define small interfaces where consumed. Keep `internal/chess` free of HTTP, SQL, provider and process dependencies. Adapt the pinned chess library behind that boundary.
- Represent a position with starting position, ordered legal history, current state and revision. Use distinct types for color, move, outcome, duration and score. Make transitions deterministic. Return the new state only after validation. Reject post-terminal moves.
- Pass `context.Context` through I/O and queue boundaries. Bound goroutines and buffers. Every goroutine needs a shutdown signal and an owner that waits for it. Close streams and release resources on every return path.
- Wrap errors with operation context, preserve causes and translate them at the transport boundary. Log once without personal payloads. Inject clocks and random sources into scheduling, match and sampling logic.
- Resolve the actor in middleware. Recheck resource permissions and mode in the use case, including jobs and tools. Keep commit rules in one place for HTTP and WebSocket callers.

## Pull request gate

Run [the Go check script](../../scripts/check-go.sh) for phase 1 with Docker available. It includes the integration suite in race and coverage checks. The [coverage gate](../../scripts/coverage.awk) counts each block once across test binaries and excludes sqlc output. Pin Staticcheck and the Go toolchain. From the repository root, require every command to succeed.

```sh
test -z "$(gofmt -l cmd internal)"
go mod verify
go build ./...
go vet ./...
staticcheck ./...
go test -count=1 -race ./...
go test -count=1 -covermode=atomic -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

Require zero formatting differences, diagnostics, races and test failures. Use the [coverage exclusions](README.md) and require **≥80% statement coverage** overall and **≥90% per critical package** for chess, match, assessment and authorization logic as introduced. Calculate from covered and total statement counts, without averaging package percentages. Require explicit tests for every permission and outcome branch.

## Rules and concurrency gate

| Fixture | Required result |
| --- | --- |
| Starting position perft | Exact leaf counts at depths 1–4 of 20, 400, 8,902 and 197,281. Also include a non-start position from the [perft reference](https://chessprogramming.org/Perft_Results). |
| Special moves | Both castling sides, castling through check, lost rights, legal and pinned en passant, four promotion choices, ambiguous SAN and moves leaving check all match reviewed expectations. |
| Endings | Checkmate, stalemate, resignation, timeout with and without a possible mate, claimable threefold and 50-move draws, automatic fivefold and 75-move draws and mate precedence match reviewed fixtures. |
| Replay | Round-trip PGN, SAN and UCI. Compare positions at every ply. Identical FEN with different histories must retain distinct repetition claims. |
| Concurrency | Repeat 100 conflicting submissions against fresh revisions. Each commits once. Cancellation and shutdown leave no owned workers or children running. |

Keep fuzz seeds for PGN, FEN and UCI decoding under version control. Run each target for at least 60 seconds nightly and at phase exit. Fail on panic, hang, invalid accepted state or replay mismatch. Save minimized failures as regression fixtures.
