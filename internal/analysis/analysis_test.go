package analysis

import (
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"testing"
)

func TestPerspective(t *testing.T) {
	for _, black := range []bool{false, true} {
		sign := 1
		var history []chess.Move
		if black {
			sign = -1
			history = []chess.Move{"e2e4"}
		}
		line := func(cp int) engine.Line {
			return engine.Line{Score: engine.Score{CP: new(sign * cp), Bound: "exact"}, Stable: true}
		}
		c := Comparison{Candidates: engine.Result{Complete: true, Request: engine.Request{History: history}, Lines: []engine.Line{line(50)}}, Played: line(-50)}
		if loss := c.loss(); loss == nil || *loss != 100 {
			t.Fatal(loss)
		}
		c.Played.Stable = false
		if c.loss() != nil {
			t.Fatal("unstable")
		}
		c.Played = line(-50)
		c.Played.Bound = "upper"
		if c.loss() != nil {
			t.Fatal("bound")
		}
		c.Played.Score = engine.Score{Mate: new(1), Bound: "exact"}
		if c.loss() != nil {
			t.Fatal("mate")
		}
	}
}
