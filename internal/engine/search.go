// Package engine exposes bounded searches over replayable standard games.
package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"chess-instructor/internal/chess"
)

const (
	BinarySHA = "0f83d24cc46d2c66c60f16001af5444873bc112b7d028594513426894c12da19"
	Network   = "nn-1a298aa575a0.nnue"
	Version   = "sf19-v1"
)

var (
	ErrInput    = errors.New("invalid search")
	ErrProtocol = errors.New("invalid engine response")
	ErrBusy     = errors.New("engine capacity reached")
)

// QueenEnding is the only nonstandard start admitted for verification and training.
const QueenEnding = "7k/8/5KQ1/8/8/8/8/8 w - - 0 1"

type Request struct {
	Start   string       `json:"start,omitempty"`
	History []chess.Move `json:"history"`
	Profile string       `json:"profile"`
	Root    chess.Move   `json:"root,omitempty"`
	Elo     int          `json:"elo,omitempty"`
}

type Limits struct {
	Nodes   int `json:"nodes"`
	MultiPV int `json:"multiPV"`
}

type Score struct {
	CP    *int   `json:"cp,omitempty"`
	Mate  *int   `json:"mate,omitempty"`
	Bound string `json:"bound"`
}

type Line struct {
	Score
	Depth  int          `json:"depth"`
	Nodes  int          `json:"nodes"`
	PV     []chess.Move `json:"pv"`
	Stable bool         `json:"stable"`
}

type Result struct {
	Version     string        `json:"version"`
	Build       string        `json:"build"`
	Network     string        `json:"network"`
	Request     Request       `json:"request"`
	Limits      Limits        `json:"limits"`
	Perspective chess.Color   `json:"perspective"`
	Terminal    chess.Outcome `json:"terminal,omitempty"`
	Complete    bool          `json:"complete"`
	Lines       []Line        `json:"lines"`
	Best        chess.Move    `json:"best,omitempty"`
}

func replay(start string, moves []chess.Move) (*chess.Game, error) {
	if start == "" {
		start = chess.Start
	}
	g, err := chess.New(start)
	if err != nil {
		return nil, err
	}
	for _, m := range moves {
		if g.Apply("move", m) != nil {
			return nil, ErrInput
		}
	}
	return g, nil
}

func prepare(req Request) (Result, error) {
	var lim Limits
	switch req.Profile {
	case "screen":
		lim = Limits{1500, 1}
	case "critical":
		lim = Limits{30000, 3}
	case "verify":
		lim = Limits{60000, 4}
	case "interactive":
		lim = Limits{12000, 2}
	case "opponent":
		lim = Limits{8000, 1}
	default:
		return Result{}, ErrInput
	}
	if req.Start != "" && (req.Start != QueenEnding || req.Profile != "verify" && req.Profile != "opponent") {
		return Result{}, ErrInput
	}
	if len(req.History) > 512 || req.Elo != 0 && (req.Profile != "opponent" || req.Elo < 1320 || req.Elo > 3190) || req.Profile == "opponent" && req.Root != "" {
		return Result{}, ErrInput
	}
	g, err := replay(req.Start, req.History)
	if err != nil {
		return Result{}, err
	}
	s := g.Snapshot()
	lim.MultiPV = min(lim.MultiPV, len(s.Legal))
	if req.Root != "" {
		if !slices.Contains(s.Legal, req.Root) {
			return Result{}, ErrInput
		}
		lim.MultiPV = 1
	}
	out := Result{Version: Version, Build: BinarySHA, Network: Network, Request: req, Limits: lim, Perspective: "w", Lines: []Line{}}
	if s.Result != "*" {
		out.Terminal = s.Result
		out.Complete = true
	}
	return out, nil
}

// Parse only scored iterations. Ignore informational strings and current-move updates.
func parse(fields []string, black bool) (int, Line, error) {
	var line Line
	index := 0
	invalid := func() (int, Line, error) { return 0, Line{}, ErrProtocol }
	for i := 1; i < len(fields); i++ {
		key := fields[i]
		switch key {
		case "pv":
			if index == 0 || line.Nodes == 0 || line.Depth == 0 || line.Bound == "" || i+1 == len(fields) || len(fields)-i > 257 {
				return invalid()
			}
			for _, m := range fields[i+1:] {
				line.PV = append(line.PV, chess.Move(m))
			}
			return index, line, nil
		case "score":
			if line.Bound != "" || i+2 >= len(fields) {
				return invalid()
			}
			v, err := strconv.Atoi(fields[i+2])
			if err != nil || v < -100000 || v > 100000 {
				return invalid()
			}
			if black {
				v = -v
			}
			switch fields[i+1] {
			case "cp":
				line.CP = &v
			case "mate":
				line.Mate = &v
			default:
				return invalid()
			}
			line.Bound = "exact"
			i += 2
		case "lowerbound", "upperbound":
			if line.Bound != "exact" {
				return invalid()
			}
			if (key == "lowerbound") != black {
				line.Bound = "lower"
			} else {
				line.Bound = "upper"
			}
		case "depth", "multipv", "nodes":
			i++
			if i >= len(fields) {
				return invalid()
			}
			v, err := strconv.Atoi(fields[i])
			if err != nil || v <= 0 {
				return invalid()
			}
			switch key {
			case "depth":
				line.Depth = v
			case "multipv":
				index = v
			case "nodes":
				line.Nodes = v
			}
		}
	}
	return invalid()
}

func consistent(a, b Line) bool {
	if a.Bound != "exact" || b.Bound != "exact" || a.PV[0] != b.PV[0] {
		return false
	}
	if a.CP != nil && b.CP != nil {
		return *a.CP-*b.CP >= -50 && *a.CP-*b.CP <= 50
	}
	return a.Mate != nil && b.Mate != nil && *a.Mate == *b.Mate
}

type iterations map[int]map[int]Line

func (it iterations) finish(out Result, best chess.Move) (Result, error) {
	req := out.Request
	g, err := replay(req.Start, req.History)
	if err != nil || g.Apply("move", best) != nil || req.Root != "" && best != req.Root {
		return Result{}, ErrProtocol
	}
	out.Best = best
	depth := 0
	for d := range it {
		depth = max(depth, d)
	}
	seen := map[chess.Move]bool{}
	for i := 1; i <= out.Limits.MultiPV; i++ {
		line, ok := it[depth][i]
		if !ok {
			continue
		}
		root := line.PV[0]
		if seen[root] || req.Root != "" && root != req.Root {
			return Result{}, ErrProtocol
		}
		seen[root] = true
		if _, err := replay(req.Start, append(slices.Clone(req.History), line.PV...)); err != nil {
			return Result{}, ErrProtocol
		}
		if prev, ok := it[depth-1][i]; ok {
			line.Stable = consistent(prev, line)
		}
		out.Lines = append(out.Lines, line)
	}
	if len(out.Lines) == 0 {
		return Result{}, ErrProtocol
	}
	out.Complete = len(out.Lines) == out.Limits.MultiPV
	if out.Complete && req.Profile != "opponent" && best != out.Lines[0].PV[0] {
		return Result{}, ErrProtocol
	}
	return out, nil
}

func (p *process) search(ctx context.Context, out Result) (Result, error) {
	req := out.Request
	options := fmt.Sprintf("setoption name MultiPV value %d\nsetoption name UCI_LimitStrength value %t\nsetoption name UCI_Elo value %d\nucinewgame", out.Limits.MultiPV, req.Elo != 0, max(req.Elo, 1320))
	if err := p.send(options); err != nil {
		return Result{}, err
	}
	if err := p.ready(ctx); err != nil {
		return Result{}, err
	}
	pos := "position startpos"
	if req.Start == QueenEnding {
		pos = "position fen " + QueenEnding
	}
	if len(req.History) > 0 {
		pos += " moves"
		for _, m := range req.History {
			pos += " " + string(m)
		}
	}
	cmd := fmt.Sprintf("%s\ngo nodes %d", pos, out.Limits.Nodes)
	if req.Root != "" {
		cmd += " searchmoves " + string(req.Root)
	}
	if err := p.send(cmd); err != nil {
		return Result{}, err
	}
	it := iterations{}
	for {
		msg, err := p.read(ctx)
		if err != nil {
			return Result{}, err
		}
		f := strings.Fields(msg)
		if len(f) < 2 {
			return Result{}, ErrProtocol
		}
		switch f[0] {
		case "bestmove":
			return it.finish(out, chess.Move(f[1]))
		case "info":
			if f[1] == "string" || !slices.Contains(f, "score") {
				continue
			}
			idx, line, err := parse(f, len(req.History)%2 == 1)
			if err != nil || idx > out.Limits.MultiPV || line.Depth > 256 {
				return Result{}, ErrProtocol
			}
			if it[line.Depth] == nil {
				it[line.Depth] = map[int]Line{}
			}
			it[line.Depth][idx] = line
		default:
			return Result{}, ErrProtocol
		}
	}
}

// Validate checks the gateway response at the persistence boundary.
func Validate(req Request, out Result) error {
	want, err := prepare(req)
	if err != nil || want.Terminal != "" || out.Terminal != "" || out.Limits != want.Limits || out.Perspective != want.Perspective || out.Build != want.Build || out.Version != want.Version || out.Network != want.Network ||
		req.Start != out.Request.Start || !slices.Equal(req.History, out.Request.History) || req.Root != out.Request.Root || req.Profile != out.Request.Profile || req.Elo != out.Request.Elo ||
		len(out.Lines) == 0 || len(out.Lines) > want.Limits.MultiPV || out.Complete != (len(out.Lines) == want.Limits.MultiPV) {
		return ErrProtocol
	}
	it := iterations{}
	for i, l := range out.Lines {
		if l.Depth <= 0 || l.Depth != out.Lines[0].Depth || l.Nodes <= 0 || len(l.PV) == 0 || (l.CP == nil) == (l.Mate == nil) || (l.Bound != "lower" && l.Bound != "upper" && l.Bound != "exact") {
			return ErrProtocol
		}
		if i == 0 {
			it[l.Depth] = map[int]Line{}
		}
		it[l.Depth][i+1] = l
	}
	_, err = it.finish(want, out.Best)
	return err
}
