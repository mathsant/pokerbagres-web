// Package dbtest gives tests an isolated PostgreSQL schema. Tests that use it
// are skipped when TEST_DATABASE_URL is not set.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mathsant/pokerbagres-web/db/migrations"
)

// Schema creates a fresh schema, returns a pool whose connections use it, and
// drops it when the test ends. With migrate, the migrations are applied.
func Schema(t testing.TB, migrate bool) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	schema := "test_" + hex.EncodeToString(b)

	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(context.Background())
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if migrate {
		if err := Migrate(ctx, pool, 0); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}
	return pool
}

// Migrate applies the migrations, or rolls them all back when version is -1.
func Migrate(ctx context.Context, pool *pgxpool.Pool, version int64) error {
	if version < 0 {
		return migrations.DownToZero(ctx, pool)
	}
	return migrations.Up(ctx, pool)
}
