// Package match owns timed play independently of transport and engine calls.
package match

import (
	"slices"
	"time"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/practice"
	"chess-instructor/internal/store"
)

type Config struct {
	Mode       string      `json:"mode"`
	Color      chess.Color `json:"color"`
	Difficulty string      `json:"difficulty"`
	Seconds    int32       `json:"seconds"`
	Branch     string      `json:"branch,omitempty"`
}
type State struct {
	Config
	Board     practice.Board `json:"board"`
	White     int64          `json:"whiteMs"`
	Black     int64          `json:"blackMs"`
	Stamp     int64          `json:"stamp"`
	Suspended bool           `json:"suspended"`
}

func New(id string, c Config, g *chess.Game, now time.Time) (State, error) {
	b := g.Snapshot()
	if c.Mode != "guided" && c.Mode != "exam" || c.Mode == "exam" && c.Branch != "" ||
		(c.Color != "w" && c.Color != "b") || !slices.Contains([]int32{60, 180, 300, 600}, c.Seconds) ||
		!slices.Contains([]string{"easy", "medium", "hard"}, c.Difficulty) || b.Result != "*" || len(b.History) > 400 {
		return State{}, store.ErrInvalid
	}
	ms := int64(c.Seconds) * 1000
	return State{Config: c, Board: practice.Board{ID: id, Snapshot: b}, White: ms, Black: ms, Stamp: now.UnixMilli()}, nil
}
func (s State) Active() bool { return !s.Suspended && s.Board.Result == "*" }
func (s State) Remaining() int64 {
	if s.Board.Turn == "w" {
		return s.White
	}
	return s.Black
}
func (s State) History() []chess.Move {
	moves := make([]chess.Move, len(s.Board.History))
	for i, p := range s.Board.History {
		moves[i] = p.UCI
	}
	return moves
}

// Advance debits the active clock before accepting a move. Negative or
// unverifiably large recovery intervals suspend the game without scoring it.
func (s State) Advance(start, action string, move chess.Move, now time.Time) (State, error) {
	if !s.Active() {
		return State{}, store.ErrConflict
	}
	elapsed := now.UnixMilli() - s.Stamp
	s.Board.Revision++
	if elapsed < 0 || elapsed > int64(24*time.Hour/time.Millisecond) {
		s.Suspended = true
		return s, nil
	}
	g, err := chess.New(start)
	if err != nil {
		return State{}, err
	}
	for _, m := range s.History() {
		if g.Apply("move", m) != nil {
			return State{}, chess.ErrIllegal
		}
	}
	if g.Snapshot().FEN != s.Board.FEN {
		return State{}, store.ErrConflict
	}
	s.Stamp = now.UnixMilli()
	remaining := max(0, s.Remaining()-elapsed)
	if s.Board.Turn == "w" {
		s.White = remaining
	} else {
		s.Black = remaining
	}
	if remaining == 0 {
		err = g.Flag()
	} else {
		err = g.Apply(action, move)
	}
	if err != nil {
		return State{}, err
	}
	s.Board.Snapshot = g.Snapshot()
	if len(s.Board.History) >= 512 && s.Board.Result == "*" {
		s.Suspended = true
	}
	return s, nil
}
