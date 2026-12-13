package arena

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/assessment"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type Summary struct {
	ID         string    `json:"id"`
	Color      string    `json:"color"`
	Mode       string    `json:"mode"`
	Seconds    int32     `json:"seconds"`
	Difficulty string    `json:"difficulty"`
	Result     string    `json:"result"`
	Started    time.Time `json:"started"`
}

func (s Service) Completed(ctx context.Context, owner int64) ([]Summary, error) {
	q := store.New(s.Pool)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return nil, err
	}
	rows, err := q.FinishedMatches(ctx, owner)
	list := make([]Summary, len(rows))
	for i, r := range rows {
		list[i] = Summary{r.ID, r.Color, r.Mode, r.Seconds, r.Difficulty, r.Result, r.CreatedAt.Time}
	}
	return list, err
}

type Review struct {
	Owner   int64  `json:"owner"`
	Match   string `json:"match"`
	Version int    `json:"version"`
}

func (Review) Kind() string { return "match_review" }

type Finding struct {
	Ply       int32             `json:"ply"`
	Played    chess.Move        `json:"played"`
	Candidate chess.Move        `json:"candidate"`
	Evidence  string            `json:"evidence"`
	Grade     assessment.Result `json:"grade"`
}
type Report struct {
	Policy   string        `json:"policy"`
	Result   chess.Outcome `json:"result"`
	Findings []Finding     `json:"findings"`
	Proposed string        `json:"proposed"`
}

func (s Service) Report(ctx context.Context, owner int64, id string) (Report, error) {
	q := store.New(s.Pool)
	if err := student.Allowed(ctx, q, owner); err != nil {
		return Report{}, err
	}
	data, err := q.ReadReport(ctx, store.ReadReportParams{Owner: owner, MatchID: id})
	if err != nil {
		return Report{}, err
	}
	var report Report
	err = json.Unmarshal(data, &report)
	return report, err
}

type Analyst struct {
	river.WorkerDefaults[Review]
	Service Service
	// Only reserved positions from an approved held-out set are eligible.
	HeldOut map[string]bool
}

func (*Analyst) Timeout(*river.Job[Review]) time.Duration { return 15 * time.Minute }
func (w *Analyst) Work(ctx context.Context, j *river.Job[Review]) error {
	if j.Args.Version != 1 {
		return river.JobCancel(store.ErrInvalid)
	}
	started := time.Now()
	log := Logger(ctx, j.Args.Owner, j.Args.Match)
	if j.JobRow != nil {
		log = log.With("attempt_number", j.Attempt)
	}
	log.Info("arena.review_start")
	err := w.analyze(ctx, j.Args)
	log.Info("arena.review_end", "outcome", Outcome(err), "duration_ms", time.Since(started).Milliseconds())
	if errors.Is(err, account.ErrForbidden) {
		return river.JobSnooze(30 * time.Second)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(err)
	}
	return err
}
func (w *Analyst) analyze(ctx context.Context, r Review) error {
	s := w.Service
	if _, err := s.Report(ctx, r.Owner, r.Match); !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	q := store.New(s.Pool)
	final, start, err := load(ctx, q, r.Owner, r.Match, -1)
	if err != nil {
		return err
	}
	if final.Active() || final.Suspended {
		return store.ErrConflict
	}
	first, _, err := load(ctx, q, r.Owner, r.Match, 0)
	if err != nil {
		return err
	}
	g, err := chess.New(start)
	if err != nil {
		return err
	}
	report := Report{Policy: "match-v1", Result: final.Board.Result, Findings: []Finding{}}
	history := final.History()
	ids := map[int32]string{}
	for i, move := range history {
		pos := g.Snapshot()
		if i >= len(first.Board.History) && pos.Turn == final.Color {
			if err = student.Allowed(ctx, q, r.Owner); err != nil {
				return err
			}
			req := engine.Request{Profile: "screen", History: history[:i]}
			if start != chess.Start {
				req.Start = start
				req.Profile = "verify"
			}
			out, err := s.Search.Search(ctx, req)
			if err != nil {
				return err
			}
			if err = engine.Validate(req, out); err != nil {
				return err
			}
			ply := int32(i + 1)
			key := g.Identity()
			grade, err := assessment.Grade(pos.FEN, move, out.Best, final.Mode == "guided", w.HeldOut[key])
			if err != nil {
				return err
			}
			if grade.Concept != "" {
				ids[ply] = key
				if !grade.Success {
					report.Proposed = grade.Concept
				}
			}
			report.Findings = append(report.Findings, Finding{ply, move, out.Best, fmt.Sprintf("match/%s/%s/%d", r.Match, engine.Version, ply), grade})
		}
		if err = g.Apply("move", move); err != nil {
			return err
		}
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, err := q.LockOwner(ctx, r.Owner); err != nil {
			return err
		}
		if err := student.Allowed(ctx, q, r.Owner); err != nil {
			return err
		}
		if _, err := q.ReadReport(ctx, store.ReadReportParams{Owner: r.Owner, MatchID: r.Match}); !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		for i, f := range report.Findings {
			key, ok := ids[f.Ply]
			if !ok {
				continue
			}
			if f.Grade.Mode == "independent" {
				n, err := q.HoldPosition(ctx, store.HoldPositionParams{Learner: r.Owner, Identity: key, Game: r.Match, Ply: f.Ply, Prefix: strings.Join(strings.Fields(key)[:2], " ") + " "})
				if err != nil {
					return err
				}
				if n == 0 {
					report.Findings[i].Grade.Mode = "practice"
				}
			}
			_, err := q.RecordLearning(ctx, store.RecordLearningParams{Owner: r.Owner, SourceID: f.Evidence, Concept: f.Grade.Concept, Mode: report.Findings[i].Grade.Mode, Success: f.Grade.Success, Control: fmt.Sprintf("%d+0", final.Seconds)})
			if err != nil {
				return err
			}
		}
		b, err := json.Marshal(report)
		if err != nil {
			return err
		}
		_, err = q.SaveReport(ctx, store.SaveReportParams{Owner: r.Owner, MatchID: r.Match, Summary: b})
		return err
	})
}
