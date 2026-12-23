package migrations_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/mathsant/pokerbagres-web/db/migrations"
	"github.com/mathsant/pokerbagres-web/internal/dbtest"
)

func TestMigrationsUpDownUp(t *testing.T) {
	pool := dbtest.Schema(t, false)
	ctx := context.Background()
	if err := dbtest.Migrate(ctx, pool, 0); err != nil {
		t.Fatalf("up: %v", err)
	}
	if err := dbtest.Migrate(ctx, pool, -1); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename LIKE 'table%'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("down left %d tables", n)
	}
	if err := dbtest.Migrate(ctx, pool, 0); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

func TestMigrationsChecks(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := context.Background()
	var id int64
	err := pool.QueryRow(ctx, `INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status)
		VALUES ('ABCDEFGH', 'ok', 10, 20, 6, 'g', 'open') RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("valid insert: %v", err)
	}
	tests := []struct {
		name string
		sql  string
		args []any
	}{
		{"seat_count 1", `INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status)
			VALUES ('ABCDEFGJ', 'x', 10, 20, 1, 'g', 'open')`, nil},
		{"code with I", `INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status)
			VALUES ('ABCDEFGI', 'x', 10, 20, 2, 'g', 'open')`, nil},
		{"negative stack", `INSERT INTO table_players (table_id, guest_id, nickname, nickname_key, seat, stack, status)
			VALUES ($1, 'g', 'Ana', 'ana', 0, -1, 'active')`, []any{id}},
		{"invalid kind", `INSERT INTO table_ledger_entries (table_id, seq, guest_id, kind, amount)
			VALUES ($1, 1, 'g', 'gift', 10)`, []any{id}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, tt.sql, tt.args...); err == nil {
				t.Fatal("insert accepted, want a check violation")
			}
		})
	}
}

func TestMigrationBotsChecks(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := context.Background()
	var id int64
	err := pool.QueryRow(ctx, `INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status)
		VALUES ('ABCDEFGH', 'ok', 10, 20, 6, 'g', 'open') RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("valid insert: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO table_players (table_id, guest_id, nickname, nickname_key, seat, stack, status, bot_level, sat_seq, played)
		VALUES ($1, 'bot:a', 'Dourado', 'dourado', 0, 100, 'active', 'medium', 1, true)`, id); err != nil {
		t.Fatalf("bot insert: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO table_players (table_id, guest_id, nickname, nickname_key, seat, stack, status)
		VALUES ($1, 'g', 'Ana', 'ana', NULL, 0, 'waiting')`, id); err != nil {
		t.Fatalf("waiting insert: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO table_players (table_id, guest_id, nickname, nickname_key, seat, stack, status, bot_level)
		VALUES ($1, 'bot:b', 'Piaba', 'piaba', 1, 100, 'active', 'expert')`, id); err == nil {
		t.Fatal("bot_level 'expert' accepted, want a check violation")
	}

	// Rolling 00002 back drops the waiting row and the bot columns.
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 1); err != nil {
		t.Fatalf("down to 1: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM table_players WHERE status = 'waiting'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("down kept %d waiting rows", n)
	}
	if _, err := pool.Exec(ctx, "SELECT bot_level FROM table_players"); err == nil {
		t.Fatal("bot_level still exists after down")
	}
}
