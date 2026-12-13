// Package exercise verifies concrete practice objectives with Go and Stockfish.
package exercise

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
)

type Key struct {
	Version  int
	Source   string
	Position string
	Concept  knowledge.Concept
	Lines    []engine.Result
}

// Candidate selects a personal missed defense only if it belongs to the learner
// and is still present in the authorized game at the recorded ply.
func Candidate(ctx context.Context, s analysis.Service, owner int64, c knowledge.Concept, item curriculum.Item) (Key, error) {
	key := Key{Version: 1, Concept: c}
	if c.Task == "avoid-mate" {
		for _, id := range item.Evidence {
			parts := strings.Split(id, "/")
			if len(parts) != 3 || parts[1] != engine.Version {
				continue
			}
			n, err := strconv.Atoi(parts[2])
			if err != nil {
				return Key{}, store.ErrInvalid
			}
			report, err := s.Report(ctx, owner, parts[0])
			if err != nil {
				return Key{}, err
			}
			if n < 1 || n > len(report.Moments) || report.State != "complete" || report.Moments[n-1].ID != id || !report.Moments[n-1].AvoidsMate || (report.Color == "w") != (n%2 == 1) {
				return Key{}, store.ErrConflict
			}
			key.Source = id
			key.Concept.Start = "standard"
			key.Concept.Examples = nil
			key.Concept.History = nil
			for _, m := range report.Moments[:n-1] {
				key.Concept.History = append(key.Concept.History, m.Move.UCI)
			}
			break
		}
	}
	return key, nil
}

// Verify enumerates the objective before searching, so MultiPV truncation
// cannot silently turn a multiple-answer drill into a single-answer puzzle.
func Verify(ctx context.Context, search analysis.Searcher, k Key, single bool) (Key, error) {
	c := k.Concept
	g, err := c.Position()
	if err != nil {
		return Key{}, err
	}
	k.Position = g.Identity()
	moves := []chess.Move{}
	for _, move := range g.Snapshot().Legal {
		ok, err := c.Outcome(move)
		if err != nil {
			return Key{}, err
		}
		if ok {
			moves = append(moves, move)
		}
	}
	if len(moves) == 0 || single && len(moves) != 1 {
		return Key{}, store.ErrConflict
	}
	slices.Sort(moves)
	k.Lines = nil
	for _, move := range moves {
		req := engine.Request{Profile: "verify", History: c.History, Root: move}
		if c.Start != "standard" {
			req.Start = c.Start
		}
		result, err := search.Search(ctx, req)
		if err != nil {
			return Key{}, err
		}
		if engine.Validate(req, result) != nil || !result.Complete {
			return Key{}, engine.ErrProtocol
		}
		k.Lines = append(k.Lines, result)
	}
	return k, nil
}

func (k Key) Accept(g *chess.Game, move chess.Move) ([]chess.Move, bool) {
	if g.Identity() != k.Position {
		return nil, false
	}
	for _, line := range k.Lines {
		if line.Best == move {
			return slices.Clone(line.Lines[0].PV[:min(2, len(line.Lines[0].PV))]), true
		}
	}
	return nil, false
}
