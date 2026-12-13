package transport

import (
	matches "chess-instructor/internal/arena"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/simulation"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
)

func arena(r chi.Router, pool *pgxpool.Pool, catalog knowledge.Catalog) {
	s := simulation.Service{Pool: pool, Catalog: catalog, Search: engine.Client{URL: "http://engine:8081"}}
	r.Post("/api/v1/simulations", func(w http.ResponseWriter, r *http.Request) {
		var c simulation.Command
		if !decode(w, r, &c, "commandId", "revision") {
			return
		}
		d, err := s.Create(r.Context(), actor(r).ID, c)
		respond(w, d, err)
	})
	r.Get("/api/v1/simulations/{id}", func(w http.ResponseWriter, r *http.Request) {
		d, err := s.Get(r.Context(), actor(r).ID, chi.URLParam(r, "id"))
		respond(w, d, err)
	})
	r.Get("/api/v1/simulations/{id}/analysis", func(w http.ResponseWriter, r *http.Request) {
		d, err := s.Analyze(r.Context(), actor(r).ID, chi.URLParam(r, "id"))
		respond(w, d, err)
	})

	m := matches.Service{Pool: pool}
	r.Get("/api/v1/matches/{id}/ws", matchSocket(m))
	r.Get("/api/v1/matches", func(w http.ResponseWriter, r *http.Request) {
		rows, err := m.Completed(r.Context(), actor(r).ID)
		respond(w, rows, err)
	})
	r.Post("/api/v1/matches", func(w http.ResponseWriter, r *http.Request) {
		var c matches.Start
		if !decode(w, r, &c, "commandId", "revision", "color", "mode", "seconds", "difficulty", "confirm") {
			return
		}
		v, err := m.Create(r.Context(), actor(r).ID, c)
		matches.Logger(r.Context(), actor(r).ID, c.CommandID).Info("arena.create", "request_id", w.Header().Get("X-Request-ID"), "outcome", matches.Outcome(err))
		respond(w, v, err)
	})
	r.Get("/api/v1/matches/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		v, err := m.Get(r.Context(), actor(r).ID, id, -1)
		if err == nil {
			id = v.Board.ID
		}
		matches.Logger(r.Context(), actor(r).ID, id).Info("arena.resume", "request_id", w.Header().Get("X-Request-ID"), "outcome", matches.Outcome(err))
		respond(w, v, err)
	})

	r.Get("/api/v1/matches/{id}/report", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		report, err := m.Report(r.Context(), actor(r).ID, id)
		matches.Logger(r.Context(), actor(r).ID, id).Info("arena.report", "request_id", w.Header().Get("X-Request-ID"), "outcome", matches.Outcome(err))
		respond(w, report, err)
	})
}
