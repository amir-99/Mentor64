package transport

import (
	"net/http"

	"chess-instructor/content"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func academy(r chi.Router, pool *pgxpool.Pool) {
	catalog, err := knowledge.Load(content.Files)
	if err != nil {
		panic(err)
	}
	s := student.Service{Pool: pool, Catalog: catalog}
	r.Get("/api/v1/profile/skills", func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Profile(r.Context(), actor(r).ID)
		respond(w, p, err)
	})
	r.Post("/api/v1/profile/diagnostic", func(w http.ResponseWriter, r *http.Request) {
		var a student.Answer
		if !decode(w, r, &a, "commandId", "revision", "uci") {
			return
		}
		result, err := s.Diagnose(r.Context(), actor(r).ID, a)
		respond(w, result, err)
	})

	planner := curriculum.Service{Pool: pool, Catalog: catalog}
	r.Get("/api/v1/courses/current", func(w http.ResponseWriter, r *http.Request) {
		plan, err := curriculum.Read(r.Context(), store.New(pool), actor(r).ID, 0)
		respond(w, plan, err)
	})
	r.Post("/api/v1/courses/generate", func(w http.ResponseWriter, r *http.Request) {
		var c curriculum.Command
		if !decode(w, r, &c, "commandId", "revision", "confirm") {
			return
		}
		plan, err := planner.Generate(r.Context(), actor(r).ID, c)
		respond(w, plan, err)
	})
}
