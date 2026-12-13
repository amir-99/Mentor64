// Package llm owns the hosted provider boundary for both service processes.
package llm

import (
	"bytes"
	"chess-instructor/internal/observe"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"chess-instructor/internal/analysis"
	"chess-instructor/internal/store"
	"chess-instructor/prompts"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDisabled = errors.New("coaching disabled")
	ErrDenied   = errors.New("coaching unavailable for this position")
	ErrBudget   = errors.New("coaching budget unavailable")
	ErrProvider = errors.New("coaching provider unavailable")
)

const (
	endpoint = "https://api.openai.com/v1"
	// Hermes may include a large server-side context in billable input.
	// This does not raise the serialized application payload limit.
	testInputLimit = 131072
	inputLimit     = 4096
	outputLimit    = 512
)

// Approval is a private operator file. Prices are conservative integer USD
// microdollars per token. Caps apply to cumulative deployment spend.
type Approval struct {
	TestTokenLimit int64    `json:"testTokenLimit,omitempty"`
	LearnerTokens  int64    `json:"learnerTokens,omitempty"`
	Synthetic      []string `json:"synthetic,omitempty"`
	Provider       string   `json:"provider,omitempty"`
	Base           string   `json:"base"`
	Model          string   `json:"model"`
	DataPolicy     string   `json:"dataPolicy"`
	Input          int64    `json:"input"`
	Output         int64    `json:"output"`
	Learner        int64    `json:"learner"`
	Deployment     int64    `json:"deployment"`
}

type Client struct {
	pool     *pgxpool.Pool
	approval Approval
	key      string
	caller   string
	http     *http.Client
	slots    chan struct{}
}

// Only operator files can pin a Hermes gateway. The environment must agree
// exactly with the pin. Neither address nor model comes from a learner.
func (a Approval) validEndpoint() bool {
	if a.Provider == "" || a.Provider == "openai" {
		return a.Base == endpoint
	}
	u, err := url.Parse(a.Base)
	return a.Provider == "hermes" && err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil &&
		u.Path == "/external-api/v1" && a.Base == "https://"+u.Host+u.Path
}

func (a Approval) validBudget() bool {
	if a.TestTokenLimit != 0 {
		return a.Provider == "hermes" && a.DataPolicy == "synthetic-only" && len(a.Synthetic) > 0 && a.LearnerTokens > 0 && a.LearnerTokens <= a.TestTokenLimit && a.TestTokenLimit <= 10_000_000 && a.Input == 0 && a.Output == 0 && a.Learner == 0 && a.Deployment == 0
	}
	return len(a.Synthetic) == 0 && a.LearnerTokens == 0 && a.DataPolicy != "synthetic-only" && a.Input > 0 && a.Input <= 1000000 && a.Output > 0 && a.Output <= 1000000 && a.Learner > 0 && a.Deployment > 0
}

func (c *Client) Evaluation() bool { return c.Enabled() && c.approval.TestTokenLimit > 0 }

func New(pool *pgxpool.Pool, caller string) *Client {
	c := &Client{pool: pool, caller: caller}
	data, err := os.ReadFile(os.Getenv("LLM_APPROVAL_FILE"))
	if err != nil || json.Unmarshal(data, &c.approval) != nil {
		return c
	}
	a := c.approval
	if (caller != "api" && caller != "worker") || !a.validEndpoint() || a.Base != os.Getenv("LLM_API_BASE_URL") ||
		a.Model == "" || a.Model != os.Getenv("LLM_MODEL") || strings.TrimSpace(a.DataPolicy) == "" ||
		!a.validBudget() {
		return c
	}
	secret, err := os.ReadFile(os.Getenv("LLM_API_KEY_FILE"))
	if err != nil {
		return c
	}
	c.key = strings.TrimSpace(string(secret))
	c.slots = make(chan struct{}, 2)
	c.http = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if c.Evaluation() {
		c.http.Timeout = 45 * time.Second
	}
	return c
}

func (c *Client) Enabled() bool { return c != nil && c.key != "" }

type Request struct {
	Revision  int32
	ID        string
	Owner     int64
	Game      string
	Ply       int32
	Objective string
}

type usage struct {
	Input  int32 `json:"prompt_tokens"`
	Output int32 `json:"completion_tokens"`
}
type reply struct {
	Choices []struct {
		Finish  string `json:"finish_reason"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage usage `json:"usage"`
}

func (c *Client) payload(ctx context.Context, r Request) ([]byte, error) {
	if r.ID == "" || (r.Objective != "compare" && r.Objective != "explain" && r.Objective != "question" && !(c.Evaluation() && (r.Objective == "hint" || r.Objective == "verify"))) {
		return nil, ErrDenied
	}
	q := store.New(c.pool)
	if r.Revision != 0 {
		msg, err := q.LatestMessage(ctx, store.LatestMessageParams{Owner: r.Owner, GameID: r.Game})
		if err != nil || msg.Revision != r.Revision || msg.ID != r.ID || msg.State != "pending" || msg.Ply != r.Ply || msg.Objective != r.Objective {
			return nil, ErrDenied
		}
	}
	row, err := q.InstructorContext(ctx, store.InstructorContextParams{Owner: r.Owner, GameID: r.Game, Ply: r.Ply})
	if err != nil {
		return nil, ErrDenied
	}
	if c.Evaluation() {
		sum := sha256.Sum256([]byte(strings.TrimSpace(row.Original)))
		if !slices.Contains(c.approval.Synthetic, hex.EncodeToString(sum[:])) {
			return nil, ErrDenied
		}
	}
	var d analysis.Decision
	if json.Unmarshal(row.Evidence, &d) != nil || d.Ply != int(r.Ply) {
		return nil, ErrDenied
	}
	comparison := d.Screen
	if d.Deep != nil {
		comparison = *d.Deep
	}
	if len(comparison.Candidates.Lines) == 0 {
		return nil, ErrDenied
	}
	// Never include PGN tags, user IDs, comments or unrelated account fields.
	memory, err := q.MemoryContext(ctx, store.MemoryContextParams{Owner: r.Owner, GameID: r.Game, Ply: r.Ply})
	if err != nil {
		return nil, ErrDenied
	}
	if c.Evaluation() {
		memory = nil
	}
	facts, err := json.Marshal(map[string]any{"learnerTopics": memory, "objective": r.Objective, "level": row.Experience, "position": d.FEN, "perspective": "white", "played": comparison.Played, "candidate": comparison.Candidates.Lines[0], "avoidsMate": d.AvoidsMate})
	if err != nil {
		return nil, ErrDenied
	}
	body, err := json.Marshal(map[string]any{"model": c.approval.Model, "store": false, "stream": false, "tool_choice": "none", "max_completion_tokens": outputLimit, "messages": []map[string]string{{"role": "system", "content": prompts.Review}, {"role": "user", "content": string(facts)}}})
	// Bound the entire serialized message by bytes with framing headroom.
	if err != nil || len(body) > inputLimit-512 {
		return nil, ErrDenied
	}
	return body, nil
}

func (c *Client) reserve(ctx context.Context, r Request, amount int64) error {
	return pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if err := q.LockLedger(ctx); err != nil {
			return err
		}
		a := c.approval
		perUser, total, tokenReserve := int64(math.MaxInt64), int64(math.MaxInt64), int64(0)
		if c.Evaluation() {
			perUser, total, tokenReserve = a.LearnerTokens, a.TestTokenLimit, testInputLimit+outputLimit
			a.Learner, a.Deployment = math.MaxInt64, math.MaxInt64
		}
		n, err := q.ReserveUsage(ctx, store.ReserveUsageParams{Provider: a.Provider, DecisionID: fmt.Sprintf("%s/%d", r.Game, r.Ply), BudgetTokens: tokenReserve, UserTokens: perUser, TotalTokens: total, RequestID: r.ID, Owner: r.Owner, Caller: c.caller, Model: c.approval.Model, Prompt: prompts.Version, Micros: amount, LearnerLimit: a.Learner, TotalLimit: a.Deployment})
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrBudget
		}
		return nil
	})
}

func (c *Client) Generate(ctx context.Context, r Request) (text string, err error) {
	if !c.Enabled() {
		return "", ErrDisabled
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return "", ErrBudget
	}
	ctx, span := observe.Begin(ctx, "provider")
	defer func() { observe.Finish(span, err != nil) }()
	ctx, cancel := context.WithTimeout(ctx, c.http.Timeout+2*time.Second)
	defer cancel()
	body, err := c.payload(ctx, r)
	if err != nil {
		return "", err
	}
	a := c.approval
	ceiling := a.Input*inputLimit + a.Output*outputLimit
	if err = c.reserve(ctx, r, ceiling); err != nil {
		return "", err
	}
	// A reservation survives crashes and ambiguous failures. Never retry a
	// possibly billed request, including a partial or malformed response.
	cost := ceiling
	state := "uncertain"
	var used usage
	current, err := c.payload(ctx, r)
	var answer string
	if err != nil || !bytes.Equal(current, body) {
		state, cost, err = "settled", 0, ErrDenied
	} else {
		answer, used, err = c.call(ctx, body)
		if err == nil {
			cost = a.Input*int64(used.Input) + a.Output*int64(used.Output)
			state = "settled"
		}
	}
	finish, stop := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer stop()
	tokens := int64(0)
	if c.Evaluation() {
		tokens = testInputLimit + outputLimit
		if state == "settled" {
			tokens = int64(used.Input) + int64(used.Output)
		}
	}
	n, finishErr := store.New(c.pool).FinishUsage(finish, store.FinishUsageParams{TokenBudget: tokens, Owner: pgtype.Int8{Int64: r.Owner, Valid: true}, RequestID: r.ID, State: state, InputTokens: used.Input, OutputTokens: used.Output, Micros: cost})
	if finishErr != nil || n != 1 {
		return "", ErrBudget
	}
	if err != nil {
		return "", err
	}
	if fresh, err := c.payload(ctx, r); err != nil || !bytes.Equal(fresh, body) {
		return "", ErrDenied
	}
	return answer, nil
}

func (c *Client) call(ctx context.Context, body []byte) (string, usage, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.approval.Base+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", usage{}, ErrProvider
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	var connected, written atomic.Bool
	if c.Evaluation() {
		trace := &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { connected.Store(true) }, WroteRequest: func(i httptrace.WroteRequestInfo) { written.Store(i.Err == nil) }}
		req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	}
	res, err := c.http.Do(req)
	if err != nil {
		var dns *net.DNSError
		slog.Warn("provider transport", "timeout", errors.Is(err, context.DeadlineExceeded), "dns", errors.As(err, &dns), "connected", connected.Load(), "sent", written.Load())
		return "", usage{}, ErrProvider
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		slog.Warn("provider status", "code", res.StatusCode)
		return "", usage{}, ErrProvider
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 32769))
	maxInput := int32(inputLimit)
	if c.Evaluation() {
		maxInput = testInputLimit
	}
	var answer reply
	if err != nil || len(b) > 32768 || json.Unmarshal(b, &answer) != nil || len(answer.Choices) != 1 || answer.Choices[0].Finish != "stop" || answer.Usage.Input <= 0 || answer.Usage.Output <= 0 || answer.Usage.Input > maxInput || answer.Usage.Output > outputLimit {
		slog.Warn("provider response rejected", "choices", len(answer.Choices), "input", answer.Usage.Input, "output", answer.Usage.Output, "bytes", len(b))
		return "", usage{}, ErrProvider
	}
	text := strings.TrimSpace(answer.Choices[0].Message.Content)
	if len(text) == 0 || len(text) > 4096 {
		return "", usage{}, ErrProvider
	}
	return text, answer.Usage, nil
}
