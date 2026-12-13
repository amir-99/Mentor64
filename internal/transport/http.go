package transport

import (
	"bytes"
	"chess-instructor/internal/observe"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"chess-instructor/content"
	"chess-instructor/internal/account"
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/ingest"
	"chess-instructor/internal/instructor"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/llm"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"
)

const cookieName = "chess_session"

type problem struct {
	Code      string `json:"code"`
	RequestID string `json:"requestId"`
}

func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code string) {
	send(w, status, problem{code, w.Header().Get("X-Request-ID")})
}
func respond(w http.ResponseWriter, v any, err error) {
	var limit *http.MaxBytesError
	switch {
	case err == nil:
		send(w, 200, v)
	case errors.Is(err, ingest.ErrSource):
		fail(w, 502, "source_unavailable")
	case errors.Is(err, ingest.ErrPlayer):
		fail(w, 404, "source_not_found")
	case errors.Is(err, ingest.ErrThrottle):
		fail(w, 429, "source_throttled")
	case errors.Is(err, ingest.ErrQuota):
		fail(w, 429, "rate_limited")
	case errors.Is(err, account.ErrUnauthorized):
		fail(w, 401, "unauthorized")
	case errors.Is(err, account.ErrForbidden):
		fail(w, 403, "forbidden")
	case errors.Is(err, pgx.ErrNoRows):
		fail(w, 404, "not_found")
	case errors.Is(err, store.ErrConflict):
		fail(w, 409, "conflict")
	case errors.Is(err, chess.ErrIllegal):
		fail(w, 422, "illegal_action")
	case errors.As(err, &limit):
		fail(w, 413, "too_large")
	case errors.Is(err, store.ErrInvalid):
		fail(w, 400, "invalid_request")
	default:
		fail(w, 500, "internal_error")
	}
}
func decode(w http.ResponseWriter, r *http.Request, target any, required ...string) bool {
	return decodeLimit(w, r, 8192, target, required...)
}
func decodeLimit(w http.ResponseWriter, r *http.Request, limit int64, target any, required ...string) bool {
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if kind != "application/json" {
		fail(w, 415, "json_required")
		return false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		respond(w, nil, err)
		return false
	}
	// A missing revision must never act like an explicit revision zero.
	var fields map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if json.Unmarshal(body, &fields) != nil || fields == nil || dec.Decode(target) != nil {
		fail(w, 400, "invalid_request")
		return false
	}
	for _, key := range required {
		if v, ok := fields[key]; !ok || string(v) == "null" {
			fail(w, 400, "invalid_request")
			return false
		}
	}
	return true
}

func token(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
func setCookie(w http.ResponseWriter, r *http.Request, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: seconds, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"})
}

type actorKey struct{}

func actor(r *http.Request) store.ActorRow { return r.Context().Value(actorKey{}).(store.ActorRow) }
func private(s account.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a, err := s.Actor(r.Context(), token(r))
			if err != nil {
				socketDenied(w, r, "session")
				respond(w, nil, err)
				return
			}
			if a.Independent && !duringExam(r, a.Exam) {
				socketDenied(w, r, "assessment")
				fail(w, 403, "forbidden")
				return
			}
			if r.Method != "GET" && subtle.ConstantTimeCompare([]byte(account.CSRF(token(r))), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
				fail(w, 403, "csrf")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), actorKey{}, a)))
		})
	}
}

func New(pool *pgxpool.Pool) http.Handler {
	return NewWithSources(pool, ingest.NewSources(false, "", nil))
}

func NewWithSources(pool *pgxpool.Pool, sources *ingest.Sources) http.Handler {
	catalog, err := knowledge.Load(content.Files)
	if err != nil {
		panic(err)
	}
	coach := instructor.Service{Pool: pool, Catalog: catalog, Provider: llm.New(pool, "api")}
	accounts := account.Service{Pool: pool}
	games := practice.Service{Pool: pool}
	exportSlots := make(chan struct{}, 1)
	importSlots := make(chan struct{}, 2)
	authRate := rate.NewLimiter(1, 20)
	slots := make(chan struct{}, 2)
	cross := http.NewCrossOriginProtection()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, span := observe.Begin(r.Context(), "request")
			r = r.WithContext(ctx)
			start := time.Now()
			id := rand.Text()
			w.Header().Set("X-Request-ID", id)
			w.Header().Set("Cache-Control", "no-store")
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			if cross.Check(r) != nil {
				socketDenied(ww, r, "cross_origin")
				fail(ww, 403, "origin")
			} else {
				next.ServeHTTP(ww, r)
			}
			observe.Finish(span, ww.Status() >= 400)
			slog.Info("request", "trace", span.SpanContext().TraceID().String(), "id", id, "route", chi.RouteContext(r.Context()).RoutePattern(), "status", ww.Status(), "duration", time.Since(start))
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { fail(w, 404, "not_found") })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { fail(w, 405, "method_not_allowed") })
	r.Get("/api/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if pool.Ping(ctx) != nil {
			fail(w, 503, "unavailable")
			return
		}
		send(w, 200, map[string]string{"status": "ready", "coaching": "disabled"})
	})
	authenticate := func(register bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var c account.Credentials
			if !decode(w, r, &c, "username", "password") {
				return
			}
			if !authRate.Allow() {
				fail(w, 429, "rate_limited")
				return
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				fail(w, 429, "rate_limited")
				return
			}
			value, err := accounts.Authenticate(r.Context(), register, c, token(r))
			if err == nil {
				setCookie(w, r, value, 86400)
			}
			respond(w, struct{}{}, err)
		}
	}
	r.Post("/api/v1/register", authenticate(true))
	r.Post("/api/v1/login", authenticate(false))
	r.Group(func(r chi.Router) {
		r.Use(private(accounts))
		instruction(r, coach, accounts)
		academy(r, pool, catalog)
		reports(r, analysis.Service{Pool: pool}, accounts)
		r.Get("/api/v1/session", func(w http.ResponseWriter, r *http.Request) {
			s, err := accounts.Session(r.Context(), actor(r), token(r))
			respond(w, struct {
				account.Session
				Online   bool `json:"onlineImports"`
				ChessCom bool `json:"chessComSync"`
			}{s, sources.Available("lichess"), sources.Available("chesscom")}, err)
		})
		r.Post("/api/v1/logout", func(w http.ResponseWriter, r *http.Request) {
			err := accounts.Logout(r.Context(), token(r))
			if err == nil {
				setCookie(w, r, "", -1)
			}
			respond(w, struct{}{}, err)
		})
		r.Put("/api/v1/settings", func(w http.ResponseWriter, r *http.Request) {
			var c account.Update
			if decode(w, r, &c, "commandId", "revision", "minutes", "goal", "language", "experience", "timezone", "aiSharing") {
				respond(w, struct{}{}, accounts.Save(r.Context(), actor(r), c))
			}
		})
		r.Get("/api/v1/account/export", func(w http.ResponseWriter, r *http.Request) {
			select {
			case exportSlots <- struct{}{}:
				defer func() { <-exportSlots }()
			default:
				fail(w, 429, "rate_limited")
				return
			}
			archive, err := accounts.Export(r.Context(), actor(r))
			if err == nil {
				w.Header().Set("Content-Disposition", `attachment; filename="mentor64.json"`)
			}
			respond(w, archive, err)
		})
		r.Post("/api/v1/account/erase", func(w http.ResponseWriter, r *http.Request) {
			var c account.Erasure
			if !decode(w, r, &c, "commandId", "revision", "password", "confirm") {
				return
			}
			if !authRate.Allow() {
				fail(w, 429, "rate_limited")
				return
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				fail(w, 429, "rate_limited")
				return
			}
			err := accounts.Erase(r.Context(), actor(r), c)
			if err == nil {
				setCookie(w, r, "", -1)
				w.Header().Set("Clear-Site-Data", `"cache", "storage"`)
			}
			respond(w, struct{}{}, err)
		})
		r.Get("/api/v1/admin/status", func(w http.ResponseWriter, r *http.Request) {
			respond(w, struct{}{}, accounts.AdminCheck(r.Context(), actor(r)))
		})
		importRoute := func(next http.HandlerFunc) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				select {
				case importSlots <- struct{}{}:
					defer func() { <-importSlots }()
				default:
					fail(w, 429, "rate_limited")
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
				defer cancel()
				next(w, r.WithContext(ctx))
			}
		}
		r.Post("/api/v1/imports/online", importRoute(func(w http.ResponseWriter, r *http.Request) {
			var c ingest.OnlineCommand
			if !decode(w, r, &c, "commandId", "revision", "source", "learner", "rights") {
				return
			}
			rows, err := sources.Import(r.Context(), pool, actor(r).ID, c)
			respond(w, rows, err)
		}))
		r.Post("/api/v1/imports", importRoute(func(w http.ResponseWriter, r *http.Request) {
			var c ingest.Command
			if !decodeLimit(w, r, 2<<20, &c, "commandId", "revision", "learner", "pgn", "rights") {
				return
			}
			rows, err := ingest.Import(r.Context(), pool, actor(r).ID, c)
			respond(w, rows, err)
		}))
		r.Get("/api/v1/games", func(w http.ResponseWriter, r *http.Request) {
			rows, err := store.New(pool).RecentGames(r.Context(), actor(r).ID)
			type summary struct {
				ID       string `json:"id"`
				Revision int32  `json:"revision"`
				Result   string `json:"result"`
			}
			list := make([]summary, len(rows))
			for i, g := range rows {
				list[i] = summary{g.ID, g.Revision, g.Result}
			}
			respond(w, list, err)
		})
		r.Post("/api/v1/games", func(w http.ResponseWriter, r *http.Request) {
			var c store.CommandMeta
			if !decode(w, r, &c, "commandId", "revision") {
				return
			}
			b, err := games.Create(r.Context(), actor(r).ID, c)
			respond(w, b, err)
		})
		r.Get("/api/v1/games/{id}", func(w http.ResponseWriter, r *http.Request) {
			b, err := games.Get(r.Context(), actor(r).ID, chi.URLParam(r, "id"))
			respond(w, b, err)
		})
		r.Post("/api/v1/games/{id}/moves", func(w http.ResponseWriter, r *http.Request) {
			var c practice.Command
			if !decode(w, r, &c, "commandId", "revision", "action") {
				return
			}
			b, err := games.Submit(r.Context(), actor(r).ID, chi.URLParam(r, "id"), c)
			respond(w, b, err)
		})
	})
	return r
}

func duringExam(r *http.Request, id string) bool {
	path := r.URL.Path
	if r.Method == "POST" {
		return path == "/api/v1/logout"
	}
	if r.Method != "GET" {
		return false
	}
	if path == "/api/v1/session" {
		return true
	}
	const base = "/api/v1/matches/"
	return id != "" && (path == base+id || path == base+id+"/ws" || path == base+"current")
}
