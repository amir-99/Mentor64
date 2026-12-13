package jobs

import (
	"context"
	"errors"
	"time"

	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

// Probe exercises transactional delivery without exposing a public job endpoint.
type Probe struct {
	Owner   int64 `json:"owner"`
	Version int   `json:"version"`
}

func (Probe) Kind() string { return "probe" }

type probeWorker struct {
	river.WorkerDefaults[Probe]
	queries *store.Queries
}

func (w *probeWorker) Work(ctx context.Context, j *river.Job[Probe]) error {
	if j.Args.Version != 1 {
		return river.JobCancel(errors.New("unsupported probe version"))
	}
	return w.queries.AuditJob(ctx, store.AuditJobParams{Owner: j.Args.Owner, JobID: j.ID})
}
func Client(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &probeWorker{queries: store.New(pool)})
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers, Queues: map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 2}},
		JobTimeout: 10 * time.Second,
	})
}

func Enqueue(ctx context.Context, c *river.Client[pgx.Tx], tx pgx.Tx, owner int64) error {
	_, err := c.InsertTx(ctx, tx, Probe{Owner: owner, Version: 1}, &river.InsertOpts{MaxAttempts: 5})
	return err
}

type Analyze struct {
	Owner   int64  `json:"owner"`
	Game    string `json:"game"`
	Version int    `json:"version"`
}

func (Analyze) Kind() string { return "analyze" }

func Producer(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{})
}

func (a Analyze) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: "analysis", MaxAttempts: 5}
}
