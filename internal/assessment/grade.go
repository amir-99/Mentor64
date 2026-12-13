// Package assessment grades concrete match decisions without model judgments.
package assessment

import (
	"chess-instructor/internal/chess"
	"chess-instructor/internal/knowledge"
)

type Result struct {
	Concept string `json:"concept"`
	Success bool   `json:"success"`
	Mode    string `json:"mode"`
}

// Only an unseen reserved position can measure independent transfer.
func Grade(fen string, played, candidate chess.Move, guided, eligible bool) (Result, error) {
	r := Result{Mode: "practice"}
	if guided {
		r.Mode = "assisted"
	} else if eligible {
		r.Mode = "independent"
	}
	objective := knowledge.Concept{Start: fen, Task: "mate"}
	mate, err := objective.Outcome(candidate)
	if err != nil {
		return Result{}, err
	}
	if mate {
		r.Concept = "mating-patterns"
		r.Success, err = objective.Outcome(played)
		return r, err
	}
	objective.Task = "avoid-mate"
	safe, err := objective.Outcome(played)
	if err != nil {
		return Result{}, err
	}
	if !safe {
		if possible, err := objective.Outcome(candidate); err != nil {
			return Result{}, err
		} else if possible {
			r.Concept = "king-safety"
		}
	}
	return r, nil
}
