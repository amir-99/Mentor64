package chess

import (
	"slices"
	"testing"
)

func FuzzUCI(f *testing.F) {
	for _, s := range []string{"e2e4", "e2e5", "h7h8n", "e1g1", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		g := newGame(t, Start)
		legal := slices.Contains(g.Snapshot().Legal, Move(s))
		if (g.Apply("move", Move(s)) == nil) != legal {
			t.Fatal(s)
		}
	})
}
func FuzzFEN(f *testing.F) {
	f.Add(Start)
	f.Add("k3r3/8/8/3pP3/8/8/8/4K3 w - d6 0 1")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 128 {
			return
		}
		if g, err := New(s); err == nil {
			fen := g.Snapshot().FEN
			if newGame(t, fen).Snapshot().FEN != fen {
				t.Fatal("unstable FEN")
			}
		}
	})
}
func FuzzPGN(f *testing.F) {
	f.Add("[Result \"0-1\"]\n\n1. f3 e5 2. g4 Qh4# 0-1")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 1024 {
			return
		}
		if g, err := ReadPGN(s); err == nil && len(g.history) > 0 {
			other, err := ReadPGN(g.PGN())
			if err != nil || other.Snapshot().FEN != g.Snapshot().FEN {
				t.Fatal("unstable PGN")
			}
		}
	})
}
