package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type scripted func(*http.Request) (*http.Response, error)

func (f scripted) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDisabledAndFaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LLM_APPROVAL_FILE", dir+"/policy")
	t.Setenv("LLM_API_BASE_URL", endpoint)
	t.Setenv("LLM_MODEL", "fixture")
	t.Setenv("LLM_API_KEY_FILE", dir+"/key")
	c := New(nil, "api")
	if _, err := c.Generate(t.Context(), Request{}); !errors.Is(err, ErrDisabled) {
		t.Fatal(err)
	}
	approval := Approval{Base: endpoint, Model: "fixture", DataPolicy: "synthetic", Input: 2, Output: 3, Learner: 20000, Deployment: 40000}
	b, _ := json.Marshal(approval)
	if err := os.WriteFile(dir+"/policy", b, 0600); err != nil {
		t.Fatal(err)
	}
	if New(nil, "worker").Enabled() {
		t.Fatal("missing secret")
	}
	if err := os.WriteFile(dir+"/key", []byte("test-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"http://api.openai.com/v1", endpoint + ".example", "https://unapproved.example"} {
		t.Setenv("LLM_API_BASE_URL", value)
		if New(nil, "api").Enabled() {
			t.Fatal(value)
		}
	}
	t.Setenv("LLM_API_BASE_URL", endpoint)
	for _, caller := range []string{"api", "worker"} {
		c := New(nil, caller)
		if !c.Enabled() {
			t.Fatal("disabled")
		}
		for _, tc := range []struct {
			status int
			body   string
		}{{0, ""}, {302, ""}, {401, ""}, {429, ""}, {500, ""}, {200, "{"}, {200, "{}"}, {200, strings.Repeat("x", 32769)}, {200, `{"choices":[{"finish_reason":"length"}]}`}} {
			count := 0
			c.http.Transport = scripted(func(r *http.Request) (*http.Response, error) {
				count++
				if r.Header.Get("Authorization") != "Bearer test-secret" || r.URL.String() != endpoint+"/chat/completions" {
					t.Fatal("unsafe request")
				}
				if tc.status == 0 {
					return nil, context.DeadlineExceeded
				}
				return &http.Response{StatusCode: tc.status, Header: http.Header{"Location": []string{"https://unapproved.example"}}, Body: io.NopCloser(strings.NewReader(tc.body)), Request: r}, nil
			})
			if text, _, err := c.call(t.Context(), nil); text != "" || err != ErrProvider || count != 1 {
				t.Fatal(err, count)
			}
		}
	}
}

func TestHermesPin(t *testing.T) {
	const base = "https://gateway.example/external-api/v1"
	a := Approval{Provider: "hermes", Model: "fixture", DataPolicy: "synthetic", Input: 2, Output: 3, Learner: 20000, Deployment: 40000}
	for _, a.Base = range []string{"http://gateway.example/external-api/v1", base + "?", base + "#fragment", base + "/redirect", "https://user@gateway.example/external-api/v1", endpoint} {
		if a.validEndpoint() {
			t.Fatal(a.Base)
		}
	}
	a.Base = base
	dir := t.TempDir()
	t.Setenv("LLM_APPROVAL_FILE", dir+"/policy")
	t.Setenv("LLM_API_BASE_URL", base)
	t.Setenv("LLM_MODEL", a.Model)
	t.Setenv("LLM_API_KEY_FILE", dir+"/key")
	b, _ := json.Marshal(a)
	if os.WriteFile(dir+"/key", []byte("dummy"), 0600) != nil || os.WriteFile(dir+"/policy", b, 0600) != nil {
		t.Fatal("fixture")
	}
	c := New(nil, "worker")
	if !c.Enabled() {
		t.Fatal("disabled")
	}
	c.http.Transport = scripted(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != base+"/chat/completions" || r.Header.Get("Authorization") != "Bearer dummy" {
			t.Fatal("pin mismatch")
		}
		return nil, context.DeadlineExceeded
	})
	if _, _, err := c.call(t.Context(), nil); err != ErrProvider {
		t.Fatal(err)
	}
	t.Setenv("LLM_API_BASE_URL", endpoint)
	if New(nil, "api").Enabled() {
		t.Fatal("credential can be sent to a different provider")
	}
}
