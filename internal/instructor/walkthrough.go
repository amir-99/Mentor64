package instructor

import (
	"context"
	"encoding/json"
	"errors"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/llm"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
)

// A walkthrough cursor is the latest accepted message. A fresh review
// starts at the learner's first critical decision. Never preload the answer.
type Walkthrough struct {
	Practice   string       `json:"practice,omitempty"`
	Learner    string       `json:"learner"`
	LineLabel  string       `json:"lineLabel,omitempty"`
	Notation   []string     `json:"notation,omitempty"`
	Revision   int32        `json:"revision"`
	Ply        int32        `json:"ply"`
	Evidence   []string     `json:"evidence"`
	FEN        string       `json:"fen"`
	Legal      []chess.Move `json:"legal"`
	Turn       chess.Color  `json:"turn"`
	State      string       `json:"state"`
	Source     string       `json:"source"`
	Text       string       `json:"text"`
	Prediction string       `json:"prediction"`
	Assistance int32        `json:"assistance"`
	Display    *llm.Display `json:"display,omitempty"`
}

func (s Service) Walkthrough(ctx context.Context, owner int64, id string) (Walkthrough, error) {
	return s.At(ctx, owner, id, 0)
}

// At previews a fresh decision without disclosing a previous answer. Only a
// submitted action can change the persisted cursor, under its current revision.
func (s Service) At(ctx context.Context, owner int64, id string, ply int32) (Walkthrough, error) {
	if err := s.Allowed(ctx, owner); err != nil {
		return Walkthrough{}, err
	}
	report, err := (analysis.Service{Pool: s.Pool}).Report(ctx, owner, id)
	if err != nil {
		return Walkthrough{}, err
	}
	if report.State != "complete" || len(report.Moments) == 0 {
		return Walkthrough{}, store.ErrConflict
	}
	state := Walkthrough{Learner: report.Color, Source: "saved", State: "complete", Text: "What would you play here? Select a move on the board to save your prediction."}
	for i, m := range report.Moments {
		state.Evidence = append(state.Evidence, m.ID)
		if state.Ply == 0 && m.Critical && (i%2 == 0) == (report.Color == "w") {
			state.Ply = int32(m.Ply)
		}
	}
	if state.Ply == 0 {
		state.Ply = 1
		if report.Color == "b" && len(report.Moments) > 1 {
			state.Ply = 2
		}
	}
	msg, err := s.Latest(ctx, owner, id)
	switch {
	case err == nil:
		state.Revision = msg.Revision
		if ply != 0 {
			break
		}
		state.Ply, state.Revision, state.State, state.Source, state.Text = msg.Ply, msg.Revision, msg.State, msg.Source, msg.Body
		if len(msg.Display) > 0 && json.Unmarshal(msg.Display, &state.Display) != nil {
			return Walkthrough{}, store.ErrConflict
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return Walkthrough{}, err
	}
	if ply != 0 {
		state.Ply = ply
	}
	if state.Ply < 1 || int(state.Ply) > len(state.Evidence) {
		return Walkthrough{}, store.ErrConflict
	}
	m := report.Moments[state.Ply-1]
	if state.Display != nil && (state.Display.Evidence != m.ID || state.Display.Revision != state.Ply-1) {
		return Walkthrough{}, store.ErrConflict
	}
	g, err := chess.New(m.FEN)
	if err != nil {
		return Walkthrough{}, err
	}
	snap := g.Snapshot()
	state.FEN, state.Legal, state.Turn = snap.FEN, snap.Legal, snap.Turn
	q := store.New(s.Pool)
	state.Assistance, err = q.AssistanceCount(ctx, store.AssistanceCountParams{Owner: owner, GameID: id})
	if err != nil {
		return Walkthrough{}, err
	}
	if ply != 0 {
		return state, nil
	}
	if state.Display != nil {
		if c := s.Catalog["king-safety"]; c.Task == "avoid-mate" && m.AvoidsMate && string(state.Turn) == report.Color && (msg.Objective == "reveal" || msg.Objective == "compare") {
			state.Practice = c.ID
		}
		state.LineLabel = "Possible continuation after the played move"
		if msg.Objective == "compare" {
			state.LineLabel = "Possible alternative"
		}
		// Old saved messages may still contain an engine continuation.
		if msg.Objective == "reveal" && len(state.Display.Moves) <= 2 && int(state.Ply)-1+len(state.Display.Moves) <= len(report.Moments) {
			state.LineLabel = "Played in the game"
			for i, move := range state.Display.Moves {
				if report.Moments[int(state.Ply)-1+i].Move.UCI != move {
					state.LineLabel = "Possible continuation after the played move"
					break
				}
			}
		}
		for i, move := range state.Display.Moves {
			if g.Apply("move", move) != nil {
				return Walkthrough{}, store.ErrConflict
			}
			snap := g.Snapshot()
			state.Notation = append(state.Notation, snap.History[i].SAN)
			if i >= len(state.Display.Positions) || state.Display.Positions[i] != snap.FEN {
				return Walkthrough{}, store.ErrConflict
			}
		}
	}
	state.Prediction, err = q.LastPrediction(ctx, store.LastPredictionParams{Owner: owner, GameID: id, Ply: state.Ply})
	return state, err
}
