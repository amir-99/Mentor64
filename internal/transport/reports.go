package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/ingest"
	"chess-instructor/internal/store"
	"github.com/go-chi/chi/v5"
)

func reports(r chi.Router, s analysis.Service, accounts account.Service) {
	r.Post("/api/v1/games/{id}/retry", func(w http.ResponseWriter, r *http.Request) {
		var c store.CommandMeta
		if !decode(w, r, &c, "commandId", "revision") {
			return
		}
		respond(w, struct{}{}, ingest.Retry(r.Context(), s.Pool, actor(r).ID, chi.URLParam(r, "id"), c))
	})
	r.Get("/api/v1/library", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.Library(r.Context(), actor(r).ID)
		respond(w, rows, err)
	})
	r.Get("/api/v1/games/{id}/analysis", func(w http.ResponseWriter, r *http.Request) {
		report, err := s.Report(r.Context(), actor(r).ID, chi.URLParam(r, "id"))
		respond(w, report, err)
	})
	r.Get("/api/v1/jobs/{id}/events", func(w http.ResponseWriter, r *http.Request) {
		id, owner := chi.URLParam(r, "id"), actor(r).ID
		if origin := r.Header.Get("Origin"); origin != "" && origin != r.Header.Get("X-Forwarded-Proto")+"://"+r.Host {
			fail(w, 403, "origin")
			return
		}
		var last int64
		if value := r.Header.Get("Last-Event-ID"); value != "" {
			n, err := strconv.ParseInt(value, 10, 32)
			if err != nil || n < 0 {
				fail(w, 400, "invalid_cursor")
				return
			}
			last = n
		}
		ctx := r.Context()
		current, err := s.Progress(ctx, owner, id)
		if err != nil {
			respond(w, nil, err)
			return
		}
		if last > int64(current.Sequence) {
			fail(w, 409, "invalid_cursor")
			return
		}
		control := http.NewResponseController(w)
		w.Header().Set("Content-Type", "text/event-stream")
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		heartbeat := time.Now()
		for {
			// Each event replaces all prior progress. Missed intermediate values are safe.
			if int64(current.Sequence) > last || time.Since(heartbeat) > 5*time.Second {
				_ = control.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if int64(current.Sequence) > last {
					event := map[string]any{"version": 1, "resource_id": id, "sequence": current.Sequence, "type": "progress", "payload": current}
					data, _ := json.Marshal(event)
					_, err = fmt.Fprintf(w, "id: %d\ndata: %s\n\n", current.Sequence, data)
					last = int64(current.Sequence)
				} else {
					_, err = fmt.Fprint(w, ": heartbeat\n\n")
				}
				if err != nil || control.Flush() != nil {
					return
				}
				heartbeat = time.Now()
			}
			if current.State != "running" && current.State != "queued" {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			a, err := accounts.Actor(ctx, token(r))
			if err != nil || a.ID != owner || a.Independent {
				return
			}
			current, err = s.Progress(ctx, owner, id)
			if err != nil {
				return
			}
		}
	})
}
