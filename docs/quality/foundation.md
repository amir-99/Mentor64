# Foundation evidence

[Phase 1](../implementation/01-foundation.md) · [Local setup](../../README.md) · [Gate rules](README.md)

Local run on 2026-12-13 against the working tree based on `4c0ed4f`. The inputs were synthetic learners, an administrator role assigned in the database fixture and the [four-ply example](../README.md). This is an implementation report. Hosted CI and independent release review remain outstanding.

## Reproduce

Use Linux AMD64, Docker with Compose, Go 1.27.5 with a C compiler and Node 24.22.3. The [Go module](../../go.mod) pins the chess library, pgx, Goose, River and testcontainers. The [npm lockfile](../../web/package-lock.json) pins browser tools. The [Compose file](../../compose.yaml) and [Go](../../deploy/go.Dockerfile) and [web](../../deploy/web.Dockerfile) builds pin image digests. The board uses original SVG silhouettes.

Run from the root with Go-installed commands on the path. Complete the [development setup](../../README.md#run-locally) first. Use an isolated project with disposable data for the browser and restart checks. The restart script stops the local services, preserves the volume, starts them again and recreates API and worker containers.

```sh
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
sqlc generate
sh scripts/check-go.sh
for target in FEN PGN UCI; do
  go test -run='^$' -fuzz="^Fuzz${target}$" -fuzztime=60s ./internal/chess
done
docker compose config --quiet
docker compose ps -a
node scripts/restart.mjs
cd web
npm ci
npm run generate
npm run lint -- --max-warnings=0
npm run typecheck
npm run test:coverage
npm run build
npx playwright install chromium firefox
npm run test:e2e
```

## Observed results

| Step and modules | Observed locally | Reproduction and limits |
| --- | --- | --- |
| 1.1 M01, M25 | Clean source copy built with locked modules and npm packages. Only web published a port at 127.0.0.1:8080. Nginx syntax, nested route, missing asset, readiness, JSON 401, 404 and 413 passed. | [Gateway probes](../../scripts/restart.mjs). OpenAPI minimal lint reported zero findings. Regeneration reproduced the checked source. No previous release for a schema comparison. |
| 1.2 M23, M24 | PostgreSQL 17.12 applied nine migrations including River, then zero. A rolled-back enqueue left zero jobs. A killed worker recorded one audit effect across two attempts. | [Integration suite](../../integration/foundation_test.go). The test holds the acknowledgement, terminates the child and makes the same job available without waiting for River’s production rescue interval. No earlier application schema to upgrade. |
| 1.3 M02, M25 | Two distinct profiles persisted. AI sharing started off. Missing CSRF, revoked and expired sessions, foreign game reads and writes and learner admin access were denied. The administrator check wrote one audit event. Forced registration failure rolled back. | [Account and transport cases](../../integration/foundation_test.go). Admin status is a protected access check. Registration always creates a learner. |
| 1.4 M03, M23 | Start perft 20, 400, 8,902 and 197,281. Endgame perft 14, 191, 2,812 and 43,238. Special moves, claimable and automatic draws, resignation, timeout material fixtures and mate precedence passed. Each of 100 competing pairs committed once and returned one conflict. | [Rules](../../internal/chess/game_test.go) and [fuzz targets](../../internal/chess/fuzz_test.go). Each notation target passed 60 seconds. PGN support is for unannotated standard-start practice lines. No import endpoint or timed play. |
| 1.5 M01, M03, M26 | Four of four Playwright runs passed across Chromium and Firefox, 1440 × 900 keyboard and 360 × 800 touch. No serious or critical axe findings on registration, board or settings. | [Browser journey](../../web/tests/practice.spec.ts) covers flip, illegal destination, mate, logout, login, underpromotion and reload. Desktop runs also check drag and stale rejection. |
| Exit | All five FENs matched PostgreSQL before and after restart. The owner recovered four plies, revision 4 and 0-1. Further play returned 409 and the second learner received 404. Nginx reached a recreated API. | [Exit exercise](../../scripts/restart.mjs). This tests an intact volume. Backup restoration and production recovery remain release work. |

Go formatting, module verification, build, vet, Staticcheck, race and integration checks passed. The [coverage script](../../scripts/coverage.awk) measured 426/514 statements (82.88%), including 123/128 for chess and 60/66 for accounts. It excludes generated sqlc files. Command entry points ran in Compose outside instrumentation. Four Vitest tests passed with 199/219 statements (90.86%) and 144/176 branches (81.81%). The production npm audit reported zero known vulnerabilities.

Keyboard review covered selecting source and destination with arrows and Enter, focus after moves, board orientation, announced status, notation, promotion and resuming after login. The [CI workflow](../../.github/workflows/foundation.yml) retains coverage, screenshots and failed browser traces. Keep traces private to the disposable test environment.

## Failures and corrections

- sqlc rejected an ambiguous job audit column. Qualifying the owner lookup fixed generation. The repeat install and redelivery tests passed.
- npm dependency resolution and duplicate Playwright type versions failed initially. Pinning TypeScript 5.9.3 and Playwright core 1.65.1 restored clean installation and type checking. Docker timed out downloading a test dependency, so service builds now resolve only their binary’s dependencies in a shared build cache.
- The first browser run flagged the rank labels on eight squares. Decorative coordinates now leave the accessible square name intact. Narrow-screen screenshots also exposed a truncated game picker, which now takes its own row. All four journeys passed on rerun.
- Fuzzing exposed library panics on a [non-ASCII rank](../../internal/chess/testdata/fuzz/FuzzFEN/745f1ec0d506d9e0) and [short PGN](../../internal/chess/testdata/fuzz/FuzzPGN/7f5131ea0ab9779f). The adapter validates FEN before decoding and matches practice SAN against legal moves. Both minimized inputs remain regression cases.

## Operational scope

This first migration creates new tables under a five-second lock timeout. The migration command has a one-minute deadline. API and worker wait for successful completion. On failure, leave the volume intact, investigate the failed migration and correct it before restarting. Preserve the matching secret. Never remove the volume to retry an upgrade. Go services use read-only filesystems, Nginx writes temporary files under `/tmp` and PostgreSQL writes the named volume.

Production TLS, separate database roles, backup restoration, image scans, operational alerts, representative load tests and an independent accessibility review were not qualified in this development run. No engine, provider, connector, stream or independent assessment was enabled. These require later phase fixtures and deployment infrastructure. See [release gates](../implementation/06-release.md).
