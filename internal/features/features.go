// Package features describes observable board geometry. It never predicts a
// forced gain. Only the side to move can have a legal hanging-piece capture.
package features

import (
	"fmt"
	"slices"
	"strings"

	"chess-instructor/internal/chess"
)

type Observation struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Confidence string   `json:"confidence"`
	Squares    []string `json:"squares"`
	Pieces     []string `json:"pieces"`
}

type board [64]byte

func square(i int) string { return string([]byte{byte('a' + i%8), byte('8' - i/8)}) }
func white(p byte) bool   { return p < 'a' }
func abs(n int) int       { return max(n, -n) }
func sign(n int) int      { return min(1, max(-1, n)) }

// ray returns the number of blockers and the lone blocker for slider pins.
// A negative count means the target is off the piece's attack pattern.
func (b board) ray(from, to int) (int, int) {
	dx, dy := to%8-from%8, to/8-from/8
	x, y := abs(dx), abs(dy)
	if from == to {
		return -1, 0
	}
	switch b[from] | 32 {
	case 'p':
		step := 1
		if white(b[from]) {
			step = -1
		}
		if dy == step && x == 1 {
			return 0, 0
		}
	case 'n':
		if x*y == 2 {
			return 0, 0
		}
	case 'k':
		if max(x, y) == 1 {
			return 0, 0
		}
	case 'b', 'q', 'r':
		kind := b[from] | 32
		if (x == y && kind != 'r') || ((x == 0 || y == 0) && kind != 'b') {
			step := sign(dy)*8 + sign(dx)
			n, last := 0, 0
			for i := from + step; i != to; i += step {
				if b[i] != 0 {
					n++
					last = i
				}
			}
			return n, last
		}
	}
	return -1, 0
}

func (b board) defended(from, target int) bool {
	b[from] = 0
	for i, p := range b {
		if p != 0 && white(p) == white(b[target]) {
			if n, _ := b.ray(i, target); n == 0 {
				return true
			}
		}
	}
	return false
}

func Detect(fen, source string) []Observation {
	out := []Observation{}
	g, err := chess.New(fen)
	if err != nil || source == "" {
		return out
	}
	snap := g.Snapshot()
	var b board
	pos := 0
	for _, p := range strings.Split(fen, " ")[0] {
		switch {
		case p == '/':
		case p >= '1' && p <= '8':
			pos += int(p - '0')
		default:
			b[pos] = byte(p)
			pos++
		}
	}
	add := func(kind, confidence string, indices ...int) {
		o := Observation{ID: fmt.Sprintf("%s/%s/%d", source, kind, len(out)), Kind: kind, Confidence: confidence}
		for _, i := range indices {
			o.Squares = append(o.Squares, square(i))
			o.Pieces = append(o.Pieces, string(b[i]))
		}
		out = append(out, o)
	}
	for from, p := range b {
		if p == 0 {
			continue
		}
		targets := []int{from}
		for to, victim := range b {
			if victim == 0 || white(p) == white(victim) {
				continue
			}
			n, block := b.ray(from, to)
			if n == 1 && victim|32 == 'k' && white(b[block]) == white(victim) {
				add("pin", "observed", from, block, to)
			}
			if n != 0 {
				continue
			}
			if victim|32 != 'p' {
				targets = append(targets, to)
			}
			if victim|32 == 'k' {
				if white(victim) == (snap.Turn == "w") {
					add("check", "observed", from, to)
				}
				continue
			}
			if white(p) == (snap.Turn == "w") && !b.defended(from, to) {
				prefix := square(from) + square(to)
				if slices.ContainsFunc(snap.Legal, func(m chess.Move) bool { return strings.HasPrefix(string(m), prefix) }) {
					add("hanging", "tentative", from, to)
				}
			}
		}
		if len(targets) >= 3 && p|32 != 'k' {
			add("fork", "tentative", targets...)
		}
	}
	return out
}
