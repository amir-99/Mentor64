# Working in chess-instructor

These instructions apply throughout the repository.

## Before changing files

- Read the [project overview](README.md) and the relevant sections of [docs/PRODUCT_DESCRIPTION.md](docs/PRODUCT_DESCRIPTION.md). Keep that file as the sole product specification.
- Find the affected modules in the [implementation map](docs/README.md). Read their phase steps and the applicable [stack standards](docs/quality/README.md).
- Check `git status --short` and the staged and unstaged diffs. Preserve unrelated work. Check which tools and application files exist before relying on commands in the design guides.

## Preserve the architecture

- Nginx is the public gateway for the SPA, REST, SSE and WebSockets. Keep the database and Stockfish gateway private.
- Go owns authorization, chess legality, game history, clocks and scoring. React renders the server state. Stockfish supplies calculation through the bounded UCI gateway.
- Use approved hosted APIs for every LLM feature. Only the Go API and worker may access provider credentials. Enforce consent, budgets and tool permissions in both. Keep deterministic play and saved material available during outages.
- Accept only authorized completed external games. Keep Chess.com sync disabled pending written approval. Deny assistance during independent assessments at the server boundary.

## Verify and hand off

- Update related implementation steps and passing gates when behavior changes. For documentation changes, verify relative links, module IDs and affected examples. For code changes, run the relevant stack checks and record the results against the step.
- Distinguish planned targets from measured results. State which checks ran, which did not and why.
- When committing, follow the [Git commit rules](docs/GIT_COMMIT_RULES.md). Keep each commit focused and review the staged diff. Do not push without a request.
