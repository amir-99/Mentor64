# Native Stockfish 19 and Go UCI gateway

[Gate rules](README.md) · [Analysis](../implementation/02-analysis.md) · [Arena](../implementation/05-arena.md)

## Build and process ownership

Treat Stockfish as a pinned native C++ dependency. Record upstream source revision, target architecture, compiler flags when built, executable digest, evaluation network identity and license materials. Verify the artifact against the [official distribution](https://github.com/official-stockfish/Stockfish) and keep the corresponding source and redistribution review with each image. Any engine patch needs a reviewed diff, native build tests and rerun of all analysis profiles.

Only the private gateway launches the binary, with a fixed executable and argument list via `os/exec`. Generate commands from validated values and legal snapshots. Never interpolate caller text into UCI. Budget pool size, threads, hash, wall time and memory. Reserve capacity for opponent and interactive work ahead of batch searches.

Give each process one search at a time. Follow the [Stockfish protocol documentation](https://official-stockfish.github.io/docs/) and product §5 M04. Confirm identity, advertised options and readiness before use. Reset game context and options between unrelated jobs. On cancellation send `stop`, consume the terminal response within a bounded grace period or kill and reap the child before replacement. Never reuse a process with unresolved output.

## Evidence contract

- Replay the starting position and history. Validate all root moves and each principal variation using Go. Distinguish terminal positions from engine failures.
- Group MultiPV by depth and index. Mark incomplete sets and unstable estimates. Store exactly one of centipawns and mate distance per numeric score. Normalize to the declared perspective once. A sign reversal swaps lower and upper bounds.
- Record build, network, supported options, profile version, limits, root restrictions, depth, nodes and completion status. Keep opponent strength settings isolated from analysis and verification.
- Use deterministic transcripts for parser assertions. For live searches pin a single-thread node budget and acceptable equivalent moves or score intervals per fixture before running. Allow no tolerance on legality, score type or perspective.

## Passing gate

| Test group | Required result |
| --- | --- |
| Protocol | Test successful startup, wrong identity, missing option, delayed readiness, malformed output, split lines, no move, mate, bound reversal and incomplete MultiPV. Every case matches its fixture. |
| Input | Reject invalid history, illegal roots and out-of-policy budgets before search. No public raw engine endpoint. |
| Real binary | Run every profile for both sides on quiet, tactical and terminal examples. Every returned line replays legally. All approved ranges hold. Opponent settings reset before analysis. |
| Faults | Repeat 100 cancellation or timeout cycles, force process death and issue another search. Zero orphan processes, leaked results or over-capacity pools. Replacement satisfies the configured readiness deadline. |
| Capacity | Capture peak RSS, CPU, pool occupancy, queue wait and latency under [mixed load](README.md) as routes land. No container limit breach, starvation or missed interactive budget. |

Attach sanitized transcripts, fixture diff, artifact identity and resource report. A pinned engine change invalidates prior profile qualification and requires a cache namespace change.

## Local evidence for 2.1

The [image](../../deploy/go.Dockerfile) keeps the entire upstream [sf_19 release](https://github.com/official-stockfish/Stockfish/releases/tag/sf_19) archive contents, including source at `edb0d9db6731067ec50ce619ff372b463bc4dd5d`, AUTHORS and GPLv3 Copying.txt. It uses the unmodified Linux x86-64 universal build with embedded `nn-1a298aa575a0.nnue`. Both archive and executable SHA-256 values are checked during the build. Distribution review is still required before shipping images.

Use the [CI download commands](../../.github/workflows/foundation.yml) and export `STOCKFISH_TEST_BINARY` pointing to the verified executable before running `sh scripts/check-go.sh`. The [native and protocol tests](../../internal/engine/engine_test.go) cover five profiles, both turns, quiet positions within ±200 cp, signed mate in one, terminal positions, restricted search, strength reset, 100 timeouts, process death, restart and reaping. The first run exposed a partial final iteration after 1.e4 at 12,000 nodes. Stockfish returned rank one at depth 9 and rank two at depth 8. The test now checks the completeness flag against the returned depth group. Go checks including race and integration passed locally. The isolated Compose engine reported healthy without published ports.

Each of two processes has one thread, 16 MiB hash and a separate four-request admission limit. Screening, critical, verification, interactive and opponent budgets are 1,500, 30,000, 60,000, 12,000 and 8,000 nodes. Stability requires the same move at consecutive depths with exact bounds, unchanged mate or at most 50 cp drift. See [search policy](../../internal/engine/search.go). Mixed load including match commands awaits the arena.
