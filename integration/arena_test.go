//go:build integration

package integration

import (
	"chess-instructor/internal/arena"
	"chess-instructor/internal/match"
	"context"
	"crypto/rand"
	"errors"
	"github.com/riverqueue/river"
	"os"
	"reflect"
	"testing"
	"time"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/simulation"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func branches(t *testing.T, p *pgxpool.Pool, owner int64, game string) {
	ctx := t.Context()
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	s := simulation.Service{Pool: p, Catalog: fixtureCatalog(t), Search: pool}
	checksum := func() string {
		var sum string
		check(t, p.QueryRow(ctx, "SELECT md5(original) FROM imported_games WHERE owner=$1 AND game_id=$2", owner, game).Scan(&sum))
		return sum
	}
	before := checksum()
	c := simulation.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: 4}, Game: game, Ply: 2}
	if _, err := s.Create(ctx, owner+1, c); err == nil {
		t.Fatal("foreign source")
	}
	root, err := s.Create(ctx, owner, c)
	check(t, err)
	if root.Original != "g2g4" || !root.Hypothetical || root.Board.Revision != 2 {
		t.Fatal(root)
	}
	child := func(parent simulation.Display, move chess.Move) simulation.Display {
		cmd := simulation.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: parent.Board.Revision}, Parent: parent.Board.ID, Move: move}
		if _, err := s.Create(ctx, owner+1, cmd); err == nil {
			t.Fatal("foreign parent")
		}
		d, err := s.Create(ctx, owner, cmd)
		check(t, err)
		replay, err := s.Create(ctx, owner, cmd)
		check(t, err)
		if !reflect.DeepEqual(d, replay) {
			t.Fatal("duplicate")
		}
		return d
	}
	a, b := child(root, "g2g3"), child(root, "e2e4")
	line, err := s.Analyze(ctx, owner, a.Board.ID)
	check(t, err)
	if len(line) == 0 {
		t.Fatal("no reply")
	}
	node := a
	for range 2 {
		for _, m := range []chess.Move{"g8f6", "g1h3", "f6g8", "h3g1"} {
			node = child(node, m)
		}
	}
	if !node.Board.CanClaim {
		t.Fatal("repetition lost")
	}
	reset, err := s.Get(ctx, owner, node.Root)
	check(t, err)
	sibling, err := s.Get(ctx, owner, b.Board.ID)
	check(t, err)
	if len(reset.Children) != 2 || !reflect.DeepEqual(reset.Board, root.Board) || !reflect.DeepEqual(sibling, b) || before != checksum() {
		t.Fatal("changed original")
	}
	c.Game = ""
	c.Ply = 0
	c.Parent = root.Root
	c.Move = "a1a1"
	c.CommandID = rand.Text()
	if _, err = s.Create(ctx, owner, c); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	c.Revision = 2
	if _, err = s.Create(ctx, owner, c); !errors.Is(err, chess.ErrIllegal) {
		t.Fatal(err)
	}
	c.Parent = ""
	c.Move = ""
	c.Lesson = "king-safety"
	if _, err = s.Create(ctx, owner, c); err != nil {
		t.Fatal(err)
	}

	t.Run("match", func(t *testing.T) { matchChecks(t, p, owner, a.Board.ID, pool) })
}

type failedSearch struct{}

func (failedSearch) Search(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{}, context.DeadlineExceeded
}
func matchChecks(t *testing.T, p *pgxpool.Pool, owner int64, branch string, pool *engine.Pool) {
	ctx := t.Context()
	now := time.Now().UTC()
	s := arena.Service{Pool: p, Search: pool, Now: func() time.Time { return now }}
	for i, difficulty := range []string{"easy", "medium", "hard"} {
		c := arena.Start{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Config: match.Config{Color: "b", Difficulty: difficulty, Seconds: 60, Mode: "guided"}}
		if i == 0 {
			c.Branch = branch
			c.Color = "w"
		}
		if _, err := s.Create(ctx, owner, c); err == nil {
			t.Fatal("unconfirmed")
		}
		c.Confirm = true
		if i == 0 {
			if _, err := s.Create(ctx, owner+1, c); err == nil {
				t.Fatal("foreign branch")
			}
		}
		v, err := s.Create(ctx, owner, c)
		check(t, err)
		retry, err := s.Create(ctx, owner, c)
		check(t, err)
		if !reflect.DeepEqual(retry, v) || v.Config != c.Config {
			t.Fatal("changed config")
		}
		id := v.Board.ID
		c.CommandID = rand.Text()
		if _, err = s.Create(ctx, owner, c); !errors.Is(err, store.ErrConflict) {
			t.Fatal(err)
		}
		if _, err = s.Get(ctx, owner+1, id, -1); err == nil {
			t.Fatal("foreign match")
		}
		cmd := arena.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Action: "resign"}
		if _, err = s.Play(ctx, owner, id, cmd); !errors.Is(err, store.ErrConflict) {
			t.Fatal(err)
		}
		w := arena.Worker{Service: s}
		job := &river.Job[arena.Turn]{Args: arena.Turn{Owner: owner, Match: id, Version: 1}}
		w.Service.Search = failedSearch{}
		if err = w.Work(ctx, job); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
		w.Service.Search = pool
		now = now.Add(250 * time.Millisecond)
		check(t, w.Work(ctx, job))
		check(t, w.Work(ctx, job))
		state, err := s.Get(ctx, owner, "current", -1)
		check(t, err)
		if state.Board.Revision != 1 || state.Board.Turn != c.Color || state.Black+state.White != 119750 {
			t.Fatal(state)
		}
		cmd.Revision = 1
		cmd.CommandID = rand.Text()
		now = now.Add(time.Second)
		done, err := s.Play(ctx, owner, id, cmd)
		check(t, err)
		dup, err := s.Play(ctx, owner, id, cmd)
		check(t, err)
		if done.Active() || !reflect.DeepEqual(done, dup) || done.Black+done.White != 118750 {
			t.Fatal(done)
		}
		check(t, w.Work(ctx, job))
	}
}
