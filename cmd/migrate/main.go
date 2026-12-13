package main

import (
	"chess-instructor/db"
	"chess-instructor/internal/platform"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"time"
)

func main() {
	platform.Run(func(ctx context.Context, p *pgxpool.Pool) error {
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		n, err := db.Migrate(ctx, p)
		if err == nil {
			slog.Info("schema ready", "applied", n)
		}
		return err
	})
}
