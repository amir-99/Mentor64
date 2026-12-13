# Git commit rules

## Plan one change at a time

Each commit should have one purpose that a reviewer can explain in one sentence. Keep the tests, documentation and generated files required by that change together. Split independent behavior changes, refactors and formatting into separate commits. Commit prerequisites first.

For example, adding a new match event belongs with its schema, producer, consumer and replay test. An unrelated change to the Nginx timeout belongs in a separate commit. Use the [implementation map](README.md) to identify the relevant step.

## Write the message

Use `type(scope): imperative summary`. Omit the parentheses when the change spans the repository. Keep the subject within 72 characters, start the summary with a verb and omit the final period. Use a short scope such as `product`, `quality`, `engine`, `web` or `match`.

| Type | Use for |
| --- | --- |
| `feat` | New user or API behavior |
| `fix` | Correcting a defect |
| `docs` | Documentation and contributor instructions |
| `test` | Tests and fixtures only |
| `refactor` | Restructuring that preserves behavior |
| `perf` | A measured performance improvement |
| `build`, `ci` | Build tools, dependencies or automation |
| `chore` | Repository maintenance outside the categories above |

Use a blank line before an optional body. Explain the reason, important tradeoffs and any migration or recovery steps. Include the phase or issue ID when it helps locate the acceptance criteria. For a breaking change, put `!` before the colon and include a `BREAKING CHANGE:` footer with the migration path.

```text
fix(match): reject stale moves after reconnect

Check the board revision before debiting the clock. Replaying a move
from an earlier snapshot must leave both clocks unchanged.

Refs: step 5.3
```

## Stage and verify

1. Inspect `git status --short`, `git diff` and `git diff --cached`. Preserve unrelated edits and anything another contributor already staged.
2. Stage named paths with `git add -- path/to/file` or select hunks with `git add -p`. Keep credentials, private game data, provider transcripts and build outputs out of Git.
3. Read `git diff --cached` and run `git diff --cached --check`. Confirm the staged patch matches the subject. If unrelated work is staged, isolate the intended paths before committing.
4. Run the applicable [quality checks](quality/README.md). For documentation, check links, headings, examples and consistency with the specification. Report any checks that could not run. Avoid claiming a gate passed without evidence.
5. Commit the reviewed change. Check `git show --stat -1` and `git status --short` before starting the next one.

Keep commits local unless publication is requested. Preserve shared history and correct published mistakes with a follow-up commit or a targeted revert.
