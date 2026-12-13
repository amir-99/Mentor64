//go:build integration

package integration

import (
	"chess-instructor/internal/revision"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/riverqueue/river"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"chess-instructor/content"
	"chess-instructor/internal/account"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/exercise"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/lesson"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"chess-instructor/internal/study"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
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
	home := study.Service{Pool: p, Catalog: s.Catalog}
	demo, err := home.Example(ctx, owner, "king-safety", nil)
	check(t, err)
	if demo.Feedback != "" || demo.Board.Turn != "w" {
		t.Fatal(demo)
	}
	for move, expected := range map[chess.Move]bool{"g2g3": true, "e2e4": true, "g2g4": false} {
		v, err := home.Example(ctx, owner, "king-safety", &study.Attempt{Revision: 1, Move: move})
		check(t, err)
		if strings.HasPrefix(v.Feedback, "Objective met.") != expected || v.Board.Turn != "b" {
			t.Fatal(v)
		}
	}
	for _, a := range []study.Attempt{{Revision: 2, Move: "g2g3"}, {Revision: 1, Move: "a1a1"}} {
		if _, err := home.Example(ctx, owner, "king-safety", &a); err == nil {
			t.Fatal(a)
		}
	}
	again, err := s.Profile(ctx, owner)
	check(t, err)
	if !reflect.DeepEqual(profile, again) {
		t.Fatal("example changed learner records")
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

	t.Run("courses", func(t *testing.T) { courseChecks(t, p, owner, source) })
	t.Run("exit", func(t *testing.T) { academyExit(t, p) })
}

func courseChecks(t *testing.T, p *pgxpool.Pool, owner int64, source string) {
	ctx := t.Context()
	s := curriculum.Service{Pool: p, Catalog: fixtureCatalog(t)}
	_, err := p.Exec(ctx, "UPDATE consent SET ai_sharing=false WHERE owner=$1", owner)
	check(t, err)
	cmd := curriculum.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Confirm: true}
	cmd.Source = "unauthorized/" + engine.Version + "/3"
	if _, err = s.Generate(ctx, owner, cmd); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	cmd.Source = source
	first, err := s.Generate(ctx, owner, cmd)
	check(t, err)
	if first.Revision != 1 || first.Minutes > first.Budget || first.Items[0].Reason != "review" || !reflect.DeepEqual(first.Items[0].Evidence, []string{source}) {
		t.Fatal(first)
	}
	activities, err := (study.Service{Pool: p, Catalog: s.Catalog}).Today(ctx, owner, 3)
	check(t, err)
	if len(activities) != 2 || activities[0].Kind != "pending" || activities[1].ID != "open-white" {
		t.Fatal(activities)
	}
	t.Run("lesson", func(t *testing.T) { lessonChecks(t, p, owner, first) })
	t.Run("practice", func(t *testing.T) { exerciseChecks(t, p, owner, first) })
	next := cmd
	next.Source = ""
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

func lessonChecks(t *testing.T, p *pgxpool.Pool, owner int64, plan curriculum.Plan) {
	ctx := t.Context()
	s := lesson.Service{Pool: p, Catalog: fixtureCatalog(t)}
	v, err := s.Current(ctx, owner)
	check(t, err)
	submit := func(action string, uci chess.Move, want error) {
		t.Helper()
		c := lesson.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: v.Revision}, Action: action, Move: uci, Course: plan.Revision}
		after, err := s.Submit(ctx, owner, c)
		if !errors.Is(err, want) {
			t.Fatalf("%s %s got %v want %v", v.Step, action, err, want)
		}
		if want == nil {
			replay, err := s.Submit(ctx, owner, c)
			check(t, err)
			if !reflect.DeepEqual(replay, after) {
				t.Fatal("replay")
			}
			v = after
			c.CommandID = rand.Text()
			if _, err = s.Submit(ctx, owner, c); !errors.Is(err, store.ErrConflict) {
				t.Fatal("stale", err)
			}
		}
		saved, err := s.Current(ctx, owner)
		check(t, err)
		if !reflect.DeepEqual(v, saved) {
			t.Fatal("reload")
		}
	}
	for _, item := range plan.Items {
		move := s.Catalog[item.Concept].Examples[0]
		if v.Step != "explain" || v.Board.ID != item.Concept {
			t.Fatal(v)
		}
		submit("move", move, store.ErrInvalid)
		submit("next", "", nil)
		submit("next", "", nil)
		submit("next", "", store.ErrInvalid)
		submit("predict", "a1a1", chess.ErrIllegal)
		submit("hint", "", nil)
		submit("predict", move, nil)
		submit("hint", "", nil)
		submit("hint", "", store.ErrInvalid)
		if item.Concept == "king-safety" {
			submit("move", "g2g4", nil)
			move = "e2e4"
		}
		submit("move", move, nil)
		if v.Step != "compare" || v.Hints != 2 || v.Played != move {
			t.Fatal(v)
		}
		submit("next", "", nil)
	}
	if v.Step != "complete" || v.Board != nil {
		t.Fatal(v)
	}
	submit("next", "", store.ErrConflict)
	var count int
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM lesson_events WHERE owner=$1 AND completed<>''", owner).Scan(&count))
	if count != len(plan.Items) {
		t.Fatal(count)
	}
}

func exerciseChecks(t *testing.T, p *pgxpool.Pool, owner int64, plan curriculum.Plan) {
	ctx := t.Context()
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	s := exercise.Service{Pool: p, Catalog: fixtureCatalog(t), Search: pool}
	c := exercise.Command{Course: plan.Revision, Concept: "king-safety"}
	submit := func(action string, move chess.Move) exercise.Display {
		t.Helper()
		c.Action = action
		c.Move = move
		c.CommandID = rand.Text()
		d, err := s.Submit(ctx, owner, c)
		check(t, err)
		retry, err := s.Submit(ctx, owner, c)
		check(t, err)
		if !reflect.DeepEqual(d, retry) {
			t.Fatal("duplicate")
		}
		c.Revision = d.Revision
		return d
	}
	first := submit("start", "")
	data, _ := json.Marshal(first)
	if len(first.Board.History) != 2 || strings.Contains(string(data), "line") || strings.Contains(string(data), "solution") {
		t.Fatal("answer leak")
	}
	if _, err := s.Read(ctx, owner+1, c.Concept, c.Course, 0); err == nil {
		t.Fatal("foreign exercise")
	}
	key, err := store.New(p).GetKey(ctx, store.GetKeyParams{Owner: owner, Course: c.Course, Concept: c.Concept})
	check(t, err)
	if !strings.Contains(string(key), plan.Items[0].Evidence[0]) {
		t.Fatal("missing source")
	}
	submit("hint", "")
	submit("hint", "")
	c.CommandID = rand.Text()
	if _, err := s.Submit(ctx, owner, c); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	c.Move = "a1a1"
	c.Action = "answer"
	if _, err := s.Submit(ctx, owner, c); !errors.Is(err, chess.ErrIllegal) {
		t.Fatal(err)
	}
	d := submit("answer", "g2g4")
	if d.Success || d.Hints != 2 || d.Elapsed <= 0 {
		t.Fatal(d)
	}
	for _, move := range []chess.Move{"e2e4", "g2g3"} {
		submit("start", "")
		d = submit("answer", move)
		if !d.Success || d.Hints != 0 || len(d.Line) < 1 || d.Line[0] != move {
			t.Fatal(d)
		}
	}
	var count int
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM learning_events WHERE owner=$1 AND control='exercise'", owner).Scan(&count))
	if count != 3 {
		t.Fatal(count)
	}

	checkRecall := func(samples, delayed int) {
		t.Helper()
		skills, err := student.Skills(ctx, store.New(p), owner)
		check(t, err)
		for _, sk := range skills {
			if sk.Control == "exercise" && sk.Concept == c.Concept {
				if sk.Samples != samples || sk.Assisted != 1 || sk.Misses != 1 || sk.Delayed != delayed || sk.DelayedCorrect != delayed {
					t.Fatal(sk)
				}
				return
			}
		}
		t.Fatal("missing cohort")
	}
	checkRecall(3, 0)
	_, err = p.Exec(ctx, "UPDATE exercise_events SET created_at=created_at-interval '25 hours',started_at=started_at-interval '25 hours' WHERE owner=$1 AND course=$2 AND concept=$3 AND revision<=$4", owner, c.Course, c.Concept, d.Revision-2)
	check(t, err)
	checkRecall(3, 1)
	t.Run("review", func(t *testing.T) { reviewChecks(t, p, owner, c, d.Revision) })
	_, err = p.Exec(ctx, "DELETE FROM learning_events WHERE owner=$1 AND source_id=$2", owner, fmt.Sprintf("exercise/%d/%s/%d", c.Course, c.Concept, d.Revision))
	check(t, err)
	checkRecall(2, 0)
}

func reviewChecks(t *testing.T, p *pgxpool.Pool, owner int64, c exercise.Command, attempt int32) {
	ctx := t.Context()
	var count int
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind='study_review' AND state='scheduled'").Scan(&count))
	if count != 3 {
		t.Fatal(count)
	}
	now := time.Now()
	list, err := revision.Queue(ctx, p, owner, now)
	check(t, err)
	if len(list) != 1 || list[0].Ready || list[0].Concept != c.Concept {
		t.Fatal(list)
	}
	due := list[0].At
	_, err = p.Exec(ctx, "UPDATE learner_settings SET timezone='America/New_York' WHERE owner=$1", owner)
	check(t, err)
	restored, err := revision.Queue(ctx, p, owner, due)
	check(t, err)
	if len(restored) != 1 || !restored[0].Ready || !restored[0].At.Equal(due) {
		t.Fatal(restored)
	}
	_, err = p.Exec(ctx, "UPDATE scheduled_reviews SET due_at=now()-interval '1 minute' WHERE owner=$1", owner)
	check(t, err)
	for _, n := range []int32{attempt - 2, attempt, attempt} {
		w := revision.Worker{Pool: p}
		check(t, w.Work(ctx, &river.Job[revision.Reminder]{Args: revision.Reminder{Owner: owner, Course: c.Course, Concept: c.Concept, Attempt: n, Version: 1}}))
	}
	check(t, p.QueryRow(ctx, "SELECT count(*) FROM scheduled_reviews WHERE owner=$1 AND activated_at IS NOT NULL", owner).Scan(&count))
	if count != 1 {
		t.Fatal(count)
	}
}

func academyExit(t *testing.T, p *pgxpool.Pool) {
	ctx := t.Context()
	auth := account.Service{Pool: p}
	catalog := fixtureCatalog(t)
	pool := engine.NewPool(os.Getenv("STOCKFISH_TEST_BINARY"))
	defer pool.Close()
	for _, tc := range []struct {
		name, concept, reason string
		minutes               int
		alternative           chess.Move
	}{
		{"recurring", "king-safety", "review", 5, "e2e4"},
		{"no_games", "open-white", "starter", 3, "d2d4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cookie, err := auth.Authenticate(ctx, true, account.Credentials{Username: tc.name, Password: rand.Text()}, "")
			check(t, err)
			actor, err := auth.Actor(ctx, cookie)
			check(t, err)
			owner := actor.ID
			_, err = p.Exec(ctx, "UPDATE learner_settings SET minutes=$1 WHERE owner=$2", tc.minutes, owner)
			check(t, err)
			if tc.name == "recurring" {
				for _, id := range []string{"fixture-a", "fixture-b", "fixture-c"} {
					_, err = store.New(p).RecordLearning(ctx, store.RecordLearningParams{Owner: owner, Concept: tc.concept, SourceID: id, Mode: "practice", Control: "exercise"})
					check(t, err)
				}
			}
			plan, err := (curriculum.Service{Pool: p, Catalog: catalog}).Generate(ctx, owner, curriculum.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Confirm: true})
			check(t, err)
			if len(plan.Items) != 1 || plan.Items[0].Concept != tc.concept || plan.Items[0].Reason != tc.reason {
				t.Fatal(plan)
			}
			lessonChecks(t, p, owner, plan)
			s := exercise.Service{Pool: p, Catalog: catalog, Search: pool}
			c := exercise.Command{Course: plan.Revision, Concept: tc.concept}
			var d exercise.Display
			for _, action := range []string{"start", "answer"} {
				c.CommandID = rand.Text()
				c.Action = action
				if action == "answer" {
					c.Move = tc.alternative
				}
				d, err = s.Submit(ctx, owner, c)
				check(t, err)
				c.Revision = d.Revision
			}
			if !d.Success {
				t.Fatal(d)
			}
			list, err := revision.Queue(ctx, p, owner, time.Now())
			check(t, err)
			if len(list) != 1 || list[0].Ready || list[0].Concept != tc.concept {
				t.Fatal(list)
			}
			t.Logf("course=%d minutes=%d concept=%s rationale=%s sources=%d alternative=%s review=%s", plan.Revision, plan.Minutes, tc.concept, tc.reason, len(plan.Items[0].Evidence), tc.alternative, list[0].At)
		})
	}
}
