package transport

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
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

func validOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	allowed := os.Getenv("WEB_ORIGIN")
	if allowed == "" {
		allowed = "http://127.0.0.1:8080"
	}
	return origin == allowed && len(r.Header.Values("Origin")) == 1
}
func matchSocket(m matches.Service) http.HandlerFunc {
	slots := make(chan struct{}, 64)
	return func(w http.ResponseWriter, r *http.Request) {
		id, owner, session := chi.URLParam(r, "id"), actor(r).ID, token(r)
		csrf := false
		for _, p := range strings.Split(r.Header.Get("Sec-WebSocket-Protocol"), ",") {
			if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(p)), []byte("csrf."+account.CSRF(session))) == 1 {
				csrf = true
			}
		}
		if !validOrigin(r) || !csrf || id == "current" {
			fail(w, 403, "forbidden")
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			fail(w, 429, "rate_limited")
			return
		}
		if _, err := m.Get(r.Context(), owner, id, -1); err != nil {
			respond(w, nil, err)
			return
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"mentor.v1"}})
		if err != nil {
			return
		}
		ctx, cancel := context.WithCancel(r.Context())
		conn.SetReadLimit(2048)
		commands := make(chan matches.Command, 1)
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer cancel()
			for {
				typ, data, err := conn.Read(ctx)
				if err != nil || typ != websocket.MessageText {
					return
				}
				var fields map[string]json.RawMessage
				var c matches.Command
				dec := json.NewDecoder(bytes.NewReader(data))
				dec.DisallowUnknownFields()
				if json.Unmarshal(data, &fields) != nil || dec.Decode(&c) != nil || fields["revision"] == nil || string(fields["revision"]) == "null" || !c.Valid() {
					return
				}
				select {
				case commands <- c:
				case <-ctx.Done():
					return
				default:
					return
				}
			}
		}()
		defer func() { cancel(); _ = conn.CloseNow(); <-done }()
		accounts := account.Service{Pool: m.Pool}
		authorized := func() bool {
			a, err := accounts.Actor(ctx, session)
			return err == nil && a.ID == owner && (!a.Independent || a.Exam == id)
		}
		last := int32(-1)
		refresh := func(force, rejected bool) bool {
			state, err := m.Get(ctx, owner, id, -1)
			if err != nil || !authorized() {
				return false
			}
			if state.Board.Revision == last && !force {
				return true
			}
			last = state.Board.Revision
			b, err := json.Marshal(matchFrame{1, last + 1, state, rejected, time.Now().UnixMilli()})
			if err != nil {
				return false
			}
			write, stop := context.WithTimeout(ctx, 2*time.Second)
			defer stop()
			return conn.Write(write, websocket.MessageText, b) == nil && state.Active()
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
				_, err := m.Play(ctx, owner, id, c)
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
				stop()
				if err != nil {
					return
				}
			}
		}
	}
}
