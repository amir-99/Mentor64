//go:build integration

package integration

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"chess-instructor/internal/account"
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/instructor"
	"chess-instructor/internal/store"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

func instruction(t *testing.T, p *pgxpool.Pool, owner int64, id string) {
	ctx := t.Context()
	s := instructor.Service{Pool: p, Catalog: fixtureCatalog(t)}
	a := account.Service{Pool: p}
	cookie, err := a.Authenticate(ctx, false, account.Credentials{Username: "alice", Password: "practice-password"}, "")
	check(t, err)
	report, err := (analysis.Service{Pool: p}).Report(ctx, owner, id)
	check(t, err)
	m := report.Moments[2]
	initial, err := s.Walkthrough(ctx, owner, id)
	check(t, err)
	if initial.Practice != "" || initial.Ply != 3 || initial.Assistance != 0 || initial.Prediction != "" || initial.Display != nil {
		t.Fatal(initial)
	}
	h := transport.New(p)
	call := func(method, path, body, cursor string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/instructor/sessions/"+id+"/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", "chess_session="+cookie)
		r.Header.Set("Last-Event-ID", cursor)
		r.Header.Set("X-CSRF-Token", account.CSRF(cookie))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("want %d got %d %s", want, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	cmd := instructor.Command{CommandMeta: store.CommandMeta{CommandID: rand.Text()}, Ply: 3, Objective: "compare", Evidence: m.ID}
	if _, err := s.Submit(ctx, owner+1, id, cmd); err == nil {
		t.Fatal("foreign")
	}
	call("GET", "events", "", "", 404)
	data, _ := json.Marshal(cmd)
	receipt := call("POST", "messages", string(data), "", 200)
	if receipt != call("POST", "messages", string(data), "", 200) {
		t.Fatal("repeated message")
	}
	cmd.CommandID = rand.Text()
	if _, err := s.Submit(ctx, owner, id, cmd); err != store.ErrConflict {
		t.Fatal("stale", err)
	}
	worker := instructor.Worker{Service: s}
	job := &river.Job[instructor.Teach]{Args: instructor.Teach{Game: id, Owner: owner, Version: 1, Revision: 1}}
	check(t, worker.Work(ctx, job))
	check(t, worker.Work(ctx, job))
	full := call("GET", "events", "", "", 200)
	for i, kind := range []string{"status", "text", "display", "end"} {
		if !strings.Contains(full, fmt.Sprintf(`"type":"%s"`, kind)) {
			t.Fatal(full)
		}
		replay := call("GET", "events", "", strconv.Itoa(i+1), 200)
		if !strings.HasSuffix(full, replay) || strings.Count(replay, "data: ") != 3-i {
			t.Fatal(replay)
		}
	}
	if !strings.Contains(full, `"board_revision":2`) || !strings.Contains(full, `"kind":"show_variation"`) {
		t.Fatal(full)
	}
	call("GET", "events", "", "invalid", 400)
	call("GET", "events", "", "9", 409)
	cmd.Revision = 1
	cmd.Objective = "explain"
	_, err = s.Submit(ctx, owner, id, cmd)
	check(t, err)
	cmd.CommandID = rand.Text()
	cmd.Revision = 2
	cmd.Objective = "question"
	_, err = s.Submit(ctx, owner, id, cmd)
	check(t, err)
	job.Args.Revision = 2
	check(t, worker.Work(ctx, job))
	job.Args.Revision = 3
	check(t, worker.Work(ctx, job))
	var state string
	check(t, p.QueryRow(ctx, "SELECT state FROM teaching_messages WHERE game_id=$1 AND revision=2", id).Scan(&state))
	if state != "incomplete" {
		t.Fatal(state)
	}
	if got := call("GET", "events", "", "4", 200); strings.Contains(got, "show_variation") || !strings.Contains(got, "Before revealing") {
		t.Fatal(got)
	}
	cmd.Revision = 3
	cmd.CommandID = rand.Text()
	cmd.Objective = "predict"
	cmd.Prediction = "g2g5"
	if _, err = s.Submit(ctx, owner, id, cmd); err == nil {
		t.Fatal("illegal prediction")
	}
	for _, objective := range []string{"predict", "hint", "reveal", "compare", "verify"} {
		cmd.Objective = objective
		cmd.CommandID = rand.Text()
		if objective == "predict" {
			cmd.Prediction = "g2g3"
		} else {
			cmd.Prediction = ""
		}
		_, err = s.Submit(ctx, owner, id, cmd)
		check(t, err)
		cmd.Revision++
		job.Args.Revision = cmd.Revision
		check(t, worker.Work(ctx, job))
		snapshot, err := s.Walkthrough(ctx, owner, id)
		check(t, err)
		if snapshot.Prediction != "g2g3" || snapshot.FEN != initial.FEN || snapshot.Revision != cmd.Revision || snapshot.State != "complete" {
			t.Fatal(snapshot)
		}
		if (snapshot.Practice == "king-safety") != (objective == "reveal" || objective == "compare") {
			t.Fatal(snapshot)
		}
		if objective == "reveal" && (snapshot.LineLabel != "Played in the game" || len(snapshot.Notation) != 2 || snapshot.Notation[1] != "Qh4#" || len(snapshot.Display.Positions) != 2) {
			t.Fatal(snapshot)
		}
		fresh, err := s.At(ctx, owner, id, 1)
		check(t, err)
		if fresh.Ply != 1 || fresh.Display != nil || fresh.Prediction != "" || fresh.Revision != snapshot.Revision || fresh.FEN == initial.FEN {
			t.Fatal(fresh)
		}
		if _, err = s.At(ctx, owner, id, 5); err == nil {
			t.Fatal("missing decision")
		}
		if objective == "compare" && (snapshot.Assistance != 5 || snapshot.Display == nil || snapshot.Display.Moves[0] != m.Candidate.PV[0]) {
			t.Fatal(snapshot)
		}
	}
	_, err = p.Exec(ctx, "UPDATE users SET independent=true WHERE id=$1", owner)
	check(t, err)
	call("GET", "events", "", "", 403)
	call("POST", "messages", string(data), "", 403)
	_, err = p.Exec(ctx, "UPDATE users SET independent=false WHERE id=$1", owner)
	check(t, err)
}
