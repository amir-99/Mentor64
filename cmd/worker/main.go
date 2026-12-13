package main

import (
	"context"
	"time"

	"chess-instructor/internal/jobs"
	"chess-instructor/internal/platform"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	platform.Run(func(ctx context.Context, p *pgxpool.Pool) error {
		c, err := jobs.Client(p)
		if err != nil {
			return err
		}
		if err = c.Start(ctx); err != nil {
			return err
		}
		<-ctx.Done()
		stop, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return c.Stop(stop)
	})
}
