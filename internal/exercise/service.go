package exercise

import (
	"chess-instructor/internal/revision"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
	Search  analysis.Searcher
}
type Command struct {
	store.CommandMeta
	Course  int32      `json:"course"`
	Concept string     `json:"concept"`
	Action  string     `json:"action"`
	Move    chess.Move `json:"uci,omitempty"`
}
type Display struct {
	Board    student.Task `json:"board"`
	Course   int32        `json:"course"`
	Revision int32        `json:"revision"`
	Hints    int          `json:"hints"`
	Feedback string       `json:"feedback"`
	Played   chess.Move   `json:"played,omitempty"`
	Success  bool         `json:"success"`
	Line     []chess.Move `json:"line,omitempty"`
	Elapsed  int64        `json:"elapsedMs"`
}

func (s Service) prepare(ctx context.Context, owner int64, c Command) ([]byte, error) {
	if c.Action != "start" || c.Revision != 0 {
		return nil, nil
	}
	q := store.New(s.Pool)
	plan, err := curriculum.Read(ctx, q, owner, 0)
	if err != nil {
		return nil, err
	}
	if plan.Revision != c.Course {
		return nil, store.ErrConflict
	}
	if _, err = q.GetKey(ctx, store.GetKeyParams{Owner: owner, Course: c.Course, Concept: c.Concept}); !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	for _, item := range plan.Items {
		concept, exists := s.Catalog[c.Concept]
		if item.Concept != c.Concept || !exists || concept.Version != item.Version {
			continue
		}
		key, err := Candidate(ctx, analysis.Service{Pool: s.Pool}, owner, concept, item)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(ctx, 9*time.Second)
		defer cancel()
		key, err = Verify(ctx, s.Search, key, false)
		if err != nil {
			return nil, err
		}
		return json.Marshal(key)
	}
	return nil, store.ErrInvalid
}

func (s Service) Read(ctx context.Context, owner int64, concept string, course, rev int32) (Display, error) {
	q := store.New(s.Pool)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return Display{}, err
	}
	if course == 0 {
		latest, err := q.CourseRevision(ctx, owner)
		if err != nil {
			return Display{}, err
		}
		course = latest
	}
	row, err := q.ExerciseAt(ctx, store.ExerciseAtParams{Owner: owner, Course: course, Concept: concept, Revision: rev})
	if err != nil {
		return Display{}, err
	}
	var d Display
	err = json.Unmarshal(row.Display, &d)
	return d, err
}

func (s Service) Submit(ctx context.Context, owner int64, c Command) (Display, error) {
	if c.Course < 1 || c.Concept == "" || c.Action != "answer" && c.Move != "" || !c.Valid() {
		return Display{}, store.ErrInvalid
	}
	prepared, err := s.prepare(ctx, owner, c)
	if err != nil {
		return Display{}, err
	}
	_, rev, err := store.ExecuteTx(ctx, s.Pool, owner, c.CommandMeta, "exercise", c, func(tx pgx.Tx, q *store.Queries) (string, int32, error) {
		p, err := curriculum.Read(ctx, q, owner, 0)
		if err != nil {
			return "", 0, err
		}
		if p.Revision != c.Course {
			return "", 0, store.ErrConflict
		}
		row, err := q.ExerciseAt(ctx, store.ExerciseAtParams{Owner: owner, Course: c.Course, Concept: c.Concept})
		var d Display
		if errors.Is(err, pgx.ErrNoRows) && len(prepared) > 0 {
			err = q.SaveKey(ctx, store.SaveKeyParams{Owner: owner, Course: c.Course, Concept: c.Concept, Solution: prepared})
		} else if err == nil {
			err = json.Unmarshal(row.Display, &d)
		}
		if err != nil {
			return "", 0, err
		}
		if d.Revision != c.Revision {
			return "", 0, store.ErrConflict
		}
		b, err := q.GetKey(ctx, store.GetKeyParams{Owner: owner, Course: c.Course, Concept: c.Concept})
		if err != nil {
			return "", 0, err
		}
		var key Key
		if json.Unmarshal(b, &key) != nil || key.Version != 1 || len(key.Lines) == 0 || key.Concept.Version != s.Catalog[c.Concept].Version {
			return "", 0, store.ErrConflict
		}
		g, err := key.Concept.Position()
		if err != nil {
			return "", 0, err
		}
		now := time.Now().UTC()
		switch c.Action {
		case "start":
			if d.Revision != 0 && d.Played == "" {
				return "", 0, store.ErrConflict
			}
			d = Display{Course: c.Course, Board: student.Task{ID: c.Concept, Objective: key.Concept.Objective, Snapshot: g.Snapshot()}}
			row.StartedAt = pgtype.Timestamptz{Time: now, Valid: true}
		case "hint":
			if d.Hints >= 2 || d.Played != "" {
				return "", 0, store.ErrConflict
			}
			d.Hints++
			d.Feedback = map[string]string{"mate": "Find a check that closes every escape.", "avoid-mate": "Check for your opponent’s mating threats.", "recall": "Recall the central pawn advances in the lesson."}[key.Concept.Task]
			if d.Hints == 2 {
				d.Feedback = "Consider the piece on " + string(key.Lines[0].Best)[:2] + "."
			}
		case "answer":
			if d.Played != "" {
				return "", 0, store.ErrConflict
			}
			d.Line, d.Success = key.Accept(g, c.Move)
			if g.Apply("move", c.Move) != nil {
				return "", 0, chess.ErrIllegal
			}
			d.Played = c.Move
			d.Board.Snapshot = g.Snapshot()
			d.Elapsed = max(0, now.Sub(row.StartedAt.Time).Milliseconds())
			d.Feedback = "Try again after checking the objective."
			if d.Success {
				d.Feedback = "Objective met."
			}
			mode := "practice"
			if d.Hints > 0 {
				mode = "assisted"
			}
			_, err = q.RecordLearning(ctx, store.RecordLearningParams{Owner: owner, SourceID: fmt.Sprintf("exercise/%d/%s/%d", c.Course, c.Concept, c.Revision+1), Concept: c.Concept, Mode: mode, Success: d.Success, Control: "exercise"})
			if err != nil {
				return "", 0, err
			}
		default:
			return "", 0, store.ErrInvalid
		}
		d.Revision = c.Revision + 1
		d.Board.Revision = d.Revision
		b, err = json.Marshal(d)
		if err != nil {
			return "", 0, err
		}
		err = q.SaveExercise(ctx, store.SaveExerciseParams{Owner: owner, Course: c.Course, Concept: c.Concept, Revision: d.Revision, Display: b, Action: c.Action, StartedAt: row.StartedAt})
		if err == nil && c.Action == "answer" {
			err = revision.Schedule(ctx, s.Pool, tx, revision.Reminder{Owner: owner, Concept: c.Concept, Course: c.Course, Attempt: d.Revision, Version: 1}, now, d.Success, d.Hints > 0)
		}
		return "", d.Revision, err
	})
	if err != nil {
		return Display{}, err
	}
	return s.Read(ctx, owner, c.Concept, c.Course, rev)
}
