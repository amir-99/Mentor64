//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type interrupted struct {
	pool  *engine.Pool
	cut   int
	min   int
	calls int
}

func (s *interrupted) Search(ctx context.Context, r engine.Request) (engine.Result, error) {
	s.calls++
	if len(r.History) < s.min {
		return engine.Result{}, errors.New("repeated ply")
	}
	if len(r.History) == s.cut {
		return engine.Result{}, context.Canceled
	}
	return s.pool.Search(ctx, r)
}

func analysisRecovery(t *testing.T, p *pgxpool.Pool) {
	path := os.Getenv("STOCKFISH_TEST_BINARY")
	if path == "" {
		t.Skip("requires native binary")
	}
	pool := engine.NewPool(path)
	defer pool.Close()
	ctx := t.Context()
	var owner int64
	var id string
	for _, ply := range []int{3, 6} {
		check(t, p.QueryRow(ctx, "SELECT owner,game_id FROM analysis_runs WHERE revision=$1", map[int]int{3: 4, 6: 7}[ply]).Scan(&owner, &id))
		search := &interrupted{pool: pool, cut: 2}
		service := analysis.Service{Pool: p, Engine: search}
		if !errors.Is(service.Run(ctx, owner+1, id), pgx.ErrNoRows) || search.calls != 0 {
			t.Fatal("foreign search")
		}
		if !errors.Is(service.Run(ctx, owner, id), context.Canceled) {
			t.Fatal("not interrupted")
		}
		q := store.New(p)
		run, err := q.GetRun(ctx, store.GetRunParams{GameID: id, Owner: owner})
		check(t, err)
		if run.Done != 2 || run.State != "running" {
			t.Fatal(run)
		}
		search.cut = -1
		search.min = 2
		check(t, service.Run(ctx, owner, id))
		calls := search.calls
		check(t, service.Run(ctx, owner, id))
		if calls != search.calls {
			t.Fatal("repeated complete run")
		}
		run, err = q.GetRun(ctx, store.GetRunParams{GameID: id, Owner: owner})
		check(t, err)
		if run.State != "complete" || run.Sequence != run.Revision+1 {
			t.Fatal(run)
		}
		var data []byte
		check(t, p.QueryRow(ctx, "SELECT evidence FROM analysis_decisions WHERE game_id=$1 AND ply=$2", id, ply).Scan(&data))
		var d analysis.Decision
		check(t, json.Unmarshal(data, &d))
		if d.Deep == nil || !d.Critical || d.Loss != nil || d.Deep.Played.Mate == nil || d.Deep.Restricted == nil || len(d.Deep.Candidates.Request.History) != ply-1 {
			t.Fatalf("ply %d: %s", ply, data)
		}
		t.Logf("ply=%d best=%s complete=%t stable=%t bound=%s mate=%d", ply, d.Deep.Candidates.Best, d.Deep.Candidates.Complete, d.Deep.Candidates.Lines[0].Stable, d.Deep.Candidates.Lines[0].Bound, *d.Deep.Played.Mate)
		if d.Alternative != nil && d.Alternative.PV[0] != d.Deep.Candidates.Best {
			t.Fatal("unlinked alternative")
		}
		if (ply == 3) != (*d.Deep.Played.Mate < 0) {
			t.Fatal("mate sign")
		}
		if d.Deep.Candidates.Limits.Nodes != d.Deep.Restricted.Limits.Nodes || d.Deep.Candidates.Perspective != d.Deep.Restricted.Perspective {
			t.Fatal("unmatched evidence")
		}
	}
}
