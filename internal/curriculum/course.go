// Package curriculum selects prerequisite-complete, time-bounded courses.
package curriculum

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"chess-instructor/internal/engine"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Item struct {
	Concept   string   `json:"concept"`
	Version   int      `json:"version"`
	Objective string   `json:"objective"`
	Minutes   int      `json:"minutes"`
	Reason    string   `json:"reason"`
	Evidence  []string `json:"evidence"`
}
type Plan struct {
	Revision int32           `json:"revision"`
	Goal     string          `json:"goal"`
	Budget   int             `json:"budget"`
	Minutes  int             `json:"minutes"`
	Policy   string          `json:"policy"`
	Skills   student.Profile `json:"baseline"`
	Items    []Item          `json:"items"`
}
type Command struct {
	store.CommandMeta
	Confirm bool   `json:"confirm"`
	Source  string `json:"source,omitempty"`
}
type Service struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
}
type candidate struct {
	item Item
	rank int
}

func Build(catalog knowledge.Catalog, skills []student.Skill, goal string, minutes int) Plan {
	return build(catalog, skills, goal, minutes, "")
}

// An explicit practice choice is considered first, with the same prerequisite
// and time limits. It does not change the stored goal or skill evidence.
func build(catalog knowledge.Catalog, skills []student.Skill, goal string, minutes int, source string) Plan {
	plan := Plan{Goal: goal, Budget: minutes, Policy: "course-v1", Skills: student.Profile{Available: len(catalog) > 0, Policy: student.Policy, Skills: skills}, Items: []Item{}}
	candidates := map[string]candidate{}
	for id, c := range catalog {
		item := Item{id, c.Version, c.Objective, c.Minutes, "starter", []string{}}
		rank := 0
		for _, word := range strings.FieldsFunc(strings.ToLower(goal), func(r rune) bool { return r < 'a' || r > 'z' }) {
			if len(word) >= 4 && strings.Contains(strings.ToLower(c.Objective+" "+id), strings.TrimSuffix(word, "s")) {
				rank += 250
				item.Reason = "goal"
				break
			}
		}
		for _, s := range skills {
			if s.Concept != id || s.Misses == 0 || s.Mastery {
				continue
			}
			impact := 1
			if c.Task == "avoid-mate" {
				impact = 3
			}
			confidence := map[string]int{"low": 1, "medium": 2, "high": 3}[s.Confidence]
			rank += impact * confidence * s.Misses * (101 - s.Score)
			item.Reason = "review"
			item.Evidence = append(item.Evidence, s.Sources...)
		}
		candidates[id] = candidate{item, rank}
	}
	ids := slices.SortedFunc(maps.Keys(candidates), func(a, b string) int {
		return cmp.Or(cmp.Compare(candidates[b].rank, candidates[a].rank), cmp.Compare(a, b))
	})
	if source != "" {
		const concept = "king-safety"
		parts := strings.Split(source, "/")
		pick, ok := candidates[concept]
		if !ok || catalog[concept].Task != "avoid-mate" || len(parts) != 3 || parts[1] != engine.Version || !slices.Contains(pick.item.Evidence, source) {
			return plan
		}
		pick.item.Evidence = []string{source}
		candidates[concept] = pick
		ids = append([]string{concept}, slices.DeleteFunc(ids, func(id string) bool { return id == concept })...)
	}
	selected := map[string]bool{}
	for _, id := range ids {
		next := maps.Clone(selected)
		pending := []Item{}
		cost := 0
		var collect func(string)
		collect = func(key string) {
			if next[key] {
				return
			}
			next[key] = true
			for _, prereq := range catalog[key].Prerequisites {
				collect(prereq)
			}
			item := candidates[key].item
			if key != id && item.Reason == "starter" {
				item.Reason = "prerequisite"
			}
			pending = append(pending, item)
			cost += item.Minutes
		}
		collect(id)
		if plan.Minutes+cost <= minutes {
			plan.Minutes += cost
			plan.Items = append(plan.Items, pending...)
			selected = next
		}
	}
	return plan
}

func Read(ctx context.Context, q *store.Queries, owner int64, rev int32) (Plan, error) {
	var plan Plan
	if err := student.Allowed(ctx, q, owner); err != nil {
		return plan, err
	}
	if rev == 0 {
		latest, err := q.CourseRevision(ctx, owner)
		if err != nil {
			return plan, err
		}
		rev = latest
	}
	data, err := q.ReadCourse(ctx, store.ReadCourseParams{Owner: owner, Revision: rev})
	if err != nil {
		return plan, err
	}
	err = json.Unmarshal(data, &plan)
	return plan, err
}

func (s Service) Generate(ctx context.Context, owner int64, c Command) (Plan, error) {
	if !c.Confirm {
		return Plan{}, store.ErrInvalid
	}
	_, revision, err := store.Execute(ctx, s.Pool, owner, c.CommandMeta, "course", c, func(q *store.Queries) (string, int32, error) {
		skills, err := student.Skills(ctx, q, owner)
		if err != nil {
			return "", 0, err
		}
		current, err := q.CourseRevision(ctx, owner)
		if err != nil {
			return "", 0, err
		}
		if current != c.Revision {
			return "", 0, store.ErrConflict
		}
		settings, err := q.Profile(ctx, owner)
		if err != nil {
			return "", 0, err
		}
		plan := build(s.Catalog, skills, settings.Goal, int(settings.Minutes), c.Source)
		if len(plan.Items) == 0 || c.Source != "" && !slices.ContainsFunc(plan.Items, func(i Item) bool { return i.Concept == "king-safety" && slices.Contains(i.Evidence, c.Source) }) {
			return "", 0, store.ErrConflict
		}
		plan.Revision = current + 1
		b, err := json.Marshal(plan)
		if err != nil {
			return "", 0, err
		}
		return "", plan.Revision, q.SaveCourse(ctx, store.SaveCourseParams{Owner: owner, Revision: plan.Revision, Plan: b})
	})
	if err != nil {
		return Plan{}, err
	}
	return Read(ctx, store.New(s.Pool), owner, revision)
}
