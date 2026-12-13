// Package simulation preserves hypothetical continuations as immutable nodes.
package simulation

import (
	"context"
	"encoding/json"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/match"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
	Search  analysis.Searcher
}
type Command struct {
	store.CommandMeta
	Parent string     `json:"parent,omitempty"`
	Move   chess.Move `json:"uci,omitempty"`
	Game   string     `json:"game,omitempty"`
	Ply    int        `json:"ply,omitempty"`
	Lesson string     `json:"lesson,omitempty"`
	Match  string     `json:"match,omitempty"`
}
type Position struct {
	FEN      string       `json:"fen"`
	Root     string       `json:"root"`
	Parent   string       `json:"parent"`
	Game     string       `json:"game"`
	Match    string       `json:"match,omitempty"`
	Course   int32        `json:"course"`
	Start    string       `json:"start"`
	History  []chess.Move `json:"history"`
	Original chess.Move   `json:"original"`
	Move     chess.Move   `json:"move"`
}
type Child struct {
	ID   string `json:"id"`
	Move string `json:"move"`
}
type Display struct {
	Board        practice.Board `json:"board"`
	Root         string         `json:"root"`
	Parent       string         `json:"parent"`
	Original     chess.Move     `json:"original"`
	Children     []Child        `json:"children"`
	Hypothetical bool           `json:"hypothetical"`
}

func (v Position) Replay() (*chess.Game, error) {
	g, err := chess.New(v.Start)
	if err != nil {
		return nil, err
	}
	for _, move := range v.History {
		if g.Apply("move", move) != nil {
			return nil, chess.ErrIllegal
		}
	}
	return g, nil
}
func Load(ctx context.Context, q *store.Queries, owner int64, id string) (Position, error) {
	var v Position
	if err := student.Allowed(ctx, q, owner); err != nil {
		return v, err
	}
	b, err := q.Variation(ctx, store.VariationParams{Owner: owner, ID: id})
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(b, &v)
	return v, err
}
func (s Service) branch(ctx context.Context, q *store.Queries, owner int64, c Command) (Position, error) {
	v := Position{Root: c.CommandID, Start: chess.Start, History: []chess.Move{}}
	if err := student.Allowed(ctx, q, owner); err != nil {
		return v, err
	}
	switch {
	case c.Match != "":
		if c.Parent != "" || c.Move != "" || c.Game != "" || c.Lesson != "" || c.Ply < 0 || c.Ply >= 512 {
			return v, store.ErrInvalid
		}
		// Only the owner's finalized report can identify a replayable decision.
		data, err := q.ReadReport(ctx, store.ReadReportParams{Owner: owner, MatchID: c.Match})
		if err != nil {
			return v, err
		}
		var report struct {
			Findings []struct {
				Ply    int        `json:"ply"`
				Played chess.Move `json:"played"`
			} `json:"findings"`
		}
		if err = json.Unmarshal(data, &report); err != nil {
			return v, err
		}
		row, err := q.MatchEvent(ctx, store.MatchEventParams{Owner: owner, MatchID: c.Match, Revision: -1})
		if err != nil {
			return v, err
		}
		var final match.State
		if err = json.Unmarshal(row.Snapshot, &final); err != nil {
			return v, err
		}
		if final.Active() || final.Suspended || c.Revision != final.Board.Revision || c.Ply >= len(final.Board.History) {
			return v, store.ErrConflict
		}
		for _, f := range report.Findings {
			if f.Ply == c.Ply+1 && f.Played == final.Board.History[c.Ply].UCI {
				v.Start = row.StartFen
				v.Match = c.Match
				v.Original = f.Played
				v.History = final.History()[:c.Ply]
				break
			}
		}
		if v.Match == "" {
			return v, store.ErrInvalid
		}
	case c.Parent != "" && c.Move != "" && c.Game == "" && c.Lesson == "" && c.Ply == 0:
		parent, err := Load(ctx, q, owner, c.Parent)
		if err != nil {
			return v, err
		}
		if int(c.Revision) != len(parent.History) || c.Revision >= 512 {
			return v, store.ErrConflict
		}
		v = parent
		v.Parent = c.Parent
		v.Move = c.Move
		v.History = append(v.History, c.Move)
	case c.Game != "" && c.Lesson == "" && c.Parent == "" && c.Move == "" && c.Ply >= 0 && c.Ply <= 512:
		rows, err := q.History(ctx, store.HistoryParams{Owner: owner, GameID: c.Game, Revision: c.Revision})
		if err != nil {
			return v, err
		}
		if len(rows) == 0 || rows[0].FinalRevision != c.Revision || c.Ply >= len(rows) {
			return v, store.ErrConflict
		}
		v.Game = c.Game
		for _, row := range rows[1 : c.Ply+1] {
			if row.Action != "move" {
				return v, store.ErrInvalid
			}
			v.History = append(v.History, chess.Move(row.Uci))
		}
		if c.Ply+1 < len(rows) {
			v.Original = chess.Move(rows[c.Ply+1].Uci)
		}
	case c.Lesson != "" && c.Game == "" && c.Parent == "" && c.Move == "" && c.Ply == 0:
		p, err := curriculum.Read(ctx, q, owner, 0)
		if err != nil {
			return v, err
		}
		concept, ok := s.Catalog[c.Lesson]
		if !ok || c.Revision != p.Revision {
			return v, store.ErrConflict
		}
		for _, item := range p.Items {
			if item.Concept == concept.ID && item.Version == concept.Version {
				v.Course = p.Revision
				if concept.Start != "standard" {
					v.Start = concept.Start
				}
				v.History = append(v.History, concept.History...)
				break
			}
		}
		if v.Course == 0 {
			return v, store.ErrInvalid
		}
	default:
		return v, store.ErrInvalid
	}
	g, err := v.Replay()
	if err == nil {
		v.FEN = g.Snapshot().FEN
	}
	return v, err
}
func (s Service) Create(ctx context.Context, owner int64, c Command) (Display, error) {
	_, _, err := store.Execute(ctx, s.Pool, owner, c.CommandMeta, "simulation", c, func(q *store.Queries) (string, int32, error) {
		v, err := s.branch(ctx, q, owner, c)
		if err != nil {
			return "", 0, err
		}
		b, err := json.Marshal(v)
		if err != nil {
			return "", 0, err
		}
		return "", int32(len(v.History)), q.AddVariation(ctx, store.AddVariationParams{Owner: owner, ID: c.CommandID, Root: v.Root, ParentID: v.Parent, Game: v.Game, Course: v.Course, MatchID: v.Match, Position: b})
	})
	if err != nil {
		return Display{}, err
	}
	return s.Get(ctx, owner, c.CommandID)
}
func (s Service) Get(ctx context.Context, owner int64, id string) (Display, error) {
	q := store.New(s.Pool)
	v, err := Load(ctx, q, owner, id)
	if err != nil {
		return Display{}, err
	}
	g, err := v.Replay()
	if err != nil {
		return Display{}, err
	}
	children, err := q.Children(ctx, store.ChildrenParams{Owner: owner, ParentID: id})
	if err != nil {
		return Display{}, err
	}
	d := Display{Board: practice.Board{ID: id, Revision: int32(len(v.History)), Snapshot: g.Snapshot()}, Root: v.Root, Parent: v.Parent, Original: v.Original, Hypothetical: true, Children: []Child{}}
	for _, child := range children {
		d.Children = append(d.Children, Child{child.ID, child.Move})
	}
	return d, nil
}

func (s Service) Analyze(ctx context.Context, owner int64, id string) ([]chess.Move, error) {
	q := store.New(s.Pool)
	v, err := Load(ctx, q, owner, id)
	if err != nil {
		return nil, err
	}
	req := engine.Request{Profile: "interactive", History: v.History}
	if v.Start != chess.Start {
		req.Start = v.Start
		req.Profile = "verify"
	}
	out, err := s.Search.Search(ctx, req)
	if err != nil {
		return nil, err
	}
	if engine.Validate(req, out) != nil {
		return nil, store.ErrConflict
	}
	if _, err = Load(ctx, q, owner, id); err != nil {
		return nil, err
	}
	return out.Lines[0].PV, nil
}
