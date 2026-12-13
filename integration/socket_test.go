//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/arena"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/match"
	"chess-instructor/internal/store"
	"chess-instructor/internal/transport"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

func sockets(t *testing.T, p *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	h := httptest.NewServer(transport.New(p))
	defer h.Close()
	t.Setenv("WEB_ORIGIN", h.URL)
	a := account.Service{Pool: p}
	cookie, err := a.Authenticate(ctx, true, account.Credentials{Username: "timed", Password: rand.Text()}, "")
	check(t, err)
	actor, err := a.Actor(ctx, cookie)
	check(t, err)
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	s := arena.Service{Pool: p, Search: pool}
	c := arena.Start{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Config: match.Config{Color: "w", Seconds: 180, Mode: "guided", Difficulty: "easy"}, Confirm: true}
	v, err := s.Create(ctx, actor.ID, c)
	check(t, err)
	id := v.Board.ID
	dial := func(origin, csrf, matchID string, code int) *websocket.Conn {
		t.Helper()
		url := "ws" + strings.TrimPrefix(h.URL, "http") + "/api/v1/matches/" + matchID + "/ws"
		conn, res, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Cookie": {"chess_session=" + cookie}, "Origin": {origin}}, Subprotocols: []string{"mentor.v1", "csrf." + csrf}})
		if code != 101 {
			if err == nil || res == nil || res.StatusCode != code {
				t.Fatal(err, res)
			}
			return nil
		}
		check(t, err)
		t.Cleanup(func() { _ = conn.CloseNow() })
		return conn
	}
	csrf := account.CSRF(cookie)
	dial("https://other.invalid", csrf, id, 403)
	dial(h.URL, "bad", id, 403)
	dial(h.URL, csrf, rand.Text(), 404)
	read := func(conn *websocket.Conn, want int32) bool {
		t.Helper()
		var event struct {
			Sequence int32
			State    match.State
			Rejected bool
		}
		check(t, wsjson.Read(ctx, conn, &event))
		if event.Sequence != want+1 || event.State.Board.Revision != want || event.State.Board.ID != id {
			t.Fatal(event)
		}
		return event.Rejected
	}
	conn := dial(h.URL, csrf, id, 101)
	read(conn, 0)
	cmd := arena.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Action: "move", UCI: "e2e4"}
	other := cmd
	other.CommandID = rand.Text()
	other.UCI = "d2d4"
	result := make(chan error, 1)
	go func() { _, err := s.Play(ctx, actor.ID, id, other); result <- err }()
	check(t, wsjson.Write(ctx, conn, cmd))
	read(conn, 1)
	if err := <-result; err == nil {
		cmd = other
	}
	_ = conn.CloseNow()
	conn = dial(h.URL, csrf, id, 101)
	read(conn, 1)
	check(t, wsjson.Write(ctx, conn, cmd))
	if read(conn, 1) {
		t.Fatal("duplicate rejected")
	}
	w := arena.Worker{Service: s}
	check(t, w.Work(ctx, &river.Job[arena.Turn]{Args: arena.Turn{Version: 1, Owner: actor.ID, Match: id, Revision: 1}}))
	read(conn, 2)
	command, _ := json.Marshal(arena.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: 2}, Action: "resign"})
	check(t, conn.Write(ctx, websocket.MessageText, command))
	read(conn, 3)
	final, err := s.Get(ctx, actor.ID, id, -1)
	check(t, err)
	if final.Board.Result != "0-1" || len(final.Board.History) != 2 || final.White > 180000 {
		t.Fatal(final)
	}
	var queued int
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind='match_review' AND priority=1 AND args->>'match'=$1", id).Scan(&queued))
	if queued != 1 {
		t.Fatal(queued)
	}
	check(t, a.Logout(ctx, cookie))
	dial(h.URL, csrf, id, 401)
}
