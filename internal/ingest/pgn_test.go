package ingest

import (
	"context"
	"encoding/csv"
	"os"
	"strings"
	"testing"
)

func TestManifest(t *testing.T) {
	data, err := os.ReadFile("../../integration/testdata/games.pgn")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open("../../integration/testdata/manifest.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	want, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := parse(t.Context(), string(data), "Learner")
	if err != nil || len(rows) != 36 || len(want) != 37 {
		t.Fatal(len(rows), err)
	}
	seen := map[[32]byte]bool{}
	for i, r := range rows {
		if r.status == "accepted" {
			if seen[r.digest] {
				r.status = "duplicate"
			}
			seen[r.digest] = true
			if string(r.color) != want[i+1][1] || len(r.positions) != len(r.game.History)+1 {
				t.Fatal(i)
			}
		}
		if r.status != want[i+1][3] || r.headers["result"] != want[i+1][2] {
			t.Fatal(i, r.status)
		}
	}
	if len(seen) != 30 || len(rows[0].clocks) != 0 || rows[2].clocks[1] != "0:04:59" || rows[2].game.History[1].UCI != "c7c5" {
		t.Fatal("normalization")
	}
}

func TestRejected(t *testing.T) {
	for _, s := range []string{"", "\xff", "\x00", strings.Repeat("x", 1<<20+1), strings.Repeat("[Event \"x\"]\n", 51)} {
		if _, err := parse(t.Context(), s, "A"); err == nil {
			t.Fatal(len(s))
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := parse(ctx, "bad", "A"); err == nil {
		t.Fatal("cancel")
	}
	const headers = "[White \"A\"]\n[Black \"B\"]\n[Result \"1-0\"]\n"
	for _, s := range []string{"1.e4 *", "1.e4 0-1", "1.e4 (d4 1-0", "1.e4 ) 1-0", "1.e4 { 1-0", "1.e4 1-0 extra", "1-0", "$5 1-0", "2.e4 1-0", "1.e4", "[Result \"1-0\"]\n1.e4 1-0", "[bad]\n1.e4 1-0", "1.f3 e5 2.g4 Qh4# 1-0"} {
		rows, err := parse(t.Context(), headers+s, "A")
		if err != nil || rows[0].status == "accepted" {
			t.Fatal(s)
		}
	}
	for status, s := range map[string]string{
		"variant":     "[SetUp \"1\"]\n",
		"unfinished":  "[Termination \"unterminated\"]\n",
		"accepted":    "[Site \"https://www.Chess.com/\"]\n",
		"standardFEN": "[FEN \"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1\"]\n[SetUp \"1\"]\n",
	} {
		rows, err := parse(t.Context(), headers+s+"1.e4! $5 (1.d4 (1.c4)) 1...e5 ; note\n1-0", "A")
		want := status
		if status == "standardFEN" {
			want = "accepted"
		}
		if err != nil || rows[0].status != want {
			t.Fatal(status, err)
		}
	}
	rows, _ := parse(t.Context(), headers+"1.e4 1-0", "C")
	if rows[0].status != "unknown_player" {
		t.Fatal(rows)
	}
}
