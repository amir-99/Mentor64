package main

import (
	"chess-instructor/internal/engine"
	"chess-instructor/internal/ingest"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"chess-instructor/internal/platform"
	"chess-instructor/internal/transport"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "check" {
		c := http.Client{Timeout: 2 * time.Second}
		res, err := c.Get("http://127.0.0.1:8080/api/ready")
		if err != nil {
			os.Exit(1)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	platform.Run(func(ctx context.Context, p *pgxpool.Pool) error {
		gateway := engine.Client{URL: "http://engine:8081"}
		if err := gateway.Ready(ctx); err != nil {
			slog.Warn("engine unavailable at startup")
		}
		sources := ingest.NewSources(os.Getenv("ONLINE_IMPORTS") == "true", "", nil)
		server := &http.Server{Addr: ":8080", Handler: transport.NewWithSources(p, sources), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
		done := make(chan error, 1)
		go func() { done <- server.ListenAndServe() }()
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			stop, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := server.Shutdown(stop); err != nil {
				return err
			}
			if err := <-done; !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		}
	})
}
