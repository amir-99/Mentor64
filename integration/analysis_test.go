//go:build integration

package integration

import (
	"chess-instructor/internal/account"
	"chess-instructor/internal/transport"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"strings"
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
		if !d.AvoidsMate || d.Alternative == nil || d.Alternative.PV[0] != d.Deep.Candidates.Best {
			t.Fatal("unlinked alternative")
		}
		report, err := service.Report(ctx, owner, id)
		check(t, err)
		if report.Moments[ply-1].ID != d.ID || report.Moments[ply-1].FEN != d.FEN {
			t.Fatal(report)
		}
		library, err := service.Library(ctx, owner)
		check(t, err)
		found := false
		for _, entry := range library {
			if entry.ID == id {
				found = entry.Focus == int32(ply)
			}
		}
		if !found {
			t.Fatal("wrong learner focus", ply)
		}
		testStream(t, p, id)
		if ply == 3 {
			t.Run("provider", func(t *testing.T) { provider(t, p) })
			t.Run("tools", func(t *testing.T) { toolMatrix(t, p, owner, id) })
			t.Run("instruction", func(t *testing.T) { instruction(t, p, owner, id) })
			t.Run("academy", func(t *testing.T) { academyChecks(t, p, owner, d.ID) })
			t.Run("branches", func(t *testing.T) { branches(t, p, owner, id) })
			t.Run("sockets", func(t *testing.T) { sockets(t, p) })
			t.Run("exam", func(t *testing.T) { exam(t, p, owner, id) })
			t.Run("reassess", func(t *testing.T) { reassess(t, p, owner) })
		}
		if (ply == 3) != (*d.Deep.Played.Mate < 0) {
			t.Fatal("mate sign")
		}
		if d.Deep.Candidates.Limits.Nodes != d.Deep.Restricted.Limits.Nodes || d.Deep.Candidates.Perspective != d.Deep.Restricted.Perspective {
			t.Fatal("unmatched evidence")
		}
	}
}

func testStream(t *testing.T, p *pgxpool.Pool, id string) {
	a := account.Service{Pool: p}
	value, err := a.Authenticate(t.Context(), false, account.Credentials{Username: "alice", Password: "practice-password"}, "")
	check(t, err)
	h := transport.New(p)
	for _, tc := range []struct {
		cursor, origin string
		status         int
	}{{"bad", "", 400}, {"999", "", 409}, {"1", "https://foreign.example", 403}, {"1", "", 200}} {
		r := httptest.NewRequest("GET", "/api/v1/jobs/"+id+"/events", nil)
		r.Header.Set("Last-Event-ID", tc.cursor)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Cookie", "chess_session="+value)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		body, err := io.ReadAll(w.Result().Body)
		check(t, err)
		if w.Code != tc.status || (tc.status == 200 && (!w.Flushed || !strings.Contains(string(body), `"state":"complete"`))) {
			t.Fatal(tc, w.Code, string(body))
		}
	}
}
