package ingest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/store"
)

const gamePGN = `[Event "Test"]
[Site "https://lichess.org/abc123XY"]
[White "Learner"]
[Black "Opponent"]
[Result "0-1"]

1. f3 { [%clk 0:05:00] } 1... e5 2. g4 Qh4# 0-1`

type responder func(*http.Request) (*http.Response, error)

func (f responder) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSourcePermissions(t *testing.T) {
	ctx := t.Context()
	s := NewSources(true, t.TempDir()+"/missing-approval", responder(func(*http.Request) (*http.Response, error) {
		t.Fatal("outbound request")
		return nil, nil
	}))
	c := OnlineCommand{CommandMeta: store.CommandMeta{CommandID: "import_online_0001"}, Source: "lichess", Learner: "Learner", Limit: 1}
	if _, err := s.Import(ctx, nil, 1, c); err != account.ErrForbidden {
		t.Fatal(err)
	}
	c.Rights = true
	c.Learner = "../../private"
	if _, err := s.Import(ctx, nil, 1, c); err != store.ErrInvalid {
		t.Fatal(err)
	}
	c.Source = "chesscom"
	if _, err := s.Import(ctx, nil, 1, c); err != store.ErrInvalid {
		t.Fatal(err)
	}
	for _, source := range []string{"lichess", "classic", "chesscom"} {
		if !s.Available(source) {
			t.Fatal(source)
		}
	}
	if s.Available("unknown") {
		t.Fatal("unknown source")
	}
	if NewSources(false, "", nil).Available("chesscom") {
		t.Fatal("disabled")
	}
}

func TestSources(t *testing.T) {
	ctx := t.Context()
	c := OnlineCommand{CommandMeta: store.CommandMeta{CommandID: "import_online_0001"}, Source: "lichess", Learner: "Learner", Limit: 2}
	endpoint, err := c.endpoint()
	if err != nil || !strings.HasPrefix(endpoint, "https://lichess.org/api/games/user/Learner?") || !strings.Contains(endpoint, "ongoing=false") {
		t.Fatal(endpoint, err)
	}
	data := gamePGN + "\n\n" + strings.ReplaceAll(gamePGN, "0-1", "*")
	rows, err := c.decode(ctx, []byte(data))
	if err != nil || len(rows) != 2 || rows[0].status != "accepted" || rows[0].clocks[1] != "0:05:00" || rows[1].status != "unfinished" {
		t.Fatal(rows, err)
	}
	c.Limit = 1
	if _, err := c.decode(ctx, []byte(data)); err != ErrSource {
		t.Fatal(err)
	}
	if rows, err := c.decode(ctx, nil); err != nil || len(rows) != 0 {
		t.Fatal(err)
	}
	c.Source = "classic"
	c.Limit = 0
	c.Game = "user/game-1"
	if url, err := c.endpoint(); err != nil || url != "https://classicchess.com/api/v1/public/imported-games/user/game-1/pgn/" {
		t.Fatal(url, err)
	}
	rows, err = c.decode(ctx, []byte(strings.ReplaceAll(gamePGN, "lichess.org", "classicchess.com")))
	if err != nil || rows[0].status != "accepted" || rows[0].externalID != "classic:user/game-1" {
		t.Fatal(rows, err)
	}
	rows, err = c.decode(ctx, []byte(strings.ReplaceAll(gamePGN, "lichess.org", "chess.com")))
	if err != nil || rows[0].status != "accepted" {
		t.Fatal(rows, err)
	}
	c.Game = "user/../../evil"
	if _, err := c.endpoint(); err != store.ErrInvalid {
		t.Fatal(err)
	}
}

func TestArchive(t *testing.T) {
	c := OnlineCommand{CommandMeta: store.CommandMeta{CommandID: "import_online_0001"}, Source: "chesscom", Learner: "Learner", Month: "2026-03", Page: 2}
	if url, err := c.endpoint(); err != nil || url != "https://api.chess.com/pub/player/learner/games/2026/03" {
		t.Fatal(url, err)
	}
	pgn := strings.ReplaceAll(gamePGN, "lichess.org", "chess.com")
	games := make([]map[string]any, 50)
	games = append(games, map[string]any{"url": "https://www.chess.com/game/live/123", "end_time": 123, "rules": "chess", "pgn": pgn},
		map[string]any{"rules": "chess", "pgn": pgn}, map[string]any{"rules": "chess960", "pgn": pgn})
	data, _ := json.Marshal(map[string]any{"games": games})
	rows, err := c.decode(t.Context(), data)
	if err != nil || len(rows) != 3 || rows[0].status != "accepted" || rows[1].status != "unfinished" || rows[2].status != "variant" {
		t.Fatal(rows, err)
	}
	c.Month = "2026-13"
	if _, err := c.endpoint(); err != store.ErrInvalid {
		t.Fatal(err)
	}
}

func TestFetchBounds(t *testing.T) {
	for _, test := range []struct {
		code int
		body string
		want error
	}{
		{200, gamePGN, nil}, {200, strings.Repeat("x", 1<<20+1), ErrSource}, {302, "", ErrSource}, {404, "", ErrPlayer}, {429, "", ErrThrottle}, {500, "", ErrSource},
	} {
		calls := 0
		s := NewSources(true, "", responder(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Header.Get("Accept") != "application/x-chess-pgn" || r.URL.Host != "lichess.org" {
				t.Fatal("request")
			}
			return &http.Response{StatusCode: test.code, Body: io.NopCloser(strings.NewReader(test.body)), Header: http.Header{"Location": {"https://elsewhere.invalid"}}}, nil
		}))
		for i, want := range []error{test.want, ErrThrottle} {
			if _, err := s.fetch(t.Context(), "lichess", "https://lichess.org/api/games/user/test"); err != want {
				t.Fatal(i, err)
			}
		}
		if calls != 1 || test.code == 429 && time.Until(s.feeds["lichess"].next) < 59*time.Second {
			t.Fatal("cooldown")
		}
	}
}
