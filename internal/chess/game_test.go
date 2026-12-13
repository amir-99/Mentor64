package chess

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	rules "github.com/corentings/chess/v2"
)

func newGame(t *testing.T, fen string) *Game {
	t.Helper()
	g, err := New(fen)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
func play(t *testing.T, g *Game, line string) {
	t.Helper()
	for _, m := range strings.Fields(line) {
		if err := g.Apply("move", Move(m)); err != nil {
			t.Fatalf("%s: %v %+v", m, err, g.Snapshot())
		}
	}
}
func leaves(p *rules.Position, depth int) int {
	if depth == 0 {
		return 1
	}
	n := 0
	for _, m := range p.ValidMoves() {
		n += leaves(p.Update(&m), depth-1)
	}
	return n
}
func TestPerft(t *testing.T) {
	for fen, counts := range map[string][]int{
		Start: {20, 400, 8902, 197281},
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1": {14, 191, 2812, 43238},
	} {
		g := newGame(t, fen)
		for i, want := range counts {
			if n := leaves(g.game.Position(), i+1); n != want {
				t.Fatalf("%s depth %d: %d", fen, i+1, n)
			}
		}
	}
}
func TestMoves(t *testing.T) {
	for _, c := range []struct {
		fen     string
		yes, no []Move
	}{
		{"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1", []Move{"e1c1", "e1g1"}, nil},
		{"4kr2/8/8/8/8/8/8/R3K2R w KQ - 0 1", []Move{"e1c1"}, []Move{"e1g1"}},
		{"4k3/8/8/8/8/8/8/R3K2R w - - 0 1", nil, []Move{"e1c1", "e1g1"}},
		{"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", []Move{"e5d6"}, nil},
		{"k3r3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", nil, []Move{"e5d6"}},
		{"4k3/P7/8/8/8/8/8/4K3 w - - 0 1", []Move{"a7a8q", "a7a8b", "a7a8n", "a7a8r"}, []Move{"a7a8", "a7a8k"}},
		{"k3r3/8/8/8/8/8/8/R3K3 w - - 0 1", nil, []Move{"a1a2", "e1e2"}},
	} {
		for _, m := range c.yes {
			g := newGame(t, c.fen)
			if !slices.Contains(g.Snapshot().Legal, m) {
				t.Fatal(m)
			}
			play(t, g, string(m))
		}
		for _, m := range c.no {
			g := newGame(t, c.fen)
			if g.Apply("move", m) == nil {
				t.Fatal(m)
			}
		}
	}
	g := newGame(t, "4k3/8/8/8/8/8/8/1N2KN2 w - - 0 1")
	play(t, g, "b1d2")
	if g.history[0].SAN != "Nbd2" {
		t.Fatal(g.history)
	}
}
func TestMate(t *testing.T) {
	g := newGame(t, Start)
	play(t, g, "f2f3 e7e5 g2g4 d8h4")
	s := g.Snapshot()
	if s.Result != "0-1" || s.Reason != "Checkmate" || s.History[3].SAN != "Qh4#" || len(s.Legal) != 0 || g.Apply("move", "e1f2") == nil || g.Flag() == nil {
		t.Fatal(s)
	}
	other, err := ReadPGN(g.PGN())
	if err != nil || !reflect.DeepEqual(s, other.Snapshot()) {
		t.Fatal(g.PGN(), err)
	}
	g = newGame(t, "7k/8/5KQ1/8/8/8/8/8 w - - 149 76")
	play(t, g, "g6g7")
	if g.reason != "Checkmate" {
		t.Fatal(g.Snapshot())
	}
}
func TestDraws(t *testing.T) {
	g := newGame(t, Start)
	for _, a := range []string{"claim", "flag", "unknown"} {
		if g.Apply(a, "") == nil {
			t.Fatal(a)
		}
	}
	if g.Apply("resign", "e2e4") == nil {
		t.Fatal("unexpected move")
	}
	cycle := "g1f3 g8f6 f3g1 f6g8 "
	play(t, g, strings.Repeat(cycle, 2))
	if newGame(t, g.Snapshot().FEN).canClaim() || g.Apply("claim", "") != nil || g.reason != "Threefold repetition" {
		t.Fatal(g.Snapshot())
	}
	g = newGame(t, Start)
	play(t, g, strings.Repeat(cycle, 4))
	if g.reason != "Fivefold repetition" {
		t.Fatal(g.Snapshot())
	}
	g = newGame(t, "7k/8/8/8/8/8/8/R3K3 w - - 100 51")
	if g.Apply("claim", "") != nil || g.reason != "50-move rule" {
		t.Fatal(g.Snapshot())
	}
	for fen, want := range map[string]string{
		"7k/8/8/8/8/8/8/R3K3 w - - 150 76": "75-move rule",
		"7k/5K2/6Q1/8/8/8/8/8 b - - 0 1":   "Stalemate",
		"7k/8/8/8/8/8/8/4K3 w - - 0 1":     "Insufficient material",
	} {
		if g = newGame(t, fen); g.reason != want {
			t.Fatal(g.Snapshot())
		}
	}
}
func TestEndings(t *testing.T) {
	for fen, want := range map[string]Outcome{Start: "0-1", "7k/8/8/8/8/8/8/R3K3 w - - 0 1": "1/2-1/2", "7k/8/8/8/8/8/8/R3K3 b - - 0 1": "1-0"} {
		g := newGame(t, fen)
		if g.Flag() != nil || g.result != want {
			t.Fatal(g.Snapshot())
		}
	}
	g := newGame(t, Start)
	if g.Apply("resign", "") != nil || g.result != "0-1" {
		t.Fatal(g.Snapshot())
	}
	if _, err := New("bad"); err == nil {
		t.Fatal("invalid FEN")
	}
	if _, err := ReadPGN(""); err == nil {
		t.Fatal("invalid PGN")
	}
}

func TestPracticeNotation(t *testing.T) {
	for _, bad := range []string{"[bad]", "[FEN \"unsupported\"]\n*", "[Result \"0-1\"]\n1. e4 *", "1. e5 *", "1. e4 nonsense", "1. f3 e5 2.g4 Qh4# 1-0"} {
		if _, err := ReadPGN(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	g, err := ReadPGN("[Event \"Practice\"]\n\n1.e4 e5 2. Nf3 1-0")
	if err != nil || len(g.history) != 3 || g.result != "1-0" {
		t.Fatal(err)
	}
	replayed, err := ReadPGN(g.PGN())
	if err != nil || !reflect.DeepEqual(replayed.Snapshot(), g.Snapshot()) {
		t.Fatal(g.PGN(), err)
	}
	g = newGame(t, "4k3/8/8/8/8/8/8/1N2KN2 w - - 0 1")
	if g.PlaySAN("Nd2") == nil || g.PlaySAN("Nfd2") != nil {
		t.Fatal(g.history)
	}
	for _, bad := range []string{"8/8/8/8/8/8/8/8 w - - 0 1", "k7/8/8/8/8/8/8/4K2 w - - 0 1", "k7/8/8/8/8/8/8/4K3 w - - 00 1"} {
		if _, err := New(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
