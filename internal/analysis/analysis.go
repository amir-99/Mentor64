// Package analysis computes and checkpoints one comparison per played ply.
package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/features"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Searcher interface {
	Search(context.Context, engine.Request) (engine.Result, error)
}
type Service struct {
	Pool   *pgxpool.Pool
	Engine Searcher
}

type Comparison struct {
	Candidates engine.Result  `json:"candidates"`
	Restricted *engine.Result `json:"restricted,omitempty"`
	Played     engine.Line    `json:"played"`
}

type Decision struct {
	AvoidsMate  bool                   `json:"avoidsMate"`
	Features    []features.Observation `json:"features"`
	Alternative *engine.Line           `json:"alternative,omitempty"`
	ID          string                 `json:"id"`
	Ply         int                    `json:"ply"`
	FEN         string                 `json:"fen"`
	Move        chess.Ply              `json:"move"`
	Screen      Comparison             `json:"screen"`
	Deep        *Comparison            `json:"deep,omitempty"`
	Critical    bool                   `json:"critical"`
	Loss        *int                   `json:"loss,omitempty"`
}

func (s Service) search(ctx context.Context, r engine.Request) (engine.Result, error) {
	out, err := s.Engine.Search(ctx, r)
	if err != nil {
		return out, err
	}
	if err = engine.Validate(r, out); err != nil {
		return engine.Result{}, err
	}
	return out, nil
}

func (s Service) compare(ctx context.Context, history []chess.Move, move chess.Move, profile string) (Comparison, error) {
	req := engine.Request{History: history, Profile: profile}
	choices, err := s.search(ctx, req)
	if err != nil {
		return Comparison{}, err
	}
	for _, line := range choices.Lines {
		if line.PV[0] == move {
			return Comparison{Candidates: choices, Played: line}, nil
		}
	}
	req.Root = move
	restricted, err := s.search(ctx, req)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{choices, &restricted, restricted.Lines[0]}, nil
}

func (c Comparison) loss() *int {
	best, played := c.Candidates.Lines[0], c.Played
	if !c.Candidates.Complete || !best.Stable || !played.Stable || best.Bound != "exact" || played.Bound != "exact" || best.CP == nil || played.CP == nil {
		return nil
	}
	delta := *best.CP - *played.CP
	if len(c.Candidates.Request.History)%2 == 1 {
		delta = -delta
	}
	return new(max(0, delta))
}

func (s Service) decide(ctx context.Context, id string, history []chess.Move, fen string, move chess.Ply) (Decision, error) {
	ply := len(history) + 1
	d := Decision{ID: fmt.Sprintf("%s/%s/%d", id, engine.Version, ply), Ply: ply, FEN: fen, Move: move}
	d.Features = features.Detect(d.FEN, d.ID)
	screen, err := s.compare(ctx, history, move.UCI, "screen")
	if err != nil {
		return d, err
	}
	d.Screen = screen
	d.Loss = screen.loss()
	if screen.Candidates.Best == move.UCI || d.Loss != nil && *d.Loss < 70 {
		return d, nil
	}
	deep, err := s.compare(ctx, history, move.UCI, "critical")
	if err != nil {
		return d, err
	}
	d.Deep = &deep
	d.Loss = deep.loss()
	best := deep.Candidates.Lines[0]
	// A distinct mating outcome merits review even when no CP loss is defined.
	d.Critical = best.PV[0] != move.UCI && (d.Loss != nil && *d.Loss >= 70 || best.Mate != nil || deep.Played.Mate != nil)
	if d.Critical && deep.Played.Mate != nil && len(deep.Played.PV) == 2 {
		d.AvoidsMate = allowsMate(history, move.UCI) && !allowsMate(history, best.PV[0])
	}
	if d.AvoidsMate || d.Critical && best.Bound == "exact" && best.Stable && deep.Candidates.Complete {
		d.Alternative = &best
	}
	return d, nil
}

func (s Service) Run(ctx context.Context, owner int64, id string) error {
	q := store.New(s.Pool)
	run, err := q.GetRun(ctx, store.GetRunParams{GameID: id, Owner: owner})
	if err != nil {
		return err
	}
	if run.Profile != engine.Version {
		return store.ErrConflict
	}
	if run.State != "queued" && run.State != "running" {
		return nil
	}
	b, err := (practice.Service{Pool: s.Pool}).Get(ctx, owner, id)
	if err != nil {
		return err
	}
	if int(run.Revision) != len(b.History) {
		return store.ErrConflict
	}
	g, _ := chess.New(chess.Start)
	history := make([]chess.Move, 0, len(b.History))
	for i, move := range b.History {
		if int32(i) >= run.Done {
			if err = student.Allowed(ctx, q, owner); err != nil {
				return err
			}
			d, err := s.decide(ctx, id, slices.Clone(history), g.Snapshot().FEN, move)
			if err != nil {
				return err
			}
			if err = student.Allowed(ctx, q, owner); err != nil {
				return err
			}
			data, err := json.Marshal(d)
			if err != nil {
				return err
			}
			n, err := q.Checkpoint(ctx, store.CheckpointParams{Owner: owner, GameID: id, Previous: int32(i), Profile: run.Profile, Evidence: data})
			if err != nil {
				return err
			}
			if n != 1 {
				return store.ErrConflict
			}
		}
		if err = g.Apply("move", move.UCI); err != nil {
			return err
		}
		history = append(history, move.UCI)
	}
	return nil
}

// Both roots have already passed engine.Validate. Exhaustively test legal
// replies from the full game history, independent of any search instability.
func allowsMate(history []chess.Move, move chess.Move) bool {
	g, _ := chess.New(chess.Start)
	for _, m := range history {
		if g.Apply("move", m) != nil {
			return false
		}
	}
	if g.Apply("move", move) != nil {
		return false
	}
	position := g.Snapshot()
	for _, reply := range position.Legal {
		child, err := chess.New(position.FEN)
		if err == nil && child.Apply("move", reply) == nil && child.Snapshot().Reason == "Checkmate" {
			return true
		}
	}
	return false
}
