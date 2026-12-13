package knowledge

import (
	"chess-instructor/internal/chess"
	"slices"
)

// Outcome tests the stated objective, including solutions beyond the examples.
func (c Concept) Outcome(move chess.Move) (bool, error) {
	g, err := c.Position()
	if err != nil || g.Apply("move", move) != nil {
		return false, chess.ErrIllegal
	}
	pos := g.Snapshot()
	switch c.Task {
	case "recall":
		return slices.Contains(c.Examples, move), nil
	case "mate":
		return pos.Reason == "Checkmate", nil
	case "avoid-mate":
		for _, reply := range pos.Legal {
			line, err := chess.New(pos.FEN)
			if err != nil || line.Apply("move", reply) != nil {
				return false, chess.ErrIllegal
			}
			if line.Snapshot().Reason == "Checkmate" {
				return false, nil
			}
		}
		return true, nil
	}
	return false, ErrCatalog
}
