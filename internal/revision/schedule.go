// Package revision schedules calendar-based recall after each graded exercise.
package revision

import (
	"context"
	"time"
	_ "time/tzdata"

	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

const Policy = "interval-v1"

func Next(at time.Time, zone string, success, hint bool) (time.Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, err
	}
	if !success {
		return at.Add(10 * time.Minute).UTC(), nil
	}
	days := 3
	if hint {
		days = 1
	}
	y, m, d := at.In(loc).Date()
	return time.Date(y, m, d+days, 9, 0, 0, 0, loc).UTC(), nil
}

type Reminder struct {
	Owner   int64  `json:"owner"`
	Course  int32  `json:"course"`
	Concept string `json:"concept"`
	Attempt int32  `json:"attempt"`
	Version int    `json:"version"`
}

func (Reminder) Kind() string { return "study_review" }
func Schedule(ctx context.Context, p *pgxpool.Pool, tx pgx.Tx, r Reminder, at time.Time, success, hint bool) error {
	q := store.New(tx)
	settings, err := q.Profile(ctx, r.Owner)
	if err != nil {
		return err
	}
	due, err := Next(at, settings.Timezone, success, hint)
	if err != nil {
		return err
	}
	if err = q.ScheduleReview(ctx, store.ScheduleReviewParams{Owner: r.Owner, Course: r.Course, Concept: r.Concept, Attempt: r.Attempt, Policy: Policy, Timezone: settings.Timezone, DueAt: pgtype.Timestamptz{Time: due, Valid: true}}); err != nil {
		return err
	}
	producer, err := river.NewClient(riverpgxv5.New(p), &river.Config{})
	if err != nil {
		return err
	}
	_, err = producer.InsertTx(ctx, tx, r, &river.InsertOpts{ScheduledAt: due, MaxAttempts: 5})
	return err
}

type Worker struct {
	river.WorkerDefaults[Reminder]
	Pool *pgxpool.Pool
}

func (w *Worker) Work(ctx context.Context, j *river.Job[Reminder]) error {
	r := j.Args
	if r.Version != 1 {
		return river.JobCancel(store.ErrInvalid)
	}
	return store.New(w.Pool).ActivateReview(ctx, store.ActivateReviewParams{Owner: r.Owner, Course: r.Course, Concept: r.Concept, Attempt: r.Attempt})
}

type Due struct {
	Concept string    `json:"concept"`
	At      time.Time `json:"at"`
	Ready   bool      `json:"ready"`
	Policy  string    `json:"policy"`
}

func Queue(ctx context.Context, p *pgxpool.Pool, owner int64, now time.Time) ([]Due, error) {
	q := store.New(p)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return nil, err
	}
	rows, err := q.DailyReviews(ctx, owner)
	list := make([]Due, len(rows))
	for i, r := range rows {
		at := r.DueAt.Time.UTC()
		list[i] = Due{r.Concept, at, !at.After(now), r.Policy}
	}
	return list, err
}
