//go:build integration

package integration

import (
	"crypto/rand"
	"errors"
	"os"
	"reflect"
	"testing"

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
}
