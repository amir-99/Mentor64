package study

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
)

type Opening struct {
	Game  string `json:"game"`
	Ply   int    `json:"ply"`
	Line  string `json:"line"`
	Count int    `json:"count"`
}

func (s Service) Openings(ctx context.Context, owner int64) ([]Opening, error) {
	q := store.New(s.Pool)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return nil, err
	}
	rows, err := q.OpeningLines(ctx, owner)
	if err != nil {
		return nil, err
	}
	return recurring(rows), nil
}

// Group identical move orders, excluding the initial board and the move to
// predict. Each source row represents one authorized completed game.
func recurring(rows []store.OpeningLinesRow) []Opening {
	lines := map[string]Opening{}
	for _, r := range rows {
		for i := 1; i < len(r.Moves); i++ {
			if (i%2 == 0) != (r.Color == "w") {
				continue
			}
			line := strings.Join(r.Moves[:i], " ")
			o := lines[line]
			if o.Count == 0 {
				o = Opening{Game: r.GameID, Ply: i + 1, Line: line}
			}
			o.Count++
			lines[line] = o
		}
	}
	result := []Opening{}
	for _, o := range lines {
		if o.Count > 1 {
			result = append(result, o)
		}
	}
	slices.SortFunc(result, func(a, b Opening) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(b.Ply, a.Ply), cmp.Compare(a.Line, b.Line))
	})
	return result[:min(5, len(result))]
}
