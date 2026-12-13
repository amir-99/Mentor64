// Package ingest accepts attested, completed standard-start PGN main lines.
package ingest

import (
	"context"
	"crypto/sha256"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/store"
)

var (
	boundary = regexp.MustCompile(`(?m)^\[Event[ \t]+`)
	tag      = regexp.MustCompile(`^\[([a-zA-Z0-9_]+)[ \t]+"((?:[^"\\]|\\["\\])*)"\]$`)
	token    = regexp.MustCompile(`\{[^{}]*\}|;[^\n]*|\(|\)|\$[0-9]+|[^{}();$\s]+|[{}$]`)
	clock    = regexp.MustCompile(`\[%clk ([0-9]{1,3}:[0-5][0-9]:[0-5][0-9](?:\.[0-9]+)?)\]`)
	number   = regexp.MustCompile(`^([0-9]+)(\.\.\.|\.)`)
)

type record struct {
	provider, externalID string
	raw                  string
	headers              map[string]string
	clocks               map[int]string
	color                chess.Color
	positions            []string
	game                 chess.Snapshot
	digest               [32]byte
	status               string
}

func parse(ctx context.Context, text, learner string) ([]record, error) {
	return parsePGN(ctx, text, learner, "")
}

func parsePGN(ctx context.Context, text, learner, provider string) ([]record, error) {
	if len(text) > 1<<20 || !utf8.ValidString(text) || strings.ContainsRune(text, 0) || strings.TrimSpace(text) == "" || len(learner) > 128 || strings.TrimSpace(learner) == "" {
		return nil, store.ErrInvalid
	}
	starts := boundary.FindAllStringIndex(text, 51)
	if len(starts) > 50 {
		return nil, store.ErrInvalid
	}
	offsets := []int{0}
	for _, loc := range starts {
		if loc[0] > 0 && strings.TrimSpace(text[:loc[0]]) != "" {
			offsets = append(offsets, loc[0])
		}
	}
	if len(offsets) > 50 {
		return nil, store.ErrInvalid
	}
	offsets = append(offsets, len(text))
	var rows []record
	for i, start := range offsets[:len(offsets)-1] {
		r := record{provider: provider, raw: text[start:offsets[i+1]], headers: map[string]string{}, clocks: map[int]string{}}
		r.status = r.validate(ctx, strings.TrimSpace(learner))
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func (r *record) validate(ctx context.Context, learner string) string {
	body := strings.TrimSpace(strings.TrimPrefix(r.raw, "\ufeff"))
	for strings.HasPrefix(body, "[") {
		line, rest, _ := strings.Cut(body, "\n")
		pair := tag.FindStringSubmatch(strings.TrimSpace(line))
		if pair == nil || len(pair[2]) > 512 {
			return "malformed"
		}
		key := strings.ToLower(pair[1])
		if _, exists := r.headers[key]; exists {
			return "malformed"
		}
		r.headers[key] = pair[2]
		body = strings.TrimSpace(rest)
	}
	h := r.headers
	standardFEN := h["fen"] == chess.Start
	customStart := h["fen"] != "" && !standardFEN
	customSetup := h["setup"] != "" && h["setup"] != "0" && !(standardFEN && h["setup"] == "1")
	if customStart || customSetup || h["variant"] != "" && !strings.EqualFold(h["variant"], "standard") {
		return "variant"
	}
	if h["result"] == "*" || strings.EqualFold(h["termination"], "unterminated") {
		return "unfinished"
	}
	if h["result"] != "1-0" && h["result"] != "0-1" && h["result"] != "1/2-1/2" {
		return "malformed"
	}
	white, black := strings.EqualFold(h["white"], learner), strings.EqualFold(h["black"], learner)
	if white == black {
		return "unknown_player"
	}
	r.color = "w"
	if black {
		r.color = "b"
	}
	g, _ := chess.New(chess.Start)
	r.positions = []string{chess.Start}
	depth, ended := 0, false
	var normalized strings.Builder
	for _, word := range token.FindAllString(body, -1) {
		if ctx.Err() != nil {
			return "malformed"
		}
		ply := len(r.positions) - 1
		switch word[0] {
		case '{', ';':
			if word == "{" {
				return "malformed"
			}
			if m := clock.FindStringSubmatch(word); depth == 0 && ply > 0 && m != nil {
				r.clocks[ply] = m[1]
			}
			continue
		case '(':
			if ended || ply == 0 {
				return "malformed"
			}
			depth++
			continue
		case ')':
			depth--
			if depth < 0 {
				return "malformed"
			}
			continue
		case '$':
			if word == "$" || ended || ply == 0 {
				return "malformed"
			}
			continue
		}
		if depth != 0 {
			continue
		}
		if ended {
			return "malformed"
		}
		if word == "*" {
			return "unfinished"
		}
		if word == h["result"] {
			ended = true
			continue
		}
		if prefix := number.FindStringSubmatch(word); prefix != nil {
			if prefix[1] != strconv.Itoa(ply/2+1) || (prefix[2] == "...") != (ply%2 == 1) {
				return "malformed"
			}
			word = strings.TrimPrefix(word, prefix[0])
			if word == "" {
				continue
			}
		}
		if ply >= 512 || g.PlaySAN(strings.TrimRight(word, "!?")) != nil {
			return "malformed"
		}
		r.game = g.Snapshot()
		r.positions = append(r.positions, r.game.FEN)
		normalized.WriteString(string(r.game.History[ply].UCI) + " ")
	}
	if depth != 0 || !ended || len(r.game.History) == 0 || r.game.Result != "*" && string(r.game.Result) != h["result"] {
		return "malformed"
	}
	r.digest = sha256.Sum256([]byte(normalized.String() + h["result"] + " " + string(r.color)))
	return "accepted"
}
