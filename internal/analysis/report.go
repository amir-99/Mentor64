package analysis

import (
	"context"
	"encoding/json"

	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/features"
	"chess-instructor/internal/store"
)

type Progress struct {
	ID       string `json:"id"`
	Revision int32  `json:"revision"`
	Done     int32  `json:"done"`
	State    string `json:"state"`
	Sequence int32  `json:"sequence"`
	Color    string `json:"color"`
}

type Summary struct {
	Progress
	White  string   `json:"white"`
	Black  string   `json:"black"`
	Result string   `json:"result"`
	Focus  int32    `json:"focus"`
	Cursor int32    `json:"cursor"`
	Marked []int32  `json:"marked"`
	Topics []string `json:"topics"`
}

func (s Service) Library(ctx context.Context, owner int64) ([]Summary, error) {
	rows, err := store.New(s.Pool).Library(ctx, owner)
	list := make([]Summary, len(rows))
	for i, r := range rows {
		list[i] = Summary{Progress{r.GameID, r.Revision, r.Done, r.State, r.Sequence, r.Color}, r.White, r.Black, r.Result, r.Focus, r.CursorPly, r.Marked, r.Topics}
	}
	return list, err
}

func (s Service) Progress(ctx context.Context, owner int64, id string) (Progress, error) {
	r, err := store.New(s.Pool).GetRun(ctx, store.GetRunParams{Owner: owner, GameID: id})
	return Progress{r.GameID, r.Revision, r.Done, r.State, r.Sequence, r.Color}, err
}

type Moment struct {
	AvoidsMate bool                   `json:"avoidsMate"`
	ID         string                 `json:"id"`
	Ply        int                    `json:"ply"`
	FEN        string                 `json:"fen"`
	Move       chess.Ply              `json:"move"`
	Critical   bool                   `json:"critical"`
	Loss       *int                   `json:"loss,omitempty"`
	Features   []features.Observation `json:"features"`
	Profile    string                 `json:"profile"`
	Played     engine.Line            `json:"played"`
	Candidate  engine.Line            `json:"candidate"`
	Verified   bool                   `json:"verified"`
}
type Report struct {
	Progress
	Moments []Moment `json:"moments"`
}

func (s Service) Report(ctx context.Context, owner int64, id string) (Report, error) {
	progress, err := s.Progress(ctx, owner, id)
	if err != nil {
		return Report{}, err
	}
	rows, err := store.New(s.Pool).Decisions(ctx, store.DecisionsParams{GameID: id, Owner: owner, Ply: progress.Done})
	if err != nil {
		return Report{}, err
	}
	if len(rows) != int(progress.Done) {
		return Report{}, store.ErrConflict
	}
	report := Report{progress, make([]Moment, len(rows))}
	for i, data := range rows {
		var d Decision
		if err = json.Unmarshal(data, &d); err != nil {
			return Report{}, err
		}
		c := d.Screen
		if d.Deep != nil {
			c = *d.Deep
		}
		if len(c.Candidates.Lines) == 0 || d.Ply != i+1 {
			return Report{}, store.ErrConflict
		}
		report.Moments[i] = Moment{d.AvoidsMate, d.ID, d.Ply, d.FEN, d.Move, d.Critical, d.Loss, d.Features, c.Candidates.Request.Profile, c.Played, c.Candidates.Lines[0], d.Alternative != nil}
	}
	return report, nil
}
