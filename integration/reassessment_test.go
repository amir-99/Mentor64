//go:build integration

package integration

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"chess-instructor/internal/arena"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/match"
	"chess-instructor/internal/simulation"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

func reassess(t *testing.T, p *pgxpool.Pool, owner int64) {
	ctx := t.Context()
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	s := arena.Service{Pool: p, Search: pool}
	q := store.New(p)
	for _, tc := range []struct {
		color, mode, expected string
		pass                  bool
	}{
		{"b", "exam", "independent", true}, {"b", "exam", "practice", true}, {"w", "guided", "assisted", false},
	} {
		id := rand.Text()
		g, _ := chess.New(chess.Start)
		now := time.Now()
		state, err := match.New(id, match.Config{Mode: tc.mode, Seconds: 60, Difficulty: "easy", Color: chess.Color(tc.color)}, g, now)
		check(t, err)
		_, err = q.StartMatch(ctx, store.StartMatchParams{Owner: owner, ID: id, Mode: tc.mode, Color: tc.color, Seconds: 60, Difficulty: "easy", StartFen: chess.Start})
		check(t, err)
		save := func() {
			b, err := json.Marshal(state)
			check(t, err)
			check(t, q.RecordMatch(ctx, store.RecordMatchParams{Owner: owner, MatchID: id, Revision: state.Board.Revision, Snapshot: b}))
		}
		save()
		held := map[string]bool{}
		for _, move := range []chess.Move{"f2f4", "e7e6", "g2g4", "d8h4"} {
			held[g.Identity()] = true
			check(t, g.Apply("move", move))
			state, err = state.Advance(chess.Start, "move", move, now)
			check(t, err)
			save()
		}
		if state.Active() {
			t.Fatal("expected mate")
		}
		check(t, q.EndMatch(ctx, store.EndMatchParams{Owner: owner, ID: id}))
		pending, err := s.Completed(ctx, owner)
		check(t, err)
		if len(pending) == 0 || pending[0].ID != id || pending[0].Result != "0-1" {
			t.Fatal(pending)
		}
		if _, err = (simulation.Service{Pool: p}).Create(ctx, owner, simulation.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: state.Board.Revision}, Match: id, Ply: 2}); err == nil {
			t.Fatal("unreported branch")
		}
		worker := arena.Analyst{Service: s, HeldOut: held}
		j := &river.Job[arena.Review]{Args: arena.Review{Owner: owner, Match: id, Version: 1}}
		check(t, worker.Work(ctx, j))
		a, err := s.Report(ctx, owner, id)
		check(t, err)
		if len(a.Findings) != 2 || a.Findings[1].Grade.Mode != tc.expected || a.Findings[1].Grade.Success != tc.pass || !tc.pass && a.Proposed != "king-safety" {
			t.Fatal(a)
		}
		check(t, worker.Work(ctx, j))
		b, err := s.Report(ctx, owner, id)
		check(t, err)
		if !reflect.DeepEqual(a, b) {
			t.Fatal("replayed report changed")
		}
		recent, err := s.Completed(ctx, owner)
		check(t, err)
		if len(recent) == 0 || recent[0].ID != id {
			t.Fatal(recent)
		}
		sim := simulation.Service{Pool: p}
		cmd := simulation.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: state.Board.Revision}, Match: id, Ply: int(a.Findings[1].Ply) - 1}
		if _, err = sim.Create(ctx, owner+1, cmd); err == nil {
			t.Fatal("foreign branch")
		}
		invalid := cmd
		invalid.Revision--
		if _, err = sim.Create(ctx, owner, invalid); err == nil {
			t.Fatal("stale branch")
		}
		invalid = cmd
		invalid.Ply--
		if _, err = sim.Create(ctx, owner, invalid); err == nil {
			t.Fatal("opponent branch")
		}
		v, err := sim.Create(ctx, owner, cmd)
		check(t, err)
		if v.Board.Turn != state.Color || len(v.Board.History) != cmd.Ply || v.Original != a.Findings[1].Played {
			t.Fatal(v)
		}
		var count int
		check(t, p.QueryRow(ctx, "SELECT count(*) FROM learning_events WHERE owner=$1 AND source_id=$2", owner, a.Findings[1].Evidence).Scan(&count))
		if count != 1 {
			t.Fatal(count)
		}
	}
}
