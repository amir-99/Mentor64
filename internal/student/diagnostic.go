package student

import (
	"context"
	"fmt"
	"slices"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
}
type Task struct {
	ID        string `json:"id"`
	Revision  int32  `json:"revision"`
	Objective string `json:"objective"`
	chess.Snapshot
}
type Answer struct {
	store.CommandMeta
	Move chess.Move `json:"uci"`
}
type Result struct {
	Success bool `json:"success"`
}

func (s Service) Profile(ctx context.Context, owner int64) (Profile, error) {
	skills, err := skillsFor(ctx, store.New(s.Pool), owner, true)
	p := Profile{Available: len(s.Catalog) > 0, Policy: Policy, Skills: skills}
	c, ok := s.Catalog["queen-mate"]
	if err != nil || !ok {
		return p, err
	}
	for _, v := range skills {
		if v.Control == "diagnostic" {
			return p, nil
		}
	}
	g, err := c.Position()
	if err != nil {
		return p, err
	}
	p.Diagnostic = &Task{c.ID, int32(c.Version), c.Objective, g.Snapshot()}
	return p, nil
}
func (s Service) Diagnose(ctx context.Context, owner int64, a Answer) (Result, error) {
	c, ok := s.Catalog["queen-mate"]
	if !ok || c.Task != "mate" || a.Revision != int32(c.Version) {
		return Result{}, store.ErrConflict
	}
	if err := Allowed(ctx, store.New(s.Pool), owner); err != nil {
		return Result{}, err
	}
	g, err := c.Position()
	if err != nil || !slices.Contains(g.Snapshot().Legal, a.Move) || g.Apply("move", a.Move) != nil {
		return Result{}, chess.ErrIllegal
	}
	result := Result{Success: g.Snapshot().Reason == "Checkmate"}
	_, _, err = store.Execute(ctx, s.Pool, owner, a.CommandMeta, "diagnostic", a, func(q *store.Queries) (string, int32, error) {
		if err := Allowed(ctx, q, owner); err != nil {
			return "", 0, err
		}
		n, err := q.RecordLearning(ctx, store.RecordLearningParams{Owner: owner, Concept: c.ID, Control: "diagnostic", Mode: "diagnostic", SourceID: fmt.Sprintf("diagnostic/%s/%d", c.ID, c.Version), Success: result.Success})
		if err == nil && n != 1 {
			err = store.ErrConflict
		}
		return "", a.Revision, err
	})
	return result, err
}
