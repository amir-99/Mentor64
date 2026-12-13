package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConflict = errors.New("revision or command conflict")
	ErrInvalid  = errors.New("invalid request")
	identifier  = regexp.MustCompile("^[a-zA-Z0-9_-]{16,80}$")
)

type CommandMeta struct {
	CommandID string `json:"commandId"`
	Revision  int32  `json:"revision"`
}

func (m CommandMeta) Valid() bool { return identifier.MatchString(m.CommandID) && m.Revision >= 0 }

// Replayed checks a committed command before external I/O. ExecuteTx still
// verifies the receipt under the owner lock when committing the result.
func Replayed(ctx context.Context, q *Queries, owner int64, meta CommandMeta, resource string, payload any) (bool, error) {
	prev, err := q.Recall(ctx, RecallParams{Owner: owner, CommandID: meta.CommandID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	hash, err := commandHash(resource, payload)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(prev.PayloadHash, hash[:]) {
		return false, ErrConflict
	}
	return true, nil
}

func commandHash(resource string, payload any) ([32]byte, error) {
	b, err := json.Marshal([]any{resource, payload})
	return sha256.Sum256(b), err
}

// Execute serializes one learner's writes. The receipt and business state
// commit together. Historical revisions let a retry return its original result.
func Execute(ctx context.Context, p *pgxpool.Pool, owner int64, meta CommandMeta, resource string, payload any, apply func(*Queries) (string, int32, error)) (string, int32, error) {
	return ExecuteTx(ctx, p, owner, meta, resource, payload, func(_ pgx.Tx, q *Queries) (string, int32, error) { return apply(q) })
}

// ExecuteTx also exposes the transaction to bulk writers and River.
func ExecuteTx(ctx context.Context, p *pgxpool.Pool, owner int64, meta CommandMeta, resource string, payload any, apply func(pgx.Tx, *Queries) (string, int32, error)) (string, int32, error) {
	if !meta.Valid() {
		return "", 0, ErrInvalid
	}
	hash, err := commandHash(resource, payload)
	if err != nil {
		return "", 0, err
	}
	var id string
	var rev int32
	err = pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		q := New(tx)
		if _, err := q.LockOwner(ctx, owner); err != nil {
			return err
		}
		prev, err := q.Recall(ctx, RecallParams{Owner: owner, CommandID: meta.CommandID})
		if err == nil {
			if !bytes.Equal(prev.PayloadHash, hash[:]) {
				return ErrConflict
			}
			id, rev = prev.Resource, prev.Revision
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		id, rev, err = apply(tx, q)
		if err != nil {
			return err
		}
		n, err := q.Remember(ctx, RememberParams{Owner: owner, CommandID: meta.CommandID, PayloadHash: hash[:], Resource: id, Revision: rev})
		if err == nil && n != 1 {
			return ErrConflict
		}
		return err
	})
	return id, rev, err
}
