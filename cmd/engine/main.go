package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chess-instructor/internal/engine"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if len(os.Args) == 2 && os.Args[1] == "check" {
		if (engine.Client{URL: "http://127.0.0.1:8081"}).Ready(ctx) != nil {
			os.Exit(1)
		}
		return
	}
	if err := run(ctx); err != nil {
		slog.Error("engine gateway failed")
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	pool := engine.NewPool("/opt/stockfish/stockfish-linux-x86-64-universal")
	defer pool.Close()
	if err := pool.Ready(ctx); err != nil {
		return err
	}
	server := http.Server{Addr: ":8081", Handler: pool.Handler(), ReadTimeout: 3 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		stop, cancel := context.WithTimeout(context.Background(), 7*time.Second)
		defer cancel()
		if err := server.Shutdown(stop); err != nil {
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
