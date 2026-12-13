package arena

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"chess-instructor/internal/account"
	"chess-instructor/internal/chess"
	"chess-instructor/internal/engine"
	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
)

func TestArenaLog(t *testing.T) {
	var b bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&b, nil)))
	const marker = "do-not-log-this-command-or-move"
	key := func(owner int64) string {
		b.Reset()
		Logger(t.Context(), owner, marker).Warn("arena.denied", "reason", Outcome(errors.New(marker)))
		if strings.Contains(b.String(), marker) {
			t.Fatal("command or error leaked")
		}
		var row map[string]any
		if json.Unmarshal(b.Bytes(), &row) != nil || row["reason"] != "internal" {
			t.Fatal("missing error category")
		}
		return row["match_ref"].(string)
	}
	if ref := key(123); len(ref) != 24 || ref != key(123) || ref == key(456) {
		t.Fatal("invalid correlation")
	}
	b.Reset()
	Logger(t.Context(), 123, "current").Info("arena.resume", "outcome", "not_found")
	if strings.Contains(b.String(), "match_ref") {
		t.Fatal("no active game should have no match reference")
	}
	for err, want := range map[error]string{
		nil: "ok", account.ErrUnauthorized: "unauthorized", account.ErrForbidden: "forbidden", pgx.ErrNoRows: "not_found",
		store.ErrConflict: "conflict", store.ErrInvalid: "invalid", chess.ErrIllegal: "illegal", engine.ErrInput: "engine_input", engine.ErrBusy: "engine_busy", engine.ErrProtocol: "engine_protocol", context.DeadlineExceeded: "timeout", context.Canceled: "cancelled",
	} {
		if Outcome(err) != want {
			t.Fatal(want)
		}
	}
}
