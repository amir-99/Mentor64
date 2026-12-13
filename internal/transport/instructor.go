package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/instructor"
	"chess-instructor/internal/memory"
	"chess-instructor/internal/store"
	"github.com/go-chi/chi/v5"
)

func instruction(r chi.Router, s instructor.Service, accounts account.Service) {
	const base = "/api/v1/instructor/sessions/{id}"
	r.Get(base, func(w http.ResponseWriter, r *http.Request) {
		var ply int64
		if query := r.URL.Query(); query.Has("ply") {
			n, err := strconv.ParseInt(query.Get("ply"), 10, 32)
			if err != nil || n < 1 || n > 512 || len(query["ply"]) != 1 {
				respond(w, nil, store.ErrInvalid)
				return
			}
			ply = n
		}
		snapshot, err := s.At(r.Context(), actor(r).ID, chi.URLParam(r, "id"), int32(ply))
		respond(w, snapshot, err)
	})
	notes := memory.Service{Pool: s.Pool}
	r.Get(base+"/memory", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Allowed(r.Context(), actor(r).ID); err != nil {
			respond(w, nil, err)
			return
		}
		rows, err := notes.List(r.Context(), actor(r).ID, chi.URLParam(r, "id"))
		respond(w, rows, err)
	})
	r.Put(base+"/memory", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Allowed(r.Context(), actor(r).ID); err != nil {
			respond(w, nil, err)
			return
		}
		var c memory.Command
		if !decode(w, r, &c, "revision", "commandId", "ply", "kind", "topic", "note") {
			return
		}
		respond(w, struct{}{}, notes.Save(r.Context(), actor(r).ID, chi.URLParam(r, "id"), c))
	})
	r.Post(base+"/messages", func(w http.ResponseWriter, r *http.Request) {
		var c instructor.Command
		if !decode(w, r, &c, "revision", "commandId", "ply", "evidence", "objective") {
			return
		}
		receipt, err := s.Submit(r.Context(), actor(r).ID, chi.URLParam(r, "id"), c)
		respond(w, receipt, err)
	})
	r.Get(base+"/events", func(w http.ResponseWriter, r *http.Request) {
		id, owner := chi.URLParam(r, "id"), actor(r).ID
		if origin := r.Header.Get("Origin"); origin != "" && origin != r.Header.Get("X-Forwarded-Proto")+"://"+r.Host {
			fail(w, 403, "origin")
			return
		}
		var last int64
		if v := r.Header.Get("Last-Event-ID"); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				fail(w, 400, "invalid_cursor")
				return
			}
			last = n
		}
		ctx := r.Context()
		msg, err := s.Latest(ctx, owner, id)
		if err != nil {
			respond(w, nil, err)
			return
		}
		rev := msg.Revision
		if last > int64(rev)*4 {
			fail(w, 409, "invalid_cursor")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		ctrl := http.NewResponseController(w)
		timer := time.NewTicker(250 * time.Millisecond)
		defer timer.Stop()
		heartbeat := time.Now()
		for {
			events := teachingEvents(msg)
			for i, e := range events {
				seq := (int64(rev)-1)*4 + int64(i) + 1
				if seq <= last {
					continue
				}
				a, err := accounts.Actor(ctx, token(r))
				if err != nil || a.ID != owner || a.Independent {
					return
				}
				fresh, err := s.Latest(ctx, owner, id)
				if err != nil || fresh.Revision != rev {
					return
				}
				e["version"] = 1
				e["resource_id"] = id
				e["message_id"] = msg.ID
				e["sequence"] = seq
				e["revision"] = rev
				e["board_revision"] = msg.Ply - 1
				data, err := json.Marshal(e)
				if err != nil {
					return
				}
				_ = ctrl.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if _, err = fmt.Fprintf(w, "id: %d\ndata: %s\n\n", seq, data); err != nil || ctrl.Flush() != nil {
					return
				}
				last = seq
				heartbeat = time.Now()
			}
			if msg.State != "pending" {
				return
			}
			if time.Since(heartbeat) > 5*time.Second {
				if _, err = accounts.Actor(ctx, token(r)); err != nil {
					return
				}
				_ = ctrl.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if _, err = fmt.Fprint(w, ": heartbeat\n\n"); err != nil || ctrl.Flush() != nil {
					return
				}
				heartbeat = time.Now()
			}
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			msg, err = s.Latest(ctx, owner, id)
			if err != nil || msg.Revision != rev {
				return
			}
		}
	})
}

func teachingEvents(msg store.TeachingMessage) []map[string]any {
	events := []map[string]any{{"type": "status", "payload": msg.Objective}}
	if msg.State == "pending" {
		return events
	}
	return append(events, map[string]any{"type": "text", "payload": msg.Body, "source": msg.Source},
		map[string]any{"type": "display", "payload": json.RawMessage(msg.Display)},
		map[string]any{"type": "end", "payload": msg.State})
}
