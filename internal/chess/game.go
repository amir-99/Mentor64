// Package chess is the authority for practice rules and notation.
package chess

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	rules "github.com/corentings/chess/v2"
)

const Start = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

var ErrIllegal = errors.New("illegal action")

type Move string
type Outcome string
type Color string
type Ply struct {
	UCI Move   `json:"uci"`
	SAN string `json:"san"`
}
type Snapshot struct {
	FEN      string  `json:"fen"`
	Turn     Color   `json:"turn"`
	Result   Outcome `json:"result"`
	Reason   string  `json:"reason"`
	Legal    []Move  `json:"legal"`
	History  []Ply   `json:"history"`
	CanClaim bool    `json:"canClaim"`
}
type Game struct {
	game    *rules.Game
	history []Ply
	visits  map[string]int
	count   int
	result  Outcome
	reason  string
}

// Reject malformed and non-ASCII ranks before the library indexes its piece table.
var fenPattern = regexp.MustCompile(`^[prnbqkPRNBQK1-8/]+ [wb] (-|K?Q?k?q?) (-|[a-h][36]) [0-9]+ [1-9][0-9]*$`)

func New(start string) (*Game, error) {
	if len(start) > 128 || !fenPattern.MatchString(start) {
		return nil, ErrIllegal
	}
	placement, _, _ := strings.Cut(start, " ")
	if strings.Count(placement, "K") != 1 || strings.Count(placement, "k") != 1 {
		return nil, ErrIllegal
	}
	opt, err := rules.FEN(start)
	if err != nil {
		return nil, err
	}
	g := &Game{game: rules.NewGame(rules.IgnoreFivefoldRepetitionDraw(), opt), visits: map[string]int{}, history: []Ply{}}
	if g.game.FEN() != start {
		return nil, ErrIllegal
	}
	g.evaluate()
	return g, nil
}

func (g *Game) Identity() string {
	// A pinned pawn cannot take en passant, so the target cannot distinguish repetitions.
	fields := strings.Fields(g.game.FEN())
	if fields[3] != "-" {
		fields[3] = "-"
		for _, m := range g.game.ValidMoves() {
			if m.HasTag(rules.EnPassant) {
				fields[3] = m.S2().String()
				break
			}
		}
	}
	return strings.Join(fields[:4], " ")
}
func (g *Game) evaluate() {
	key := g.Identity()
	g.visits[key]++
	g.count = g.visits[key]
	g.result = Outcome(g.game.Outcome())
	switch g.game.Method() {
	case rules.Checkmate:
		g.reason = "Checkmate"
	case rules.Stalemate:
		g.reason = "Stalemate"
	case rules.SeventyFiveMoveRule:
		g.reason = "75-move rule"
	case rules.InsufficientMaterial:
		g.reason = "Insufficient material"
	default:
		if g.count >= 5 {
			g.result = "1/2-1/2"
			g.reason = "Fivefold repetition"
		}
	}
}

func (g *Game) canClaim() bool {
	return g.result == "*" && (g.count >= 3 || g.game.Position().HalfMoveClock() >= 100)
}

func (g *Game) Snapshot() Snapshot {
	legal := []Move{}
	if g.result == "*" {
		for _, m := range g.game.ValidMoves() {
			legal = append(legal, Move(m.String()))
		}
	}
	return Snapshot{g.game.FEN(), Color(g.game.Position().Turn().String()), g.result, g.reason, legal, g.history, g.canClaim()}
}

func (g *Game) Apply(action string, uci Move) error {
	if g.result != "*" || (action != "move" && uci != "") {
		return ErrIllegal
	}
	switch action {
	case "claim":
		if !g.canClaim() {
			return ErrIllegal
		}
		g.result = "1/2-1/2"
		g.reason = "50-move rule"
		if g.count >= 3 {
			g.reason = "Threefold repetition"
		}
	case "resign":
		g.lose("Resignation")
	case "move":
		for _, m := range g.game.ValidMoves() {
			if Move(m.String()) != uci {
				continue
			}
			san := rules.AlgebraicNotation{}.Encode(g.game.Position(), &m)
			if err := g.game.Move(&m, nil); err != nil {
				return ErrIllegal
			}
			g.history = append(g.history, Ply{uci, san})
			g.evaluate()
			return nil
		}
		return ErrIllegal
	default:
		return ErrIllegal
	}
	return nil
}

func (g *Game) lose(reason string) {
	g.result = "0-1"
	if g.game.Position().Turn() == rules.Black {
		g.result = "1-0"
	}
	g.reason = reason
}

// Flag is a clock operation, never an action accepted from a player.
func (g *Game) Flag() error {
	if g.result != "*" {
		return ErrIllegal
	}
	p := g.game.Position()
	minors, helpers := 0, 0
	for _, piece := range p.Board().SquareMap() {
		if piece.Type() == rules.King {
			continue
		}
		if piece.Color() == p.Turn() {
			helpers++
			continue
		}
		switch piece.Type() {
		case rules.Bishop, rules.Knight:
			minors++
		default:
			g.lose("Timeout")
			return nil
		}
	}
	if minors == 0 || (minors == 1 && helpers == 0) {
		g.reason = "Timeout without mating material"
		g.result = "1/2-1/2"
	} else {
		g.lose("Timeout")
	}
	return nil
}

// PGN returns the main line with the authoritative result.
func (g *Game) PGN() string {
	g.game.AddTagPair("Result", string(g.result))
	text := g.game.String()
	return strings.TrimSuffix(strings.TrimSpace(text), string(g.game.Outcome())) + string(g.result)
}

// ReadPGN accepts the unannotated, standard-start main lines emitted by
// practice. Each SAN token must identify a legal move, including disambiguation.
// External imports, variations and annotated games belong to the ingestion step.
func ReadPGN(text string) (*Game, error) {
	if len(text) > 1<<20 {
		return nil, ErrIllegal
	}
	text = strings.TrimSpace(text)
	var result string
	for strings.HasPrefix(text, "[") {
		line, rest, ok := strings.Cut(text, "\n")
		if !ok {
			return nil, ErrIllegal
		}
		key, value, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok || key == "[FEN" || key == "[SetUp" || !strings.HasPrefix(value, `"`) || !strings.HasSuffix(value, `"]`) {
			return nil, ErrIllegal
		}
		if key == "[Result" {
			result = strings.TrimSuffix(strings.TrimPrefix(value, `"`), `"]`)
		}
		text = strings.TrimSpace(rest)
	}
	tokens := strings.Fields(text)
	if len(tokens) == 0 {
		return nil, ErrIllegal
	}
	end := tokens[len(tokens)-1]
	if result != "" && result != end {
		return nil, ErrIllegal
	}
	g, err := New(Start)
	if err != nil {
		return nil, err
	}
	for _, token := range tokens[:len(tokens)-1] {
		if len(g.history)%2 == 0 {
			prefix := strconv.Itoa(len(g.history)/2+1) + "."
			if strings.HasPrefix(token, prefix) {
				token = strings.TrimPrefix(token, prefix)
				if token == "" {
					continue
				}
			}
		}
		if err := g.PlaySAN(token); err != nil {
			return nil, err
		}
	}
	if string(g.result) != end {
		if g.result != "*" || (end != "1-0" && end != "0-1" && end != "1/2-1/2") {
			return nil, ErrIllegal
		}
		g.RecordResult(Outcome(end))
	}
	return g, nil
}

func (g *Game) PlaySAN(san string) error {
	for _, m := range g.game.ValidMoves() {
		if (rules.AlgebraicNotation{}).Encode(g.game.Position(), &m) == san {
			return g.Apply("move", Move(m.String()))
		}
	}
	return ErrIllegal
}

// RecordResult restores the verified result of a completed external game.
func (g *Game) RecordResult(result Outcome) {
	if g.result == "*" && (result == "1-0" || result == "0-1" || result == "1/2-1/2") {
		g.result = result
		g.reason = "Recorded result"
	}
}
