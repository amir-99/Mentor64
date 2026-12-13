//go:build integration

package integration

import (
	"chess-instructor/internal/platform"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"chess-instructor/db"
	"chess-instructor/internal/account"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/jobs"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func TestFoundation(t *testing.T) {
	ctx := t.Context()
	c, err := postgres.Run(ctx, "postgres:17-alpine@sha256:69bacad2d537e24ac7f3e54cf875c3f0c2e8a985a40db3f63d27ab777748cd67", postgres.WithPassword(rand.Text()), postgres.BasicWaitStrategies())
	check(t, err)
	defer c.Terminate(context.Background())
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	check(t, err)
	u, err := url.Parse(dsn)
	check(t, err)
	pw, _ := u.User.Password()
	secret := t.TempDir() + "/password"
	check(t, os.WriteFile(secret, []byte(pw+"\n"), 0600))
	t.Setenv("DB_PASSWORD_FILE", secret)
	t.Setenv("PGHOST", u.Hostname())
	t.Setenv("PGPORT", u.Port())
	t.Setenv("PGUSER", u.User.Username())
	t.Setenv("PGDATABASE", strings.TrimPrefix(u.Path, "/"))
	platform.Run(func(ctx context.Context, pool *pgxpool.Pool) error {
		for i := range 2 {
			n, err := db.Migrate(ctx, pool)
			check(t, err)
			if (i == 0) != (n > 0) {
				t.Fatal(n)
			}
		}
		t.Run("upgrade", func(t *testing.T) { upgrade(t, pool) })
		t.Run("requests", func(t *testing.T) { requests(t, pool) })
		t.Run("concurrency", func(t *testing.T) { conflicts(t, pool) })
		t.Run("rollback", func(t *testing.T) {
			a := account.Service{Pool: pool}
			_, err := pool.Exec(ctx, "ALTER TABLE consent ADD CONSTRAINT force_failure CHECK (false) NOT VALID")
			check(t, err)
			if _, err = a.Authenticate(ctx, true, account.Credentials{Username: "rollback", Password: rand.Text()}, ""); err == nil {
				t.Fatal("expected failure")
			}
			_, err = pool.Exec(ctx, "ALTER TABLE consent DROP CONSTRAINT force_failure")
			check(t, err)
			var count int
			check(t, pool.QueryRow(ctx, "SELECT count(*) FROM users WHERE username='rollback'").Scan(&count))
			if count != 0 {
				t.Fatal("failed registration left an account")
			}
			cancelled, cancel := context.WithCancel(ctx)
			cancel()
			if _, err = a.Authenticate(cancelled, false, account.Credentials{Username: "alice", Password: rand.Text()}, ""); err == nil {
				t.Fatal("cancelled login")
			}
		})
		t.Run("worker", func(t *testing.T) { worker(t, pool, dsn) })
		t.Run("analysis", func(t *testing.T) { analysisRecovery(t, pool) })
		t.Run("privacy", func(t *testing.T) { privacy(t, pool) })
		t.Run("online", func(t *testing.T) { onlineImports(t, pool) })
		return nil
	})
}

func requests(t *testing.T, p *pgxpool.Pool) {
	h := transport.New(p)
	var cookie, csrf string
	call := func(method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-CSRF-Token", csrf)
		r.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Request-ID") == "" {
			t.Fatalf("%s got %d %s", path, w.Code, w.Body.String())
		}
		if cs := w.Result().Cookies(); len(cs) > 0 {
			if !cs[0].HttpOnly || cs[0].SameSite != http.SameSiteStrictMode {
				t.Fatal("unsafe cookie")
			}
			cookie = cs[0].Name + "=" + cs[0].Value
		}
		return w.Body.String()
	}
	session := func() account.Session {
		var s account.Session
		check(t, json.Unmarshal([]byte(call("GET", "session", "", 200)), &s))
		csrf = s.CSRF
		return s
	}
	alice := `{"username":"alice","password":"practice-password"}`
	bob := `{"username":"bobby","password":"practice-password"}`
	call("GET", "unknown", "", 404)
	call("GET", "register", "", 405)
	call("GET", "session", "", 401)
	call("POST", "login", bob, 401)
	call("POST", "register", "{}", 400)
	call("POST", "register", alice, 200)
	call("POST", "register", alice, 409)
	call("POST", "games", "{}", 403)
	call("GET", "admin/status", "", 403)
	if session().AISharing {
		t.Fatal("consent default")
	}
	call("PUT", "settings", `{"owner":2}`, 400)
	settings := `{"commandId":"alice_settings_01","revision":0,"goal":"Review","minutes":30,"language":"English","timezone":"Asia/Tehran","experience":"advanced","aiSharing":true}`
	call("PUT", "settings", settings, 200)
	call("PUT", "settings", settings, 200)
	call("PUT", "settings", strings.Replace(settings, "01", "02", 1), 409)
	call("PUT", "settings", strings.Replace(settings, "advanced", "oops", 1), 400)
	call("PUT", "settings", strings.Replace(settings, "Asia/Tehran", "bad", 1), 400)
	if s := session(); !s.AISharing || s.Goal != "Review" || s.Revision != 1 {
		t.Fatal("settings")
	}
	call("POST", "games", `{"commandId":"`+strings.Repeat("x", 9000)+`"}`, 413)
	call("POST", "games", `{}`, 400)
	create := `{"commandId":"create_new_game_1","revision":0}`
	var b practice.Board
	call("POST", "games", `{"commandId":"create_new_game_1"}`, 400)
	call("POST", "games", `{"commandId":"create_new_game_1","revision":null}`, 400)
	first := call("POST", "games", create, 200)
	if call("POST", "games", create, 200) != first {
		t.Fatal("duplicate game")
	}
	check(t, json.Unmarshal([]byte(first), &b))
	call("GET", "games", "", 200)
	call("POST", "games", strings.Replace(create, "0", "1", 1), 400)
	path := "games/" + b.ID
	cmd := func(i int, uci string) string {
		return fmt.Sprintf(`{"commandId":"submit_practice_%d","revision":%d,"action":"move","uci":"%s"}`, i, i, uci)
	}
	call("POST", path+"/moves", cmd(0, "e2e5"), 422)
	var accepted string
	for i, m := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		got := call("POST", path+"/moves", cmd(i, m), 200)
		if i == 0 {
			accepted = got
			call("POST", path+"/moves", cmd(i, "g2g4"), 409)
			call("POST", path+"/moves", strings.Replace(cmd(i, m), "submit", "second", 1), 409)
		}
	}
	if call("POST", path+"/moves", cmd(0, "f2f3"), 200) != accepted {
		t.Fatal("receipt mismatch")
	}
	call("POST", path+"/moves", cmd(4, "e1f2"), 409)
	importID := imports(t, p, call)
	call("GET", "games/"+importID+"/analysis", "", 200)
	if !strings.Contains(call("GET", "library", "", 200), importID) {
		t.Fatal("missing import")
	}
	owner := cookie
	call("POST", "logout", "", 200)
	cookie = owner
	call("GET", "session", "", 401)
	call("POST", "register", bob, 200)
	if s := session(); s.Goal != "" || s.AISharing {
		t.Fatal("foreign settings")
	}
	call("GET", "games/"+importID, "", 404)
	call("GET", "games/"+importID+"/analysis", "", 404)
	call("POST", "games/"+importID+"/retry", `{"commandId":"retry_other_00001","revision":1}`, 409)
	call("GET", "jobs/"+importID+"/events", "", 404)
	if strings.TrimSpace(call("GET", "library", "", 200)) != "[]" {
		t.Fatal("foreign imports")
	}
	call("PUT", "settings", strings.Replace(settings, "Review", "Other", 1), 200)
	call("GET", path, "", 404)
	call("POST", path+"/moves", cmd(4, "e1f2"), 404)
	if strings.TrimSpace(call("GET", "games", "", 200)) != "[]" {
		t.Fatal("foreign games")
	}
	if session().Goal != "Other" {
		t.Fatal("second profile not persisted")
	}
	_, err := p.Exec(t.Context(), "UPDATE users SET role='admin' WHERE username='bobby'")
	check(t, err)
	call("GET", "admin/status", "", 200)
	var audits int
	check(t, p.QueryRow(t.Context(), "SELECT count(*) FROM audit_events WHERE action='admin_check'").Scan(&audits))
	if audits != 1 {
		t.Fatal("admin audit", audits)
	}
	_, err = p.Exec(t.Context(), "UPDATE sessions SET expires_at=now()")
	check(t, err)
	call("GET", path, "", 401)
	call("POST", "login", alice, 200)
	if session().Goal != "Review" {
		t.Fatal("settings overwritten")
	}
	check(t, json.Unmarshal([]byte(call("GET", path, "", 200)), &b))
	if b.Result != "0-1" || b.Revision != 4 || len(b.History) != 4 || len(b.Legal) != 0 {
		t.Fatal(b)
	}
}

func conflicts(t *testing.T, p *pgxpool.Pool) {
	ctx := t.Context()
	var owner int64
	check(t, p.QueryRow(ctx, "SELECT id FROM users WHERE username='alice'").Scan(&owner))
	service := practice.Service{Pool: p}
	for range 100 {
		b, err := service.Create(ctx, owner, store.CommandMeta{CommandID: rand.Text()})
		check(t, err)
		results := make(chan error, 2)
		for _, m := range []chess.Move{"e2e4", "d2d4"} {
			go func() {
				_, err := service.Submit(ctx, owner, b.ID, practice.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Action: "move", UCI: m})
				results <- err
			}()
		}
		a, z := <-results, <-results
		if (a == nil) == (z == nil) || !errors.Is(errors.Join(a, z), store.ErrConflict) {
			t.Fatal(a, z)
		}
		got, err := service.Get(ctx, owner, b.ID)
		check(t, err)
		if got.Revision != 1 || len(got.History) != 1 {
			t.Fatal(got)
		}
	}
}

func TestWorkerChild(t *testing.T) {
	url := os.Getenv("PROBE_DATABASE")
	if url == "" {
		return
	}
	ctx := t.Context()
	p, err := pgxpool.New(ctx, url)
	check(t, err)
	c, err := jobs.Client(p, nil)
	check(t, err)
	check(t, c.Start(ctx))
	<-ctx.Done()
}
func worker(t *testing.T, p *pgxpool.Pool, url string) {
	ctx := t.Context()
	c, err := jobs.Client(p, nil)
	check(t, err)
	var owner int64
	check(t, p.QueryRow(ctx, "SELECT id FROM users WHERE username='alice'").Scan(&owner))
	waitFor := func(query string, want int) {
		t.Helper()
		for range 200 {
			var n int
			check(t, p.QueryRow(ctx, query).Scan(&n))
			if n == want {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal(query)
	}
	for _, commit := range []bool{false, true} {
		tx, err := p.Begin(ctx)
		check(t, err)
		check(t, jobs.Enqueue(ctx, c, tx, owner))
		if !commit {
			check(t, tx.Rollback(ctx))
			waitFor("SELECT count(*) FROM river_job WHERE kind='probe'", 0)
		} else {
			check(t, tx.Commit(ctx))
		}
	}
	// Hold the acknowledgement open until the handler's independent effect is visible.
	_, err = p.Exec(ctx, `CREATE FUNCTION hold_ack() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN IF NEW.state='completed' THEN PERFORM pg_sleep(30); END IF; RETURN NEW; END $$;
 CREATE TRIGGER hold_ack BEFORE UPDATE ON river_job FOR EACH ROW EXECUTE FUNCTION hold_ack()`)
	check(t, err)
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWorkerChild$")
	child.Env = append(os.Environ(), "PROBE_DATABASE="+url)
	check(t, child.Start())
	waitFor("SELECT count(*) FROM audit_events WHERE job_id IS NOT NULL", 1)
	check(t, child.Process.Kill())
	_ = child.Wait()
	// Skip the production rescue delay while retaining the original job ID and attempt count.
	_, err = p.Exec(ctx, `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() AND state='active' AND query LIKE '%river_job%'`)
	check(t, err)
	_, err = p.Exec(ctx, `DROP TRIGGER hold_ack ON river_job; UPDATE river_job SET state='available', scheduled_at=now() WHERE state='running'`)
	check(t, err)
	check(t, c.Start(ctx))
	defer c.Stop(context.Background())
	waitFor("SELECT count(*) FROM river_job WHERE state='completed' AND attempt=2", 1)
	waitFor("SELECT count(*) FROM audit_events WHERE job_id IS NOT NULL", 1)
}
