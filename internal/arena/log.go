package arena

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"

	"chess-instructor/internal/account"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/trace"
)

// Logger joins the HTTP and River traces without recording a user, route ID,
// command ID, board or move. Match IDs are client supplied, even on denial.
func Logger(ctx context.Context, owner int64, id string) *slog.Logger {
	log := slog.With("component", "arena", "trace", trace.SpanContextFromContext(ctx).TraceID().String())
	if id == "" || id == "current" {
		return log
	}
	key := sha256.Sum256([]byte(fmt.Sprintf("arena/%d/%s", owner, id)))
	return log.With("match_ref", fmt.Sprintf("%x", key[:12]))
}

// Outcome is deliberately bounded. Never pass arbitrary driver or engine errors
// to the logger, since they can contain sensitive inputs.
func Outcome(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, pgx.ErrNoRows):
		return "not_found"
	case errors.Is(err, account.ErrForbidden):
		return "forbidden"
	case errors.Is(err, account.ErrUnauthorized):
		return "unauthorized"
	case errors.Is(err, store.ErrConflict):
		return "conflict"
	case errors.Is(err, store.ErrInvalid):
		return "invalid"
	case errors.Is(err, chess.ErrIllegal):
		return "illegal"
	case errors.Is(err, engine.ErrBusy):
		return "engine_busy"
	case errors.Is(err, engine.ErrProtocol):
		return "engine_protocol"
	case errors.Is(err, engine.ErrInput):
		return "engine_input"
	default:
		return "internal"
	}
}
