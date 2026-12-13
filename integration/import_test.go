//go:build integration

package integration

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"chess-instructor/internal/ingest"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func imports(t *testing.T, p *pgxpool.Pool, call func(string, string, string, int) string) string {
	t.Helper()
	ctx := t.Context()
	data, err := os.ReadFile("testdata/games.pgn")
	check(t, err)
	c := ingest.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, PGN: string(data), Learner: "Learner"}
	send := func(status int) string {
		t.Helper()
		body, err := json.Marshal(c)
		check(t, err)
		return call("POST", "imports", string(body), status)
	}
	counts := func(want int) {
		t.Helper()
		var games, jobs int
		check(t, p.QueryRow(ctx, "SELECT (SELECT count(*) FROM imported_games), (SELECT count(*) FROM river_job WHERE kind='analyze' AND queue='analysis' AND priority=3)").Scan(&games, &jobs))
		if games != want || jobs != want {
			t.Fatalf("games %d jobs %d", games, jobs)
		}
	}
	send(403)
	counts(0)
	c.Rights = true
	c.Revision = 1
	send(400)
	c.Revision = 0
	_, err = p.Exec(ctx, "ALTER TABLE river_job ADD CONSTRAINT force_import_failure CHECK(kind<>'analyze') NOT VALID")
	check(t, err)
	send(500)
	counts(0)
	_, err = p.Exec(ctx, "ALTER TABLE river_job DROP CONSTRAINT force_import_failure")
	check(t, err)
	first := send(200)
	if send(200) != first {
		t.Fatal("receipt")
	}
	c.PGN = strings.Replace(c.PGN, "Training fixture", "Renamed", 1)
	send(409)
	counts(30)
	var rows []ingest.Result
	check(t, json.Unmarshal([]byte(first), &rows))
	if len(rows) != 36 || rows[30].Game != rows[0].Game || rows[30].Status != "duplicate" {
		t.Fatal(rows)
	}
	for i, row := range rows[:30] {
		var board practice.Board
		check(t, json.Unmarshal([]byte(call("GET", "games/"+row.Game, "", 200)), &board))
		if row.Status != "accepted" || board.Result == "*" || len(board.Legal) > 0 || int(board.Revision) != len(board.History) {
			t.Fatal(i, board)
		}
	}
	id := rows[0].Game
	call("POST", "games/"+id+"/moves", `{"commandId":"edit_import_00001","revision":4,"action":"resign"}`, 409)
	c.CommandID = rand.Text()
	check(t, json.Unmarshal([]byte(send(200)), &rows))
	for _, row := range rows[:33] {
		if row.Status != "duplicate" {
			t.Fatal(row)
		}
	}
	counts(30)
	// Fail one short draw and ensure a replay queues only one replacement.
	retryID := rows[2].Game
	_, err = p.Exec(ctx, "UPDATE analysis_runs SET state='failed',sequence=2 WHERE game_id=$1", retryID)
	check(t, err)
	path := "games/" + retryID + "/retry"
	call("POST", path, `{"commandId":"retry_stale_00001","revision":1}`, 409)
	for range 2 {
		call("POST", path, `{"commandId":"retry_analysis_00001","revision":2}`, 200)
	}
	call("POST", path, `{"commandId":"retry_analysis_00002","revision":2}`, 409)
	var jobs int
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind='analyze' AND priority=1").Scan(&jobs))
	if jobs != 1 {
		t.Fatal(jobs)
	}
	var original string
	check(t, p.QueryRow(ctx, "SELECT original FROM imported_games WHERE game_id=$1 AND rights AND metadata->'clocks'='{}'::jsonb", id).Scan(&original))
	if !strings.HasPrefix(string(data), original) {
		t.Fatal("original")
	}
	return id
}
