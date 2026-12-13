package assessment

import (
	"chess-instructor/internal/chess"
	"testing"
)

func TestGrade(t *testing.T) {
	g, _ := chess.New(chess.Start)
	for _, m := range []chess.Move{"f2f3", "e7e5"} {
		_ = g.Apply("move", m)
	}
	fen := g.Snapshot().FEN
	for _, tc := range []struct {
		played, candidate chess.Move
		want              string
		bad               bool
	}{
		{"g2g4", "e2e4", "king-safety", false}, {"g2g4", "g2g4", "", false}, {"e2e4", "g2g3", "", false}, {"a1a1", "e2e4", "", true}, {"g2g4", "a1a1", "", true},
	} {
		r, err := Grade(fen, tc.played, tc.candidate, false, false)
		if (err != nil) != tc.bad || tc.want != r.Concept {
			t.Fatal(tc, r, err)
		}
	}
	_ = g.Apply("move", "g2g4")
	for _, row := range []struct {
		guided, eligible bool
		mode             string
	}{{true, true, "assisted"}, {false, false, "practice"}, {false, true, "independent"}} {
		r, err := Grade(g.Snapshot().FEN, "d8h4", "d8h4", row.guided, row.eligible)
		if err != nil || r.Mode != row.mode || !r.Success || r.Concept != "mating-patterns" {
			t.Fatal(r, err)
		}
	}
}
