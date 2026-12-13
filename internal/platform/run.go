package platform

import (
	"chess-instructor/internal/observe"
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(run func(context.Context, *pgxpool.Pool) error) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	defer observe.Install()()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := connect(ctx, run); err != nil {
		// Driver errors can contain parameters and credentials.
		slog.Error("service failed", "category", category(err))
		os.Exit(1)
	}
}

func category(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "startup_or_runtime"
}

func connect(ctx context.Context, run func(context.Context, *pgxpool.Pool) error) error {
	password, err := os.ReadFile(os.Getenv("DB_PASSWORD_FILE"))
	if err != nil {
		return err
	}
	cfg, err := pgxpool.ParseConfig("sslmode=disable")
	if err != nil {
		return err
	}
	cfg.ConnConfig.Password = strings.TrimSpace(string(password))
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	cfg.MaxConns = 10
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer p.Close()
	if err = p.Ping(ctx); err != nil {
		return err
	}
	return run(ctx, p)
}
