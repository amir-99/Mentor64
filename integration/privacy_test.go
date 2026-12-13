//go:build integration

package integration

import (
	"chess-instructor/internal/llm"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"chess-instructor/internal/account"
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/instructor"
	"chess-instructor/internal/store"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type erasingSearch struct {
	engine *engine.Pool
	erase  func()
}

func (s *erasingSearch) Search(ctx context.Context, r engine.Request) (engine.Result, error) {
	if s.erase != nil {
		s.erase()
		s.erase = nil
	}
	return s.engine.Search(ctx, r)
}

func privacy(t *testing.T, p *pgxpool.Pool) {
	ctx := t.Context()
	auth := account.Service{Pool: p}
	login := func(name string) string {
		token, err := auth.Authenticate(ctx, false, account.Credentials{Username: name, Password: "practice-password"}, "")
		check(t, err)
		return token
	}
	token, second, other := login("alice"), login("alice"), login("bobby")
	a, err := auth.Actor(ctx, token)
	check(t, err)
	h := transport.New(p)
	call := func(cookie, path string, body any, status int) string {
		t.Helper()
		method := "GET"
		if body != nil {
			method = "POST"
		}
		b, _ := json.Marshal(body)
		r := httptest.NewRequest(method, "/api/v1/account/"+path, strings.NewReader(string(b)))
		r.Header.Set("Cookie", "chess_session="+cookie)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-CSRF-Token", account.CSRF(cookie))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s wanted %d got %d", path, status, w.Code)
		}
		if status == 200 && path == "export" && !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
			t.Fatal("attachment")
		}
		return w.Body.String()
	}
	call("", "export", nil, 401)
	exec := func(query string, args ...any) { t.Helper(); _, err := p.Exec(ctx, query, args...); check(t, err) }
	exec("UPDATE users SET independent=true WHERE id=$1", a.ID)
	if b, err := auth.Export(ctx, a); err == nil || len(b) != 0 {
		t.Fatal("stale authorization during exam")
	}
	exec("UPDATE users SET independent=false WHERE id=$1", a.ID)
	first := call(other, "export", nil, 200)
	archive := call(token, "export", nil, 200)
	for _, key := range []string{"password_hash", "digest", "salt", "csrf", "recovery_id", "solution", "bobby", "practice-password", "request_id"} {
		if strings.Contains(archive, key) {
			t.Fatal("unexpected export field", key)
		}
	}
	var contents map[string]json.RawMessage
	check(t, json.Unmarshal([]byte(archive), &contents))
	for _, key := range []string{"games", "positions", "game_plies", "imported_games", "analysis_decisions", "teaching_messages", "courses", "lesson_events", "exercise_events", "scheduled_reviews", "learning_events", "match_reports", "variations", "usage"} {
		if len(contents[key]) <= 2 {
			t.Fatal("missing", key)
		}
	}
	session, err := auth.Session(ctx, a, token)
	check(t, err)
	// A revoked consent must invalidate an old generation even if re-enabled.
	_, err = p.Exec(ctx, "UPDATE teaching_messages SET state='pending' WHERE owner=$1", a.ID)
	check(t, err)
	_, err = p.Exec(ctx, "UPDATE consent SET ai_sharing=true WHERE owner=$1", a.ID)
	check(t, err)
	save := account.Update{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: session.Revision}, Preferences: session.Preferences}
	save.AISharing = false
	exec("ALTER TABLE teaching_messages ADD CONSTRAINT force_revocation_failure CHECK (state<>'incomplete') NOT VALID")
	if auth.Save(ctx, a, save) == nil {
		t.Fatal("partial revocation")
	}
	exec("ALTER TABLE teaching_messages DROP CONSTRAINT force_revocation_failure")
	check(t, auth.Save(ctx, a, save))
	var n int
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM teaching_messages WHERE owner=$1 AND state='pending'", a.ID).Scan(&n))
	if n != 0 {
		t.Fatal("pending after revocation")
	}
	c := account.Erasure{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: session.Revision}, Password: "practice-password"}
	call(token, "erase", c, 400)
	c.Confirm = true
	call(token, "erase", c, 409)
	c.Revision++
	c.Password = "wrong-password"
	call(token, "erase", c, 401)
	c.Password = "practice-password"
	c.CommandID = save.CommandID
	call(token, "erase", c, 409)
	c.CommandID = rand.Text()
	exec("ALTER TABLE audit_events ADD CONSTRAINT force_audit_failure CHECK(action<>'account_erased') NOT VALID")
	call(token, "erase", c, 500)
	exec("ALTER TABLE audit_events DROP CONSTRAINT force_audit_failure")
	call(token, "export", nil, 200)
	var game string
	check(t, p.QueryRow(ctx, "SELECT game_id FROM analysis_runs WHERE owner=$1 AND state='queued' LIMIT 1", a.ID).Scan(&game))
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	search := &erasingSearch{pool, func() { call(token, "erase", c, 200) }}
	s := analysis.Service{Pool: p, Engine: search}
	// Delete while a fixture provider and an engine search both have outstanding results.
	exec("UPDATE consent SET ai_sharing=true WHERE owner=$1", a.ID)
	var completed string
	check(t, p.QueryRow(ctx, "SELECT game_id FROM analysis_runs WHERE owner=$1 AND revision=4 AND state='complete'", a.ID).Scan(&completed))
	dir := t.TempDir()
	policy := llm.Approval{Base: "https://api.openai.com/v1", Model: "fixture", DataPolicy: "synthetic only", Input: 1, Output: 1, Learner: 1000000, Deployment: 1000000}
	data, _ := json.Marshal(policy)
	check(t, os.WriteFile(dir+"/policy", data, 0600))
	check(t, os.WriteFile(dir+"/key", []byte("test-marker"), 0600))
	t.Setenv("LLM_APPROVAL_FILE", dir+"/policy")
	t.Setenv("LLM_MODEL", policy.Model)
	t.Setenv("LLM_API_BASE_URL", policy.Base)
	t.Setenv("LLM_API_KEY_FILE", dir+"/key")
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = fixtureTransport(func(*http.Request) (*http.Response, error) {
		if err := s.Run(ctx, a.ID, game); !errors.Is(err, account.ErrForbidden) {
			t.Fatal("late write", err)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"finish_reason":"stop","message":{"content":"Which diagonal is open?"}}],"usage":{"prompt_tokens":50,"completion_tokens":10}}`))}, nil
	})
	answer, err := llm.New(p, "worker").Generate(ctx, llm.Request{ID: rand.Text(), Owner: a.ID, Game: completed, Ply: 3, Objective: "compare"})
	if err == nil || answer != "" || search.erase != nil {
		t.Fatal("late generation", err)
	}
	if !errors.Is(s.Run(ctx, a.ID, game), pgx.ErrNoRows) {
		t.Fatal("replayed after erasure")
	}
	if (instructor.Service{Pool: p}).Process(ctx, instructor.Teach{Owner: a.ID, Game: game}) == nil {
		t.Fatal("message recreated")
	}
	call(token, "erase", c, 401)
	call(second, "export", nil, 401)
	if call(other, "export", nil, 200) != first {
		t.Fatal("other account changed")
	}
	if _, err = auth.Export(ctx, a); err == nil {
		t.Fatal("deleted export")
	}
	_, err = p.Exec(ctx, "INSERT INTO erasures VALUES (gen_random_uuid(),now()-interval '61 days'); INSERT INTO audit_events(action,created_at) VALUES ('old',now()-interval '91 days')")
	check(t, err)
	check(t, store.New(p).ExpireData(ctx))
	for _, query := range []string{
		"SELECT count(*) FROM users WHERE id=$1", "SELECT count(*) FROM games WHERE owner=$1", "SELECT count(*) FROM learning_events WHERE owner=$1",
		"SELECT count(*) FROM river_job WHERE args->>'owner'=$1::bigint::text", "SELECT count(*) FROM audit_events WHERE owner=$1 OR action='old'",
		"SELECT count(*) FROM provider_usage WHERE owner=$1 OR (owner IS NULL AND decision_id<>'')",
		"SELECT count(*) FROM sessions WHERE owner=$1 OR expires_at<now()", "SELECT count(*) FROM scheduled_reviews WHERE owner=$1",
	} {
		check(t, p.QueryRow(ctx, query, a.ID).Scan(&n))
		if n != 0 {
			t.Fatal(query, n)
		}
	}
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM erasures").Scan(&n))
	if n != 1 {
		t.Fatal(n)
	}
}
