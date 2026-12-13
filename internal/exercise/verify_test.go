package exercise

import (
	"context"
	"os"
	"testing"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
)

type inconclusive struct{}

func (inconclusive) Search(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{}, nil
}

func TestVerify(t *testing.T) {
	c := knowledge.Concept{Task: "avoid-mate", Start: "standard", History: []chess.Move{"f2f3", "e7e5"}}
	if _, err := Verify(t.Context(), inconclusive{}, Key{Concept: c}, true); err != store.ErrConflict {
		t.Fatal(err)
	}
	if _, err := Verify(t.Context(), inconclusive{}, Key{Concept: c}, false); err != engine.ErrProtocol {
		t.Fatal(err)
	}
	if os.Getenv("STOCKFISH_TEST_BINARY") == "" {
		t.Skip("requires native engine")
	}
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	k, err := Verify(t.Context(), pool, Key{Concept: c}, false)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := c.Position()
	for _, m := range []chess.Move{"g2g3", "e2e4", "g2g4"} {
		if _, ok := k.Accept(g, m); ok != (m != "g2g4") {
			t.Fatal(m)
		}
	}
	end := knowledge.Concept{Task: "mate", Start: engine.QueenEnding}
	k, err = Verify(t.Context(), pool, Key{Concept: end}, true)
	if err != nil || k.Lines[0].Best != "g6g7" {
		t.Fatal(err)
	}
	open := knowledge.Concept{Task: "recall", Start: "standard", History: []chess.Move{"g1f3", "g8f6", "g2g3", "g7g6"}, Examples: []chess.Move{"f1g2"}}
	k, err = Verify(t.Context(), pool, Key{Concept: open}, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := k.Accept(g, "f1g2"); ok {
		t.Fatal("unrelated line")
	}
	open.History = []chess.Move{"g2g3", "g7g6", "g1f3", "g8f6"}
	g, _ = open.Position()
	if _, ok := k.Accept(g, "f1g2"); !ok {
		t.Fatal("transposition")
	}
}
