// Package memory stores learner edits separately from scores and skills.
package memory

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Entry struct {
	Ply   int32  `json:"ply"`
	Kind  string `json:"kind"`
	Topic string `json:"topic"`
	Note  string `json:"note"`
}
type Command struct {
	store.CommandMeta
	Entry
}
type Record struct {
	Revision int32 `json:"revision"`
	Entry
}

type Service struct{ Pool *pgxpool.Pool }

func (s Service) List(ctx context.Context, owner int64, id string) ([]Record, error) {
	q := store.New(s.Pool)
	if _, err := q.GetRun(ctx, store.GetRunParams{Owner: owner, GameID: id}); err != nil {
		return nil, err
	}
	rows, err := q.Memories(ctx, store.MemoriesParams{Owner: owner, GameID: id})
	out := make([]Record, len(rows))
	for i, r := range rows {
		out[i] = Record{r.Revision, Entry{r.Ply, r.Kind, r.Topic, r.Note}}
	}
	return out, err
}

func (s Service) Save(ctx context.Context, owner int64, id string, c Command) error {
	if c.Ply < 1 || c.Ply > 512 || (c.Kind != "observation" && c.Kind != "summary") ||
		!slices.Contains([]string{"", "checks", "captures", "threats", "development", "king safety"}, c.Topic) ||
		utf8.RuneCountInString(c.Note) > 280 || strings.ContainsRune(c.Note, 0) || c.Topic == "" && c.Note != "" {
		return store.ErrInvalid
	}
	if _, err := store.New(s.Pool).GetRun(ctx, store.GetRunParams{Owner: owner, GameID: id}); err != nil {
		return err
	}
	_, _, err := store.Execute(ctx, s.Pool, owner, c.CommandMeta, "memory/"+id, c, func(q *store.Queries) (string, int32, error) {
		next := c.Revision + 1
		n, err := q.UpdateMemory(ctx, store.UpdateMemoryParams{Owner: owner, GameID: id, Kind: c.Kind, Topic: c.Topic, Note: c.Note, Ply: c.Ply, Next: next})
		if err == nil && n != 1 {
			return "", 0, store.ErrConflict
		}
		return id, next, err
	})
	return err
}
