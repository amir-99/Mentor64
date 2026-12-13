// Package lesson controls course progression. Every accepted transition is replayable.
package lesson

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
}
type Command struct {
	store.CommandMeta
	Course int32      `json:"course"`
	Action string     `json:"action"`
	Move   chess.Move `json:"uci,omitempty"`
}
type State struct {
	Course     int32         `json:"course"`
	Revision   int32         `json:"revision"`
	Index      int           `json:"index"`
	Step       string        `json:"step"`
	Text       string        `json:"text"`
	Prediction chess.Move    `json:"prediction"`
	Played     chess.Move    `json:"played"`
	Hints      int           `json:"hints"`
	Board      *student.Task `json:"board,omitempty"`
}

func (s Service) render(p curriculum.Plan, v *State) error {
	v.Board = nil
	if v.Index == len(p.Items) {
		v.Step = "complete"
		v.Text = "Course complete. Review your progress before the next session."
		return nil
	}
	item := p.Items[v.Index]
	c, ok := s.Catalog[item.Concept]
	if !ok || c.Version != item.Version {
		return store.ErrConflict
	}
	g, err := c.Position()
	if err != nil {
		return err
	}
	var move chess.Move
	switch v.Step {
	case "explain":
		v.Text = c.Markdown
	case "demonstrate":
		move = c.Examples[0]
		v.Text = "Watch the example move. Notice which squares have changed."
	case "predict":
		v.Text = "Predict a move that meets the objective."
	case "move":
		v.Text = "Play your choice. You can revise your prediction."
	case "compare":
		move = v.Played
		v.Text = fmt.Sprintf("You predicted %s and played %s. The example was %s. Your move meets the objective.", v.Prediction, v.Played, c.Examples[0])
	}
	if move != "" {
		if err := g.Apply("move", move); err != nil {
			return err
		}
	}
	v.Board = &student.Task{ID: c.ID, Revision: v.Revision, Objective: c.Objective, Snapshot: g.Snapshot()}
	return nil
}

func (s Service) read(ctx context.Context, q *store.Queries, owner int64, p curriculum.Plan, rev int32) (State, error) {
	b, err := q.ReadLesson(ctx, store.ReadLessonParams{Owner: owner, Course: p.Revision, Revision: rev})
	if rev == 0 && errors.Is(err, pgx.ErrNoRows) {
		v := State{Course: p.Revision, Step: "explain"}
		err = s.render(p, &v)
		return v, err
	}
	var v State
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(b, &v)
	return v, err
}
func (s Service) Current(ctx context.Context, owner int64) (State, error) {
	q := store.New(s.Pool)
	p, err := curriculum.Read(ctx, q, owner, 0)
	if err != nil {
		return State{}, err
	}
	return s.read(ctx, q, owner, p, 0)
}

func (s Service) advance(p curriculum.Plan, v *State, c Command) (string, error) {
	if v.Revision != c.Revision || v.Step == "complete" || v.Board == nil {
		return "", store.ErrConflict
	}
	concept := s.Catalog[v.Board.ID]
	if concept.Version != p.Items[v.Index].Version {
		return "", store.ErrConflict
	}
	v.Revision++
	completed := ""
	feedback := ""
	switch {
	case c.Action == "hint" && c.Move == "" && (v.Step == "predict" || v.Step == "move") && v.Hints < 2:
		v.Hints++
		feedback = "Think about the squares the example piece controls."
		if v.Hints == 2 {
			feedback = "Look at the piece on " + string(concept.Examples[0])[:2] + "."
		}
	case c.Action == "next" && c.Move == "":
		switch v.Step {
		case "explain":
			v.Step = "demonstrate"
		case "demonstrate":
			v.Step = "predict"
		case "compare":
			completed = concept.ID
			*v = State{Course: v.Course, Revision: v.Revision, Index: v.Index + 1, Step: "explain"}
		default:
			return "", store.ErrInvalid
		}
	case c.Action == v.Step && (v.Step == "predict" || v.Step == "move"):
		success, err := concept.Outcome(c.Move)
		if err != nil {
			return "", err
		}
		if v.Step == "predict" {
			v.Prediction = c.Move
			v.Step = "move"
		} else if success {
			v.Played = c.Move
			v.Step = "compare"
		} else {
			feedback = "That legal move misses the objective. Try another move."
		}
	default:
		return "", store.ErrInvalid
	}
	if err := s.render(p, v); err != nil {
		return "", err
	}
	if feedback != "" {
		v.Text = feedback
	}
	return completed, nil
}
func (s Service) Submit(ctx context.Context, owner int64, c Command) (State, error) {
	if c.Course <= 0 {
		return State{}, store.ErrInvalid
	}
	_, rev, err := store.Execute(ctx, s.Pool, owner, c.CommandMeta, "lesson", c, func(q *store.Queries) (string, int32, error) {
		p, err := curriculum.Read(ctx, q, owner, 0)
		if err != nil {
			return "", 0, err
		}
		if c.Course != p.Revision {
			return "", 0, store.ErrConflict
		}
		v, err := s.read(ctx, q, owner, p, 0)
		if err != nil {
			return "", 0, err
		}
		completed, err := s.advance(p, &v, c)
		if err != nil {
			return "", 0, err
		}
		b, err := json.Marshal(v)
		if err != nil {
			return "", 0, err
		}
		if completed != "" {
			_, err = q.RecordLearning(ctx, store.RecordLearningParams{Owner: owner, Concept: completed, SourceID: fmt.Sprintf("lesson/%d/%s", c.Course, completed), Control: "lesson", Mode: "assisted", Success: true})
			if err != nil {
				return "", 0, err
			}
		}
		return "", v.Revision, q.SaveLesson(ctx, store.SaveLessonParams{Owner: owner, Course: c.Course, Revision: v.Revision, CursorState: b, Completed: completed})
	})
	if err != nil {
		return State{}, err
	}
	q := store.New(s.Pool)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return State{}, err
	}
	return s.read(ctx, q, owner, curriculum.Plan{Revision: c.Course}, rev)
}
