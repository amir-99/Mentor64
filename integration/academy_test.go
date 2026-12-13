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
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
	"reflect"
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

	t.Run("courses", func(t *testing.T) { courseChecks(t, p, owner) })
}

func courseChecks(t *testing.T, p *pgxpool.Pool, owner int64) {
	ctx := t.Context()
	s := curriculum.Service{Pool: p, Catalog: fixtureCatalog(t)}
	_, err := p.Exec(ctx, "UPDATE consent SET ai_sharing=false WHERE owner=$1", owner)
	check(t, err)
	cmd := curriculum.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Confirm: true}
	first, err := s.Generate(ctx, owner, cmd)
	check(t, err)
	if first.Revision != 1 || first.Minutes > first.Budget || first.Items[0].Reason != "review" || len(first.Items[0].Evidence) == 0 {
		t.Fatal(first)
	}
	next := cmd
	next.CommandID = rand.Text()
	if _, err = s.Generate(ctx, owner, next); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	next.Revision = 1
	next.Confirm = false
	if _, err = s.Generate(ctx, owner, next); !errors.Is(err, store.ErrInvalid) {
		t.Fatal(err)
	}
	next.Confirm = true
	_, err = p.Exec(ctx, "UPDATE learner_settings SET goal='opening',minutes=6 WHERE owner=$1", owner)
	check(t, err)
	plan, err := s.Generate(ctx, owner, next)
	check(t, err)
	if plan.Revision != 2 || plan.Minutes != 5 && plan.Minutes != 6 {
		t.Fatal(plan)
	}
	retry, err := s.Generate(ctx, owner, cmd)
	check(t, err)
	if !reflect.DeepEqual(retry, first) {
		t.Fatal("old course changed")
	}
	q := store.New(p)
	active, err := curriculum.Read(ctx, q, owner, 0)
	check(t, err)
	if !reflect.DeepEqual(active, plan) {
		t.Fatal("wrong version")
	}
	if _, err = curriculum.Read(ctx, q, owner+1, 1); err == nil {
		t.Fatal("foreign plan")
	}
	_, err = p.Exec(ctx, "UPDATE learner_settings SET goal=$2,minutes=$3 WHERE owner=$1", owner, first.Goal, first.Budget)
	check(t, err)
}

func TestCourseBudgets(t *testing.T) {
	catalog := fixtureCatalog(t)
	for _, n := range []int{0, 1, 3} {
		skills := []student.Skill{}
		if n != 0 {
			skills = append(skills, student.Skill{Concept: "king-safety", Sources: []string{"source-1"}, Misses: n, Confidence: "medium"})
		}
		for budget := 1; budget <= 15; budget++ {
			plan := curriculum.Build(catalog, skills, "opening", budget)
			seen := map[string]bool{}
			cost := 0
			for _, item := range plan.Items {
				for _, prereq := range catalog[item.Concept].Prerequisites {
					if !seen[prereq] {
						t.Fatal(plan)
					}
				}
				if seen[item.Concept] || item.Reason == "" {
					t.Fatal(plan)
				}
				seen[item.Concept] = true
				cost += item.Minutes
			}
			if cost > budget || cost != plan.Minutes || budget >= 3 && cost == 0 {
				t.Fatal(plan)
			}
			if budget >= 5 && n == 3 && (plan.Items[0].Concept != "king-safety" || len(plan.Items[0].Evidence) != 1) {
				t.Fatal(plan)
			}
			if budget >= 3 && n == 0 && plan.Items[0].Concept != "open-white" {
				t.Fatal(plan)
			}
		}
	}
}
