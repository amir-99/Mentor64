package features

import (
	"slices"
	"strings"
	"testing"

	"chess-instructor/internal/chess"
)

func TestGeometry(t *testing.T) {
	// Three positions and their color-reversed reflections per motif.
	cases := []struct{ kind, positive, negative, coords, pieces string }{
		{"check", "4k3/8/8/8/8/8/8/K3R3", "4k3/8/8/8/4p3/8/8/K3R3", "e1 e8", "Rk"},
		{"check", "4k3/8/5N2/8/8/8/8/K7", "4k3/8/4N3/8/8/8/8/K7", "f6 e8", "Nk"},
		{"check", "4k3/3P4/8/8/8/8/8/K7", "4k3/4P3/8/8/8/8/8/K7", "d7 e8", "Pk"},
		{"pin", "4k3/4n3/8/8/8/8/8/K3R3", "4k3/4n3/4p3/8/8/8/8/K3R3", "e1 e7 e8", "Rnk"},
		{"pin", "4k3/3p4/8/1B6/8/8/8/K7", "4k3/3p4/8/2B5/8/8/8/K7", "b5 d7 e8", "Bpk"},
		{"pin", "Q3b2k/8/8/8/8/8/8/K7", "Q3b3/7k/8/8/8/8/8/K7", "a8 e8 h8", "Qbk"},
		{"fork", "4k1r1/8/5N2/8/8/8/8/K7", "4k2r/8/5N2/8/8/8/8/K7", "f6 e8 g8", "Nkr"},
		{"fork", "7k/8/2r1b3/3P4/8/8/8/K7", "7k/8/2r2b2/3P4/8/8/8/K7", "d5 c6 e6", "Prb"},
		{"fork", "7k/8/8/q2R2b1/8/8/8/1K6", "7k/8/8/q1pR2b1/8/8/8/1K6", "d5 a5 g5", "Rqb"},
		{"hanging", "7k/8/8/8/3Q4/8/8/K2r4", "7k/8/8/8/3Q4/2P5/8/K2r4", "d1 d4", "rQ"},
		{"hanging", "7k/8/5n2/3R4/8/8/8/K7", "7k/8/5n2/3R4/8/8/8/K2R4", "f6 d5", "nR"},
		{"hanging", "7k/8/8/2p5/3B4/8/8/K7", "7k/8/8/2p5/3B4/4P3/8/K7", "c5 d4", "pB"},
	}
	for _, c := range cases {
		for _, flip := range []bool{false, true} {
			for _, positive := range []bool{true, false} {
				fen := c.negative
				if positive {
					fen = c.positive
				}
				coords, pieces, turn := c.coords, c.pieces, "b"
				if flip {
					ranks := strings.Split(fen, "/")
					slices.Reverse(ranks)
					fen = swap(strings.Join(ranks, "/"))
					pieces = swap(pieces)
					coords = strings.Map(func(r rune) rune {
						if r >= '1' && r <= '8' {
							return '1' + '8' - r
						}
						return r
					}, coords)
					turn = "w"
				}
				fen += " " + turn + " - - 0 1"
				if _, err := chess.New(fen); err != nil {
					t.Fatal(fen, err)
				}
				found := false
				for _, o := range Detect(fen, "source") {
					if o.Kind != c.kind {
						continue
					}
					if strings.Join(o.Squares, " ") == coords && strings.Join(o.Pieces, "") == pieces && strings.HasPrefix(o.ID, "source/") {
						found = true
					}
					if !positive || ((c.kind == "fork" || c.kind == "hanging") && o.Confidence != "tentative") {
						t.Fatal(fen, o)
					}
				}
				if positive != found {
					t.Fatal(c.kind, fen, Detect(fen, "source"))
				}
			}
		}
	}
}
func swap(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' {
			return r ^ 32
		}
		return r
	}, s)
}

func TestCounterplay(t *testing.T) {
	// The pinned knight attacks the rook but cannot take it.
	for _, o := range Detect("4k3/4n3/8/5R2/8/8/8/K3R3 b - - 0 1", "p") {
		if o.Kind == "hanging" && o.Squares[0] == "e7" {
			t.Fatal(o)
		}
	}
	if len(Detect("invalid", "p")) != 0 || len(Detect(chess.Start, "")) != 0 {
		t.Fatal("missing source")
	}
}
