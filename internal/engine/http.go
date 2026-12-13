package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"chess-instructor/internal/observe"
	"go.opentelemetry.io/otel/trace"
)

func (p *Pool) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if p.Ready(r.Context()) != nil {
			w.WriteHeader(503)
		}
	})
	mux.HandleFunc("POST /search", func(w http.ResponseWriter, r *http.Request) {
		var req Request
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		d.DisallowUnknownFields()
		if r.Header.Get("Content-Type") != "application/json" || d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
			w.WriteHeader(400)
			return
		}
		started := time.Now()
		out, err := p.Search(r.Context(), req)
		if id, parseErr := trace.TraceIDFromHex(r.Header.Get("X-Engine-Trace")); parseErr == nil && req.Profile == "opponent" {
			slog.Info("arena.engine", "trace", id.String(), "success", err == nil, "duration_ms", time.Since(started).Milliseconds())
		}
		switch {
		case errors.Is(err, ErrInput):
			w.WriteHeader(400)
		case errors.Is(err, ErrBusy):
			w.WriteHeader(429)
		case err != nil:
			w.WriteHeader(503)
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(out)
		}
	})
	return mux
}

type Client struct{ URL string }

func (c Client) call(ctx context.Context, method, path string, b []byte, out *Result) (err error) {
	ctx, span := observe.Begin(ctx, "engine")
	defer func() { observe.Finish(span, err != nil) }()
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.URL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if id := span.SpanContext().TraceID(); id.IsValid() {
		req.Header.Set("X-Engine-Trace", id.String())
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
		if out != nil {
			return json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(out)
		}
		return nil
	case 400:
		return ErrInput
	case 429:
		return ErrBusy
	default:
		return ErrProtocol
	}
}
func (c Client) Ready(ctx context.Context) error { return c.call(ctx, "GET", "/ready", nil, nil) }
func (c Client) Search(ctx context.Context, req Request) (Result, error) {
	var out Result
	b, _ := json.Marshal(req)
	err := c.call(ctx, "POST", "/search", b, &out)
	return out, err
}
