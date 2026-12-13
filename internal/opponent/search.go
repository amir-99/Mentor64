// Package opponent selects a bounded native engine policy for training only.
package opponent

import (
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/match"
	"chess-instructor/internal/store"
	"context"
)

func Reply(ctx context.Context, search analysis.Searcher, start string, s match.State) (chess.Move, error) {
	if !s.Active() || s.Board.Turn == s.Color {
		return "", store.ErrConflict
	}
	req := engine.Request{Profile: "opponent", History: s.History(), Elo: map[string]int{"easy": 1320, "medium": 1800, "hard": 2400}[s.Difficulty]}
	if start != chess.Start {
		req.Start = start
	}
	out, err := search.Search(ctx, req)
	if err != nil {
		return "", err
	}
	if err = engine.Validate(req, out); err != nil {
		return "", err
	}
	return out.Best, nil
}
