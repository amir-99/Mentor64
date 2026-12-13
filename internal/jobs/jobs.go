package jobs

import (
	"chess-instructor/internal/observe"
	"chess-instructor/internal/revision"
	"context"
	"errors"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/arena"
	"chess-instructor/internal/instructor"
	"chess-instructor/internal/llm"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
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
func Client(pool *pgxpool.Pool, search analysis.Searcher) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &revision.Worker{Pool: pool})
	river.AddWorker(workers, &probeWorker{queries: store.New(pool)})
	queues := map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 2}}
	if search != nil {
		river.AddWorker(workers, &arena.Analyst{Service: arena.Service{Pool: pool, Search: search}})
		river.AddWorker(workers, &arena.Worker{Service: arena.Service{Pool: pool, Search: search}})
		queues["opponent"] = river.QueueConfig{MaxWorkers: 2}
		river.AddWorker(workers, &instructor.Worker{Service: instructor.Service{Pool: pool, Provider: llm.New(pool, "worker")}})
		queues["instruction"] = river.QueueConfig{MaxWorkers: 2}
		river.AddWorker(workers, &analysisWorker{service: analysis.Service{Pool: pool, Engine: search}})
		queues["analysis"] = river.QueueConfig{MaxWorkers: 1}
	}
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers, Queues: queues,
		Middleware: []rivertype.Middleware{river.WorkerMiddlewareFunc(func(ctx context.Context, _ *rivertype.JobRow, work func(context.Context) error) error {
			ctx, span := observe.Begin(ctx, "worker")
			err := work(ctx)
			observe.Finish(span, err != nil)
			return err
		})},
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

type analysisWorker struct {
	river.WorkerDefaults[Analyze]
	service analysis.Service
}

func (w *analysisWorker) Timeout(*river.Job[Analyze]) time.Duration { return 15 * time.Minute }
func (w *analysisWorker) Work(ctx context.Context, j *river.Job[Analyze]) error {
	if j.Args.Version != 1 {
		return river.JobCancel(errors.New("unsupported analysis version"))
	}
	err := w.service.Run(ctx, j.Args.Owner, j.Args.Game)
	if errors.Is(err, account.ErrForbidden) {
		return river.JobSnooze(30 * time.Second)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(err)
	}
	if err != nil && j.Attempt >= j.MaxAttempts {
		if failed := store.New(w.service.Pool).FailRun(ctx, store.FailRunParams{Owner: j.Args.Owner, GameID: j.Args.Game}); failed != nil {
			return failed
		}
	}
	return err
}
