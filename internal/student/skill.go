// Package student replays source-linked learner evidence under a fixed policy.
package student

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
)

const Policy = "skills-v1"

type Event struct {
	ID, Concept, Control, Mode string
	At                         time.Time
	Success, Delayed           bool
}
type Observation struct {
	ID      string    `json:"id"`
	Mode    string    `json:"mode"`
	At      time.Time `json:"at"`
	Success bool      `json:"success"`
	Delayed bool      `json:"delayed"`
}

type Skill struct {
	Observations       []Observation `json:"observations,omitempty"`
	Concept            string        `json:"concept"`
	Control            string        `json:"control"`
	Sources            []string      `json:"sources"`
	Last               time.Time     `json:"last"`
	Score              int           `json:"score"`
	Samples            int           `json:"samples"`
	Assisted           int           `json:"assisted"`
	Independent        int           `json:"independent"`
	IndependentCorrect int           `json:"independentCorrect"`
	Delayed            int           `json:"delayed"`
	DelayedCorrect     int           `json:"delayedCorrect"`
	Misses             int           `json:"misses"`
	Confidence         string        `json:"confidence"`
	Mastery            bool          `json:"mastery"`
}
type Profile struct {
	Available  bool    `json:"available"`
	Policy     string  `json:"policy"`
	Skills     []Skill `json:"skills"`
	Diagnostic *Task   `json:"diagnostic,omitempty"`
}

func Replay(now time.Time, input []Event) []Skill {
	return replay(now, input, false)
}

// Include individual results only for the progress view. Course snapshots
// retain their compact source IDs.
func replay(now time.Time, input []Event, details bool) []Skill {
	events := slices.Clone(input)
	slices.SortFunc(events, func(a, b Event) int { return cmp.Or(a.At.Compare(b.At), cmp.Compare(a.ID, b.ID)) })
	type total struct {
		Skill
		weight, correct int
	}
	groups := map[[2]string]*total{}
	seen := map[string]bool{}
	skills := []Skill{}
	for _, e := range events {
		if seen[e.ID] || e.At.After(now) {
			continue
		}
		seen[e.ID] = true
		key := [2]string{e.Concept, e.Control}
		t := groups[key]
		if t == nil {
			t = &total{Skill: Skill{Concept: e.Concept, Control: e.Control, Confidence: "low"}}
			groups[key] = t
		}
		t.Last = e.At.UTC()
		t.Sources = append(t.Sources, e.ID)
		if details {
			t.Observations = append(t.Observations, Observation{e.ID, e.Mode, e.At.UTC(), e.Success, e.Mode == "practice" && e.Delayed})
		}
		t.Samples++
		weight := 8
		if now.Sub(e.At) > 30*24*time.Hour {
			weight /= 2
		}
		switch e.Mode {
		case "practice":
			if e.Delayed {
				t.Delayed++
				if e.Success {
					t.DelayedCorrect++
				}
			}
		case "assisted":
			weight /= 4
			t.Assisted++
		case "independent":
			t.Independent++
			if e.Success {
				t.IndependentCorrect++
			}
		}
		t.weight += weight
		if e.Success {
			t.correct += weight
		} else {
			t.Misses++
		}
	}
	for _, t := range groups {
		t.Score = t.correct * 100 / t.weight
		if t.Samples-t.Assisted >= 3 {
			t.Confidence = "medium"
		}
		if t.Independent >= 5 {
			t.Confidence = "high"
			t.Mastery = t.Score >= 80 && t.IndependentCorrect*5 >= t.Independent*4
		}
		skills = append(skills, t.Skill)
	}
	slices.SortFunc(skills, func(a, b Skill) int {
		return cmp.Or(cmp.Compare(a.Concept, b.Concept), cmp.Compare(a.Control, b.Control))
	})
	return skills
}

func Allowed(ctx context.Context, q *store.Queries, owner int64) error {
	_, err := q.AllowAssistance(ctx, owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return account.ErrForbidden
	}
	return err
}
func Skills(ctx context.Context, q *store.Queries, owner int64) ([]Skill, error) {
	return skillsFor(ctx, q, owner, false)
}
func skillsFor(ctx context.Context, q *store.Queries, owner int64, details bool) ([]Skill, error) {
	if err := Allowed(ctx, q, owner); err != nil {
		return nil, err
	}
	rows, err := q.LearningHistory(ctx, owner)
	if err != nil {
		return nil, err
	}
	events := make([]Event, len(rows))
	for i, r := range rows {
		events[i] = Event{r.SourceID, r.Concept, r.Control, r.Mode, r.OccurredAt.Time, r.Success, r.Delayed}
	}
	return replay(time.Now(), events, details), nil
}
