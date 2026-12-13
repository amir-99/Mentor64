# MVP rehearsal

[Phase 6](../implementation/06-release.md) · [Decision rules](README.md) · [Operations](operations.md)

## 6.1 Progress

The [ledger query](../../db/queries/academy.sql) computes delayed recall only when an unaided exercise starts at least 24 hours after the immediately preceding answer for the same learner, course and concept. A slow answer on an immediate retry cannot qualify. This reporting interval is a development assumption. The [replay](../../internal/student/skill.go) keeps comparable controls separate and counts correct independent decisions separately from assisted practice. The academy links to game plies and match reports, shows due reviews and suppresses accuracy when evidence is absent. The weights and mastery threshold of skills-v1 are unchanged.

[Database fixtures](../../integration/academy_test.go) cover one assisted miss, two unaided successes, immediate retries, a 25-hour gap and removal of the delayed observation. [Web tests](../../web/src/App.test.tsx) cover the links and denominators. Type checking, OpenAPI lint, production build, ESLint and eight web tests passed with 86.50% statement and 76.01% branch coverage. No improvement claim or population estimate is supported.

The complete Go gate passed with 2,441/2,944 statements (82.91%), including the real database replay and observation removal checks.
