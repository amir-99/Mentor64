//go:build integration

package integration

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"chess-instructor/content"
	"chess-instructor/internal/account"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The private test filesystem never alters the embedded draft catalog.
func fixtureCatalog(t *testing.T) knowledge.Catalog {
	data, err := content.Files.ReadFile("catalog.json")
	check(t, err)
	var list []knowledge.Concept
	check(t, json.Unmarshal(data, &list))
	files := fstest.MapFS{}
	for i, c := range list {
		list[i].State = "published"
		list[i].Reviewer = "unit fixture"
		b, err := content.Files.ReadFile(c.ID + ".md")
		check(t, err)
		files[c.ID+".md"] = &fstest.MapFile{Data: b}
	}
	data, err = json.Marshal(list)
	check(t, err)
	files["catalog.json"] = &fstest.MapFile{Data: data}
	catalog, err := knowledge.Load(files)
	check(t, err)
	return catalog
}
func academyChecks(t *testing.T, p *pgxpool.Pool, owner int64, source string) {
	ctx := t.Context()
	s := student.Service{Pool: p, Catalog: fixtureCatalog(t)}
	profile, err := s.Profile(ctx, owner)
	check(t, err)
	if len(profile.Skills) != 1 || profile.Skills[0].Sources[0] != source || profile.Skills[0].Score != 0 || profile.Diagnostic == nil {
		t.Fatal(profile)
	}
	cookie, err := (account.Service{Pool: p}).Authenticate(ctx, false, account.Credentials{Username: "alice", Password: "practice-password"}, "")
	check(t, err)
	h := transport.New(p)
	call := func(method, path, body, token string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/profile/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", "chess_session="+token)
		r.Header.Set("X-CSRF-Token", account.CSRF(token))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	call("GET", "skills", "", "", 401)
	if !strings.Contains(call("GET", "skills", "", cookie, 200), source) {
		t.Fatal("missing source")
	}
	call("POST", "diagnostic", "{}", cookie, 400)
	call("POST", "diagnostic", strings.Repeat("x", 8193), cookie, 413)
	a := student.Answer{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: 1}, Move: "a1a1"}
	if _, err := s.Diagnose(ctx, owner, a); !errors.Is(err, chess.ErrIllegal) {
		t.Fatal(err)
	}
	a.Move = "g6g7"
	for range 2 {
		r, err := s.Diagnose(ctx, owner, a)
		check(t, err)
		if !r.Success {
			t.Fatal(r)
		}
	}
	a.CommandID = rand.Text()
	if _, err := s.Diagnose(ctx, owner, a); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	profile, err = s.Profile(ctx, owner)
	check(t, err)
	if profile.Diagnostic != nil || len(profile.Skills) != 2 || profile.Skills[1].Mastery {
		t.Fatal(profile)
	}
	_, err = p.Exec(ctx, "UPDATE users SET independent=true WHERE id=$1", owner)
	check(t, err)
	call("GET", "skills", "", cookie, 403)
	if _, err = s.Diagnose(ctx, owner, a); !errors.Is(err, account.ErrForbidden) {
		t.Fatal(err)
	}
	_, err = p.Exec(ctx, "UPDATE users SET independent=false WHERE id=$1", owner)
	check(t, err)
}
