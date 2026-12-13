package transport

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"chess-instructor/internal/account"
	matches "chess-instructor/internal/arena"
	"chess-instructor/internal/match"
	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
)

type matchFrame struct {
	Version    int         `json:"version"`
	Sequence   int32       `json:"sequence"`
	State      match.State `json:"state"`
	Rejected   bool        `json:"rejected"`
	ServerTime int64       `json:"serverTime"`
}

var attemptID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

func socketAttempt(r *http.Request) string {
	id := r.URL.Query().Get("attempt")
	if !attemptID.MatchString(id) {
		return "-"
	}
	return id
}

func socketDenied(w http.ResponseWriter, r *http.Request, reason string) {
	if !strings.HasPrefix(r.URL.Path, "/api/v1/matches/") || !strings.HasSuffix(r.URL.Path, "/ws") {
		return
	}
	slog.Warn("arena.denied", "request_id", w.Header().Get("X-Request-ID"), "attempt", socketAttempt(r), "reason", reason)
}

// Only the two browser spellings of the local HTTP deployment are aliases.
// The browser must still address the exact authority that initiated the socket.
func originCheck(r *http.Request) string {
	if len(r.Header.Values("Origin")) != 1 {
		return "origin_count"
	}
	origin := r.Header.Get("Origin")
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || origin != u.Scheme+"://"+u.Host {
		return "origin_invalid"
	}
	if u.Host != r.Host {
		return "origin_host"
	}
	allowed := os.Getenv("WEB_ORIGIN")
	if allowed == "" {
		allowed = "http://127.0.0.1:8080"
	}
	if origin == allowed {
		return ""
	}
	if u.Scheme == "http" && u.Port() != "" {
		numeric := "http://127.0.0.1:" + u.Port()
		local := "http://localhost:" + u.Port()
		if (origin == local && allowed == numeric) || (origin == numeric && allowed == local) {
			return ""
		}
	}
	return "origin_unapproved"
}

func matchSocket(m matches.Service) http.HandlerFunc {
	slots := make(chan struct{}, 64)
	return func(w http.ResponseWriter, r *http.Request) {
		id, owner, session := chi.URLParam(r, "id"), actor(r).ID, token(r)
		log := matches.Logger(r.Context(), owner, id).With("request_id", w.Header().Get("X-Request-ID"), "attempt", socketAttempt(r))
		started := time.Now()
		deny := func(reason string, status int, code string) {
			log.Warn("arena.denied", "reason", reason, "status", status)
			fail(w, status, code)
		}
		if reason := originCheck(r); reason != "" {
			deny(reason, 403, "forbidden")
			return
		}
		csrf := false
		for _, p := range strings.Split(r.Header.Get("Sec-WebSocket-Protocol"), ",") {
			if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(p)), []byte("csrf."+account.CSRF(session))) == 1 {
				csrf = true
			}
		}
		if !csrf {
			deny("csrf", 403, "forbidden")
			return
		}
		if id == "current" {
			deny("invalid_target", 403, "forbidden")
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			deny("capacity", 429, "rate_limited")
			return
		}
		if _, err := m.Get(r.Context(), owner, id, -1); err != nil {
			log.Warn("arena.denied", "reason", matches.Outcome(err))
			respond(w, nil, err)
			return
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"mentor.v1"}})
		if err != nil {
			log.Warn("arena.denied", "reason", "upgrade")
			return
		}
		log.Info("arena.connected", "upgrade_ms", time.Since(started).Milliseconds())
		defer func() { log.Info("arena.closed", "duration_ms", time.Since(started).Milliseconds()) }()
		ctx, cancel := context.WithCancel(r.Context())
		conn.SetReadLimit(2048)
		commands := make(chan matches.Command, 1)
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer cancel()
			for {
				typ, data, err := conn.Read(ctx)
				if err != nil {
					if ctx.Err() == nil {
						log.Info("arena.peer_closed", "code", int(websocket.CloseStatus(err)))
					}
					return
				}
				if typ != websocket.MessageText {
					log.Warn("arena.invalid_frame", "reason", "binary")
					return
				}
				var fields map[string]json.RawMessage
				var c matches.Command
				dec := json.NewDecoder(bytes.NewReader(data))
				dec.DisallowUnknownFields()
				if json.Unmarshal(data, &fields) != nil || dec.Decode(&c) != nil || fields["revision"] == nil || string(fields["revision"]) == "null" || !c.Valid() {
					log.Warn("arena.invalid_frame", "reason", "command")
					return
				}
				select {
				case commands <- c:
				case <-ctx.Done():
					return
				default:
					log.Warn("arena.invalid_frame", "reason", "queue_full")
					return
				}
			}
		}()
		defer func() { cancel(); _ = conn.CloseNow(); <-done }()
		accounts := account.Service{Pool: m.Pool}
		authorized := func() bool {
			a, err := accounts.Actor(ctx, session)
			if err == nil && (a.ID != owner || (a.Independent && a.Exam != id)) {
				err = account.ErrForbidden
			}
			if err != nil {
				if ctx.Err() == nil {
					log.Warn("arena.access_lost", "reason", matches.Outcome(err))
				}
				return false
			}
			return true
		}
		last := int32(-1)
		refresh := func(force, rejected bool) bool {
			state, err := m.Get(ctx, owner, id, -1)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					log.Warn("arena.snapshot_failed", "reason", matches.Outcome(err))
				}
				return false
			}
			if !authorized() {
				return false
			}
			if state.Board.Revision == last && !force {
				return true
			}
			last = state.Board.Revision
			b, err := json.Marshal(matchFrame{1, last + 1, state, rejected, time.Now().UnixMilli()})
			if err != nil {
				log.Error("arena.snapshot_failed", "reason", "encode")
				return false
			}
			write, stop := context.WithTimeout(ctx, 2*time.Second)
			defer stop()
			if err = conn.Write(write, websocket.MessageText, b); err != nil {
				log.Warn("arena.snapshot_failed", "reason", "write", "revision", last)
				return false
			}
			log.Info("arena.snapshot", "revision", last, "rejected", rejected, "active", state.Active())
			return state.Active()
		}
		if !refresh(true, false) {
			return
		}
		poll := time.NewTicker(250 * time.Millisecond)
		defer poll.Stop()
		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case c := <-commands:
				if !authorized() {
					return
				}
				begin := time.Now()
				log.Info("arena.command", "revision", c.Revision)
				_, err := m.Play(ctx, owner, id, c)
				log.Info("arena.command_result", "revision", c.Revision, "outcome", matches.Outcome(err), "duration_ms", time.Since(begin).Milliseconds())
				if !refresh(true, err != nil) {
					return
				}
			case <-poll.C:
				if !refresh(false, false) {
					return
				}
			case <-heartbeat.C:
				ping, stop := context.WithTimeout(ctx, 3*time.Second)
				err := conn.Ping(ping)
				log.Info("arena.heartbeat", "outcome", matches.Outcome(err), "revision", last)
				stop()
				if err != nil {
					return
				}
			}
		}
	}
}
