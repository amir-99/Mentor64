// Package study selects read-only next steps from authorized learning records.
package study

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/lesson"
	"chess-instructor/internal/revision"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool    *pgxpool.Pool
	Catalog knowledge.Catalog
}
type Activity struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Minutes int    `json:"minutes"`
	Ply     int32  `json:"ply"`
}

func (s Service) Today(ctx context.Context, owner int64, minutes int) ([]Activity, error) {
	if minutes < 1 || minutes > 1440 {
		return nil, store.ErrInvalid
	}
	q := store.New(s.Pool)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return nil, err
	}
	id, err := q.ActiveMatch(ctx, owner)
	if err == nil {
		return []Activity{{"match", id, "Your timed match", 0, 0}}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	imports, err := (analysis.Service{Pool: s.Pool}).Library(ctx, owner)
	if err != nil {
		return nil, err
	}
	plan, err := curriculum.Read(ctx, q, owner, 0)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	var cursor lesson.State
	var queue []revision.Due
	if plan.Revision > 0 {
		cursor, err = (lesson.Service{Pool: s.Pool, Catalog: s.Catalog}).Current(ctx, owner)
		if err != nil && !errors.Is(err, store.ErrConflict) {
			return nil, err
		}
		queue, err = revision.Queue(ctx, s.Pool, owner, time.Now())
		if err != nil {
			return nil, err
		}
	}
	return s.selectWork(minutes, imports, plan, cursor, queue), student.Allowed(ctx, q, owner)
}

func (s Service) selectWork(minutes int, imports []analysis.Summary, plan curriculum.Plan, cursor lesson.State, queue []revision.Due) []Activity {
	list := []Activity{}
	// Keep at most one saved review and one fresh decision on the home screen.
	var fresh, pending Activity
	for _, g := range imports {
		title := fmt.Sprintf("%s vs %s", g.White, g.Black)
		if (g.State == "queued" || g.State == "running") && pending.ID == "" {
			pending = Activity{"pending", g.ID, title, 0, 0}
		}
		if g.State != "complete" || minutes < 5 {
			continue
		}
		if g.Cursor > 0 {
			if len(list) == 0 {
				list = append(list, Activity{"resume", g.ID, title, 5, g.Cursor})
			}
		} else if fresh.ID == "" && g.Focus > 0 {
			fresh = Activity{"game", g.ID, title, 5, g.Focus}
		}
	}
	items := map[string]curriculum.Item{}
	for i, item := range plan.Items {
		c, ok := s.Catalog[item.Concept]
		if !ok || c.State != "published" || c.Version != item.Version || item.Minutes > minutes {
			continue
		}
		items[item.Concept] = item
		if cursor.Course == plan.Revision && cursor.Revision > 0 && cursor.Index == i && cursor.Step != "complete" {
			list = append(list, Activity{"lesson", item.Concept, item.Objective, item.Minutes, 0})
		}
	}
	for _, due := range queue {
		if item, ok := items[due.Concept]; ok && due.Ready {
			list = append(list, Activity{"review", item.Concept, item.Objective, item.Minutes, 0})
			break
		}
	}
	if fresh.ID != "" {
		list = append(list, fresh)
	}
	if pending.ID != "" {
		list = append(list, pending)
	}
	for _, id := range slices.Sorted(maps.Keys(s.Catalog)) {
		c := s.Catalog[id]
		if starter(c) && c.Minutes <= minutes {
			list = append(list, Activity{"example", id, c.Objective, c.Minutes, 0})
		}
	}
	return list
}
