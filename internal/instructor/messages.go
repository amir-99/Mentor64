package instructor

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"chess-instructor/internal/account"
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/llm"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"slices"
)

type Service struct {
	Pool     *pgxpool.Pool
	Provider *llm.Client
	Catalog  knowledge.Catalog
}
type Command struct {
	Prediction string `json:"prediction,omitempty"`
	store.CommandMeta
	Ply       int32  `json:"ply"`
	Evidence  string `json:"evidence"`
	Objective string `json:"objective"`
}
type Receipt struct {
	Game     string `json:"game"`
	Revision int32  `json:"revision"`
}
type Teach struct {
	Owner    int64  `json:"owner"`
	Game     string `json:"game"`
	Revision int32  `json:"revision"`
	Version  int    `json:"version"`
}

func (Teach) Kind() string { return "teach" }

func (s Service) Allowed(ctx context.Context, owner int64) error {
	_, err := store.New(s.Pool).AllowAssistance(ctx, owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return account.ErrForbidden
	}
	return err
}
func (s Service) moment(ctx context.Context, owner int64, id string, c Command) (analysis.Moment, error) {
	if err := s.Allowed(ctx, owner); err != nil {
		return analysis.Moment{}, err
	}
	report, err := (analysis.Service{Pool: s.Pool}).Report(ctx, owner, id)
	if err != nil {
		return analysis.Moment{}, err
	}
	if report.State != "complete" || c.Ply <= 0 || int(c.Ply) > len(report.Moments) || report.Moments[c.Ply-1].ID != c.Evidence {
		return analysis.Moment{}, store.ErrConflict
	}
	m := report.Moments[c.Ply-1]
	if c.Objective == "reveal" {
		// The engine response to a played move may differ from the actual game.
		m.Played.PV = []chess.Move{m.Move.UCI}
		if int(c.Ply) < len(report.Moments) {
			m.Played.PV = append(m.Played.PV, report.Moments[c.Ply].Move.UCI)
		}
	}
	return m, nil
}
func (s Service) Submit(ctx context.Context, owner int64, id string, c Command) (Receipt, error) {
	if !slices.Contains([]string{"question", "explain", "compare", "predict", "hint", "reveal", "verify"}, c.Objective) || (c.Objective == "predict") != (c.Prediction != "") {
		return Receipt{}, store.ErrInvalid
	}
	m, err := s.moment(ctx, owner, id, c)
	if err != nil {
		return Receipt{}, err
	}
	if c.Objective == "predict" {
		g, err := chess.New(m.FEN)
		if err != nil || g.Apply("move", chess.Move(c.Prediction)) != nil {
			return Receipt{}, chess.ErrIllegal
		}
	}
	producer, err := river.NewClient(riverpgxv5.New(s.Pool), &river.Config{})
	if err != nil {
		return Receipt{}, err
	}
	_, rev, err := store.ExecuteTx(ctx, s.Pool, owner, c.CommandMeta, "instruction/"+id, c, func(tx pgx.Tx, q *store.Queries) (string, int32, error) {
		rev := c.Revision + 1
		n, err := q.AddMessage(ctx, store.AddMessageParams{Owner: owner, ID: rand.Text(), GameID: id, Rev: rev, Ply: c.Ply, Objective: c.Objective, Prediction: c.Prediction, EvidenceID: c.Evidence})
		if err != nil {
			return "", 0, err
		}
		if n != 1 {
			return "", 0, store.ErrConflict
		}
		if err = q.InterruptMessages(ctx, store.InterruptMessagesParams{Owner: owner, GameID: id, Revision: rev}); err != nil {
			return "", 0, err
		}
		_, err = producer.InsertTx(ctx, tx, Teach{owner, id, rev, 1}, &river.InsertOpts{Queue: "instruction", MaxAttempts: 3})
		return id, rev, err
	})
	return Receipt{id, rev}, err
}

func (s Service) Latest(ctx context.Context, owner int64, id string) (store.TeachingMessage, error) {
	if err := s.Allowed(ctx, owner); err != nil {
		return store.TeachingMessage{}, err
	}
	return store.New(s.Pool).LatestMessage(ctx, store.LatestMessageParams{Owner: owner, GameID: id})
}

type Worker struct {
	river.WorkerDefaults[Teach]
	Service Service
}

func (w *Worker) Timeout(*river.Job[Teach]) time.Duration {
	if w.Service.Provider.Evaluation() {
		return 55 * time.Second
	}
	return 20 * time.Second
}
func (w *Worker) Work(ctx context.Context, j *river.Job[Teach]) error {
	if j.Args.Version != 1 {
		return river.JobCancel(store.ErrInvalid)
	}
	err := w.Service.Process(ctx, j.Args)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, account.ErrForbidden) {
		return river.JobCancel(err)
	}
	return err
}

func saved(m analysis.Moment, objective string) (string, *llm.Display) {
	switch objective {
	case "hint":
		return "Look at forcing moves first. Which checks could your opponent give if you make a quiet move?", nil
	case "predict":
		return "Prediction saved. What is the strongest reply you expect?", nil
	case "verify":
		return "The saved analysis does not prove a unique best move. Compare the candidate and the played line before drawing a conclusion.", nil
	}
	if objective == "question" {
		return "Before revealing the move, what checks, captures or threats could your opponent play next?", nil
	}
	pv := m.Played.PV
	text := fmt.Sprintf("The game continued with %s. Follow the saved line and look for the opponent’s first threat.", m.Move.SAN)
	if objective == "reveal" {
		text = "Step through the game to see what happened."
		if m.AvoidsMate {
			text = "This move allowed checkmate in one. Check every forcing reply before you choose a defense."
		}
	} else if objective == "compare" {
		pv = m.Candidate.PV
		text = "This is a candidate from the same position. Its advantage has not been established."
		if m.AvoidsMate {
			text = "The played move allows checkmate on the next turn. This alternative avoids immediate mate. Which square changes the threat?"
		} else if m.Verified {
			text = "Compare this verified alternative with the played line. What changed for the opponent?"
		}
	} else if m.AvoidsMate {
		text = "The played move allows checkmate in one. Follow the reply and identify the threatened squares."
	}
	display, err := llm.DisplayFor(m, "show_variation", pv, nil)
	if err != nil {
		return text, nil
	}
	return text, &display
}

func (s Service) Process(ctx context.Context, j Teach) error {
	msg, err := s.Latest(ctx, j.Owner, j.Game)
	if err != nil {
		return err
	}
	if msg.Revision != j.Revision || msg.State != "pending" {
		return nil
	}
	m, err := s.moment(ctx, j.Owner, j.Game, Command{Ply: msg.Ply, Evidence: msg.EvidenceID})
	if err != nil {
		return err
	}
	text, display := saved(m, msg.Objective)
	state, source := "complete", "saved"
	if (msg.Objective == "compare" || msg.Objective == "explain" || s.Provider.Evaluation() && (msg.Objective == "hint" || msg.Objective == "verify")) && s.Provider.Enabled() {
		answer, err := s.Provider.Generate(ctx, llm.Request{ID: msg.ID, Revision: msg.Revision, Owner: msg.Owner, Game: msg.GameID, Ply: msg.Ply, Objective: msg.Objective})
		switch {
		case err == nil:
			source, text = "hosted", answer
		case errors.Is(err, llm.ErrProvider) || ctx.Err() != nil:
			state = "incomplete"
		}
	}
	payload, err := json.Marshal(display)
	if err != nil {
		return err
	}
	commit, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	_, err = store.New(s.Pool).FinishMessage(commit, store.FinishMessageParams{Owner: j.Owner, ID: msg.ID, Body: text, State: state, Display: payload, Source: source})
	return err
}
