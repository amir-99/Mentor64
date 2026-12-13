//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"chess-instructor/internal/llm"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func provider(t *testing.T, p *pgxpool.Pool) {
	ctx := t.Context()
	var owner int64
	var game string
	check(t, p.QueryRow(ctx, "SELECT owner,game_id FROM analysis_runs WHERE state='complete' AND revision=4").Scan(&owner, &game))
	dir := t.TempDir()
	a := llm.Approval{Base: "https://api.openai.com/v1", Model: "fixture", DataPolicy: "synthetic only", Input: 1, Output: 1, Learner: 100000, Deployment: 100000}
	t.Setenv("LLM_APPROVAL_FILE", dir+"/policy")
	t.Setenv("LLM_API_BASE_URL", a.Base)
	t.Setenv("LLM_MODEL", a.Model)
	t.Setenv("LLM_API_KEY_FILE", dir+"/key")
	check(t, os.WriteFile(dir+"/key", []byte("test-marker"), 0600))
	configure := func() {
		data, err := json.Marshal(a)
		check(t, err)
		check(t, os.WriteFile(dir+"/policy", data, 0600))
	}
	configure()
	request := func() llm.Request {
		return llm.Request{ID: rand.Text(), Owner: owner, Game: game, Ply: 3, Objective: "compare"}
	}
	consent := func(v bool) {
		_, err := p.Exec(ctx, "UPDATE consent SET ai_sharing=$1 WHERE owner=$2", v, owner)
		check(t, err)
	}
	var count atomic.Int32
	mode := "ok"
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = fixtureTransport(func(r *http.Request) (*http.Response, error) {
		count.Add(1)
		data, err := io.ReadAll(r.Body)
		if err != nil || r.URL.String() != a.Base+"/chat/completions" || !strings.Contains(string(data), `"tool_choice":"none"`) || !strings.Contains(string(data), "g2g4") || strings.Contains(string(data), game) || strings.Contains(string(data), "Learner") || strings.Contains(string(data), "test-marker") {
			t.Error("wrong context")
		}
		if mode == "timeout" {
			return nil, context.DeadlineExceeded
		}
		if mode == "revoke" {
			consent(false)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"finish_reason":"stop","message":{"content":"Which diagonal is open?"}}],"usage":{"prompt_tokens":50,"completion_tokens":10}}`))}, nil
	})
	for _, caller := range []string{"api", "worker"} {
		if caller == "worker" {
			a.Provider = "hermes"
			a.Base = "https://gateway.example/external-api/v1"
			t.Setenv("LLM_API_BASE_URL", a.Base)
			configure()
		}
		c := llm.New(p, caller)
		before := count.Load()
		consent(false)
		if _, err := c.Generate(ctx, request()); err != llm.ErrDenied {
			t.Fatal(err)
		}
		consent(true)
		foreign := request()
		foreign.Owner++
		if _, err := c.Generate(ctx, foreign); err != llm.ErrDenied {
			t.Fatal(err)
		}
		_, err := p.Exec(ctx, "UPDATE users SET independent=true WHERE id=$1", owner)
		check(t, err)
		if _, err := c.Generate(ctx, request()); err != llm.ErrDenied {
			t.Fatal(err)
		}
		_, err = p.Exec(ctx, "UPDATE users SET independent=false WHERE id=$1", owner)
		check(t, err)
		if count.Load() != before {
			t.Fatal("denied dispatch")
		}
		mode = "ok"
		r := request()
		answer, err := c.Generate(ctx, r)
		check(t, err)
		if answer != "Which diagonal is open?" {
			t.Fatal("answer")
		}
		if _, err := c.Generate(ctx, r); err != llm.ErrBudget {
			t.Fatal("duplicate", err)
		}
		mode = "revoke"
		if _, err := c.Generate(ctx, request()); err != llm.ErrDenied {
			t.Fatal(err)
		}
		consent(true)
		mode = "timeout"
		if _, err := c.Generate(ctx, request()); err != llm.ErrProvider {
			t.Fatal(err)
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := c.Generate(cancelled, request()); err == nil {
			t.Fatal("cancellation")
		}
		if count.Load() != before+3 {
			t.Fatal("unexpected dispatch")
		}
	}
	var total int64
	check(t, p.QueryRow(ctx, "SELECT sum(micros) FROM provider_usage").Scan(&total))
	if total != 2*(120+4608) {
		t.Fatal(total)
	}
	a.Deployment = total + 4608
	configure()
	errs := make(chan error, 2)
	for _, caller := range []string{"api", "worker"} {
		c := llm.New(p, caller)
		go func() { _, err := c.Generate(ctx, request()); errs <- err }()
	}
	err := errors.Join(<-errs, <-errs)
	if !errors.Is(err, llm.ErrProvider) || !errors.Is(err, llm.ErrBudget) || count.Load() != 7 {
		t.Fatal(err, count.Load())
	}

	a.Deployment = 100000
	configure()
	t.Run("memory", func(t *testing.T) { memoryEdits(t, p, llm.New(p, "worker"), owner, game) })

	mode = "ok"
	consent(true)
	a.Input, a.Output, a.Learner, a.Deployment = 0, 0, 0, 0
	a.DataPolicy = "synthetic-only"
	a.TestTokenLimit = 10000001
	a.LearnerTokens = 131584
	a.Synthetic = []string{"wrong"}
	configure()
	if llm.New(p, "worker").Enabled() {
		t.Fatal("oversized test budget")
	}
	a.TestTokenLimit = 131584
	configure()
	if _, err := llm.New(p, "worker").Generate(ctx, request()); err != llm.ErrDenied {
		t.Fatal(err)
	}
	var original string
	check(t, p.QueryRow(ctx, "SELECT original FROM imported_games WHERE owner=$1 AND game_id=$2", owner, game).Scan(&original))
	a.Synthetic = []string{fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimSpace(original))))}
	configure()
	r := request()
	r.Objective = "hint"
	_, err = llm.New(p, "worker").Generate(ctx, r)
	check(t, err)
	if _, err = llm.New(p, "api").Generate(ctx, request()); err != llm.ErrBudget {
		t.Fatal(err)
	}
	check(t, p.QueryRow(ctx, "SELECT sum(token_budget) FROM provider_usage").Scan(&total))
	if total != 60 {
		t.Fatal(total)
	}
}
