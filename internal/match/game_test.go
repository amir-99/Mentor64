package match

import (
	"chess-instructor/internal/chess"
	"testing"
	"time"
)

func TestClock(t *testing.T) {
	start := time.Unix(100, 0)
	c := Config{Mode: "guided", Color: "w", Seconds: 60, Difficulty: "easy"}
	g, _ := chess.New(chess.Start)
	s, err := New("test", c, g, start)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = New("bad", Config{}, g, start); err == nil {
		t.Fatal("invalid")
	}
	if _, err = s.Advance(chess.Start, "move", "e2e5", start); err == nil {
		t.Fatal("illegal")
	}
	for _, d := range []time.Duration{-time.Second, 25 * time.Hour} {
		recovered, err := s.Advance(chess.Start, "move", "e2e4", start.Add(d))
		if err != nil || !recovered.Suspended || recovered.Active() {
			t.Fatal(recovered, err)
		}
	}
	for _, ms := range []int64{59999, 60000, 60001} {
		v, err := s.Advance(chess.Start, "move", "e2e4", start.Add(time.Duration(ms)*time.Millisecond))
		if err != nil || v.Active() != (ms < 60000) || v.Black != 60000 {
			t.Fatal(v, err)
		}
		if !v.Active() {
			if v.Board.Result != "0-1" || len(v.Board.History) != 0 {
				t.Fatal(v)
			}
			if _, err = v.Advance(chess.Start, "resign", "", start); err == nil {
				t.Fatal("post terminal")
			}
		} else {
			v, err = v.Advance(chess.Start, "move", "e7e5", start.Add(60*time.Second))
			if err != nil || v.White != 1 || v.Black != 59999 {
				t.Fatal(v, err)
			}
		}
	}
	bad := s
	bad.Board.FEN = "invalid"
	if _, err = bad.Advance(chess.Start, "move", "e2e4", start); err == nil {
		t.Fatal("mismatch")
	}
	bad.Board.History = []chess.Ply{{UCI: "a1a1"}}
	if _, err = bad.Advance(chess.Start, "move", "e2e4", start); err == nil {
		t.Fatal("bad history")
	}
	if _, err = s.Advance("bad", "resign", "", start); err == nil {
		t.Fatal("bad start")
	}
	for _, m := range []chess.Move{"f2f3", "e7e5", "g2g4", "d8h4"} {
		s, err = s.Advance(chess.Start, "move", m, start)
		if err != nil {
			t.Fatal(err)
		}
	}
	if s.Board.Reason != "Checkmate" {
		t.Fatal(s)
	}
}
