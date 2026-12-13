package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OnlineCommand never accepts a URL or caller-supplied PGN.
type OnlineCommand struct {
	store.CommandMeta
	Source  string `json:"source"`
	Learner string `json:"learner"`
	Rights  bool   `json:"rights"`
	Limit   int    `json:"limit,omitempty"`
	Game    string `json:"game,omitempty"`
	Month   string `json:"month,omitempty"`
	Page    int    `json:"page,omitempty"`
}

var (
	ErrSource   = errors.New("game source unavailable")
	ErrPlayer   = errors.New("player or game not found")
	ErrThrottle = errors.New("game source throttled")
	username    = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)
	classicGame = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}/[a-zA-Z0-9_-]{1,128}$`)
	lichessSite = regexp.MustCompile(`^https://lichess\.org/[a-zA-Z0-9]{8}$`)
	chessLink   = regexp.MustCompile(`^https://www\.chess\.com/game/(live|daily)/[0-9]+$`)
)

type Sources struct {
	enabled bool
	client  http.Client
	feeds   map[string]*feed
}

// Each provider has its own single request slot and cooldown.
type feed struct {
	sync.Mutex
	next time.Time
}

// NewSources enables the supported online sources. The legacy approval-file
// argument is ignored and retained only so existing callers keep compiling.
func NewSources(enabled bool, _ string, transport http.RoundTripper) *Sources {
	return &Sources{
		enabled: enabled,
		client: http.Client{
			Transport:     transport,
			Timeout:       6 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		feeds: map[string]*feed{"lichess": {}, "classic": {}, "chesscom": {}},
	}
}

func (s *Sources) Available(source string) bool {
	return s.enabled && s.feeds[source] != nil
}

func (c OnlineCommand) endpoint() (string, error) {
	if !c.Valid() || c.Revision != 0 || len(c.Learner) > 128 || strings.TrimSpace(c.Learner) == "" {
		return "", store.ErrInvalid
	}
	switch c.Source {
	case "lichess":
		if !username.MatchString(c.Learner) || c.Limit < 1 || c.Limit > 50 || c.Game != "" || c.Month != "" || c.Page != 0 {
			return "", store.ErrInvalid
		}
		return "https://lichess.org/api/games/user/" + c.Learner + "?finished=true&ongoing=false&clocks=true&opening=true&perfType=ultraBullet,bullet,blitz,rapid,classical,correspondence&max=" + strconv.Itoa(c.Limit), nil
	case "classic":
		if !classicGame.MatchString(c.Game) || c.Month != "" || c.Page != 0 || c.Limit != 0 {
			return "", store.ErrInvalid
		}
		return "https://classicchess.com/api/v1/public/imported-games/" + c.Game + "/pgn/", nil
	case "chesscom":
		month, err := time.Parse("2006-01", c.Month)
		if err != nil || !username.MatchString(c.Learner) || c.Game != "" || c.Page < 1 || c.Page > 1000 || c.Limit != 0 {
			return "", store.ErrInvalid
		}
		return "https://api.chess.com/pub/player/" + strings.ToLower(c.Learner) + "/games/" + month.Format("2006/01"), nil
	}
	return "", store.ErrInvalid
}

func (s *Sources) Import(ctx context.Context, pool *pgxpool.Pool, owner int64, c OnlineCommand) ([]Result, error) {
	if !c.Rights || !s.Available(c.Source) {
		return nil, account.ErrForbidden
	}
	endpoint, err := c.endpoint()
	if err != nil {
		return nil, err
	}
	replay, err := store.Replayed(ctx, store.New(pool), owner, c.CommandMeta, "import", c)
	if err != nil {
		return nil, err
	}
	if replay {
		return resultsFor(ctx, pool, owner, c.CommandMeta)
	}
	data, err := s.fetch(ctx, c.Source, endpoint)
	if err != nil {
		return nil, err
	}
	records, err := c.decode(ctx, data)
	if err != nil {
		return nil, err
	}
	return save(ctx, pool, owner, c.CommandMeta, c, records)
}

func (s *Sources) fetch(ctx context.Context, source, endpoint string) ([]byte, error) {
	if !s.Available(source) {
		return nil, account.ErrForbidden
	}
	f := s.feeds[source]
	if !f.TryLock() {
		return nil, ErrThrottle
	}
	defer f.Unlock()
	if time.Now().Before(f.next) {
		return nil, ErrThrottle
	}
	f.next = time.Now().Add(time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, ErrSource
	}
	req.Header.Set("User-Agent", "Mentor64/1.0 (completed game import)")
	req.Header.Set("Accept", "application/x-chess-pgn")
	maxBytes := int64(1 << 20)
	if source == "classic" {
		req.Header.Set("Accept", "text/plain")
	}
	if source == "chesscom" {
		req.Header.Set("Accept", "application/json")
		maxBytes = 16 << 20 // Monthly JSON envelope. Selected PGNs still share 1 MiB.
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, ErrSource
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 404:
		return nil, ErrPlayer
	case 429:
		delay := time.Minute
		if source == "classic" {
			delay = 15 * time.Minute
		}
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds > 0 && seconds <= 86400 {
			delay = max(delay, time.Duration(seconds)*time.Second)
		}
		f.next = time.Now().Add(delay)
		return nil, ErrThrottle
	case 200:
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
		if err == nil && int64(len(data)) <= maxBytes {
			return data, nil
		}
	}
	return nil, ErrSource
}

func (c OnlineCommand) decode(ctx context.Context, data []byte) ([]record, error) {
	if c.Source == "chesscom" {
		return c.archive(ctx, data)
	}
	if strings.TrimSpace(string(data)) == "" && c.Source == "lichess" {
		return nil, nil
	}
	rows, err := parsePGN(ctx, string(data), c.Learner, c.Source)
	if err != nil || c.Source == "classic" && len(rows) != 1 || c.Source == "lichess" && len(rows) > c.Limit {
		return nil, ErrSource
	}
	for i, r := range rows {
		if c.Source == "classic" {
			rows[i].externalID = "classic:" + c.Game
		} else if site := r.headers["site"]; lichessSite.MatchString(site) {
			rows[i].externalID = site
		} else if r.status == "accepted" {
			rows[i].status = "malformed"
		}
	}
	return rows, nil
}

// Chess.com archives are in ascending end-time order. Page offsets stay
// stable as newly completed games are appended to the current month.
func (c OnlineCommand) archive(ctx context.Context, data []byte) ([]record, error) {
	var month struct {
		Games []struct {
			URL, PGN, Rules string
			End             int64 `json:"end_time"`
		}
	}
	if json.Unmarshal(data, &month) != nil || month.Games == nil {
		return nil, ErrSource
	}
	var rows []record
	total := 0
	start := min((c.Page-1)*50, len(month.Games))
	for _, g := range month.Games[start:min(start+50, len(month.Games))] {
		total += len(g.PGN)
		if total > 1<<20 {
			return nil, ErrSource
		}
		r := record{status: "malformed"}
		switch {
		case g.Rules != "chess":
			r.status = "variant"
		case g.End <= 0:
			r.status = "unfinished"
		case chessLink.MatchString(g.URL):
			parsed, err := parsePGN(ctx, g.PGN, c.Learner, c.Source)
			if err == nil && len(parsed) == 1 {
				r = parsed[0]
				r.externalID = g.URL
			}
		}
		rows = append(rows, r)
	}
	return rows, ctx.Err()
}
