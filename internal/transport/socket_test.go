package transport

import (
	"net/http/httptest"
	"testing"
)

func TestOriginCheck(t *testing.T) {
	const numeric = "http://127.0.0.1:8080"
	const local = "http://localhost:8080"
	for _, tc := range []struct{ configured, host, origin, reason string }{
		{"", "localhost:8080", local, ""},
		{numeric, "127.0.0.1:8080", numeric, ""},
		{local, "127.0.0.1:8080", numeric, ""},
		{numeric, "localhost:8080", numeric, "origin_host"},
		{numeric, "localhost:8081", "http://localhost:8081", "origin_unapproved"},
		{numeric, "localhost.bad:8080", "http://localhost.bad:8080", "origin_unapproved"},
		{numeric, "localhost:8080", "http://localhost:8080/path", "origin_invalid"},
		{numeric, "localhost:8080", "null", "origin_invalid"},
		{numeric, "localhost:8080", "", "origin_count"},
		{"https://127.0.0.1:18443", "localhost:18443", "https://localhost:18443", "origin_unapproved"},
		{"https://chess.example", "chess.example", "https://chess.example", ""},
		{"https://chess.example", "chess.example", "http://chess.example", "origin_unapproved"},
	} {
		t.Setenv("WEB_ORIGIN", tc.configured)
		r := httptest.NewRequest("GET", "/api/v1/matches/x/ws", nil)
		r.Host = tc.host
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if got := originCheck(r); got != tc.reason {
			t.Errorf("%+v got %q", tc, got)
		}
		if tc.origin != "" {
			r.Header.Add("Origin", tc.origin)
			if originCheck(r) != "origin_count" {
				t.Error("accepted duplicate")
			}
		}
	}
}
func TestSocketAttempt(t *testing.T) {
	const id = "ea952272-4f69-41b8-914f-d5aca9f12c03"
	for input, want := range map[string]string{id: id, "private-marker": "-", id + "extra": "-", "": "-"} {
		r := httptest.NewRequest("GET", "/?attempt="+input, nil)
		if socketAttempt(r) != want {
			t.Fatal("unvalidated attempt")
		}
	}
}
