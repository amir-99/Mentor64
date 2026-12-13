package study

import (
	"context"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
)

type Attempt struct {
	Revision int32      `json:"revision"`
	Move     chess.Move `json:"uci"`
}
type Example struct {
	Board    student.Task `json:"board"`
	Feedback string       `json:"feedback"`
}

func starter(c knowledge.Concept) bool {
	return c.State == "published" && c.Reviewer != "" && len(c.Prerequisites) == 0 && c.ID != "queen-mate"
}

// Example never records a game, a score or a scheduled attempt. Only return
// coaching after a legal move against the same published version.
func (s Service) Example(ctx context.Context, owner int64, id string, a *Attempt) (Example, error) {
	if err := student.Allowed(ctx, store.New(s.Pool), owner); err != nil {
		return Example{}, err
	}
	c := s.Catalog[id]
	if !starter(c) {
		return Example{}, pgx.ErrNoRows
	}
	g, err := c.Position()
	if err != nil {
		return Example{}, err
	}
	v := Example{}
	if a != nil {
		if a.Revision != int32(c.Version) {
			return Example{}, store.ErrConflict
		}
		success, err := c.Outcome(a.Move)
		if err != nil || g.Apply("move", a.Move) != nil {
			return Example{}, chess.ErrIllegal
		}
		if success {
			v.Feedback = "Objective met. "
		} else {
			v.Feedback = "Try a different move. "
		}
		v.Feedback += c.Markdown
	}
	v.Board = student.Task{ID: id, Revision: int32(c.Version), Objective: c.Objective, Snapshot: g.Snapshot()}
	return v, nil
}
