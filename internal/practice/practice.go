package practice

import (
	"context"
	"crypto/rand"
	"errors"
	"math"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct{ Pool *pgxpool.Pool }
type Board struct {
	ID       string `json:"id"`
	Revision int32  `json:"revision"`
	chess.Snapshot
}
type Command struct {
	store.CommandMeta
	Action string     `json:"action"`
	UCI    chess.Move `json:"uci,omitempty"`
}

func (s Service) Create(ctx context.Context, owner int64, c store.CommandMeta) (Board, error) {
	if c.Revision != 0 {
		return Board{}, store.ErrInvalid
	}
	id, rev, err := store.Execute(ctx, s.Pool, owner, c, "new", c, func(q *store.Queries) (string, int32, error) {
		id := rand.Text()
		if err := q.CreateGame(ctx, store.CreateGameParams{ID: id, Owner: owner, StartFen: chess.Start}); err != nil {
			return "", 0, err
		}
		return id, 0, q.AddPosition(ctx, store.AddPositionParams{ID: id, Owner: owner, Fen: chess.Start, Action: "start"})
	})
	if err != nil {
		return Board{}, err
	}
	return s.snapshot(ctx, owner, id, rev)
}

var errReplay = errors.New("inconsistent game history")

func replay(ctx context.Context, q *store.Queries, owner int64, id string, through int32) (*chess.Game, int32, error) {
	rows, err := q.History(ctx, store.HistoryParams{GameID: id, Owner: owner, Revision: through})
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return nil, 0, pgx.ErrNoRows
	}
	if rows[0].Action != "start" || rows[0].Revision != 0 || rows[0].Fen != chess.Start {
		return nil, 0, errReplay
	}
	g, err := chess.New(rows[0].Fen)
	if err != nil {
		return nil, 0, err
	}
	for i, row := range rows[1:] {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		if int(row.Revision) != i+1 || g.Apply(row.Action, chess.Move(row.Uci)) != nil {
			return nil, 0, errReplay
		}
		snap := g.Snapshot()
		if row.Fen != snap.FEN || (row.Action == "move" && row.San != snap.History[i].SAN) {
			return nil, 0, errReplay
		}
	}
	last := rows[len(rows)-1]
	if last.Revision == last.FinalRevision && last.Result != "*" && g.Snapshot().Result == "*" {
		// Imported PGNs can end by agreement or resignation off the board.
		g.RecordResult(chess.Outcome(last.Result))
	}
	return g, last.Revision, nil
}
func (s Service) snapshot(ctx context.Context, owner int64, id string, through int32) (Board, error) {
	g, rev, err := replay(ctx, store.New(s.Pool), owner, id, through)
	if err != nil {
		return Board{}, err
	}
	return Board{id, rev, g.Snapshot()}, nil
}
func (s Service) Get(ctx context.Context, owner int64, id string) (Board, error) {
	return s.snapshot(ctx, owner, id, math.MaxInt32)
}
func (s Service) Submit(ctx context.Context, owner int64, id string, c Command) (Board, error) {
	var accepted *Board
	_, rev, err := store.Execute(ctx, s.Pool, owner, c.CommandMeta, id, c, func(q *store.Queries) (string, int32, error) {
		game, err := q.GameForUpdate(ctx, store.GameForUpdateParams{ID: id, Owner: owner})
		if err != nil {
			return "", 0, err
		}
		if game.Revision != c.Revision || game.Result != "*" {
			return "", 0, store.ErrConflict
		}
		g, current, err := replay(ctx, q, owner, id, math.MaxInt32)
		if err != nil {
			return "", 0, err
		}
		if current != game.Revision || game.StartFen != chess.Start {
			return "", 0, errReplay
		}
		if err = g.Apply(c.Action, c.UCI); err != nil {
			return "", 0, err
		}
		next := g.Snapshot()
		rev := current + 1
		if err = q.AddPosition(ctx, store.AddPositionParams{ID: id, Owner: owner, Revision: rev, Fen: next.FEN, Action: c.Action}); err != nil {
			return "", 0, err
		}
		if c.Action == "move" {
			ply := next.History[len(next.History)-1]
			if err = q.AddPly(ctx, store.AddPlyParams{ID: id, Owner: owner, Revision: rev, Uci: string(ply.UCI), San: ply.SAN}); err != nil {
				return "", 0, err
			}
		}
		n, err := q.Advance(ctx, store.AdvanceParams{ID: id, Owner: owner, Revision: current, Result: string(next.Result)})
		if err == nil && n != 1 {
			return "", 0, store.ErrConflict
		}
		accepted = &Board{id, rev, next}
		return id, rev, err
	})
	if err != nil {
		return Board{}, err
	}
	if accepted != nil {
		return *accepted, nil
	}
	// Duplicate command. Return the original revision, even if play has continued.
	return s.snapshot(ctx, owner, id, rev)
}
