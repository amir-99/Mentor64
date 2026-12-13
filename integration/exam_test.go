//go:build integration

package integration

import (
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"chess-instructor/internal/account"
	"chess-instructor/internal/arena"
	"chess-instructor/internal/match"
	"chess-instructor/internal/store"
	"chess-instructor/internal/study"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
)

func exam(t *testing.T, p *pgxpool.Pool, owner int64, game string) {
	ctx := t.Context()
	auth := account.Service{Pool: p}
	cookie, err := auth.Authenticate(ctx, false, account.Credentials{Username: "alice", Password: "practice-password"}, "")
	check(t, err)
	other, err := auth.Authenticate(ctx, false, account.Credentials{Username: "alice", Password: "practice-password"}, "")
	check(t, err)
	h := transport.New(p)
	call := func(token, method, path string, body any, code int) string {
		t.Helper()
		data, _ := json.Marshal(body)
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(string(data)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", "chess_session="+token)
		r.Header.Set("X-CSRF-Token", account.CSRF(token))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s wanted %d got %d", path, code, w.Code)
		}
		return w.Body.String()
	}
	settings := arena.Start{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Config: match.Config{Color: "w", Seconds: 180, Mode: "exam", Difficulty: "easy"}, Confirm: true}
	id := settings.CommandID
	call(cookie, "GET", "openings", nil, 200)
	call(cookie, "GET", "today?minutes=0", nil, 400)
	call(cookie, "GET", "today?minutes=5", nil, 200)
	call(cookie, "GET", "examples/king-safety", nil, 200)
	call(cookie, "POST", "examples/king-safety", study.Attempt{Revision: 1, Move: "e2e4"}, 200)
	call(cookie, "GET", "examples/queen-mate", nil, 404)
	call(cookie, "GET", "examples/italian", nil, 404)
	call(cookie, "POST", "matches", settings, 200)
	for _, token := range []string{cookie, other} {
		if !strings.Contains(call(token, "GET", "session", nil, 200), id) {
			t.Fatal("missing exam")
		}
		for _, path := range []string{"openings", "today?minutes=5", "examples/king-safety", "account/export", "matches", "library", "games", "games/" + game, "games/" + game + "/analysis", "jobs/" + game + "/events", "instructor/sessions/" + game, "instructor/sessions/" + game + "/events", "instructor/sessions/" + game + "/memory", "profile/skills", "courses/current", "lessons/current", "reviews", "exercises/king-safety", "simulations/" + game, "simulations/" + game + "/analysis", "matches/other", "matches/other/ws"} {
			call(token, "GET", path, nil, 403)
		}
		for _, path := range []string{"examples/king-safety", "account/erase", "games/" + game + "/retry", "games", "imports", "imports/online", "matches", "simulations", "instructor/sessions/" + game + "/messages", "profile/diagnostic", "courses/generate", "lessons/advance", "exercises"} {
			call(token, "POST", path, struct{}{}, 403)
		}
		state := call(token, "GET", "matches/"+id, nil, 200)
		for _, key := range []string{"solution", "evidence", "candidate", "evaluation", "reply", "hint", "score", "analysis"} {
			if strings.Contains(state, "\""+key+"\"") {
				t.Fatal(key)
			}
		}
	}
	s := arena.Service{Pool: p}
	result, err := s.Play(ctx, owner, id, arena.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Action: "resign"})
	check(t, err)
	if result.Active() {
		t.Fatal(result)
	}
	call(other, "GET", "games/"+game+"/analysis", nil, 200)
}
