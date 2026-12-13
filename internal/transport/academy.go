package transport

import (
	"chess-instructor/internal/revision"
	"net/http"
	"time"

	"chess-instructor/content"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/exercise"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/lesson"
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
	arena(r, pool, catalog)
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

	player := lesson.Service{Pool: pool, Catalog: catalog}
	r.Get("/api/v1/lessons/current", func(w http.ResponseWriter, r *http.Request) {
		v, err := player.Current(r.Context(), actor(r).ID)
		respond(w, v, err)
	})
	r.Post("/api/v1/lessons/advance", func(w http.ResponseWriter, r *http.Request) {
		var c lesson.Command
		if !decode(w, r, &c, "commandId", "revision", "course", "action") {
			return
		}
		v, err := player.Submit(r.Context(), actor(r).ID, c)
		respond(w, v, err)
	})

	drills := exercise.Service{Pool: pool, Catalog: catalog, Search: engine.Client{URL: "http://engine:8081"}}
	r.Get("/api/v1/exercises/{concept}", func(w http.ResponseWriter, r *http.Request) {
		v, err := drills.Read(r.Context(), actor(r).ID, chi.URLParam(r, "concept"), 0, 0)
		respond(w, v, err)
	})
	r.Post("/api/v1/exercises", func(w http.ResponseWriter, r *http.Request) {
		var c exercise.Command
		if !decode(w, r, &c, "commandId", "revision", "course", "concept", "action") {
			return
		}
		v, err := drills.Submit(r.Context(), actor(r).ID, c)
		respond(w, v, err)
	})

	r.Get("/api/v1/reviews", func(w http.ResponseWriter, r *http.Request) {
		due, err := revision.Queue(r.Context(), pool, actor(r).ID, time.Now())
		respond(w, due, err)
	})
}
