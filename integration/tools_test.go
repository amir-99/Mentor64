//go:build integration

package integration

import (
	"encoding/json"
	"reflect"
	"testing"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/llm"
	"github.com/jackc/pgx/v5/pgxpool"
)

func toolMatrix(t *testing.T, p *pgxpool.Pool, owner int64, id string) {
	ctx := t.Context()
	tools := llm.Tools{Pool: p, Catalog: fixtureCatalog(t)}
	scope := llm.Scope{Owner: owner, Game: id, Revision: 2}
	report, err := (analysis.Service{Pool: p}).Report(ctx, owner, id)
	check(t, err)
	m := report.Moments[2]
	setMode := func(v bool) {
		_, err := p.Exec(ctx, "UPDATE users SET independent=$1 WHERE id=$2", v, owner)
		check(t, err)
	}
	if len(llm.Schemas()) != 14 {
		t.Fatal("registry")
	}
	for name := range llm.Schemas() {
		args := map[string]any{"revision": 2, "evidence": m.ID}
		switch name {
		case "highlight_squares":
			args["squares"] = []string{"g2", "g4"}
		case "show_variation":
			args["moves"] = m.Played.PV
		}
		data, _ := json.Marshal(args)
		result, err := tools.Execute(ctx, scope, name, data)
		if err != nil || result == nil {
			t.Fatal(name, err)
		}
		deny := func(scope llm.Scope, input []byte) {
			result, err := tools.Execute(ctx, scope, name, input)
			if err != llm.ErrDenied || result != nil {
				t.Fatal(name, "allowed")
			}
		}
		if name == "record_learning_observation" || name == "propose_exercise" || name == "propose_course_update" {
			again, err := tools.Execute(ctx, scope, name, data)
			check(t, err)
			if !reflect.DeepEqual(again, result) {
				t.Fatal("proposal changed")
			}
			var writes int
			check(t, p.QueryRow(ctx, "SELECT count(*) FROM learning_events WHERE owner=$1", owner).Scan(&writes))
			if writes != 0 {
				t.Fatal("unauthorized proposal write")
			}
		}
		setMode(true)
		deny(scope, data)
		setMode(false)
		foreign := scope
		foreign.Owner++
		deny(foreign, data)
		stale := scope
		stale.Revision++
		deny(stale, data)
		args["evidence"] = "invented"
		invented, _ := json.Marshal(args)
		deny(scope, invented)
		args["evidence"] = m.ID
		args["owner"] = owner
		invalid, _ := json.Marshal(args)
		deny(scope, invalid)
		deny(scope, []byte("{}"))
	}
	for _, raw := range []string{"shell", "create_training_match", "record_learning_observation"} {
		if _, err := tools.Execute(ctx, scope, raw, nil); err != llm.ErrDenied {
			t.Fatal(raw)
		}
	}
	if _, err := llm.DisplayFor(m, "highlight_squares", nil, []string{"a9"}); err == nil {
		t.Fatal("invalid highlight")
	}
	m.Played.PV[0] = "a1a8"
	if _, err := llm.DisplayFor(m, "show_variation", m.Played.PV, nil); err == nil {
		t.Fatal("illegal line")
	}
}
