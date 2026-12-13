# AI Chess Instructor

A student reviews completed games, practices a recurring weakness and tests it again without help. The [product specification](docs/PRODUCT_DESCRIPTION.md) defines the learning experience and modules M01–M26. This repository currently contains the design and delivery plan. Application code, CI and measured results are still to come.

## Implementation order

Find a feature in the [module map and worked game](docs/README.md). Start with [the gate rules](docs/quality/README.md) and step 1.1. Each guide gives the inputs, implementation work, tests and evidence for the next handoff. The module column identifies where each capability first becomes usable. Later phases extend those same modules.

| Phase | Modules | Required demonstration |
| --- | --- | --- |
| [1. Foundation](docs/implementation/01-foundation.md) | M01–M03, M23–M25, M26 core accessibility | Sign in, play legal moves and resume the same board after restart. |
| [2. Engine and analysis](docs/implementation/02-analysis.md) | M04, M07–M09 | Import authorized PGNs and trace a critical moment to a legal engine line. |
| [3. Instructor](docs/implementation/03-instructor.md) | M05, M06, M11, M16 | Walk through a decision, then demonstrate safe behavior during an API outage. |
| [4. Personalized academy](docs/implementation/04-academy.md) | M10, M12–M15, M20, M21 baseline, M22 | Complete an individual lesson and schedule a verified exercise for review. |
| [5. Simulation and arena](docs/implementation/05-arena.md) | M17–M19, M21 independent tests | Branch from a mistake, finish an exam match and score it once. |
| [6. MVP release](docs/implementation/06-release.md) | M01–M25, M26 core accessibility | Prove the learning loop, privacy controls, performance and recovery on the release build. |
| [7. Optional expansion](docs/implementation/07-expansion.md) | M07, M09, M19–M21, M26 extensions | Qualify each feature separately before enabling it. |

Phases 1–6 define the MVP. Importing by username remains disabled pending written authorization. The release fixture uses synthetic or otherwise authorized completed games.

## Architecture decisions

- **Nginx** serves the React SPA and proxies REST, server-sent events and WebSockets to Go. It is the only public service.
- **Go** checks ownership, legal moves, clocks and scoring. A private gateway supervises native Stockfish 19 for calculation. PostgreSQL holds state, evidence and durable River jobs.
- **Hosted APIs only** for all LLM work. The Go API and worker share one policy for credentials, consent, budgets and validation. When generation is unavailable, students can still use the board, engine and saved materials.

The first useful handoff is a durable game with a replayable history. That history feeds the engine, whose evidence supports both coaching and deterministic scoring. Keep the two paths separate so a teaching error cannot change a result.

## Working with these documents

[Stack standards and passing gates](docs/quality/README.md) define review requirements and measurements. Copy the [evidence record](docs/quality/evidence.md) into a change or release review. Commands in the guides describe the checks to implement as each stack lands.

Keep [the product specification](docs/PRODUCT_DESCRIPTION.md) as the single source of product requirements. Update affected steps and gates alongside it. See the [agent instructions](AGENTS.md) and [Git commit rules](docs/GIT_COMMIT_RULES.md) for the repository workflow.
