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

func TestMigrationPublicTables(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := context.Background()
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(sql string) error {
		_, err := pool.Exec(ctx, sql)
		return err
	}

	// A table from before 00003 becomes private, created by its host.
	if _, err := p.DownTo(ctx, 2); err != nil {
		t.Fatalf("down to 2: %v", err)
	}
	if err := exec(`INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status)
		VALUES ('ABCDEFGH', 'old', 10, 20, 6, 'g', 'open')`); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	var visibility, creator string
	if err := pool.QueryRow(ctx, "SELECT visibility, creator_guest_id FROM tables WHERE code = 'ABCDEFGH'").Scan(&visibility, &creator); err != nil {
		t.Fatal(err)
	}
	if visibility != "private" || creator != "g" {
		t.Fatalf("old table: visibility %q, creator %q", visibility, creator)
	}

	insert := func(code, visibility, status, address string) error {
		return exec(`INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, creator_guest_id, status, visibility, creator_address)
			VALUES ('` + code + `', 'x', 10, 20, 6, 'g', 'g', '` + status + `', '` + visibility + `', ` + address + `)`)
	}
	if err := insert("BCDEFGHJ", "public", "open", "'203.0.113.7'"); err != nil {
		t.Fatalf("open public table with address: %v", err)
	}
	for _, tt := range []struct{ name, visibility, status, address string }{
		{"address on a private table", "private", "open", "'203.0.113.7'"},
		{"address on a closed table", "public", "closed", "'203.0.113.7'"},
		{"unknown visibility", "friends", "open", "NULL"},
	} {
		if err := insert("CDEFGHJK", tt.visibility, tt.status, tt.address); err == nil {
			t.Fatalf("%s accepted, want a check violation", tt.name)
		}
	}

	// Rolling back closes the public tables: they must not become private ones.
	if _, err := p.DownTo(ctx, 2); err != nil {
		t.Fatalf("down to 2 again: %v", err)
	}
	for code, want := range map[string]string{"ABCDEFGH": "open", "BCDEFGHJ": "closed"} {
		var status string
		if err := pool.QueryRow(ctx, "SELECT status FROM tables WHERE code = $1", code).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != want {
			t.Fatalf("%s after down: %s, want %s", code, status, want)
		}
	}
}

func TestMigrationAccountsWallet(t *testing.T) {
	pool := dbtest.Schema(t, true)
	ctx := context.Background()
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(sql string) error {
		_, err := pool.Exec(ctx, sql)
		return err
	}
	must := func(sql string) {
		t.Helper()
		if err := exec(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	refused := func(name, sql string) {
		t.Helper()
		if exec(sql) == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	insertTable := func(code, chips string) string {
		return `INSERT INTO tables (code, name, small_blind, big_blind, seat_count, host_guest_id, status` + chips
	}

	// A table from before 00004 plays with table chips.
	if _, err := p.DownTo(ctx, 3); err != nil {
		t.Fatalf("down to 3: %v", err)
	}
	must(insertTable("ABCDEFGH", `) VALUES ('ABCDEFGH', 'old', 10, 20, 6, 'g', 'open')`))
	if _, err := p.UpTo(ctx, 4); err != nil {
		t.Fatalf("up to 4: %v", err)
	}
	var chips string
	if err := pool.QueryRow(ctx, "SELECT chip_kind FROM tables").Scan(&chips); err != nil || chips != "table" {
		t.Fatalf("old table: chip_kind %q, %v", chips, err)
	}
	refused("unknown chip kind", insertTable("", `, chip_kind) VALUES ('BCDEFGHJ', 'x', 10, 20, 6, 'g', 'open', 'gold')`))
	must(insertTable("", `, chip_kind) VALUES ('BCDEFGHJ', 'x', 10, 20, 6, 'g', 'open', 'wallet'), ('CDEFGHJK', 'y', 10, 20, 6, 'g', 'open', 'wallet')`))

	// Accounts: all the personal data, or none once deleted.
	must(`INSERT INTO accounts (google_subject, email, nickname, nickname_key) VALUES ('s1', 'a@x', 'Ana', 'ana')`)
	refused("open account with no email", `INSERT INTO accounts (google_subject, nickname, nickname_key) VALUES ('s2', 'Bia', 'bia')`)
	refused("deleted account with data", `UPDATE accounts SET deleted_at = now()`)
	refused("same google subject", `INSERT INTO accounts (google_subject, email, nickname, nickname_key) VALUES ('s1', 'b@x', 'Bia', 'bia')`)
	refused("same nickname", `INSERT INTO accounts (google_subject, email, nickname, nickname_key) VALUES ('s2', 'b@x', 'ANA', 'ana')`)
	var acct string
	if err := pool.QueryRow(ctx, "SELECT id::text FROM accounts").Scan(&acct); err != nil {
		t.Fatal(err)
	}

	// The ledger only grows and never goes below zero.
	entry := func(seq, kind, amount, balance, key string) string {
		return `INSERT INTO wallet_entries (account_id, seq, kind, amount, balance_after, idempotency_key, created_at)
			VALUES (` + acct + `, ` + seq + `, '` + kind + `', ` + amount + `, ` + balance + `, '` + key + `', now())`
	}
	must(entry("1", "welcome", "100", "100", "k1"))
	refused("same key", entry("2", "refill", "100", "200", "k1"))
	refused("negative balance", entry("2", "refill", "100", "-1", "k2"))
	refused("negative refill", entry("2", "refill", "-100", "0", "k2"))
	refused("update of an entry", `UPDATE wallet_entries SET amount = 5`)
	refused("delete of an entry", `DELETE FROM wallet_entries`)

	// One seat per account.
	seat := func(code string) string {
		return `INSERT INTO table_players (table_id, guest_id, account_id, nickname, nickname_key, seat, stack, status)
			SELECT id, 'acct:1', ` + acct + `, 'Ana', 'ana', 0, 100, 'active' FROM tables WHERE code = '` + code + `'`
	}
	must(seat("BCDEFGHJ"))
	refused("second seat of an account", seat("CDEFGHJK"))
	must(`UPDATE table_players SET seat = NULL`)
	must(seat("CDEFGHJK"))

	if _, err := p.DownTo(ctx, 3); err != nil {
		t.Fatalf("down to 3 again: %v", err)
	}
	var open int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM tables WHERE status = 'open'").Scan(&open); err != nil || open != 1 {
		t.Fatalf("open tables after down = %d, %v; want only the old one", open, err)
	}
	refused("accounts after down", `SELECT 1 FROM accounts`)
}

// Accounts with a password (spec 007): one email, one account, and at least
// one way in.
func TestPasswordLoginMigration(t *testing.T) {
	pool := dbtest.Schema(t, false)
	ctx := t.Context()
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(sql string) error {
		_, err := pool.Exec(ctx, sql)
		return err
	}
	must := func(sql string) {
		t.Helper()
		if err := exec(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	refused := func(name, sql string) {
		t.Helper()
		if exec(sql) == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	if _, err := p.UpTo(ctx, 4); err != nil {
		t.Fatalf("up to 4: %v", err)
	}
	must(`INSERT INTO accounts (google_subject, email, nickname, nickname_key) VALUES ('s1', 'Ana@X.com ', 'Ana', 'ana')`)
	must(`INSERT INTO accounts (deleted_at) VALUES (now())`)
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	var key string
	if err := pool.QueryRow(ctx, "SELECT email_key FROM accounts WHERE google_subject = 's1'").Scan(&key); err != nil || key != "ana@x.com" {
		t.Fatalf("email key = %q, %v", key, err)
	}
	insert := `INSERT INTO accounts (email, email_key, nickname, nickname_key, google_subject, password_hash) VALUES `
	refused("same email", insert+`('a', 'ana@x.com', 'Bia', 'bia', NULL, 'h')`)
	refused("no way in", insert+`('b', 'b@x.com', 'Bia', 'bia', NULL, NULL)`)
	must(insert + `('b', 'b@x.com', 'Bia', 'bia', NULL, 'h')`)
	refused("deleted with a password", `UPDATE accounts SET deleted_at = now(), email = NULL, email_key = NULL, nickname = NULL, nickname_key = NULL WHERE nickname = 'Bia'`)

	flow := `INSERT INTO email_flows (token_hash, purpose, email, email_key, password_hash, code_hash, code_sent_at, code_expires_at, expires_at) VALUES `
	must(flow + `('a', 'signup', 'c', 'c', 'h', 'x', now(), now(), now())`)
	refused("sign-up with no password", flow+`('b', 'signup', 'c', 'c', NULL, 'x', now(), now(), now())`)
	refused("new password for no account", flow+`('b', 'create_password', 'c', 'c', NULL, 'x', now(), now(), now())`)

	if _, err := p.DownTo(ctx, 4); err != nil {
		t.Fatalf("down to 4: %v", err)
	}
	var open int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM accounts WHERE deleted_at IS NULL").Scan(&open); err != nil || open != 2 {
		t.Fatalf("%d open accounts after down, %v", open, err)
	}
	refused("flows after down", `SELECT 1 FROM email_flows`)
}
