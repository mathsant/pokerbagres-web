// Package migrations embeds the goose SQL migrations and applies them.
package migrations

import (
	"context"
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// FS holds every migration file.
//
//go:embed *.sql
var FS embed.FS

// Up applies every migration not yet applied.
func Up(ctx context.Context, pool *pgxpool.Pool) error {
	return run(ctx, pool, func(p *goose.Provider) error { _, err := p.Up(ctx); return err })
}

// DownToZero rolls every migration back (tests and CI).
func DownToZero(ctx context.Context, pool *pgxpool.Pool) error {
	return run(ctx, pool, func(p *goose.Provider) error { _, err := p.DownTo(ctx, 0); return err })
}

func run(_ context.Context, pool *pgxpool.Pool, f func(*goose.Provider) error) error {
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, db, FS)
	if err != nil {
		return err
	}
	return f(p)
}
