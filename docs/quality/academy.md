# Academy implementation evidence

[Phase 4](../implementation/04-academy.md) · [Learning checks](learning.md)

## 4.1 Catalog

The [catalog](../../content/catalog.json) includes a threat example, opening recall for each side and a queen endgame. Each entry has an original Markdown source. [Validation](../../internal/knowledge/catalog.go) checks the full dependency graph and replays all examples, including drafts. The threat examples must prevent every mating reply. The queen example must deliver mate. Only published entries with a recorded reviewer and published prerequisites are returned.

Run `go test -cover ./internal/knowledge`. The [suite](../../internal/knowledge/catalog_test.go) checks all four entries and rejects invalid examples, bad histories, missing rights, missing reviews, unsafe text, dangling or cyclic prerequisites, duplicate IDs and a refuted defense. Local coverage was 97.0%. The reviewer in the in-memory positive test exists only in a fixture. The real catalog has zero published entries. An independent chess reviewer must check each teaching objective, explanation, move and accepted alternative before publication.
