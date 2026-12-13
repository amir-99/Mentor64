//go:build integration

package integration

import (
	"os"
	"testing"

	"chess-instructor/db"
	"chess-instructor/internal/chess"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func upgrade(t *testing.T, source *pgxpool.Pool) {
	ctx := t.Context()
	_, err := source.Exec(ctx, "CREATE DATABASE upgrade_test")
	check(t, err)
	cfg := source.Config()
	cfg.ConnConfig.Database = "upgrade_test"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	check(t, err)
	defer pool.Close()
	conn := stdlib.OpenDBFromPool(pool)
	defer conn.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("../db/migrations"))
	check(t, err)
	_, err = provider.UpTo(ctx, 1)
	check(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO users (username,password_hash,salt) VALUES ('upgrade','','')`)
	check(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO games(id,owner,start_fen) VALUES ('prior',1,$1)", chess.Start)
	check(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO positions VALUES ('prior',0,$1,'start')", chess.Start)
	check(t, err)
	_, err = db.Migrate(ctx, pool)
	check(t, err)
	n, err := db.Migrate(ctx, pool)
	check(t, err)
	var fen string
	check(t, pool.QueryRow(ctx, "SELECT fen FROM games JOIN positions ON id=game_id WHERE owner=1 AND game_id='prior'").Scan(&fen))
	if n != 0 || fen != chess.Start {
		t.Fatal(n, fen)
	}
}
