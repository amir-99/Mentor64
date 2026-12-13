//go:build integration

package integration

import (
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"chess-instructor/internal/account"
	"chess-instructor/internal/ingest"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
	"chess-instructor/internal/transport"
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

type onlineFixture struct {
	calls int
}

func (f *onlineFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls++
	const pgn = `[Event "Test"]
[Site "https://lichess.org/abc123XY"]
[White "Learner"]
[Black "Opponent"]
[Result "0-1"]

1. f3 e5 2. g4 Qh4# 0-1`
	body := pgn
	if r.URL.Host == "api.chess.com" {
		record := map[string]any{"url": "https://www.chess.com/game/live/123", "end_time": 123, "rules": "chess", "pgn": strings.NewReplacer("lichess.org", "chess.com", "f3 e5 2. g4 Qh4#", "d4 d5").Replace(pgn)}
		data, err := json.Marshal(map[string]any{"games": []any{record, record}})
		if err != nil {
			return nil, err
		}
		body = string(data)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func onlineImports(t *testing.T, p *pgxpool.Pool) {
	a := account.Service{Pool: p}
	ctx := t.Context()
	token, err := a.Authenticate(ctx, true, account.Credentials{Username: "online", Password: rand.Text()}, "")
	check(t, err)
	actor, err := a.Actor(ctx, token)
	check(t, err)
	fixture := &onlineFixture{}
	// The legacy approval-file argument must not affect availability.
	handler := transport.NewWithSources(p, ingest.NewSources(true, t.TempDir()+"/missing-approval", fixture))
	send := func(body string, status int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "/api/v1/imports/online", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if status != 401 {
			r.Header.Set("Cookie", "chess_session="+token)
		}
		r.Header.Set("X-CSRF-Token", account.CSRF(token))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const req = `{"commandId":"import_online_0001","revision":0,"learner":"Learner","source":"lichess","rights":true,"limit":5}`
	send(req, 401)
	send(strings.Replace(req, "true", "false", 1), 403)
	const archive = `{"commandId":"import_archive_01","revision":0,"learner":"Learner","source":"chesscom","rights":true,"month":"2026-03","page":1}`
	send(strings.Replace(req, "Learner", "../escape", 1), 400)
	send(strings.Replace(req, "limit", "pgn", 1), 400)
	if fixture.calls != 0 {
		t.Fatal("request after denial")
	}
	receipt := send(req, 200)
	if !strings.Contains(receipt, "accepted") || send(req, 200) != receipt {
		t.Fatal(receipt)
	}
	send(strings.Replace(req, "Learner", "Other", 1), 409)
	if fixture.calls != 1 {
		t.Fatal("refetched command")
	}
	var count int
	check(t, p.QueryRow(ctx, `SELECT count(*) FROM imported_games WHERE owner=$1 AND metadata->>'provider'='lichess' AND metadata->>'externalId'='https://lichess.org/abc123XY'`, actor.ID).Scan(&count))
	if count != 1 {
		t.Fatal("missing source")
	}
	rows, err := ingest.Import(ctx, p, actor.ID, ingest.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Rights: true, Learner: "Learner", PGN: "[White \"Learner\"]\n[Black \"Other\"]\n[Result \"0-1\"]\n1.f3 e5 2.g4 Qh4# 0-1"})
	check(t, err)
	if len(rows) != 1 || rows[0].Status != "duplicate" || !strings.Contains(receipt, rows[0].Game) {
		t.Fatal(rows)
	}

	// A disabled online-import switch denies the request before any I/O.
	disabled := strings.Replace(archive, "import_archive_01", "import_archive_02", 1)
	handler = transport.NewWithSources(p, ingest.NewSources(false, "", fixture))
	send(disabled, 403)
	if fixture.calls != 1 {
		t.Fatal("request while online imports are disabled")
	}

	// Chess.com shares the online-import switch. A fresh process can resume
	// the same page, replay its receipt and recognize overlapping source IDs.
	handler = transport.NewWithSources(p, ingest.NewSources(true, t.TempDir()+"/missing-approval", fixture))
	check(t, json.Unmarshal([]byte(send(archive, 200)), &rows))
	if len(rows) != 2 || rows[0].Status != "accepted" || rows[1].Status != "duplicate" || rows[0].Game != rows[1].Game {
		t.Fatal(rows)
	}
	if fixture.calls != 2 {
		t.Fatal("missing Chess.com request")
	}
	handler = transport.NewWithSources(p, ingest.NewSources(true, "", fixture))
	send(archive, 200)
	if fixture.calls != 2 {
		t.Fatal("refetched after restart")
	}
}
