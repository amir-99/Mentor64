//go:build integration

package integration

import (
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"chess-instructor/internal/llm"
	"chess-instructor/internal/memory"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func memoryEdits(t *testing.T, p *pgxpool.Pool, c *llm.Client, owner int64, id string) {
	ctx := t.Context()
	s := memory.Service{Pool: p}
	var payload string
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(r.Body)
		payload = string(data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"finish_reason":"stop","message":{"content":"ok"}}],"usage":{"prompt_tokens":50,"completion_tokens":10}}`))}, nil
	})
	edit := memory.Command{Entry: memory.Entry{Ply: 3, Kind: "observation", Topic: "development", Note: "PRIVATE_NOTE"}}
	if _, err := s.List(ctx, owner+1, id); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	if err := s.Save(ctx, owner+1, id, edit); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	for i, topic := range []string{"development", "king safety", ""} {
		edit.CommandMeta = store.CommandMeta{CommandID: rand.Text(), Revision: int32(i)}
		edit.Topic = topic
		if topic == "" {
			edit.Note = ""
		}
		check(t, s.Save(ctx, owner, id, edit))
		check(t, s.Save(ctx, owner, id, edit))
		records, err := s.List(ctx, owner, id)
		check(t, err)
		if len(records) != 1 || records[0].Revision != int32(i+1) || records[0].Entry != edit.Entry {
			t.Fatal(records)
		}
		_, err = c.Generate(ctx, llm.Request{ID: rand.Text(), Owner: owner, Game: id, Ply: 3, Objective: "compare"})
		check(t, err)
		if strings.Contains(payload, "PRIVATE_NOTE") || strings.Contains(payload, "king safety") != (topic == "king safety") || strings.Contains(payload, "development") != (topic == "development") {
			t.Fatal("obsolete or private memory in context")
		}
	}
	edit.CommandID = rand.Text()
	if err := s.Save(ctx, owner, id, edit); err != store.ErrConflict {
		t.Fatal("stale", err)
	}
	edit.Topic = "invented"
	if err := s.Save(ctx, owner, id, edit); err != store.ErrInvalid {
		t.Fatal(err)
	}
}
