package ingest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"

	"chess-instructor/internal/account"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/jobs"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

type Command struct {
	store.CommandMeta
	PGN     string `json:"pgn"`
	Learner string `json:"learner"`
	Rights  bool   `json:"rights"`
}
type Result struct {
	Ordinal int32  `json:"ordinal"`
	Status  string `json:"status"`
	Game    string `json:"game,omitempty"`
}

var ErrQuota = errors.New("analysis quota reached")

func Import(ctx context.Context, pool *pgxpool.Pool, owner int64, c Command) ([]Result, error) {
	if !c.Rights {
		return nil, account.ErrForbidden
	}
	if c.Revision != 0 {
		return nil, store.ErrInvalid
	}
	records, err := parse(ctx, c.PGN, c.Learner)
	if err != nil {
		return nil, err
	}
	return save(ctx, pool, owner, c.CommandMeta, c, records)
}

func save(ctx context.Context, pool *pgxpool.Pool, owner int64, meta store.CommandMeta, payload any, records []record) ([]Result, error) {
	priority := 1
	if len(records) > 1 {
		priority = 3
	}
	producer, err := jobs.Producer(pool)
	if err != nil {
		return nil, err
	}
	_, _, err = store.ExecuteTx(ctx, pool, owner, meta, "import", payload, func(tx pgx.Tx, q *store.Queries) (string, int32, error) {
		for i, r := range records {
			id := ""
			if r.status == "accepted" {
				found, err := q.FindImport(ctx, store.FindImportParams{Owner: owner, Digest: r.digest[:], ExternalID: r.externalID})
				switch {
				case err == nil:
					r.status = "duplicate"
					id = found
				case errors.Is(err, pgx.ErrNoRows):
					id = rand.Text()
					if err = r.persist(ctx, tx, q, owner, id); err != nil {
						return "", 0, err
					}
					n, err := q.QueueRun(ctx, store.QueueRunParams{GameID: id, Owner: owner, Revision: int32(len(r.game.History)), Profile: engine.Version})
					if err != nil {
						return "", 0, err
					}
					if n != 1 {
						return "", 0, ErrQuota
					}
					if _, err = producer.InsertTx(ctx, tx, jobs.Analyze{Game: id, Owner: owner, Version: 1}, &river.InsertOpts{Priority: priority}); err != nil {
						return "", 0, err
					}
				default:
					return "", 0, err
				}
			}
			if err := q.SaveRecord(ctx, store.SaveRecordParams{Owner: owner, CommandID: meta.CommandID, Ordinal: int32(i + 1), Game: id, Status: r.status}); err != nil {
				return "", 0, err
			}
		}
		return "", 0, nil
	})
	if err != nil {
		return nil, err
	}
	return resultsFor(ctx, pool, owner, meta)
}

func resultsFor(ctx context.Context, pool *pgxpool.Pool, owner int64, meta store.CommandMeta) ([]Result, error) {
	rows, err := store.New(pool).ImportResults(ctx, store.ImportResultsParams{Owner: owner, CommandID: meta.CommandID})
	results := make([]Result, len(rows))
	for i, r := range rows {
		results[i] = Result{r.Ordinal, r.Status, r.Game}
	}
	return results, err
}

func (r record) persist(ctx context.Context, tx pgx.Tx, q *store.Queries, owner int64, id string) error {
	err := q.ImportGame(ctx, store.ImportGameParams{ID: id, Owner: owner, StartFen: chess.Start, Revision: int32(len(r.game.History)), Result: r.headers["result"]})
	if err != nil {
		return err
	}
	data := map[string]any{"version": 1, "headers": r.headers, "clocks": r.clocks}
	if r.externalID != "" {
		data["provider"] = r.provider
		data["externalId"] = r.externalID
	}
	meta, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err = q.SaveSource(ctx, store.SaveSourceParams{GameID: id, Owner: owner, Digest: r.digest[:], Color: string(r.color), Original: r.raw, Metadata: meta}); err != nil {
		return err
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"positions"}, []string{"game_id", "revision", "fen", "action"}, pgx.CopyFromSlice(len(r.positions), func(i int) ([]any, error) {
		action := "move"
		if i == 0 {
			action = "start"
		}
		return []any{id, i, r.positions[i], action}, nil
	}))
	if err != nil {
		return err
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"game_plies"}, []string{"game_id", "revision", "uci", "san"}, pgx.CopyFromSlice(len(r.game.History), func(i int) ([]any, error) {
		ply := r.game.History[i]
		return []any{id, i + 1, string(ply.UCI), ply.SAN}, nil
	}))
	return err
}

// Retry uses the changing run sequence, not the immutable game revision.
func Retry(ctx context.Context, p *pgxpool.Pool, owner int64, id string, c store.CommandMeta) error {
	producer, err := jobs.Producer(p)
	if err != nil {
		return err
	}
	_, _, err = store.ExecuteTx(ctx, p, owner, c, "retry/"+id, c, func(tx pgx.Tx, q *store.Queries) (string, int32, error) {
		n, err := q.RetryRun(ctx, store.RetryRunParams{Owner: owner, GameID: id, Sequence: c.Revision, Profile: engine.Version})
		if err != nil {
			return "", 0, err
		}
		if n != 1 {
			return "", 0, store.ErrConflict
		}
		_, err = producer.InsertTx(ctx, tx, jobs.Analyze{Game: id, Owner: owner, Version: 1}, &river.InsertOpts{Priority: 1})
		return id, c.Revision + 1, err
	})
	return err
}
