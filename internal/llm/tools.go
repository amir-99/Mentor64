package llm

import (
	"bytes"
	"chess-instructor/content"
	"chess-instructor/internal/knowledge"
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"io"
	"slices"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Scope is constructed by the session owner, never decoded from a model call.
type Scope struct {
	Owner    int64
	Game     string
	Revision int32
}

type arguments struct {
	Evidence string       `json:"evidence"`
	Revision *int32       `json:"revision"`
	Moves    []chess.Move `json:"moves,omitempty"`
	Squares  []string     `json:"squares,omitempty"`
}

type Display struct {
	Kind      string       `json:"kind"`
	Revision  int32        `json:"revision"`
	Evidence  string       `json:"evidence"`
	Moves     []chess.Move `json:"moves,omitempty"`
	Squares   []string     `json:"squares,omitempty"`
	Positions []string     `json:"positions,omitempty"`
}

type Tools struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
}

var registry = map[string]string{
	"get_course_progress": "read", "retrieve_concepts": "read", "propose_exercise": "read", "propose_course_update": "read", "record_learning_observation": "read",
	"get_student_profile": "read", "list_completed_games": "read", "get_game_position": "read",
	"get_legal_moves": "read", "analyze_position": "read", "compare_moves": "read",
	"get_position_features": "read", "highlight_squares": "squares", "show_variation": "moves",
}

// Schemas is the allowlist. No tool accepts identity, URLs or writes.
func Schemas() map[string]any {
	result := map[string]any{}
	for name, kind := range registry {
		props := map[string]any{"revision": map[string]any{"type": "integer", "minimum": 0}, "evidence": map[string]any{"type": "string"}}
		required := []string{"revision", "evidence"}
		if kind != "read" {
			required = append(required, kind)
			props[kind] = map[string]any{"type": "array", "minItems": 1, "maxItems": 16, "items": map[string]any{"type": "string"}}
		}
		result[name] = map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	return result
}

func decodeArgs(kind string, raw []byte) (arguments, error) {
	var a arguments
	var fields map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if kind == "" || len(raw) > 2048 || dec.Decode(&a) != nil || dec.Decode(new(any)) != io.EOF || json.Unmarshal(raw, &fields) != nil ||
		a.Revision == nil || a.Evidence == "" || fields["revision"] == nil || fields["evidence"] == nil {
		return a, ErrDenied
	}
	if kind == "read" && len(fields) != 2 || kind != "read" && (len(fields) != 3 || fields[kind] == nil || len(a.Moves)+len(a.Squares) == 0 || len(a.Moves)+len(a.Squares) > 16) {
		return a, ErrDenied
	}
	return a, nil
}

// DisplayFor also validates deterministic displays while hosted sharing is off.
func DisplayFor(m analysis.Moment, kind string, moves []chess.Move, squares []string) (Display, error) {
	d := Display{Kind: kind, Evidence: m.ID, Revision: int32(m.Ply - 1)}
	switch kind {
	case "show_variation":
		if len(moves) == 0 || len(moves) > 16 || len(squares) != 0 || (!slices.Equal(moves, m.Played.PV) && !slices.Equal(moves, m.Candidate.PV)) {
			return Display{}, ErrDenied
		}
		g, err := chess.New(m.FEN)
		if err != nil {
			return Display{}, ErrDenied
		}
		for _, move := range moves {
			if g.Apply("move", move) != nil {
				return Display{}, ErrDenied
			}
			d.Positions = append(d.Positions, g.Snapshot().FEN)
		}
		d.Moves = moves
	case "highlight_squares":
		if len(moves) != 0 || len(squares) == 0 || len(squares) > 16 {
			return Display{}, ErrDenied
		}
		allowed := []string{}
		for _, f := range m.Features {
			allowed = append(allowed, f.Squares...)
		}
		for _, line := range [][]chess.Move{m.Played.PV, m.Candidate.PV} {
			if len(line) > 0 && len(line[0]) >= 4 {
				allowed = append(allowed, string(line[0][:2]), string(line[0][2:4]))
			}
		}
		for i, square := range squares {
			if !slices.Contains(allowed, square) || slices.Contains(squares[:i], square) {
				return Display{}, ErrDenied
			}
		}
		d.Squares = squares
	default:
		return Display{}, ErrDenied
	}
	return d, nil
}

func (t Tools) Execute(ctx context.Context, s Scope, name string, raw []byte) (any, error) {
	args, err := decodeArgs(registry[name], raw)
	if err != nil || s.Revision < 0 || *args.Revision != s.Revision {
		return nil, ErrDenied
	}
	q := store.New(t.Pool)
	permission, err := q.InstructorContext(ctx, store.InstructorContextParams{Owner: s.Owner, GameID: s.Game, Ply: s.Revision + 1})
	if err != nil {
		return nil, ErrDenied
	}
	service := analysis.Service{Pool: t.Pool}
	report, err := service.Report(ctx, s.Owner, s.Game)
	if err != nil || int(s.Revision) >= len(report.Moments) {
		return nil, ErrDenied
	}
	m := report.Moments[s.Revision]
	if m.ID != args.Evidence {
		return nil, ErrDenied
	}
	switch name {
	case "get_student_profile":
		return map[string]string{"experience": permission.Experience}, nil
	case "get_course_progress":
		rev, err := q.CourseRevision(ctx, s.Owner)
		if err != nil {
			return nil, err
		}
		row, err := q.ReadLesson(ctx, store.ReadLessonParams{Owner: s.Owner, Course: rev})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		var progress struct {
			Index int    `json:"index"`
			Step  string `json:"step"`
		}
		if len(row) > 0 && json.Unmarshal(row, &progress) != nil {
			return nil, ErrDenied
		}
		return map[string]any{"active": rev > 0, "completed": progress.Index, "step": progress.Step}, nil
	case "retrieve_concepts", "propose_exercise", "propose_course_update", "record_learning_observation":
		catalog := t.Catalog
		if catalog == nil {
			catalog, err = knowledge.Load(content.Files)
			if err != nil {
				return nil, ErrDenied
			}
		}
		concept, ok := catalog["king-safety"]
		if !ok || concept.State != "published" || concept.Reviewer == "" || !m.AvoidsMate || (report.Color == "w") != (m.Ply%2 == 1) {
			return nil, ErrDenied
		}
		if name == "retrieve_concepts" {
			return map[string]string{"objective": concept.Objective, "lesson": concept.Markdown}, nil
		}
		// Proposals carry no command ID, answer key or authority to mutate progress.
		return map[string]any{"proposal": name, "concept": concept.ID, "version": concept.Version, "ply": m.Ply, "requiresConfirmation": true}, nil
	case "list_completed_games":
		list, err := service.Library(ctx, s.Owner)
		if err != nil {
			return nil, err
		}
		results := []string{}
		for _, game := range list {
			if game.State == "complete" {
				results = append(results, game.Result)
			}
		}
		return results, nil
	case "get_game_position":
		return m.FEN, nil
	case "get_legal_moves":
		g, err := chess.New(m.FEN)
		if err != nil {
			return nil, ErrDenied
		}
		return g.Snapshot().Legal, nil
	case "get_position_features":
		return m.Features, nil
	case "analyze_position":
		return m.Candidate, nil
	case "compare_moves":
		return map[string]any{"candidate": m.Candidate, "played": m.Played, "perspective": "white"}, nil
	default:
		action, err := DisplayFor(m, name, args.Moves, args.Squares)
		if err != nil {
			return nil, err
		}
		return action, nil
	}
}
