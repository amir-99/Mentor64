package account

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"

	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
)

type Erasure struct {
	store.CommandMeta
	Password string `json:"password"`
	Confirm  bool   `json:"confirm"`
}

func (s Service) Export(ctx context.Context, a store.ActorRow) (json.RawMessage, error) {
	var data []byte
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, err := q.LockOwner(ctx, a.ID); err != nil {
			return err
		}
		var err error
		data, err = q.ExportAccount(ctx, a.ID)
		if err != nil {
			return err
		}
		return q.Audit(ctx, store.AuditParams{Actor: a.ID, Action: "account_export"})
	})
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Erasure removes the command history and all sessions. Retries after commit
// are unauthenticated. Never put a password or a digest of it into a receipt.
func (s Service) Erase(ctx context.Context, a store.ActorRow, c Erasure) error {
	if !c.Valid() || !c.Confirm || len(c.Password) < 12 || len(c.Password) > 256 {
		return store.ErrInvalid
	}
	row, err := store.New(s.Pool).Credentials(ctx, a.Username)
	if err != nil || row.ID != a.ID || subtle.ConstantTimeCompare(row.PasswordHash, hash(c.Password, row.Salt)) != 1 {
		return ErrUnauthorized
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, err := q.LockOwner(ctx, a.ID); err != nil {
			return err
		}
		if _, err := q.Recall(ctx, store.RecallParams{Owner: a.ID, CommandID: c.CommandID}); !errors.Is(err, pgx.ErrNoRows) {
			if err != nil {
				return err
			}
			return store.ErrConflict
		}
		if err := q.Audit(ctx, store.AuditParams{Actor: a.ID, Action: "account_erased"}); err != nil {
			return err
		}
		n, err := q.EraseAccount(ctx, store.EraseAccountParams{ID: a.ID, Revision: c.Revision})
		if err == nil && n != 1 {
			return store.ErrConflict
		}
		return err
	})
}
