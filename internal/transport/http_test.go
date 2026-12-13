package transport

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoundary(t *testing.T) {
	h := New(nil)
	for _, c := range []struct {
		origin, kind, body string
		status             int
	}{
		{"https://foreign.example", "application/json", "{}", 403},
		{"", "text/plain", "{}", 415},
		{"", "application/json", "{}{}", 400},
	} {
		r := httptest.NewRequest("POST", "/api/v1/login", strings.NewReader(c.body))
		r.Header.Set("Content-Type", c.kind)
		r.Header.Set("Origin", c.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatal(w.Code)
		}
	}
	w := httptest.NewRecorder()
	respond(w, nil, errors.New("private marker"))
	if w.Code != 500 || strings.Contains(w.Body.String(), "private marker") {
		t.Fatal(w.Body.String())
	}
	for i := range 25 {
		r := httptest.NewRequest("POST", "/api/v1/login", strings.NewReader(`{"username":"","password":""}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if i == 24 && w.Code != 429 {
			t.Fatal(w.Code)
		}
	}
}
