// Package arena coordinates authorized match events and durable opponent turns.
package arena

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"time"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/match"
	"chess-instructor/internal/opponent"
	"chess-instructor/internal/simulation"
	"chess-instructor/internal/store"
	"chess-instructor/internal/student"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

type Service struct {
	Pool   *pgxpool.Pool
	Search analysis.Searcher
	Now    func() time.Time
}

var epoch = time.Now()

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return epoch.Add(time.Since(epoch))
}

type Start struct {
	store.CommandMeta
	match.Config
	Confirm bool `json:"confirm"`
}
type Command struct {
	store.CommandMeta
	Action string     `json:"action"`
	UCI    chess.Move `json:"uci,omitempty"`
}
type Turn struct {
	Owner    int64  `json:"owner"`
	Match    string `json:"match"`
	Revision int32  `json:"revision"`
	Timer    bool   `json:"timer"`
	Version  int    `json:"version"`
}

func (Turn) Kind() string { return "match_turn" }

func load(ctx context.Context, q *store.Queries, owner int64, id string, rev int32) (match.State, string, error) {
	row, err := q.MatchEvent(ctx, store.MatchEventParams{Owner: owner, MatchID: id, Revision: rev})
	if err != nil {
		return match.State{}, "", err
	}
	var v match.State
	err = json.Unmarshal(row.Snapshot, &v)
	return v, row.StartFen, err
}
func (s Service) Get(ctx context.Context, owner int64, id string, rev int32) (match.State, error) {
	q := store.New(s.Pool)
	if id == "current" {
		active, err := q.ActiveMatch(ctx, owner)
		if err != nil {
			return match.State{}, err
		}
		id = active
	}
	v, _, err := load(ctx, q, owner, id, rev)
	return v, err
}
func (s Service) save(ctx context.Context, tx pgx.Tx, q *store.Queries, owner int64, v match.State) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	id := v.Board.ID
	if err = q.RecordMatch(ctx, store.RecordMatchParams{Owner: owner, MatchID: id, Revision: v.Board.Revision, Snapshot: data}); err != nil {
		return err
	}
	if !v.Active() {
		if v.Mode == "exam" {
			if err := q.SetIndependent(ctx, store.SetIndependentParams{ID: owner}); err != nil {
				return err
			}
		}
		if err = q.EndMatch(ctx, store.EndMatchParams{Owner: owner, ID: id}); err != nil || v.Suspended {
			return err
		}
		client, err := river.NewClient(riverpgxv5.New(s.Pool), &river.Config{})
		if err != nil {
			return err
		}
		_, err = client.InsertTx(ctx, tx, Review{Owner: owner, Match: id, Version: 1}, &river.InsertOpts{Queue: "analysis", Priority: 1, MaxAttempts: 5})
		return err
	}
	client, err := river.NewClient(riverpgxv5.New(s.Pool), &river.Config{})
	if err != nil {
		return err
	}
	job := Turn{Owner: owner, Match: id, Revision: v.Board.Revision, Version: 1}
	if v.Board.Turn != v.Color {
		if _, err = client.InsertTx(ctx, tx, job, &river.InsertOpts{Queue: "opponent", MaxAttempts: 5}); err != nil {
			return err
		}
	}
	job.Timer = true
	_, err = client.InsertTx(ctx, tx, job, &river.InsertOpts{ScheduledAt: time.UnixMilli(v.Stamp + v.Remaining()), MaxAttempts: 5})
	return err
}
func (s Service) Create(ctx context.Context, owner int64, c Start) (match.State, error) {
	if !c.Confirm || c.Revision != 0 || c.Mode != "guided" && c.Mode != "exam" || c.CommandID == "current" {
		return match.State{}, store.ErrInvalid
	}
	_, _, err := store.ExecuteTx(ctx, s.Pool, owner, c.CommandMeta, "match", c, func(tx pgx.Tx, q *store.Queries) (string, int32, error) {
		if err := student.Allowed(ctx, q, owner); err != nil {
			return "", 0, err
		}
		pos := simulation.Position{Start: chess.Start}
		if c.Branch != "" {
			v, err := simulation.Load(ctx, q, owner, c.Branch)
			if err != nil {
				return "", 0, err
			}
			pos = v
		}
		g, err := pos.Replay()
		if err != nil {
			return "", 0, err
		}
		v, err := match.New(c.CommandID, c.Config, g, s.now())
		if err != nil {
			return "", 0, err
		}
		n, err := q.StartMatch(ctx, store.StartMatchParams{Owner: owner, ID: c.CommandID, Mode: c.Mode, Seconds: c.Seconds, Difficulty: c.Difficulty, Color: string(c.Color), StartFen: pos.Start, Source: c.Branch})
		if err != nil {
			return "", 0, err
		}
		if n != 1 {
			return "", 0, store.ErrConflict
		}
		if v.Mode == "exam" {
			if err := q.SetIndependent(ctx, store.SetIndependentParams{ID: owner, Independent: true}); err != nil {
				return "", 0, err
			}
		}
		return "", 0, s.save(ctx, tx, q, owner, v)
	})
	if err != nil {
		return match.State{}, err
	}
	return s.Get(ctx, owner, c.CommandID, 0)
}
func (s Service) Play(ctx context.Context, owner int64, id string, c Command) (match.State, error) {
	if c.Action != "move" && c.Action != "resign" && c.Action != "claim" {
		return match.State{}, store.ErrInvalid
	}
	return s.apply(ctx, owner, id, c, false)
}
func (s Service) apply(ctx context.Context, owner int64, id string, c Command, worker bool) (match.State, error) {
	_, rev, err := store.ExecuteTx(ctx, s.Pool, owner, c.CommandMeta, "turn/"+id, struct {
		Command
		Worker bool
	}{c, worker}, func(tx pgx.Tx, q *store.Queries) (string, int32, error) {
		current, start, err := load(ctx, q, owner, id, -1)
		if err != nil {
			return "", 0, err
		}
		if current.Board.Revision != c.Revision || !current.Active() || c.Action != "timeout" && (current.Color == current.Board.Turn) == worker {
			return "", 0, store.ErrConflict
		}
		next, err := current.Advance(start, c.Action, c.UCI, s.now())
		if err != nil {
			return "", 0, err
		}
		return "", next.Board.Revision, s.save(ctx, tx, q, owner, next)
	})
	if err != nil {
		return match.State{}, err
	}
	return s.Get(ctx, owner, id, rev)
}

type Worker struct {
	river.WorkerDefaults[Turn]
	Service Service
}

func (w *Worker) Work(ctx context.Context, j *river.Job[Turn]) error {
	r := j.Args
	started := time.Now()
	log := Logger(ctx, r.Owner, r.Match).With("revision", r.Revision, "timer", r.Timer)
	if j.JobRow != nil {
		log = log.With("attempt_number", j.Attempt)
	}
	log.Info("arena.turn_start")
	outcome := "invalid_version"
	defer func() {
		log.Info("arena.turn_end", "outcome", outcome, "duration_ms", time.Since(started).Milliseconds())
	}()
	if r.Version != 1 {
		return river.JobCancel(store.ErrInvalid)
	}
	s := w.Service
	v, start, err := load(ctx, store.New(s.Pool), r.Owner, r.Match, -1)
	outcome = Outcome(err)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !v.Active() || v.Board.Revision != r.Revision {
		outcome = "obsolete"
		return nil
	}
	c := Command{CommandMeta: store.CommandMeta{CommandID: rand.Text(), Revision: r.Revision}, Action: "timeout"}
	if r.Timer {
		if wait := v.Stamp + v.Remaining() - s.now().UnixMilli(); wait > 0 && wait <= v.Remaining() {
			outcome = "rescheduled"
			return river.JobSnooze(time.Duration(wait) * time.Millisecond)
		}
	} else {
		c.Action = "move"
		begin := time.Now()
		c.UCI, err = opponent.Reply(ctx, s.Search, start, v)
		outcome = Outcome(err)
		log.Info("arena.opponent_reply", "outcome", outcome, "duration_ms", time.Since(begin).Milliseconds())
		if err != nil {
			return err
		}
	}
	_, err = s.apply(ctx, r.Owner, r.Match, c, true)
	outcome = Outcome(err)
	if errors.Is(err, store.ErrConflict) {
		return nil
	}
	return err
}
