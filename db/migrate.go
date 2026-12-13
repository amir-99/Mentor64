package db

import (
	"context"
	"embed"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Migrate(ctx context.Context, p *pgxpool.Pool) (int, error) {
	conn := stdlib.OpenDBFromPool(p)
	defer conn.Close()
	files, _ := fs.Sub(migrations, "migrations")
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, files)
	if err != nil {
		return 0, err
	}
	changes, err := provider.Up(ctx)
	if err != nil {
		return 0, err
	}
	m, err := rivermigrate.New(riverpgxv5.New(p), nil)
	if err != nil {
		return 0, err
	}
	result, err := m.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return 0, err
	}
	return len(changes) + len(result.Versions), nil
}
